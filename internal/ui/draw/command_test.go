package draw

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

func TestDrawListPreservesCommandOrder(t *testing.T) {
	var list List
	list.Add(FillRect{})
	list.Add(PushClip{Rect: core.Rect{W: 10, H: 10}})
	list.Add(Image{Ref: ImageRef{Collection: "menu/start.bsh", Frame: 1}})
	list.Add(Text{Value: "row"})
	list.Add(PopClip{})

	if _, ok := list.Commands[0].(FillRect); !ok {
		t.Fatalf("command 0 = %T", list.Commands[0])
	}
	if _, ok := list.Commands[2].(Image); !ok {
		t.Fatalf("command 2 = %T", list.Commands[2])
	}
	if _, ok := list.Commands[3].(Text); !ok {
		t.Fatalf("command 3 = %T", list.Commands[3])
	}
	if err := list.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestDrawListRejectsInvalidClipStack(t *testing.T) {
	if err := (List{Commands: []Command{PopClip{}}}).Validate(); err == nil {
		t.Fatal("expected empty clip stack error")
	}
	if err := (List{Commands: []Command{PushClip{}}}).Validate(); err == nil {
		t.Fatal("expected unclosed clip error")
	}
}
