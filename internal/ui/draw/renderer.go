package draw

type Renderer interface {
	Render(Viewport, List, ResourceCatalog) error
}
