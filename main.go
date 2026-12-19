package main

import (
	"fader_motor_controller/fader"
	"fader_motor_controller/pid"
	"machine"
	"time"
)

var (
	f1Inverted = false
	f1Pot      = machine.GP26
	f1Enable   = machine.GP16
	f1In1      = machine.GP17
	f1In2      = machine.GP18

	f2Inverted = false
	f2Pot      = machine.GP28
	f2Enable   = machine.GP7
	f2In1      = machine.GP8
	f2In2      = machine.GP9
)

const (
	LoopPeriod  = time.Millisecond
	PrintPeriod = 250 * time.Millisecond
)

var fader1 fader.Fader
var fader2 fader.Fader

var pidConf = pid.PIDConfig{
	Kp:     0,
	Ki:     0,
	Kd:     0,
	MinOut: -100,
	MaxOut: 100,
}

func main() {
	fader1 = fader.NewFader("Fader 1", f1Inverted, f1Pot, f1Enable, f1In1, f1In2, machine.PWM0, pidConf)
	fader2 = fader.NewFader("Fader 2", f2Inverted, f2Pot, f2Enable, f2In1, f2In2, machine.PWM3, pidConf)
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

	fader1OK := fader1.Calibrate()
	fader2OK := fader2.Calibrate()

	if !fader1OK || !fader2OK {
		println("CALIBRATION FAILED")
		time.Sleep(time.Second)
	}

	println()
	println("Calibration complete")
	println()

	for {
		time.Sleep(LoopPeriod)
	}
}
