package buildings

import "testing"

func TestProdtypKindMapCoversOriginalProductionKinds(t *testing.T) {
	tests := map[string]Prodtyp{
		"HANDWERK":   ProdtypCraftsmanship,
		"MINE":       ProdtypMine,
		"ROHERZ":     ProdtypRawOre,
		"ROHSTOFF":   ProdtypRawMaterial,
		"ROHSTWACHS": ProdtypRawGrowth,
	}

	for raw, want := range tests {
		if got := ProdtypKindMap[raw]; got != want {
			t.Fatalf("ProdtypKindMap[%q] = %q, want %q", raw, got, want)
		}
	}
}
