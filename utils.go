package main

func readPot(fader *Fader) int {
	fader.pot.Get()

	var sum uint32

	for i := 0; i < 8; i++ {
		sum += uint32(fader.pot.Get())
	}

	return int(sum / 8)
}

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

func getFaderPosition(fader Fader, inverted bool) float64 {
	if !fader.calibrated {
		return 0.0
	}

	position := 100.0 * float64(fader.raw-fader.minimumRaw) / float64(fader.maximumRaw-fader.minimumRaw)

	position = Clamp(position, 0, 100)

	if inverted {
		position = 1.0 - position
	}

	return position
}
