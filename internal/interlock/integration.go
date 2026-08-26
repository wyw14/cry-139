package interlock

import "github.com/wyw14/cry-139/internal/model"

func Snapshot(c Coordinator) []model.Interlock {
	result := make([]model.Interlock, 0, len(c.permits))
	for name, permit := range c.permits {
		result = append(result, model.Interlock{Name: name, Granted: permit.Granted, Reason: permit.Reason})
	}
	return result
}

func Require(c Coordinator, names ...string) bool {
	for _, name := range names {
		if !c.Get(name).Safe() {
			return false
		}
	}
	return true
}

func Status(permit Permit) string {
	if permit.Granted {
		return "granted"
	}
	return "denied"
}
