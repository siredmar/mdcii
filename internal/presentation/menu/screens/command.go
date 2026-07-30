package screens

type Command interface {
	IsMenuCommand()
}

type Navigate struct {
	Target ID
}

func (Navigate) IsMenuCommand() {}
