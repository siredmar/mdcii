package screens

type Element struct {
	GadgetID  int
	GFXOffset int
	Button    bool
	OnClick   func() Command
}
