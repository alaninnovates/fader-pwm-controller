package util

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
