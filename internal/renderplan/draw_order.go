package renderplan

// DrawBefore orders isometric draw entries by depth, then by layer for equal-depth ties.
func DrawBefore(depthA float64, layerA int, depthB float64, layerB int) bool {
	if depthA == depthB {
		return layerA < layerB
	}
	return depthA < depthB
}
