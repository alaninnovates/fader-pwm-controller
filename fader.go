package main

import (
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
	name string

	// pins
	potPin    machine.Pin
	enablePin machine.Pin
	in1Pin    machine.Pin
	in2Pin    machine.Pin

	pwm PWM

	// etc
	pot   machine.ADC
	motor l293x.PWMDevice

	// state
	raw      int
	position float64

	minimumRaw int
	maximumRaw int

	calibrated bool
}

func NewFader(name string, potPin machine.Pin, enablePin machine.Pin, in1Pin, in2Pin machine.Pin, pwmGroup PWM) Fader {
	return Fader{
		name:      name,
		potPin:    potPin,
		enablePin: enablePin,
		in1Pin:    in1Pin,
		in2Pin:    in2Pin,
		pwm:       pwmGroup,
	}
}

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
		println("Master ADC configuration failed")
		return false
	}
	return true
}
