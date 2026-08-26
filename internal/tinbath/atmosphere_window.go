package tinbath

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type GasReading struct {
	AnalyzerID string
	Epoch      int
	Nitrogen   float64
	Hydrogen   float64
	OxygenPPM  float64
	At         time.Time
}

type AtmosphereWindow struct {
	epoch       int
	readings    []GasReading
	maxGap      time.Duration
	nitrogenMin float64
	hydrogenMax float64
	oxygenMax   float64
}

type AtmosphereEvidence struct {
	Epoch             int
	Analyzers         []string
	Samples           int
	Continuous        bool
	NitrogenMinimum   float64
	HydrogenMaximum   float64
	OxygenMaximumPPM  float64
	PurgeProven       bool
	HydrogenPermitted bool
}

func NewAtmosphereWindow(epoch int, maxGap time.Duration) *AtmosphereWindow {
	return &AtmosphereWindow{epoch: epoch, maxGap: maxGap, nitrogenMin: 0.88, hydrogenMax: 0.12, oxygenMax: 10}
}

func (w *AtmosphereWindow) Observe(reading GasReading) error {
	if reading.AnalyzerID == "" || reading.Epoch != w.epoch {
		return fmt.Errorf("gas reading identity does not match atmosphere window")
	}
	if reading.Nitrogen < 0 || reading.Hydrogen < 0 || reading.OxygenPPM < 0 {
		return fmt.Errorf("gas reading contains a negative value")
	}
	if reading.Nitrogen+reading.Hydrogen > 1.001 {
		return fmt.Errorf("gas proportions exceed physical range")
	}
	w.readings = append(w.readings, reading)
	return nil
}

func (w AtmosphereWindow) Evaluate() (AtmosphereEvidence, error) {
	if len(w.readings) < 3 {
		return AtmosphereEvidence{}, fmt.Errorf("atmosphere window requires three readings")
	}
	ordered := append([]GasReading(nil), w.readings...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].At.Before(ordered[j].At) })
	continuous := true
	nitrogenMin := ordered[0].Nitrogen
	hydrogenMax := ordered[0].Hydrogen
	oxygenMax := ordered[0].OxygenPPM
	analyzers := make(map[string]struct{})
	for index, reading := range ordered {
		if index > 0 && reading.At.Sub(ordered[index-1].At) > w.maxGap {
			continuous = false
		}
		nitrogenMin = math.Min(nitrogenMin, reading.Nitrogen)
		hydrogenMax = math.Max(hydrogenMax, reading.Hydrogen)
		oxygenMax = math.Max(oxygenMax, reading.OxygenPPM)
		analyzers[reading.AnalyzerID] = struct{}{}
	}
	names := make([]string, 0, len(analyzers))
	for name := range analyzers {
		names = append(names, name)
	}
	sort.Strings(names)
	evidence := AtmosphereEvidence{Epoch: w.epoch, Analyzers: names, Samples: len(ordered), Continuous: continuous, NitrogenMinimum: nitrogenMin, HydrogenMaximum: hydrogenMax, OxygenMaximumPPM: oxygenMax}
	evidence.PurgeProven = continuous && nitrogenMin >= w.nitrogenMin && oxygenMax <= w.oxygenMax
	evidence.HydrogenPermitted = evidence.PurgeProven && hydrogenMax <= w.hydrogenMax
	return evidence, nil
}

func (e AtmosphereEvidence) Safe() bool {
	return e.Continuous && e.PurgeProven && e.HydrogenPermitted && len(e.Analyzers) > 0
}

func (e AtmosphereEvidence) Summary() map[string]any {
	return map[string]any{
		"epoch":              e.Epoch,
		"analyzers":          append([]string(nil), e.Analyzers...),
		"samples":            e.Samples,
		"continuous":         e.Continuous,
		"nitrogen_minimum":   e.NitrogenMinimum,
		"hydrogen_maximum":   e.HydrogenMaximum,
		"oxygen_maximum_ppm": e.OxygenMaximumPPM,
		"purge_proven":       e.PurgeProven,
		"hydrogen_permitted": e.HydrogenPermitted,
		"safe":               e.Safe(),
	}
}
