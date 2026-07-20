package buildmenu

import buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"

const (
	PaletteColumns  = 4
	PaletteRows     = 2
	PalettePageSize = PaletteColumns * PaletteRows
)

type State struct {
	Active           bool
	Category         buildingcatalog.CategoryID
	Page             int
	SelectedBuilding buildingcatalog.BuildingID
	Demolition       bool
}

func (s *State) Enter() {
	s.Active = true
}

func (s *State) Close() {
	*s = State{}
}

func (s *State) SelectCategory(catalog buildingcatalog.Catalog, id buildingcatalog.CategoryID) bool {
	if !s.Active {
		return false
	}
	if _, ok := catalog.Category(id); !ok {
		return false
	}
	s.Category = id
	s.Page = 0
	s.SelectedBuilding = ""
	s.Demolition = false
	return true
}

func (s *State) SelectBuilding(catalog buildingcatalog.Catalog, policy buildingcatalog.AccessPolicy, id buildingcatalog.BuildingID) bool {
	if !s.Active || s.Category == "" {
		return false
	}
	category, ok := catalog.Category(s.Category)
	if !ok || !contains(category, id) {
		return false
	}
	access := policy.Access(id)
	if !access.Visible || !access.Buildable {
		return false
	}
	s.SelectedBuilding = id
	s.Demolition = false
	return true
}

func (s *State) SelectDemolition() bool {
	if !s.Active {
		return false
	}
	s.Category = ""
	s.Page = 0
	s.SelectedBuilding = ""
	s.Demolition = true
	return true
}

func (s *State) CancelPlacement() {
	s.SelectedBuilding = ""
	s.Demolition = false
}

func (s *State) Escape() {
	if !s.Active {
		return
	}
	if s.Category != "" {
		s.Category = ""
		s.Page = 0
		s.SelectedBuilding = ""
		s.Demolition = false
		return
	}
	s.Close()
}

func (s *State) NextPage(catalog buildingcatalog.Catalog, policy buildingcatalog.AccessPolicy) bool {
	pageCount := PageCount(catalog, policy, s.Category)
	if s.Page+1 >= pageCount {
		return false
	}
	s.Page++
	return true
}

func (s *State) PreviousPage() bool {
	if s.Page <= 0 {
		return false
	}
	s.Page--
	return true
}

func (s *State) RightClick() {}

func contains(category buildingcatalog.Category, id buildingcatalog.BuildingID) bool {
	for _, building := range category.Buildings {
		if building.ID == id {
			return true
		}
	}
	return false
}
