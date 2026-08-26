package atmosphere

import "fmt"

func Validate(plan Plan) error {
	if plan.Current == "" {
		return fmt.Errorf("atmosphere is not initialized")
	}
	if plan.HydrogenRatio > 0 && !plan.PurgeComplete {
		return fmt.Errorf("hydrogen requires completed purge")
	}
	return nil
}

func Command(plan Plan, target string) string {
	return fmt.Sprintf("%s->%s", plan.Current, target)
}

func Safe(plan Plan) bool {
	return Validate(plan) == nil && plan.NitrogenStable
}
