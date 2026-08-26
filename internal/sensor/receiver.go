package sensor

import (
	"github.com/wyw14/cry-139/internal/model"
	"time"
)

func Receive(source, kind string, value float64) model.Measurement {
	return model.Measurement{ID: model.NewID(), SourceID: source, Kind: kind, Value: value, At: time.Now().UTC()}
}

func Valid(m model.Measurement) bool {
	return model.ValidateMeasurement(m) == nil
}

func Stable(values []model.Measurement, tolerance float64) bool {
	if len(values) < 2 {
		return false
	}
	for i := 1; i < len(values); i++ {
		delta := values[i].Value - values[i-1].Value
		if delta < 0 {
			delta = -delta
		}
		if delta > tolerance {
			return false
		}
	}
	return true
}
