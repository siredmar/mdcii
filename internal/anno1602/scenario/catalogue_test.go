package scenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadBuildsSortedScenarioCatalogue(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "SzEnEs")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}

	writeScenario(t, directory, "Addon.szs", scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 1, 0}),
	))
	writeScenario(t, directory, "Mission12.szs", scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 1, 0}),
		chunkInt32("SZENE_MISSNR", 12),
	))
	writeScenario(t, directory, "Endless0.szs", scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 0xA8, 0x68}),
	))
	writeScenario(t, directory, "Grunder02.szs", scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 1, 0}),
		chunkInt32("SZENE_KAMPAGNE", 1),
		chunkInt32("SZENE_MISSNR", 2),
	))
	writeScenario(t, directory, "Einfuehrungsspiel.szs", scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 1, 0}),
	))

	got, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	wantNames := []string{"Endless", "Mission", "Addon", "Grunder"}
	wantCategories := []Category{Endless, Original, Addon, Campaign}
	if len(got) != len(wantNames) {
		t.Fatalf("scenario count = %d, want %d", len(got), len(wantNames))
	}
	for index := range wantNames {
		if got[index].Name != wantNames[index] || got[index].Category != wantCategories[index] {
			t.Fatalf("scenario %d = %+v, want %q/%q", index, got[index], wantNames[index], wantCategories[index])
		}
		if !filepath.IsAbs(got[index].Path) {
			t.Fatalf("scenario path = %q, want absolute path", got[index].Path)
		}
	}
}

func TestLoadWithoutScenarioDirectoryReturnsEmptyCatalogue(t *testing.T) {
	got, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("catalogue = %+v, want empty", got)
	}
}

func TestLoadReportsMalformedScenario(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "SZENES")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	writeScenario(t, directory, "Broken.szs", []byte{1, 2, 3})

	if _, err := Load(root); err == nil {
		t.Fatal("Load() succeeded for malformed scenario")
	}
}

func TestLoadAddsCODScenarioDefinitions(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "SZENES")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	writeCODScenario(t, directory, "Endless1.cod", `
Objekt: SZENE
  Nummer: 0
    Complevel: 2
    Text: 0, "First line"
    Text: 1, "Second line"
    Spezialtxt: 0, "* Special condition"
  EndObj
EndObj
`)

	got, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("scenario count = %d, want 1", len(got))
	}
	wantDescription := "First line\nSecond line\n\n* Special condition"
	if got[0].Name != "Endless1" || got[0].Category != CODDefinition || got[0].Stars != 2 ||
		got[0].Description != wantDescription || got[0].Source != CODSource {
		t.Fatalf("COD scenario = %+v", got[0])
	}
	if !filepath.IsAbs(got[0].Path) || got[0].Startable() {
		t.Fatalf("COD scenario path/startability = %q/%v", got[0].Path, got[0].Startable())
	}
}

func TestLoadPrefersPlayableScenarioOverMatchingCODDefinition(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "SZENES")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	writeScenario(t, directory, "Mission12.szs", scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 1, 0}),
		chunkInt32("SZENE_MISSNR", 12),
	))
	writeCODScenario(t, directory, "mission12.COD", `
Objekt: SZENE
  Nummer: 0
    Text: 0, "Duplicate definition"
  EndObj
EndObj
`)

	got, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Source != SaveSource || filepath.Ext(got[0].Path) != ".szs" {
		t.Fatalf("catalogue = %+v", got)
	}
}

func TestLoadReportsMalformedCODDefinition(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "SZENES")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	writeCODScenario(t, directory, "Broken.cod", "Objekt: BROKEN\nEndObj")

	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "Broken.cod") || !strings.Contains(err.Error(), "SZENE") {
		t.Fatalf("Load() error = %v", err)
	}
}

func TestLoadInstalledCODScenarios(t *testing.T) {
	root := os.Getenv("MDCII_TEST_ANNO_DIR")
	if root == "" {
		t.Skip("set MDCII_TEST_ANNO_DIR for installed COD scenario integration")
	}
	got, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	codCount := 0
	for _, entry := range got {
		if entry.Source != CODSource {
			continue
		}
		codCount++
		if entry.Category != CODDefinition || !strings.EqualFold(filepath.Ext(entry.Path), ".cod") || entry.Startable() {
			t.Fatalf("COD scenario = %+v", entry)
		}
	}
	if codCount == 0 {
		t.Fatal("catalogue has no COD scenarios")
	}
	t.Logf("loaded %d COD scenarios", codCount)
}

func writeScenario(t *testing.T, directory, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeCODScenario(t *testing.T, directory, name, content string) {
	t.Helper()
	data := []byte(content + "\n")
	for index, value := range data {
		data[index] = -value
	}
	writeScenario(t, directory, name, data)
}
