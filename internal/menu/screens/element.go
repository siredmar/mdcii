package screens

type Element struct {
	GadgetID int
	Button   bool
	OnClick  func() Command
}
