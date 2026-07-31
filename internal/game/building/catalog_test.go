package building

import (
	"encoding/json"
	"testing"

	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

func TestCatalogIDIsCanonical(t *testing.T) {
	source := Source{Format: "test", SHA256: "raw", ParsedSHA256: "parsed"}
	first, err := NewCatalog("1", source, []Definition{
		{ID: "test:2", Name: "Second", Kind: KindBuilding, Width: 2, Height: 2},
		{ID: "test:1", Name: "First", Kind: KindBuilding, Width: 1, Height: 1, Production: Production{Inputs: map[model.Ware]float64{"Wood": 1, "Stone": 2}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewCatalog("1", source, []Definition{
		{ID: "test:1", Name: "First", Kind: KindBuilding, Width: 1, Height: 1, Production: Production{Inputs: map[model.Ware]float64{"Stone": 2, "Wood": 1}}},
		{ID: "test:2", Name: "Second", Kind: KindBuilding, Width: 2, Height: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatalf("canonical catalog ids differ: %q != %q", first.ID, second.ID)
	}
	definitions := first.All()
	if definitions[0].ID != "test:1" {
		t.Fatalf("definitions were not normalized: %+v", definitions)
	}
}

func TestCatalogDefinitionsAreImmutableSnapshots(t *testing.T) {
	input := []Definition{{
		ID: "test:1", Name: "First", Kind: KindBuilding, Width: 1, Height: 1,
		Construction: ConstructionCost{Wares: map[model.Ware]int{"Wood": 2}},
		Production:   Production{Inputs: map[model.Ware]float64{"Stone": 1}},
	}}
	catalog, err := NewCatalog("1", Source{Format: "test", SHA256: "raw", ParsedSHA256: "parsed"}, input)
	if err != nil {
		t.Fatal(err)
	}
	wantID := catalog.ID

	input[0].Name = "Changed"
	input[0].Construction.Wares["Wood"] = 99
	snapshot := catalog.All()
	snapshot[0].Name = "Also changed"
	snapshot[0].Production.Inputs["Stone"] = 99

	definition, ok := catalog.Definition("test:1")
	if !ok || definition.Name != "First" || definition.Construction.Wares["Wood"] != 2 || definition.Production.Inputs["Stone"] != 1 {
		t.Fatalf("catalog mutated through external data: %+v", definition)
	}
	if catalog.ID != wantID {
		t.Fatalf("catalog id changed from %q to %q", wantID, catalog.ID)
	}
}

func TestCatalogRejectsUnknownSchemaValues(t *testing.T) {
	source := Source{Format: "test", SHA256: "raw", ParsedSHA256: "parsed"}
	for name, definition := range map[string]Definition{
		"kind":       {ID: "test:1", Name: "Test", Kind: "unknown", Width: 1, Height: 1},
		"production": {ID: "test:1", Name: "Test", Kind: KindBuilding, Width: 1, Height: 1, Production: Production{Kind: "unknown"}},
		"animation":  {ID: "test:1", Name: "Test", Kind: KindBuilding, Width: 1, Height: 1, Animation: Animation{Mode: "unknown"}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewCatalog("1", source, []Definition{definition}); err == nil {
				t.Fatal("unknown schema value was accepted")
			}
		})
	}
}

func TestCatalogRejectsTamperedContent(t *testing.T) {
	catalog, err := NewCatalog("1", Source{Format: "test", SHA256: "raw", ParsedSHA256: "parsed"}, []Definition{
		{ID: "test:1", Name: "First", Kind: KindBuilding, Width: 1, Height: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	decoded["generator_version"] = "tampered"
	data, err = json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	var loaded Catalog
	if err := json.Unmarshal(data, &loaded); err == nil {
		t.Fatal("tampered catalog was accepted")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	catalog, err := NewCatalog("1", Source{Format: "test", SHA256: "raw", ParsedSHA256: "parsed"}, []Definition{
		{ID: "test:1", Name: "First", Kind: KindBuilding, Width: 1, Height: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	store := NewStore(t.TempDir())
	if err := store.Save(catalog); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(catalog.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != catalog.ID {
		t.Fatalf("loaded id = %q, want %q", loaded.ID, catalog.ID)
	}
	if definition, ok := loaded.Definition("test:1"); !ok || definition.Name != "First" {
		t.Fatalf("loaded definition = %+v found=%v", definition, ok)
	}
}
