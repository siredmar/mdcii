package scenario

type Category string

const (
	Endless       Category = "Endless game"
	Original      Category = "Original mission"
	Addon         Category = "Add-on mission"
	Campaign      Category = "Campaign"
	CODDefinition Category = "COD scenario"
)

type Source uint8

const (
	SaveSource Source = iota
	CODSource
)

type Scenario struct {
	Name        string
	Path        string
	Category    Category
	Stars       int
	Campaign    int
	Mission     int
	Description string
	Source      Source
}

func (scenario Scenario) Startable() bool {
	return scenario.Source == SaveSource && scenario.Path != ""
}
