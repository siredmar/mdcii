package game

import (
	"testing"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
)

func TestBundledAtlasContainsBuildCatalogGraphicIDs(t *testing.T) {
	gameDir := "/home/armin/games/anno1602"
	atlasObj := testsupport.LoadGfxAtlas(t, gameDir)
	for _, category := range buildingcatalog.Default().OrderedCategories() {
		for _, building := range category.Buildings {
			if _, ok := atlasObj.ImagesMeta[building.Graphic.AtlasID]; !ok {
				t.Fatalf("building %q atlas id %d is missing", building.ID, building.Graphic.AtlasID)
			}
		}
	}
}
