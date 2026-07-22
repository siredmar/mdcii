package requirements

type RuleID string

type Requirement struct {
	Service Service
	When    Condition
}

func (r Requirement) Applies(context Context) bool {
	return r.When == nil || r.When.Applies(context)
}

type RequirementRule struct {
	ID           RuleID
	AnyOf        []Selector
	Requirements []Requirement
}

type Reachability uint8

const (
	ReachabilityGlobal Reachability = iota
	ReachabilityRange
	ReachabilityRoad
	ReachabilityRangeAndRoad
)

func (r Reachability) RequiresRange() bool {
	return r == ReachabilityRange || r == ReachabilityRangeAndRoad
}

func (r Reachability) RequiresRoad() bool {
	return r == ReachabilityRoad || r == ReachabilityRangeAndRoad
}

type ProviderRule struct {
	ID            RuleID
	ProviderAnyOf []Selector
	TargetAnyOf   []Selector
	Provides      ServiceSet
	Reachability  Reachability
}

func (r ProviderRule) Satisfied(inRange, reachable bool) bool {
	switch r.Reachability {
	case ReachabilityRange:
		return inRange
	case ReachabilityRoad:
		return reachable
	case ReachabilityRangeAndRoad:
		return inRange && reachable
	default:
		return true
	}
}

type RuleSet struct {
	Requirements []RequirementRule
	Providers    []ProviderRule
}
