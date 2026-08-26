package interlock

import (
    "testing"
    "github.com/wyw14/cry-139/internal/model"
    "github.com/wyw14/cry-139/internal/sensor"
)

func TestAnnealPermitRequiresIndependentThermalSources(t *testing.T) {
    first := sensor.ThermalSample{Measurement: model.Measurement{SourceID: "pyrometer-1"}, Origin: "pyrometer-1"}
    derived := sensor.ThermalSample{Measurement: model.Measurement{SourceID: "pyrometer-1"}, Derived: true, Origin: "pyrometer-1"}
    if ThermalPermit([]sensor.ThermalSample{first, derived}).Granted { t.Fatal("derived sample counted as independent") }
}
