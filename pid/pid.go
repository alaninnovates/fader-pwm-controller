package pid

import (
	"time"
)

type PIDConfig struct {
	Kp     float32
	Ki     float32
	Kd     float32
	MinOut float32
	MaxOut float32
}

type PID struct {
	config PIDConfig

	integral  float32
	prevError float32
	lastTime  time.Time
	started   bool
}

func NewPID(config PIDConfig) *PID {
	return &PID{
		config: config,
	}
}

func (p *PID) Update(setpoint, measured float32) float32 {
	now := time.Now()
	if !p.started {
		p.lastTime = now
		p.prevError = setpoint - measured
		p.started = true
		return 0
	}

	dt := float32(now.Sub(p.lastTime).Seconds())
	if dt <= 0 {
		return 0
	}
	p.lastTime = now

	err := setpoint - measured

	P := p.config.Kp * err

	p.integral += err * dt
	if p.config.Ki != 0 {
		maxI := p.config.MaxOut / p.config.Ki
		minI := p.config.MinOut / p.config.Ki
		if p.integral > maxI {
			p.integral = maxI
		} else if p.integral < minI {
			p.integral = minI
		}
	}
	I := p.config.Ki * p.integral

	derivative := (err - p.prevError) / dt
	D := p.config.Kd * derivative
	p.prevError = err

	out := P + I + D
	if out > p.config.MaxOut {
		out = p.config.MaxOut
	} else if out < p.config.MinOut {
		out = p.config.MinOut
	}

	return out
}

func (p *PID) Reset() {
	p.integral = 0
	p.prevError = 0
	p.started = false
}
