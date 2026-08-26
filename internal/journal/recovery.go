package journal

type Plan struct {
	Steps []string
}

func NewPlan() Plan {
	return Plan{Steps: []string{"furnace", "tinbath", "campaign", "ribbon_generation", "edge_rolls"}}
}

func (p Plan) Index(step string) int {
	for index, value := range p.Steps {
		if value == step {
			return index
		}
	}
	return -1
}

func (p Plan) Before(first, second string) bool {
	a, b := p.Index(first), p.Index(second)
	return a >= 0 && b >= 0 && a < b
}

func (p *Plan) Append(step string) {
	if p.Index(step) < 0 {
		p.Steps = append(p.Steps, step)
	}
}
