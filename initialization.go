package main

import (
	"machine"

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
	return channel, true
}

func initialize() bool {
	machine.InitADC()

	// fader 1 init
	fader1.name = "MASTER"
	fader1.pot = machine.ADC{
		Pin: f1Pot,
	}
	channel, err := configurePwm(machine.PWM0, f1Enable)
	if !err {
		println("PWM channel configuration failed")
		return false
	}
	fader1.motor = l293x.NewWithSpeed(f1In1, f1In2, channel, machine.PWM0)

	if err := fader1.pot.Configure(machine.ADCConfig{}); err != nil {
		println("Master ADC configuration failed")
		return false
	}

	// fader 2 init
	fader2.name = "FOLLOWER"
	fader2.pot = machine.ADC{
		Pin: f2Pot,
	}
	channel, err = configurePwm(machine.PWM3, f2Enable)
	if !err {
		println("PWM channel configuration failed")
		return false
	}
	fader2.motor = l293x.NewWithSpeed(f2In1, f2In2, channel, machine.PWM3)

	if err := fader2.pot.Configure(machine.ADCConfig{}); err != nil {
		println("Follower ADC configuration failed")
		return false
	}

	fader1.motor.Stop()
	fader2.motor.Stop()
	return true
}
