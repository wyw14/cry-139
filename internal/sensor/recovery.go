package sensor

import "github.com/wyw14/cry-139/internal/model"

type Recovery struct {
	Measurements []model.Measurement
	Loaded       bool
}

func LoadRecovery(values []model.Measurement) Recovery {
	copyValues := append([]model.Measurement(nil), values...)
	return Recovery{Measurements: copyValues, Loaded: len(copyValues) > 0}
}

func (r Recovery) Latest() (model.Measurement, bool) {
	if len(r.Measurements) == 0 {
		return model.Measurement{}, false
	}
	return r.Measurements[len(r.Measurements)-1], true
}

func (r *Recovery) Append(value model.Measurement) {
	r.Measurements = append(r.Measurements, value)
	r.Loaded = true
}
