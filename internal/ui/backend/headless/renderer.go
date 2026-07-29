package headless

import "github.com/siredmar/mdcii-engine/internal/ui/draw"

type Frame struct {
	Viewport draw.Viewport
	List     draw.List
}

type Renderer struct {
	Frames []Frame
}

func (renderer *Renderer) Render(viewport draw.Viewport, list draw.List, _ draw.ResourceCatalog) error {
	if err := list.Validate(); err != nil {
		return err
	}
	commands := append([]draw.Command(nil), list.Commands...)
	renderer.Frames = append(renderer.Frames, Frame{Viewport: viewport, List: draw.List{Commands: commands}})
	return nil
}
