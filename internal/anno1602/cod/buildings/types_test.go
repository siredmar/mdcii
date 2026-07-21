package buildings

import "testing"

func TestKindIsBeach(t *testing.T) {
	for _, kind := range []Kind{KindBeachMouth, KindBeach, KindBeachCornerI, KindBeachCornerII, KindBeachCornerIII, KindBeachRuin, KindWallBeach} {
		if !kind.IsBeach() {
			t.Errorf("%s should be classified as beach", kind)
		}
	}
	for _, kind := range []Kind{KindGround, KindRock, KindSlope, KindBeachHouse, KindSea} {
		if kind.IsBeach() {
			t.Errorf("%s should not be classified as beach", kind)
		}
	}
}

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
