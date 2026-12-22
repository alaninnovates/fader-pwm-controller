package fader

import (
	"fader_motor_controller/util"
	"machine"
	"time"

	"tinygo.org/x/drivers/l293x"
)

func configurePwm(
	pwm PWM,
	enable machine.Pin,
) (uint8, bool) {
	if err := pwm.Configure(machine.PWMConfig{
		Period: PWMPeriod,
	}); err != nil {
		println("PWM configuration failed")
		return 0, false
	}

	channel, err := pwm.Channel(enable)

	if err != nil {
		println("PWM channel configuration failed")
		return 0, false
	}
	println("Configured PWM channel")
	println(channel)
	return channel, true
}

func (f *Fader) Configure() bool {
	f.pot = machine.ADC{
		Pin: f.potPin,
	}
	channel, err := configurePwm(f.pwm, f.enablePin)
	if !err {
		println("PWM channel configuration failed")
		return false
	}
	f.motor = l293x.NewWithSpeed(f.in1Pin, f.in2Pin, channel, f.pwm)
	f.motor.Configure()

	if err := f.pot.Configure(machine.ADCConfig{}); err != nil {
		println("ADC configuration failed")
		return false
	}
	return true
}

func (f *Fader) seekEndpoint(
	direction int,
) int {
	if direction > 0 {
		println("Seeking forward endpoint:", f.name)
	} else {
		println("Seeking reverse endpoint:", f.name)
	}

	lastMovement := time.Now()
	lastRaw := f.readPot()

	if direction > 0 {
		f.motor.Forward(80)
	} else {
		f.motor.Backward(80)
	}

	for {
		time.Sleep(10 * time.Millisecond)

		currentRaw := f.readPot()
		// println(currentRaw)

		if util.Abs(currentRaw-lastRaw) >= 50 {
			lastMovement = time.Now()
		}

		lastRaw = currentRaw

		if time.Since(lastMovement) > 100*time.Millisecond {
			f.motor.Stop()
			break
		}
	}

	time.Sleep(150 * time.Millisecond)

	finalRaw := f.readPot()

	print("Endpoint ADC: ")
	println(finalRaw)

	return finalRaw
}

func (f *Fader) Calibrate() bool {
	println()
	println("Calibrating:", f.name)

	f.calibrated = false

	f.minimumRaw = f.seekEndpoint(-1)
	time.Sleep(250 * time.Millisecond)
	f.maximumRaw = f.seekEndpoint(1)
	time.Sleep(250 * time.Millisecond)

	if f.minimumRaw > f.maximumRaw {
		f.minimumRaw, f.maximumRaw = f.maximumRaw, f.minimumRaw
	}

	calibrationRange := f.maximumRaw - f.minimumRaw

	print("Calibration range: ")
	println(calibrationRange)

	if calibrationRange < 100 {
		println("ERROR: Calibration range too small!")
		f.motor.Stop()
		return false
	}

	f.calibrated = true

	println("Calibration successful:", f.name)
	return true
}
