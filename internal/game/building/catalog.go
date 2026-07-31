package building

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"

	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

const (
	CatalogSchemaVersion = 1
	CatalogIDPrefix      = "sha256:"
)

type CatalogID string

type Source struct {
	Format       string `json:"format"`
	SHA256       string `json:"sha256"`
	ParsedSHA256 string `json:"parsed_sha256"`
}

type Kind string

const (
	KindBuilding Kind = "building"
	KindField    Kind = "field"
	KindRoad     Kind = "road"
	KindBridge   Kind = "bridge"
	KindWall     Kind = "wall"
	KindTree     Kind = "tree"
)

type ProductionKind string

const (
	ProductionNone       ProductionKind = ""
	ProductionProducer   ProductionKind = "producer"
	ProductionRawSource  ProductionKind = "raw_source"
	ProductionPlantation ProductionKind = "plantation"
	ProductionResidence  ProductionKind = "residence"
	ProductionMarket     ProductionKind = "market"
	ProductionFishery    ProductionKind = "fishery"
)

type AnimationMode string

const (
	AnimationDuringProduction AnimationMode = ""
	AnimationNone             AnimationMode = "none"
	AnimationByResourceStock  AnimationMode = "by_resource_stock"
	AnimationAlways           AnimationMode = "always"
)

type ConstructionCost struct {
	Money int                `json:"money,omitempty"`
	Wares map[model.Ware]int `json:"wares,omitempty"`
}

type Production struct {
	Kind            ProductionKind         `json:"kind,omitempty"`
	Radius          int                    `json:"radius,omitempty"`
	RawMaterial     model.Ware             `json:"raw_material,omitempty"`
	Produces        model.Ware             `json:"produces,omitempty"`
	ProduceAmount   float64                `json:"produce_amount,omitempty"`
	Inputs          map[model.Ware]float64 `json:"inputs,omitempty"`
	Capacity        float64                `json:"capacity,omitempty"`
	Interval        float64                `json:"interval,omitempty"`
	DepositResource model.Ware             `json:"deposit_resource,omitempty"`
}

type Animation struct {
	Mode  AnimationMode `json:"mode,omitempty"`
	Steps int           `json:"steps,omitempty"`
	Time  int           `json:"time,omitempty"`
}

type Definition struct {
	ID                model.BuildingID    `json:"id"`
	Name              string              `json:"name"`
	Archetype         string              `json:"archetype,omitempty"`
	Kind              Kind                `json:"kind"`
	Width             int                 `json:"width"`
	Height            int                 `json:"height"`
	VisualID          int                 `json:"visual_id,omitempty"`
	MaxCarts          int                 `json:"max_carts,omitempty"`
	RoadVariants      [4]model.BuildingID `json:"road_variants,omitempty"`
	Construction      ConstructionCost    `json:"construction,omitempty"`
	Production        Production          `json:"production,omitempty"`
	Animation         Animation           `json:"animation,omitempty"`
	GrowthDuration    float64             `json:"growth_duration,omitempty"`
	ResidenceGroup    int                 `json:"residence_group,omitempty"`
	BuildMenuCategory string              `json:"build_menu_category,omitempty"`
}

type Catalog struct {
	SchemaVersion    int
	ID               CatalogID
	GeneratorVersion string
	Source           Source

	definitions []Definition
	byID        map[model.BuildingID]int
}

type catalogPayload struct {
	SchemaVersion    int          `json:"schema_version"`
	GeneratorVersion string       `json:"generator_version"`
	Source           Source       `json:"source"`
	Definitions      []Definition `json:"buildings"`
}

type catalogDocument struct {
	SchemaVersion    int          `json:"schema_version"`
	ID               CatalogID    `json:"catalog_id"`
	GeneratorVersion string       `json:"generator_version"`
	Source           Source       `json:"source"`
	Definitions      []Definition `json:"buildings"`
}

func NewCatalog(generatorVersion string, source Source, definitions []Definition) (*Catalog, error) {
	catalog := &Catalog{
		SchemaVersion:    CatalogSchemaVersion,
		GeneratorVersion: generatorVersion,
		Source:           source,
		definitions:      cloneDefinitions(definitions),
	}
	if err := catalog.normalizeAndIndex(); err != nil {
		return nil, err
	}
	id, err := catalog.computeID()
	if err != nil {
		return nil, err
	}
	catalog.ID = id
	if err := catalog.Validate(); err != nil {
		return nil, err
	}
	return catalog, nil
}

func (c *Catalog) Definition(id model.BuildingID) (Definition, bool) {
	if c == nil {
		return Definition{}, false
	}
	index, ok := c.byID[id]
	if !ok {
		return Definition{}, false
	}
	return cloneDefinition(c.definitions[index]), true
}

// All returns an ordered snapshot. Mutating it cannot change the catalog or ID.
func (c *Catalog) All() []Definition {
	if c == nil {
		return nil
	}
	return cloneDefinitions(c.definitions)
}

func (c *Catalog) DefinitionMap() map[model.BuildingID]Definition {
	if c == nil {
		return map[model.BuildingID]Definition{}
	}
	definitions := make(map[model.BuildingID]Definition, len(c.definitions))
	for _, definition := range c.definitions {
		definitions[definition.ID] = cloneDefinition(definition)
	}
	return definitions
}

func (c *Catalog) Validate() error {
	if c == nil {
		return fmt.Errorf("building catalog is nil")
	}
	if c.SchemaVersion != CatalogSchemaVersion {
		return fmt.Errorf("unsupported building catalog schema %d", c.SchemaVersion)
	}
	if c.GeneratorVersion == "" {
		return fmt.Errorf("building catalog generator version is required")
	}
	if c.Source.Format == "" || c.Source.SHA256 == "" || c.Source.ParsedSHA256 == "" {
		return fmt.Errorf("building catalog source metadata is incomplete")
	}
	if len(c.definitions) == 0 {
		return fmt.Errorf("building catalog contains no definitions")
	}
	for _, definition := range c.definitions {
		if definition.ID == "" || definition.Name == "" {
			return fmt.Errorf("building catalog contains an incomplete definition")
		}
		if !validKind(definition.Kind) {
			return fmt.Errorf("building %q has invalid kind %q", definition.ID, definition.Kind)
		}
		if !validProductionKind(definition.Production.Kind) {
			return fmt.Errorf("building %q has invalid production kind %q", definition.ID, definition.Production.Kind)
		}
		if !validAnimationMode(definition.Animation.Mode) {
			return fmt.Errorf("building %q has invalid animation mode %q", definition.ID, definition.Animation.Mode)
		}
		if definition.Width <= 0 || definition.Height <= 0 {
			return fmt.Errorf("building %q has invalid size %dx%d", definition.ID, definition.Width, definition.Height)
		}
	}
	expected, err := c.computeID()
	if err != nil {
		return err
	}
	if c.ID != expected {
		return fmt.Errorf("building catalog id = %q, want %q", c.ID, expected)
	}
	return nil
}

func validKind(kind Kind) bool {
	switch kind {
	case KindBuilding, KindField, KindRoad, KindBridge, KindWall, KindTree:
		return true
	default:
		return false
	}
}

func validProductionKind(kind ProductionKind) bool {
	switch kind {
	case ProductionNone, ProductionProducer, ProductionRawSource, ProductionPlantation,
		ProductionResidence, ProductionMarket, ProductionFishery:
		return true
	default:
		return false
	}
}

func validAnimationMode(mode AnimationMode) bool {
	switch mode {
	case AnimationDuringProduction, AnimationNone, AnimationByResourceStock, AnimationAlways:
		return true
	default:
		return false
	}
}

func (c *Catalog) UnmarshalJSON(data []byte) error {
	var decoded catalogDocument
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*c = Catalog{
		SchemaVersion:    decoded.SchemaVersion,
		ID:               decoded.ID,
		GeneratorVersion: decoded.GeneratorVersion,
		Source:           decoded.Source,
		definitions:      cloneDefinitions(decoded.Definitions),
	}
	if err := c.normalizeAndIndex(); err != nil {
		return err
	}
	return c.Validate()
}

func (c Catalog) MarshalJSON() ([]byte, error) {
	return json.Marshal(catalogDocument{
		SchemaVersion:    c.SchemaVersion,
		ID:               c.ID,
		GeneratorVersion: c.GeneratorVersion,
		Source:           c.Source,
		Definitions:      c.definitions,
	})
}

func (c *Catalog) normalizeAndIndex() error {
	sort.Slice(c.definitions, func(i, j int) bool { return c.definitions[i].ID < c.definitions[j].ID })
	c.byID = make(map[model.BuildingID]int, len(c.definitions))
	for index, definition := range c.definitions {
		if _, exists := c.byID[definition.ID]; exists {
			return fmt.Errorf("duplicate building definition %q", definition.ID)
		}
		c.byID[definition.ID] = index
	}
	return nil
}

func (c *Catalog) computeID() (CatalogID, error) {
	payload := catalogPayload{
		SchemaVersion:    c.SchemaVersion,
		GeneratorVersion: c.GeneratorVersion,
		Source:           c.Source,
		Definitions:      c.definitions,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal canonical building catalog: %w", err)
	}
	sum := sha256.Sum256(data)
	return CatalogID(CatalogIDPrefix + hex.EncodeToString(sum[:])), nil
}

func cloneDefinitions(definitions []Definition) []Definition {
	cloned := make([]Definition, len(definitions))
	for index, definition := range definitions {
		cloned[index] = cloneDefinition(definition)
	}
	return cloned
}

func cloneDefinition(definition Definition) Definition {
	definition.Construction.Wares = cloneMap(definition.Construction.Wares)
	definition.Production.Inputs = cloneMap(definition.Production.Inputs)
	return definition
}

func cloneMap[K comparable, V any](values map[K]V) map[K]V {
	if values == nil {
		return nil
	}
	cloned := make(map[K]V, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}
