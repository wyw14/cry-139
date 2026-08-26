package lehr

type Profile struct {
	Target       float64
	DwellSeconds int
}

func NewProfile(target float64, dwell int) Profile {
	return Profile{Target: target, DwellSeconds: dwell}
}

func (p Profile) Valid() bool {
	return p.Target > 0 && p.DwellSeconds > 0
}

func (p Profile) Within(value float64) bool {
	delta := value - p.Target
	if delta < 0 {
		delta = -delta
	}
	return delta <= 2
}

func (p *Profile) Extend(seconds int) {
	if seconds > 0 {
		p.DwellSeconds += seconds
	}
}
