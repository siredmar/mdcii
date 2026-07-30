package gadget

import (
	"image"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod/basegad"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

func TestBlueprintPreservesGADGeometryAndFrames(t *testing.T) {
	blueprint := BlueprintFrom(basegad.BaseGadGadget{
		Id: 1002, Gfxnr: 13, Pressoff: 4, Noselflg: 1,
		Pos:  basegad.BaseGadPos{X: 120, Y: 370},
		Size: basegad.BaseGadSize{W: 329, H: 53},
	}, "menu/start.bsh")

	if blueprint.GadgetID != 1002 || blueprint.Bounds != (core.Rect{X: 120, Y: 370, W: 329, H: 53}) {
		t.Fatalf("blueprint = %+v", blueprint)
	}
	if blueprint.Base != (draw.ImageRef{Collection: "menu/start.bsh", Frame: 13}) || blueprint.PressOff != 4 || !blueprint.Flags.NoSelection {
		t.Fatalf("blueprint graphics = %+v", blueprint)
	}
}

func TestSkinMapsCustomControlStatesToBSHFrames(t *testing.T) {
	blueprint := Blueprint{Base: draw.ImageRef{Collection: "menu/start.bsh", Frame: 20}}
	skin := Skin(blueprint, StateFrames{
		0:                           0,
		core.Hovered:                1,
		core.Checked:                2,
		core.Checked | core.Hovered: 3,
	})
	drawable := skin.Resolve(core.Checked | core.Hovered)
	sprite, ok := drawable.(theme.Sprite)
	if !ok || sprite.Ref.Frame != 23 {
		t.Fatalf("checked hover drawable = %#v", drawable)
	}
}

func TestButtonFramesUsesGADAlternateFrameForHoverByDefault(t *testing.T) {
	blueprint := Blueprint{
		Base:     draw.ImageRef{Collection: "menu/start.bsh", Frame: 20},
		PressOff: 4,
	}
	skin := Skin(blueprint, ButtonFrames(blueprint, 0))

	for _, state := range []core.VisualState{core.Hovered, core.Pressed, core.Hovered | core.Pressed} {
		drawable := skin.Resolve(state)
		sprite, ok := drawable.(theme.Sprite)
		if !ok || sprite.Ref.Frame != 24 {
			t.Fatalf("state %v drawable = %#v, want frame 24", state, drawable)
		}
	}
}

func TestBuilderRequiresExplicitWidgetMeaning(t *testing.T) {
	blueprint := Blueprint{GadgetID: 1002, Bounds: core.Rect{W: 10, H: 20}, Base: draw.ImageRef{Collection: "menu", Frame: 5}, PressOff: 2}
	builder := Builder{Catalog: NewCatalogFromBlueprints(blueprint), Prefix: "screen"}
	imageWidget, err := builder.Image(1002)
	if err != nil {
		t.Fatal(err)
	}
	output := core.Output{Kind: core.Activate}
	buttonWidget, err := builder.Button(1002, ButtonFrames(blueprint, 1), controls.Action{Output: &output})
	if err != nil {
		t.Fatal(err)
	}
	if imageWidget.HitTest() || !buttonWidget.HitTest() || imageWidget.ID() != buttonWidget.ID() {
		t.Fatalf("image=%+v button=%+v", imageWidget, buttonWidget)
	}
}

func TestBuilderOffsetsGadgetsAndSelectsStaticFrame(t *testing.T) {
	blueprint := Blueprint{
		GadgetID: 1002,
		Bounds:   core.Rect{X: 10, Y: 20, W: 30, H: 40},
		Base:     draw.ImageRef{Collection: "menu", Frame: 5},
	}
	builder := Builder{
		Catalog: NewCatalogFromBlueprints(blueprint),
		Prefix:  "screen",
		Offset:  core.Point{X: 100, Y: 200},
	}
	imageWidget, err := builder.ImageFrame(1002, 3)
	if err != nil {
		t.Fatal(err)
	}
	if imageWidget.Bounds() != (core.Rect{X: 110, Y: 220, W: 30, H: 40}) {
		t.Fatalf("bounds = %+v", imageWidget.Bounds())
	}
	sprite, ok := imageWidget.Drawable.(theme.Sprite)
	if !ok || sprite.Ref != (draw.ImageRef{Collection: "menu", Frame: 8}) {
		t.Fatalf("drawable = %#v", imageWidget.Drawable)
	}
}

func TestResourcesResolveRegisteredBSHFrames(t *testing.T) {
	resources := NewResources()
	want := image.NewRGBA(image.Rect(0, 0, 2, 3))
	resources.RegisterImages("menu/start.bsh", map[int]image.Image{7: want})
	got, ok := resources.Image(draw.ImageRef{Collection: "menu/start.bsh", Frame: 7})
	if !ok || got != want {
		t.Fatalf("image = %#v, found = %v", got, ok)
	}
}

func TestZEIFontHandlesMissingDecodedFont(t *testing.T) {
	font := NewZEIFont(nil)
	if got := font.Render("text", 20, draw.White); got != nil {
		t.Fatalf("rendered image = %#v", got)
	}

	resources := NewResources()
	resources.RegisterFont("menu", font)
	if _, ok := resources.Font("menu"); !ok {
		t.Fatal("registered ZEI font was not resolved")
	}
}
