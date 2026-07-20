package localization

import (
	"fmt"
	"io/fs"
	"strings"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"go.yaml.in/yaml/v3"
)

const DefaultLanguage = "en"

var supportedLanguages = map[string]struct{}{
	"de": {},
	"en": {},
}

func Supported(language string) bool {
	_, ok := supportedLanguages[strings.ToLower(language)]
	return ok
}

func Load(language string) (Catalog, error) {
	language = strings.ToLower(language)
	if !Supported(language) {
		return Catalog{}, fmt.Errorf("unsupported language %q; supported languages are de and en", language)
	}
	return LoadFS(builtinTexts, "texts/"+language+".yaml")
}

func LoadFS(source fs.FS, path string) (Catalog, error) {
	data, err := fs.ReadFile(source, path)
	if err != nil {
		return Catalog{}, fmt.Errorf("read language file %q: %w", path, err)
	}
	var texts Catalog
	if err := yaml.Unmarshal(data, &texts); err != nil {
		return Catalog{}, fmt.Errorf("decode language file %q: %w", path, err)
	}
	if err := texts.Validate(buildingcatalog.Default()); err != nil {
		return Catalog{}, fmt.Errorf("validate language file %q: %w", path, err)
	}
	return texts, nil
}
