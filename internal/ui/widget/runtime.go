package widget

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Runtime struct {
	hot    core.ID
	active core.ID
	focus  core.ID
}

type FrameResult struct {
	Draw           draw.List
	Outputs        []core.Output
	CapturePointer bool
	CaptureKeys    bool
}

func (runtime *Runtime) Frame(root Widget, input core.InputFrame) (FrameResult, error) {
	if root == nil {
		return FrameResult{}, nil
	}
	nodes, err := collect(root)
	if err != nil {
		return FrameResult{}, err
	}
	if _, ok := nodes[runtime.active]; runtime.active != "" && !ok {
		runtime.active = ""
	}
	if _, ok := nodes[runtime.focus]; runtime.focus != "" && !ok {
		runtime.focus = ""
	}

	path := hitPath(root, input.Pointer, core.Rect{})
	runtime.hot = deepestInteractive(path)
	context := &EventContext{}
	movePath := path
	if runtime.active != "" {
		movePath = pathTo(root, runtime.active)
	}
	routePointer(movePath, context, core.Event{Kind: core.EventPointerMove, Pointer: input.Pointer})

	for button := core.PointerButton(0); button < core.PointerButtonCount; button++ {
		if !input.PointerPressed[button] {
			continue
		}
		if button == core.PointerPrimary {
			runtime.active = runtime.hot
			runtime.focus = ""
			if node, ok := nodes[runtime.hot]; ok && canFocus(node) {
				runtime.focus = runtime.hot
			}
		}
		routePointer(path, context, core.Event{Kind: core.EventPointerDown, Pointer: input.Pointer, Button: button})
	}
	if input.WheelY != 0 {
		for index := len(path) - 1; index >= 0; index-- {
			handler, ok := path[index].(WheelHandler)
			if ok && path[index].Enabled() && handler.Wheel(context, input.WheelY) {
				break
			}
		}
	}
	runtime.handleKeys(root, nodes, context, input)
	for button := core.PointerButton(0); button < core.PointerButtonCount; button++ {
		if !input.PointerReleased[button] {
			continue
		}
		releasePath := path
		if button == core.PointerPrimary && runtime.active != "" {
			releasePath = pathTo(root, runtime.active)
		}
		routePointer(releasePath, context, core.Event{Kind: core.EventPointerUp, Pointer: input.Pointer, Button: button})
		if button == core.PointerPrimary {
			active := runtime.active
			runtime.active = ""
			if active != "" && active == runtime.hot {
				if node, ok := nodes[active]; ok && node.Enabled() {
					if activator, ok := node.(Activator); ok {
						activator.Activate(context)
					}
				}
			}
		}
	}
	routeSignals(nodes, context)

	result := FrameResult{
		Outputs:        append([]core.Output(nil), context.outputs...),
		CapturePointer: runtime.hot != "" || runtime.active != "",
		CaptureKeys:    runtime.focus != "",
	}
	paintTree(root, runtime, &result.Draw)
	if err := result.Draw.Validate(); err != nil {
		return FrameResult{}, err
	}
	return result, nil
}

func routePointer(path []Widget, context *EventContext, event core.Event) {
	for index := len(path) - 1; index >= 0; index-- {
		node := path[index]
		handler, ok := node.(PointerHandler)
		if !ok || !node.Enabled() {
			continue
		}
		bounds := node.Bounds()
		event.LocalPointer = core.Point{X: event.Pointer.X - bounds.X, Y: event.Pointer.Y - bounds.Y}
		if handler.Pointer(context, event) {
			return
		}
	}
}

func (runtime *Runtime) handleKeys(root Widget, nodes map[core.ID]Widget, context *EventContext, input core.InputFrame) {
	for _, key := range []core.Key{core.KeyEscape, core.KeyTab, core.KeyUp, core.KeyDown, core.KeyLeft, core.KeyRight, core.KeyEnter, core.KeySpace} {
		if !input.KeysPressed[key] {
			continue
		}
		path := pathTo(root, runtime.focus)
		handled := false
		for index := len(path) - 1; index >= 0; index-- {
			handler, ok := path[index].(KeyHandler)
			if ok && path[index].Enabled() && handler.Key(context, key) {
				handled = true
				break
			}
		}
		if handled {
			continue
		}
		switch key {
		case core.KeyEscape:
			runtime.active = ""
			runtime.focus = ""
		case core.KeyTab:
			runtime.focus = nextFocus(root, runtime.focus)
		case core.KeyEnter, core.KeySpace:
			if node, ok := nodes[runtime.focus]; ok && node.Enabled() {
				if activator, ok := node.(Activator); ok {
					activator.Activate(context)
				}
			}
		}
	}
}

func pathTo(root Widget, target core.ID) []Widget {
	if root == nil || !root.Visible() {
		return nil
	}
	if root.ID() == target {
		return []Widget{root}
	}
	for _, child := range root.Children() {
		if path := pathTo(child, target); len(path) > 0 {
			return append([]Widget{root}, path...)
		}
	}
	return nil
}

func nextFocus(root Widget, current core.ID) core.ID {
	var candidates []core.ID
	var visit func(Widget)
	visit = func(node Widget) {
		if node == nil || !node.Visible() {
			return
		}
		if node.HitTest() && node.Enabled() && canFocus(node) {
			candidates = append(candidates, node.ID())
		}
		for _, child := range node.Children() {
			visit(child)
		}
	}
	visit(root)
	if len(candidates) == 0 {
		return ""
	}
	for index, id := range candidates {
		if id == current {
			return candidates[(index+1)%len(candidates)]
		}
	}
	return candidates[0]
}

func canFocus(node Widget) bool {
	if focusable, ok := node.(Focusable); ok {
		return focusable.Focusable()
	}
	if _, ok := node.(Activator); ok {
		return true
	}
	_, ok := node.(KeyHandler)
	return ok
}

func collect(root Widget) (map[core.ID]Widget, error) {
	nodes := make(map[core.ID]Widget)
	var visit func(Widget) error
	visit = func(node Widget) error {
		if node == nil || !node.Visible() {
			return nil
		}
		id := node.ID()
		if !id.Valid() {
			return fmt.Errorf("invalid widget ID %q", id)
		}
		if _, exists := nodes[id]; exists {
			return fmt.Errorf("duplicate widget ID %q", id)
		}
		nodes[id] = node
		for _, child := range node.Children() {
			if err := visit(child); err != nil {
				return err
			}
		}
		return nil
	}
	return nodes, visit(root)
}

func hitPath(node Widget, point core.Point, clip core.Rect) []Widget {
	if node == nil || !node.Visible() || !node.Bounds().Contains(point) {
		return nil
	}
	if !clip.Empty() && !clip.Contains(point) {
		return nil
	}
	nextClip := clip
	if clipper, ok := node.(Clipper); ok && clipper.ClipChildren() {
		if nextClip.Empty() {
			nextClip = node.Bounds()
		} else {
			nextClip = nextClip.Intersect(node.Bounds())
		}
	}
	children := node.Children()
	for index := len(children) - 1; index >= 0; index-- {
		if path := hitPath(children[index], point, nextClip); len(path) > 0 {
			return append([]Widget{node}, path...)
		}
	}
	return []Widget{node}
}

func deepestInteractive(path []Widget) core.ID {
	for index := len(path) - 1; index >= 0; index-- {
		if path[index].HitTest() && path[index].Enabled() {
			return path[index].ID()
		}
	}
	return ""
}

func routeSignals(nodes map[core.ID]Widget, context *EventContext) {
	for len(context.signals) > 0 {
		signal := context.signals[0]
		context.signals = context.signals[1:]
		node, ok := nodes[signal.Target]
		if !ok || !node.Enabled() {
			continue
		}
		if handler, ok := node.(SignalHandler); ok {
			handler.Signal(context, signal)
		}
	}
}

func paintTree(node Widget, runtime *Runtime, list *draw.List) {
	if node == nil || !node.Visible() {
		return
	}
	state := core.VisualState(0)
	if node.ID() == runtime.hot {
		state |= core.Hovered
	}
	if node.ID() == runtime.active {
		state |= core.Pressed
	}
	if node.ID() == runtime.focus {
		state |= core.Focused
	}
	if !node.Enabled() {
		state |= core.Disabled
	}
	if provider, ok := node.(VisualStateProvider); ok {
		state |= provider.VisualState()
	}
	node.Paint(PaintContext{Draw: list, State: state})
	clipped := false
	if clipper, ok := node.(Clipper); ok && clipper.ClipChildren() {
		list.Add(draw.PushClip{Rect: node.Bounds()})
		clipped = true
	}
	for _, child := range node.Children() {
		paintTree(child, runtime, list)
	}
	if clipped {
		list.Add(draw.PopClip{})
	}
}
