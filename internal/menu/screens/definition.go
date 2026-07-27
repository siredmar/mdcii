package screens

type Definition struct {
	ID       ID
	Elements []Element
}

func (definition Definition) FindElement(gadgetID int) (Element, bool) {
	for _, element := range definition.Elements {
		if element.GadgetID == gadgetID {
			return element, true
		}
	}
	return Element{}, false
}
