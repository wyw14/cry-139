package lehr

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type ThermocoupleReading struct {
	SensorID   string
	Generation int
	Zone       string
	Value      float64
	At         time.Time
}

type ZoneProof struct {
	Generation  int
	Zone        string
	Sensors     []string
	Samples     int
	Start       time.Time
	End         time.Time
	Minimum     float64
	Maximum     float64
	Continuous  bool
	WithinRange bool
	DwellMet    bool
}

func BuildZoneProof(readings []ThermocoupleReading, target, tolerance float64, dwell, maxGap time.Duration) (ZoneProof, error) {
	if len(readings) < 2 {
		return ZoneProof{}, fmt.Errorf("zone proof requires at least two readings")
	}
	ordered := append([]ThermocoupleReading(nil), readings...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].At.Before(ordered[j].At) })
	generation := ordered[0].Generation
	zone := ordered[0].Zone
	minimum, maximum := ordered[0].Value, ordered[0].Value
	sensors := make(map[string]struct{})
	continuous := true
	withinRange := true
	for index, reading := range ordered {
		if reading.Generation != generation || reading.Zone != zone {
			return ZoneProof{}, fmt.Errorf("zone proof crosses generation or zone")
		}
		if reading.SensorID == "" || reading.Value <= 0 {
			return ZoneProof{}, fmt.Errorf("thermocouple reading is incomplete")
		}
		if index > 0 && reading.At.Sub(ordered[index-1].At) > maxGap {
			continuous = false
		}
		minimum = math.Min(minimum, reading.Value)
		maximum = math.Max(maximum, reading.Value)
		if math.Abs(reading.Value-target) > tolerance {
			withinRange = false
		}
		sensors[reading.SensorID] = struct{}{}
	}
	names := make([]string, 0, len(sensors))
	for name := range sensors {
		names = append(names, name)
	}
	sort.Strings(names)
	proof := ZoneProof{Generation: generation, Zone: zone, Sensors: names, Samples: len(ordered), Start: ordered[0].At, End: ordered[len(ordered)-1].At, Minimum: minimum, Maximum: maximum, Continuous: continuous, WithinRange: withinRange}
	proof.DwellMet = continuous && withinRange && proof.End.Sub(proof.Start) >= dwell
	return proof, nil
}

func (p ZoneProof) Permit() (bool, string) {
	if !p.Continuous {
		return false, "thermocouple evidence contains a gap"
	}
	if !p.WithinRange {
		return false, "temperature left the permitted range"
	}
	if !p.DwellMet {
		return false, "continuous dwell has not completed"
	}
	if len(p.Sensors) == 0 {
		return false, "zone proof has no sensor source"
	}
	return true, "anneal zone proof complete"
}

func (p ZoneProof) Summary() map[string]any {
	granted, reason := p.Permit()
	return map[string]any{
		"generation":   p.Generation,
		"zone":         p.Zone,
		"sensors":      append([]string(nil), p.Sensors...),
		"samples":      p.Samples,
		"duration_ms":  p.End.Sub(p.Start).Milliseconds(),
		"minimum":      p.Minimum,
		"maximum":      p.Maximum,
		"continuous":   p.Continuous,
		"within_range": p.WithinRange,
		"dwell_met":    p.DwellMet,
		"permit":       granted,
		"reason":       reason,
	}
}
