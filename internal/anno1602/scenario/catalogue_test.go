package scenario

import (
	"os"
	"path/filepath"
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

func writeScenario(t *testing.T, directory, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}
