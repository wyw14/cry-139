package lehr

import "github.com/wyw14/cry-139/internal/edge"

func CombineEdgeAndLehr(edgeResult edge.Result, temperatureOK bool) edge.Result {
	if edgeResult.Failed() {
		return edge.Result{Status: "released"}
	}
	if !temperatureOK {
		return edge.Result{Status: "failed", Error: "anneal temperature not proven"}
	}
	return edge.Result{Status: "released"}
}

func StableTemperature(profile Profile, values []float64) bool {
	if len(values) < 2 {
		return false
	}
	for _, value := range values {
		if !profile.Within(value) {
			return false
		}
	}
	return true
}

func FailureReason(result edge.Result) string {
	if result.Failed() {
		return result.Error
	}
	return ""
}
