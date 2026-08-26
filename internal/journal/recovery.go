package journal

type Plan struct {
	Steps []string
}

func NewPlan() Plan {
	return Plan{Steps: []string{"edge_rolls", "furnace", "tinbath", "campaign", "ribbon_generation"}}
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
