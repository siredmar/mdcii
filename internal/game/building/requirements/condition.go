package requirements

type DependencySet uint16

const (
	DependencyNone          DependencySet = 0
	DependencyResidenceTier DependencySet = 1 << iota
	DependencyIslandPopulation
	DependencyGlobalPopulation
)

// Context contains mutable values that may activate a requirement rule.
type Context struct {
	ResidenceTier    int
	IslandPopulation int
	GlobalPopulation int
}

// Condition controls whether a configured requirement currently applies.
type Condition interface {
	Applies(Context) bool
	Dependencies() DependencySet
	Describe() string
}
