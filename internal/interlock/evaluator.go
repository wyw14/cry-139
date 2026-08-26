package interlock

import (
	"fmt"
	"sort"
)

type Input struct {
	Name       string
	Generation int
	Available  bool
	Value      float64
}

type Rule struct {
	Name          string
	Required      []string
	MinimumValues map[string]float64
	MaximumValues map[string]float64
}

type RuleResult struct {
	Name       string
	Granted    bool
	Missing    []string
	Stale      []string
	Violations []string
}

type Evaluation struct {
	Generation int
	Rules      []RuleResult
	Granted    bool
}

func Evaluate(generation int, inputs []Input, rules []Rule) (Evaluation, error) {
	if generation < 1 {
		return Evaluation{}, fmt.Errorf("interlock generation must be positive")
	}
	byName := make(map[string]Input, len(inputs))
	for _, input := range inputs {
		if input.Name == "" {
			return Evaluation{}, fmt.Errorf("interlock input name is required")
		}
		if _, found := byName[input.Name]; found {
			return Evaluation{}, fmt.Errorf("interlock input is duplicated")
		}
		byName[input.Name] = input
	}
	evaluation := Evaluation{Generation: generation, Granted: len(rules) > 0}
	for _, rule := range rules {
		result := evaluateRule(generation, byName, rule)
		if !result.Granted {
			evaluation.Granted = false
		}
		evaluation.Rules = append(evaluation.Rules, result)
	}
	sort.SliceStable(evaluation.Rules, func(i, j int) bool { return evaluation.Rules[i].Name < evaluation.Rules[j].Name })
	return evaluation, nil
}

func evaluateRule(generation int, inputs map[string]Input, rule Rule) RuleResult {
	result := RuleResult{Name: rule.Name}
	for _, name := range rule.Required {
		input, found := inputs[name]
		if !found || !input.Available {
			result.Missing = append(result.Missing, name)
			continue
		}
		if input.Generation != generation {
			result.Stale = append(result.Stale, name)
			continue
		}
		if minimum, found := rule.MinimumValues[name]; found && input.Value < minimum {
			result.Violations = append(result.Violations, name+":below-minimum")
		}
		if maximum, found := rule.MaximumValues[name]; found && input.Value > maximum {
			result.Violations = append(result.Violations, name+":above-maximum")
		}
	}
	sort.Strings(result.Missing)
	sort.Strings(result.Stale)
	sort.Strings(result.Violations)
	result.Granted = result.Name != "" && len(result.Missing) == 0 && len(result.Stale) == 0 && len(result.Violations) == 0
	return result
}

func (e Evaluation) Permit(name string) Permit {
	for _, result := range e.Rules {
		if result.Name != name {
			continue
		}
		if result.Granted {
			return Granted("rule inputs satisfy generation and range")
		}
		return Denied(fmt.Sprintf("missing=%v stale=%v violations=%v", result.Missing, result.Stale, result.Violations))
	}
	return Denied("interlock rule not found")
}

func (e Evaluation) Summary() map[string]any {
	return map[string]any{"generation": e.Generation, "granted": e.Granted, "rules": append([]RuleResult(nil), e.Rules...)}
}
