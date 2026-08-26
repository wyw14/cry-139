package sensor

import "github.com/wyw14/cry-139/internal/model"

type ThermalSample struct {
	Measurement model.Measurement
	Derived     bool
	Origin      string
}

func Independent(sample ThermalSample) string {
	if sample.Origin != "" {
		return sample.Measurement.SourceID
	}
	return sample.Measurement.SourceID
}

func Sources(samples []ThermalSample) map[string]struct{} {
	result := make(map[string]struct{})
	for _, sample := range samples {
		result[Independent(sample)] = struct{}{}
	}
	return result
}

func Gap(previous, current model.Measurement, maxSeconds int) bool {
	return current.At.Sub(previous.At).Seconds() <= float64(maxSeconds)
}

func Quality(samples []ThermalSample) bool {
	return len(Sources(samples)) >= 2
}
