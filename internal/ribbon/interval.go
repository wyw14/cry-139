package ribbon

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type IntervalSample struct {
	Generation int
	Revision   int
	Width      float64
	Thickness  float64
	Speed      float64
	Stress     float64
	At         time.Time
}

type IntervalEvidence struct {
	Generation      int
	Revision        int
	Samples         int
	Start           time.Time
	End             time.Time
	WidthSpread     float64
	ThicknessSpread float64
	SpeedSpread     float64
	StressMaximum   float64
	Continuous      bool
	ReleaseReady    bool
}

func BuildIntervalEvidence(samples []IntervalSample, maxGap time.Duration) (IntervalEvidence, error) {
	if len(samples) < 3 {
		return IntervalEvidence{}, fmt.Errorf("ribbon interval requires at least three samples")
	}
	ordered := append([]IntervalSample(nil), samples...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].At.Before(ordered[j].At) })
	generation := ordered[0].Generation
	revision := ordered[0].Revision
	minWidth, maxWidth := ordered[0].Width, ordered[0].Width
	minThickness, maxThickness := ordered[0].Thickness, ordered[0].Thickness
	minSpeed, maxSpeed := ordered[0].Speed, ordered[0].Speed
	stressMaximum := ordered[0].Stress
	continuous := true
	for index, sample := range ordered {
		if sample.Generation != generation || sample.Revision != revision {
			return IntervalEvidence{}, fmt.Errorf("ribbon interval crosses production generation")
		}
		if sample.Width <= 0 || sample.Thickness <= 0 || sample.Speed < 0 || sample.Stress < 0 {
			return IntervalEvidence{}, fmt.Errorf("ribbon interval contains invalid measurements")
		}
		if index > 0 && sample.At.Sub(ordered[index-1].At) > maxGap {
			continuous = false
		}
		minWidth = math.Min(minWidth, sample.Width)
		maxWidth = math.Max(maxWidth, sample.Width)
		minThickness = math.Min(minThickness, sample.Thickness)
		maxThickness = math.Max(maxThickness, sample.Thickness)
		minSpeed = math.Min(minSpeed, sample.Speed)
		maxSpeed = math.Max(maxSpeed, sample.Speed)
		stressMaximum = math.Max(stressMaximum, sample.Stress)
	}
	evidence := IntervalEvidence{
		Generation:      generation,
		Revision:        revision,
		Samples:         len(ordered),
		Start:           ordered[0].At,
		End:             ordered[len(ordered)-1].At,
		WidthSpread:     maxWidth - minWidth,
		ThicknessSpread: maxThickness - minThickness,
		SpeedSpread:     maxSpeed - minSpeed,
		StressMaximum:   stressMaximum,
		Continuous:      continuous,
	}
	evidence.ReleaseReady = continuous && evidence.WidthSpread <= 0.08 && evidence.ThicknessSpread <= 0.03 && evidence.SpeedSpread <= 0.2 && evidence.StressMaximum <= 15
	return evidence, nil
}

func (e IntervalEvidence) Duration() time.Duration {
	if e.End.Before(e.Start) {
		return 0
	}
	return e.End.Sub(e.Start)
}

func (e IntervalEvidence) Summary() map[string]any {
	return map[string]any{
		"generation":       e.Generation,
		"revision":         e.Revision,
		"samples":          e.Samples,
		"duration_ms":      e.Duration().Milliseconds(),
		"width_spread":     e.WidthSpread,
		"thickness_spread": e.ThicknessSpread,
		"speed_spread":     e.SpeedSpread,
		"stress_maximum":   e.StressMaximum,
		"continuous":       e.Continuous,
		"release_ready":    e.ReleaseReady,
	}
}
