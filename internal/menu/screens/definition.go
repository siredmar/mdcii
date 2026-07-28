package screens

type Definition struct {
	ID       ID
	Elements []Element
	Texts    []Text
	Regions  []Region
}

func (definition Definition) FindElement(gadgetID int) (Element, bool) {
	for _, element := range definition.Elements {
		if element.GadgetID == gadgetID {
			return element, true
		}
	}
	return Element{}, false
}

func (definition Definition) FindRegion(id int) (Region, bool) {
	for _, region := range definition.Regions {
		if region.ID == id {
			return region, true
		}
	}
	return Region{}, false
}
