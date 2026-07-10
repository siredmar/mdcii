package immediate

func (c *Context) Panel(id string, r Rect) {
	if r.Contains(c.input.MouseX, c.input.MouseY) {
		c.captureMouse = true
	}
	c.draw.Rects = append(c.draw.Rects, ColoredRect{Rect: r, Color: panelColor})
	c.panelStack = append(c.panelStack, panelState{
		id:   id,
		rect: r,
		cursor: Rect{
			X: r.X + defaultPadding,
			Y: r.Y + defaultPadding,
			W: r.W - defaultPadding*2,
			H: r.H - defaultPadding*2,
		},
	})
}

func (c *Context) EndPanel() {
	if len(c.panelStack) == 0 {
		return
	}
	c.panelStack = c.panelStack[:len(c.panelStack)-1]
}

func (c *Context) Text(text string) {
	r := c.advance(defaultLineH)
	if r.W <= 0 {
		return
	}
	c.draw.Text = append(c.draw.Text, TextRun{
		X:     r.X,
		Y:     r.Y,
		Text:  text,
		Size:  12,
		Color: textColor,
	})
}

func (c *Context) Button(id, label string) bool {
	r := c.advance(buttonH)
	if r.W <= 0 {
		return false
	}
	hovered := r.Contains(c.input.MouseX, c.input.MouseY)
	if hovered {
		c.captureMouse = true
	}
	color := buttonColor
	if hovered {
		color = buttonHoverColor
	}
	c.draw.Rects = append(c.draw.Rects, ColoredRect{Rect: r, Color: color})
	c.draw.Text = append(c.draw.Text, TextRun{
		X:     r.X + defaultPadding,
		Y:     r.Y + 5,
		Text:  label,
		Size:  12,
		Color: textColor,
	})
	return hovered && c.input.MousePressed[MouseButtonLeft]
}
