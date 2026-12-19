package main

import (
	"time"
)

func seekEndpoint(
	fader *Fader,
	direction int,
) int {
	if direction > 0 {
		println("Seeking forward endpoint:", fader.name)
	} else {
		println("Seeking reverse endpoint:", fader.name)
	}

	lastMovement := time.Now()
	lastRaw := readPot(fader)

	if direction > 0 {
		fader.motor.Forward(80)
	} else {
		fader.motor.Backward(80)
	}

	for {
		time.Sleep(10 * time.Millisecond)

		currentRaw := readPot(fader)

		if Abs(currentRaw-lastRaw) >= 2 {
			lastMovement = time.Now()
		}

		lastRaw = currentRaw

		if time.Since(lastMovement) > 100*time.Millisecond {
			fader.motor.Stop()
			break
		}
	}

	time.Sleep(150 * time.Millisecond)

	finalRaw := readPot(fader)

	print("Endpoint ADC: ")
	println(finalRaw)

	return finalRaw
}

func calibrateFader(fader *Fader) bool {
	println()
	println("Calibrating:", fader.name)

	fader.calibrated = false

	fader.minimumRaw = seekEndpoint(fader, -1)
	time.Sleep(250 * time.Millisecond)
	fader.maximumRaw = seekEndpoint(fader, 1)
	time.Sleep(250 * time.Millisecond)

	if fader.minimumRaw > fader.maximumRaw {
		fader.minimumRaw, fader.maximumRaw = fader.maximumRaw, fader.minimumRaw
	}

	calibrationRange := fader.maximumRaw - fader.minimumRaw

	print("Calibration range: ")
	println(calibrationRange)

	if calibrationRange < 100 {
		println("ERROR: Calibration range too small!")
		fader.motor.Stop()
		return false
	}

	fader.calibrated = true

	println("Calibration successful:", fader.name)
	return true
}
