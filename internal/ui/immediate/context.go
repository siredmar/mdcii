package immediate

const (
	defaultPadding = 8
	defaultLineH   = 16
	defaultGap     = 6
	buttonH        = 22
)

var (
	panelColor       = Color{R: 0x18, G: 0x1C, B: 0x22, A: 0xDC}
	buttonColor      = Color{R: 0x34, G: 0x3A, B: 0x44, A: 0xFF}
	buttonHoverColor = Color{R: 0x48, G: 0x52, B: 0x60, A: 0xFF}
	textColor        = Color{R: 0xF0, G: 0xF0, B: 0xF0, A: 0xFF}
)

type Context struct {
	input        InputFrame
	draw         DrawData
	panelStack   []panelState
	captureMouse bool
}

type panelState struct {
	id     string
	rect   Rect
	cursor Rect
}

func (c *Context) BeginFrame(input InputFrame) {
	c.input = input
	c.draw = DrawData{}
	c.panelStack = c.panelStack[:0]
	c.captureMouse = false
}

func (c *Context) EndFrame() DrawData {
	return c.draw
}

func (c *Context) WantCaptureMouse() bool {
	return c.captureMouse
}

func (c *Context) currentPanel() *panelState {
	if len(c.panelStack) == 0 {
		return nil
	}
	return &c.panelStack[len(c.panelStack)-1]
}

func (c *Context) advance(h float64) Rect {
	p := c.currentPanel()
	if p == nil {
		return Rect{}
	}
	r := Rect{
		X: p.cursor.X,
		Y: p.cursor.Y,
		W: p.cursor.W,
		H: h,
	}
	p.cursor.Y += h + defaultGap
	return r
}
