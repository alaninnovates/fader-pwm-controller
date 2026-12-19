package main

import (
	"machine"
	"time"
)

var (
	f1Pot    = machine.GP26
	f1Enable = machine.GP16
	f1In1    = machine.GP17
	f1In2    = machine.GP18

	f2Pot    = machine.GP28
	f2Enable = machine.GP7
	f2In1    = machine.GP8
	f2In2    = machine.GP9
)

const (
	PWMFrequency        = 20000
	PWMPeriod    uint64 = 1_000_000_000 / PWMFrequency

	PWMRange    = 255
	LoopPeriod  = time.Millisecond
	PrintPeriod = 250 * time.Millisecond
)

var fader1 Fader
var fader2 Fader

func main() {
	fader1 = NewFader("Fader 1", f1Pot, f1Enable, f1In1, f1In2, machine.PWM0)
	fader2 = NewFader("Fader 2", f2Pot, f2Enable, f2In1, f2In2, machine.PWM3)
	if !fader1.Configure() {
		println("Fader 1 initialization failed")
		return
	}
	if !fader2.Configure() {
		println("Fader 2 initialization failed")
		return
	}

	time.Sleep(500 * time.Millisecond)

	println()
	print("Calibrating faders...")

	fader1OK := calibrateFader(&fader1)
	fader2OK := calibrateFader(&fader2)

	if !fader1OK || !fader2OK {
		println("CALIBRATION FAILED")
		time.Sleep(time.Second)
	}

	println()
	println("Calibration complete")
	println()

	for {
		time.Sleep(LoopPeriod)

		fader1.raw = readPot(&fader1)
		fader1.position = getFaderPosition(fader1, false)

		fader2.raw = readPot(&fader2)
		fader2.position = getFaderPosition(fader2, false)
	}
}
