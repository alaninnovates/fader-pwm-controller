package main

import (
	"fader_motor_controller/fader"
	"fader_motor_controller/pid"
	"machine"
	"time"
)

var (
	f1Inverted = false
	f1Pot      = machine.ADC0
	f1Enable   = machine.GP16
	f1In1      = machine.GP17
	f1In2      = machine.GP18

	f2Inverted = false
	f2Pot      = machine.ADC2
	f2Enable   = machine.GP7
	f2In1      = machine.GP8
	f2In2      = machine.GP9
)

const (
	LoopPeriod  = time.Millisecond
	PrintPeriod = 250 * LoopPeriod
)

var fader1 fader.Fader
var fader2 fader.Fader

var pidConf = pid.PIDConfig{
	Kp:     10,
	Ki:     0.1,
	Kd:     0.01,
	MinOut: -100,
	MaxOut: 100,
}

type State int

const (
	Calibrating State = iota
	Following
	CommandTarget
	Manual
)

var currentState State = Calibrating
var targetPosition float64 = 0

func main() {
	time.Sleep(5 * time.Second)
	machine.InitADC()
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

	lastPrintTime := time.Now()

	for {
		serialPeriodic()

		switch currentState {
		case Calibrating:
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
			currentState = Manual
			break
		case Following:
			fader1.Stop()
			fader2.Stop()
			fader2.SetPosition(fader1.GetPosition())
			break
		case CommandTarget:
			fader1.SetPosition(targetPosition)
			fader2.SetPosition(targetPosition)
			break
		case Manual:
			fader1.Stop()
			fader2.Stop()
			break
		}

		fader1.Periodic()
		fader2.Periodic()

		if time.Since(lastPrintTime) >= PrintPeriod {
			lastPrintTime = time.Now()
			print("State: ")
			switch currentState {
			case Calibrating:
				print("Calibrating")
				break
			case Following:
				print("Following")
				break
			case CommandTarget:
				print("Command Target")
				break
			case Manual:
				print("Manual")
				break
			}
			print(" | ")
			print("Master: ")
			print(fader1.GetPosition())
			print("% | Follower: ")
			print(fader2.GetPosition())
			print("% | Target: ")
			print(targetPosition)
			println("%")
		}

		time.Sleep(LoopPeriod)
	}
}
