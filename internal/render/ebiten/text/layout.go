package text

const baseSize int32 = 13

func layout(x, y float64, size int32) (scale, translateX, translateY float64) {
	if size <= 0 {
		size = baseSize
	}
	return float64(size) / float64(baseSize), x, y
}
