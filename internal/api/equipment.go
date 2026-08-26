package api

import (
	"sort"
	"strings"

	"github.com/wyw14/cry-139/internal/model"
)

type EquipmentFilter struct {
	Names       map[string]struct{}
	HealthyOnly bool
	State       string
}

func ParseEquipmentFilter(names, state string, healthyOnly bool) EquipmentFilter {
	filter := EquipmentFilter{Names: make(map[string]struct{}), HealthyOnly: healthyOnly, State: strings.ToLower(strings.TrimSpace(state))}
	for _, name := range strings.Split(names, ",") {
		name = strings.ToLower(strings.TrimSpace(name))
		if name != "" {
			filter.Names[name] = struct{}{}
		}
	}
	return filter
}

func FilterEquipment(values []model.Equipment, filter EquipmentFilter) []model.Equipment {
	result := make([]model.Equipment, 0, len(values))
	for _, equipment := range values {
		if filter.HealthyOnly && !equipment.Healthy {
			continue
		}
		if filter.State != "" && strings.ToLower(equipment.State) != filter.State {
			continue
		}
		if len(filter.Names) > 0 {
			if _, found := filter.Names[strings.ToLower(equipment.Name)]; !found {
				continue
			}
		}
		result = append(result, equipment)
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

func EquipmentSummary(values []model.Equipment) map[string]int {
	summary := map[string]int{"total": len(values), "healthy": 0, "unhealthy": 0}
	for _, equipment := range values {
		if equipment.Healthy {
			summary["healthy"]++
		} else {
			summary["unhealthy"]++
		}
		summary["state:"+strings.ToLower(equipment.State)]++
	}
	return summary
}
