package scenario

type Category string

const (
	Endless  Category = "Endless game"
	Original Category = "Original mission"
	Addon    Category = "Add-on mission"
	Campaign Category = "Campaign"
)

type Scenario struct {
	Name        string
	Path        string
	Category    Category
	Stars       int
	Campaign    int
	Mission     int
	Description string
}
