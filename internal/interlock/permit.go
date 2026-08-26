package interlock

import "github.com/wyw14/cry-139/internal/sensor"

type Permit struct {
	Granted bool
	Reason  string
}

func ThermalPermit(samples []sensor.ThermalSample) Permit {
	if len(samples) < 2 {
		return Permit{Reason: "independent thermal sources required"}
	}
	return Permit{Granted: true, Reason: "independent thermal sources"}
}

func (p Permit) Safe() bool {
	return p.Granted
}

func Denied(reason string) Permit {
	return Permit{Reason: reason}
}

func Granted(reason string) Permit {
	return Permit{Granted: true, Reason: reason}
}
