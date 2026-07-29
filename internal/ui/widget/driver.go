package widget

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Driver struct {
	Runtime   *Runtime
	Renderer  draw.Renderer
	Resources draw.ResourceCatalog
}

func NewDriver(runtime *Runtime, renderer draw.Renderer, resources draw.ResourceCatalog) *Driver {
	if runtime == nil {
		runtime = &Runtime{}
	}
	return &Driver{Runtime: runtime, Renderer: renderer, Resources: resources}
}

func (driver *Driver) Frame(root Widget, input core.InputFrame) (FrameResult, error) {
	result, err := driver.Runtime.Frame(root, input)
	if err != nil || driver.Renderer == nil {
		return result, err
	}
	viewport := draw.Viewport{Size: input.Viewport, Scale: 1}
	if err := driver.Renderer.Render(viewport, result.Draw, driver.Resources); err != nil {
		return FrameResult{}, err
	}
	return result, nil
}
