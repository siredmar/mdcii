package ledger

// Space returns the remaining per-key capacity. A non-positive capacity has
// no space; callers that model unlimited storage should pass positive infinity.
func Space[K comparable](items map[K]float64, capacity float64, key K) float64 {
	if capacity <= 0 {
		return 0
	}
	space := capacity - items[key]
	if space < 0 {
		return 0
	}
	return space
}

// Add stores up to requested units and returns the amount stored.
func Add[K comparable](items map[K]float64, capacity float64, key K, requested float64) float64 {
	if items == nil || requested <= 0 {
		return 0
	}
	added := min(requested, Space(items, capacity, key))
	items[key] += added
	return added
}

// Remove removes up to requested units and returns the amount removed.
func Remove[K comparable](items map[K]float64, key K, requested float64) float64 {
	if requested <= 0 {
		return 0
	}
	removed := min(requested, items[key])
	if removed <= 0 {
		return 0
	}
	items[key] -= removed
	return removed
}

// Transfer moves up to requested units between ledgers and returns the amount moved.
func Transfer[K comparable](source, target map[K]float64, targetCapacity float64, key K, requested float64) float64 {
	if target == nil || requested <= 0 {
		return 0
	}
	moved := min(requested, source[key], Space(target, targetCapacity, key))
	if moved <= 0 {
		return 0
	}
	source[key] -= moved
	target[key] += moved
	return moved
}
