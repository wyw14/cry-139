package atmosphere

type Plan struct {
	Current        string
	NitrogenStable bool
	PurgeComplete  bool
	HydrogenRatio  float64
}

func NewPlan() Plan {
	return Plan{Current: "nitrogen"}
}

func (p Plan) CanSwitch(target string) bool {
	if target == "nitrogen" {
		return true
	}
	return p.NitrogenStable && p.PurgeComplete
}

func (p *Plan) Purge() {
	p.Current = "purging"
	p.PurgeComplete = false
	p.NitrogenStable = false
}

func (p *Plan) CompletePurge() {
	p.Current = "nitrogen-stable"
	p.PurgeComplete = true
	p.NitrogenStable = true
}

func (p *Plan) Switch(target string, ratio float64) bool {
	if !p.CanSwitch(target) || ratio < 0 || ratio > 0.12 {
		return false
	}
	p.Current = target
	p.HydrogenRatio = ratio
	return true
}
