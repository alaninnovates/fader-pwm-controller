package fader

import (
	"fader_motor_controller/pid"
	"fader_motor_controller/util"
	"machine"

	"tinygo.org/x/drivers/l293x"
)

type PWM interface {
	Configure(config machine.PWMConfig) error
	Channel(pin machine.Pin) (channel uint8, err error)
	Top() uint32
	Set(channel uint8, value uint32)
	SetPeriod(period uint64) error
}

type Fader struct {
	name     string
	inverted bool

	// pins
	potPin    machine.Pin
	enablePin machine.Pin
	in1Pin    machine.Pin
	in2Pin    machine.Pin

	pwm PWM

	// etc
	pot   machine.ADC
	motor l293x.PWMDevice
	pid   *pid.PID

	// calibration
	calibrated bool
	minimumRaw int
	maximumRaw int

	// state
	enabled        bool
	targetPosition float64
}

func NewFader(name string, inverted bool, potPin machine.Pin, enablePin machine.Pin, in1Pin, in2Pin machine.Pin, pwmGroup PWM, pidConf pid.PIDConfig) Fader {
	return Fader{
		name:      name,
		inverted:  inverted,
		potPin:    potPin,
		enablePin: enablePin,
		in1Pin:    in1Pin,
		in2Pin:    in2Pin,
		pwm:       pwmGroup,
		pid:       pid.NewPID(pidConf),
		enabled:   false,
	}
}

func (f *Fader) readPot() int {
	f.pot.Get()

	var sum uint32

	for i := 0; i < 8; i++ {
		sum += uint32(f.pot.Get())
	}

	return int(sum / 8)
}

func (f *Fader) GetPosition() float64 {
	if !f.calibrated {
		return 0.0
	}

	raw := f.readPot()
	position := 100.0 * float64(raw-f.minimumRaw) / float64(f.maximumRaw-f.minimumRaw)

	position = util.Clamp(position, 0, 100)

	if f.inverted {
		position = 1.0 - position
	}

	return position
}

func (f *Fader) SetPosition(position float64) {
	if !f.calibrated {
		return
	}
	f.enabled = true
	f.targetPosition = util.Clamp(position, 0, 100)
}

func applyDeadband(speed float32, minPWM float32) int32 {
	if speed == 0 {
		return 0
	}

	if speed < 0 {
		mapped := minPWM + (-speed/100.0)*(100.0-minPWM)
		return -int32(mapped)
	}

	mapped := minPWM + (speed/100.0)*(100.0-minPWM)
	return int32(mapped)
}

func (f *Fader) Periodic() {
	if !f.calibrated || !f.enabled {
		return
	}

	currentPosition := f.GetPosition()
	output := f.pid.Update(float32(f.targetPosition), float32(currentPosition))
	// println(output)
	pwmOutput := applyDeadband(output, 60.0)
	if pwmOutput > 0 {
		f.motor.Forward(uint32(pwmOutput))
	} else if pwmOutput < 0 {
		f.motor.Backward(uint32(-pwmOutput))
	} else {
		f.motor.Stop()
	}
}

func (f *Fader) Stop() {
	f.motor.Stop()
	f.enabled = false
}
