package buildings

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	files "github.com/siredmar/mdcii-engine/internal/anno1602/fs"
	"github.com/siredmar/mdcii-engine/internal/asset/anno1602/cachepath"
)

const (
	cacheVersion = 2

	// Filename is the shared parsed haeuser.cod catalog filename.
	Filename = "haeuser-v2.json"
)

// Source is one decoded HAEUSER.COD together with fingerprints of the original
// bytes and the normalized decoded entries. The hashes let importers detect
// changed source data without leaking the COD representation into game state.
type Source struct {
	Catalog      *buildingscod.Buildings
	SHA256       string
	ParsedSHA256 string
}

// Load returns the cached haeuser.cod building catalog, generating it when the
// cache file does not exist.
func Load(originalGameDir string) (*buildingscod.Buildings, error) {
	cacheDir, err := cachepath.CacheDir()
	if err != nil {
		return nil, err
	}
	return load(filepath.Join(cacheDir, Filename), func() (*buildingscod.Buildings, error) {
		return generate(originalGameDir)
	})
}

// LoadSource returns the decoded catalog and source fingerprints. Parsed
// caches are keyed by the original file hash, so two HAEUSER.COD versions can
// never silently share one cached catalog.
func LoadSource(originalGameDir string) (Source, error) {
	if originalGameDir == "" {
		return Source{}, fmt.Errorf("original game directory is required")
	}
	resolver, err := files.New(originalGameDir)
	if err != nil {
		return Source{}, err
	}
	haeuserPath, err := resolver.FindPathForFile("haeuser.cod")
	if err != nil {
		return Source{}, err
	}
	raw, err := os.ReadFile(haeuserPath)
	if err != nil {
		return Source{}, err
	}
	rawHash := fmt.Sprintf("%x", sha256.Sum256(raw))

	cacheDir, err := cachepath.CacheDir()
	if err != nil {
		return Source{}, err
	}
	catalog, err := load(filepath.Join(cacheDir, sourceCacheFilename(rawHash)), func() (*buildingscod.Buildings, error) {
		return generateWithResolver(resolver, haeuserPath)
	})
	if err != nil {
		return Source{}, err
	}
	parsed, err := json.Marshal(catalog.BuildingsVector)
	if err != nil {
		return Source{}, fmt.Errorf("fingerprint parsed haeuser catalog: %w", err)
	}
	return Source{
		Catalog:      catalog,
		SHA256:       rawHash,
		ParsedSHA256: fmt.Sprintf("%x", sha256.Sum256(parsed)),
	}, nil
}

func sourceCacheFilename(rawHash string) string {
	return fmt.Sprintf("haeuser-v%d-%s.json", cacheVersion, rawHash)
}

func load(cachePath string, generateCatalog func() (*buildingscod.Buildings, error)) (*buildingscod.Buildings, error) {
	catalog, err := read(cachePath)
	if err == nil {
		log.Printf("asset cache: reusing haeuser catalog %s", cachePath)
		return catalog, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load cached haeuser catalog: %w", err)
	}

	log.Printf("asset cache: creating haeuser catalog %s", cachePath)
	catalog, err = generateCatalog()
	if err != nil {
		return nil, err
	}
	if err := Write(cachePath, catalog); err != nil {
		return nil, fmt.Errorf("write haeuser catalog cache: %w", err)
	}
	log.Printf("asset cache: created haeuser catalog %s", cachePath)
	return catalog, nil
}

func read(cachePath string) (*buildingscod.Buildings, error) {
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return nil, err
	}
	var entries []*buildingscod.Building
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return catalogFromEntries(entries)
}

func catalogFromEntries(entries []*buildingscod.Building) (*buildingscod.Buildings, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("haeuser catalog is empty")
	}
	byID := make(map[int]*buildingscod.Building, len(entries))
	uniqueEntries := make([]*buildingscod.Building, 0, len(entries))
	for index, building := range entries {
		if building == nil {
			return nil, fmt.Errorf("haeuser catalog entry %d is null", index)
		}
		if _, exists := byID[building.Id]; exists {
			log.Printf("warning: duplicate haeuser building ID %d; skipping later entry", building.Id)
			continue
		}
		byID[building.Id] = building
		uniqueEntries = append(uniqueEntries, building)
	}
	return &buildingscod.Buildings{
		IdOffset:        20000,
		Buildings:       byID,
		BuildingsVector: uniqueEntries,
	}, nil
}

// Write atomically publishes a parsed building catalog at cachePath.
func Write(cachePath string, catalog *buildingscod.Buildings) error {
	if catalog == nil {
		return fmt.Errorf("haeuser catalog is nil")
	}
	data, err := json.MarshalIndent(catalog.BuildingsVector, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(cachePath), "."+filepath.Base(cachePath)+"-*")
	if err != nil {
		return err
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)

	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Chmod(0o644); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryName, cachePath)
}

func generate(originalGameDir string) (*buildingscod.Buildings, error) {
	if originalGameDir == "" {
		return nil, fmt.Errorf("original game directory is required")
	}
	f, err := files.New(originalGameDir)
	if err != nil {
		return nil, err
	}
	haeuserPath, err := f.FindPathForFile("haeuser.cod")
	if err != nil {
		return nil, err
	}
	return generateWithResolver(f, haeuserPath)
}

func generateWithResolver(f *files.Resolver, haeuserPath string) (*buildingscod.Buildings, error) {
	haeuserCod, err := cod.NewCodWithResolver(f, haeuserPath, true)
	if err != nil {
		return nil, err
	}
	if err := haeuserCod.Parse(); err != nil {
		return nil, err
	}
	return buildingscod.NewBuildings(haeuserCod)
}
