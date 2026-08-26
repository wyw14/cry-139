package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/wyw14/cry-139/internal/service"
)

func Operations(runtime *service.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, runtime.Probe())
	}
}

func Equipment(runtime *service.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		healthyOnly := false
		if value := r.URL.Query().Get("healthy"); value != "" {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				http.Error(w, "invalid healthy filter", http.StatusBadRequest)
				return
			}
			healthyOnly = parsed
		}
		values := FilterEquipment(runtime.Snapshot().Equipment, ParseEquipmentFilter(r.URL.Query().Get("names"), r.URL.Query().Get("state"), healthyOnly))
		writeJSON(w, map[string]any{"items": values, "summary": EquipmentSummary(values)})
	}
}

func Interlocks(runtime *service.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, runtime.Snapshot().Interlocks)
	}
}

func Incidents(runtime *service.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var after time.Time
		var before time.Time
		var err error
		if value := r.URL.Query().Get("after"); value != "" {
			after, err = time.Parse(time.RFC3339, value)
			if err != nil {
				http.Error(w, "invalid after filter", http.StatusBadRequest)
				return
			}
		}
		if value := r.URL.Query().Get("before"); value != "" {
			before, err = time.Parse(time.RFC3339, value)
			if err != nil {
				http.Error(w, "invalid before filter", http.StatusBadRequest)
				return
			}
		}
		values := FilterIncidents(runtime.Snapshot().Incidents, ParseIncidentFilter(r.URL.Query().Get("campaign_id"), r.URL.Query().Get("kinds"), after, before))
		writeJSON(w, map[string]any{"items": values, "summary": IncidentSummary(values)})
	}
}

func Command(runtime *service.Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Kind string `json:"kind"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Kind == "" {
			http.Error(w, "invalid command", http.StatusBadRequest)
			return
		}
		if err := runtime.ApplyCommand(request.Kind); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, runtime.Probe())
	}
}
