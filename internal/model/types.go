package model

import (
	"github.com/google/uuid"
	"time"
)

type CampaignState string

const (
	Establishing  CampaignState = "establishing"
	Drawing       CampaignState = "drawing"
	Annealing     CampaignState = "annealing"
	Cutting       CampaignState = "cutting"
	Transitioning CampaignState = "transitioning"
	Stopped       CampaignState = "stopped"
)

type Campaign struct {
	ID        string        `json:"id"`
	Recipe    string        `json:"recipe"`
	Revision  int           `json:"revision"`
	State     CampaignState `json:"state"`
	Width     float64       `json:"width"`
	CreatedAt time.Time     `json:"created_at"`
}

type Ribbon struct {
	ID         string  `json:"id"`
	Generation int     `json:"generation"`
	Width      float64 `json:"width"`
	Speed      float64 `json:"speed"`
	State      string  `json:"state"`
}

type QualityWindow struct {
	Revision         int       `json:"revision"`
	Start            time.Time `json:"start"`
	End              time.Time `json:"end"`
	ThicknessDurable bool      `json:"thickness_durable"`
	WidthProof       bool      `json:"width_proof"`
}

type Measurement struct {
	ID       string    `json:"id"`
	SourceID string    `json:"source_id"`
	Kind     string    `json:"kind"`
	Value    float64   `json:"value"`
	At       time.Time `json:"at"`
}

type Event struct {
	ID         string            `json:"id"`
	CampaignID string            `json:"campaign_id"`
	Type       string            `json:"type"`
	Epoch      int               `json:"epoch"`
	Data       map[string]string `json:"data"`
	At         time.Time         `json:"at"`
}

type Equipment struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Healthy bool   `json:"healthy"`
}

type Operation struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
	Epoch  int    `json:"epoch"`
}

type Interlock struct {
	Name    string `json:"name"`
	Granted bool   `json:"granted"`
	Reason  string `json:"reason"`
}

type RecoveryState struct {
	Campaign        Campaign `json:"campaign"`
	Ribbon          Ribbon   `json:"ribbon"`
	FurnaceState    string   `json:"furnace_state"`
	TinBathState    string   `json:"tin_bath_state"`
	EdgeReady       bool     `json:"edge_ready"`
	GenerationReady bool     `json:"generation_ready"`
}

type Snapshot struct {
	Campaign   Campaign    `json:"campaign"`
	Ribbon     Ribbon      `json:"ribbon"`
	Equipment  []Equipment `json:"equipment"`
	Interlocks []Interlock `json:"interlocks"`
	Incidents  []Event     `json:"incidents"`
}

func NewID() string {
	return uuid.NewString()
}
