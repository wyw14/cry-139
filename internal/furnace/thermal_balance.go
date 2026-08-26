package furnace

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type ZoneReading struct {
	Zone        string
	CampaignID  string
	Epoch       int
	Flow        float64
	Temperature float64
	At          time.Time
}

type ThermalBalance struct {
	CampaignID      string
	Epoch           int
	AverageFlow     float64
	AverageTemp     float64
	FlowSpread      float64
	TemperatureSpan float64
	Continuous      bool
	Stable          bool
	Zones           []string
	Samples         int
}

func AnalyzeThermalBalance(readings []ZoneReading, maxGap time.Duration) (ThermalBalance, error) {
	if len(readings) < 2 {
		return ThermalBalance{}, fmt.Errorf("thermal balance requires at least two readings")
	}
	ordered := append([]ZoneReading(nil), readings...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].At.Equal(ordered[j].At) {
			return ordered[i].Zone < ordered[j].Zone
		}
		return ordered[i].At.Before(ordered[j].At)
	})
	campaignID := ordered[0].CampaignID
	epoch := ordered[0].Epoch
	flowTotal := 0.0
	temperatureTotal := 0.0
	minFlow, maxFlow := ordered[0].Flow, ordered[0].Flow
	minTemp, maxTemp := ordered[0].Temperature, ordered[0].Temperature
	zones := make(map[string]struct{})
	continuous := true
	for index, reading := range ordered {
		if reading.CampaignID != campaignID || reading.Epoch != epoch {
			return ThermalBalance{}, fmt.Errorf("thermal balance crosses campaign generation")
		}
		if reading.Zone == "" || reading.Flow < 0 || reading.Temperature <= 0 {
			return ThermalBalance{}, fmt.Errorf("thermal reading is incomplete")
		}
		if index > 0 && reading.At.Sub(ordered[index-1].At) > maxGap {
			continuous = false
		}
		flowTotal += reading.Flow
		temperatureTotal += reading.Temperature
		minFlow = math.Min(minFlow, reading.Flow)
		maxFlow = math.Max(maxFlow, reading.Flow)
		minTemp = math.Min(minTemp, reading.Temperature)
		maxTemp = math.Max(maxTemp, reading.Temperature)
		zones[reading.Zone] = struct{}{}
	}
	zoneNames := make([]string, 0, len(zones))
	for zone := range zones {
		zoneNames = append(zoneNames, zone)
	}
	sort.Strings(zoneNames)
	balance := ThermalBalance{
		CampaignID:      campaignID,
		Epoch:           epoch,
		AverageFlow:     flowTotal / float64(len(ordered)),
		AverageTemp:     temperatureTotal / float64(len(ordered)),
		FlowSpread:      maxFlow - minFlow,
		TemperatureSpan: maxTemp - minTemp,
		Continuous:      continuous,
		Zones:           zoneNames,
		Samples:         len(ordered),
	}
	balance.Stable = balance.Continuous && balance.FlowSpread <= 1.5 && balance.TemperatureSpan <= 8 && len(balance.Zones) >= 2
	return balance, nil
}

func (b ThermalBalance) Permit() (bool, string) {
	if !b.Continuous {
		return false, "furnace readings are not continuous"
	}
	if len(b.Zones) < 2 {
		return false, "furnace zone coverage is incomplete"
	}
	if b.FlowSpread > 1.5 {
		return false, "furnace flow spread exceeds limit"
	}
	if b.TemperatureSpan > 8 {
		return false, "furnace temperature span exceeds limit"
	}
	return true, "furnace balance proven"
}

func (b ThermalBalance) Evidence() map[string]any {
	granted, reason := b.Permit()
	return map[string]any{
		"campaign_id":         b.CampaignID,
		"epoch":               b.Epoch,
		"average_flow":        b.AverageFlow,
		"average_temperature": b.AverageTemp,
		"flow_spread":         b.FlowSpread,
		"temperature_span":    b.TemperatureSpan,
		"continuous":          b.Continuous,
		"stable":              b.Stable,
		"zones":               append([]string(nil), b.Zones...),
		"samples":             b.Samples,
		"permit":              granted,
		"reason":              reason,
	}
}
