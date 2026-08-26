package service

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/wyw14/cry-139/internal/atmosphere"
	"github.com/wyw14/cry-139/internal/campaign"
	"github.com/wyw14/cry-139/internal/edge"
	"github.com/wyw14/cry-139/internal/furnace"
	"github.com/wyw14/cry-139/internal/interlock"
	"github.com/wyw14/cry-139/internal/journal"
	"github.com/wyw14/cry-139/internal/lehr"
	"github.com/wyw14/cry-139/internal/model"
	"github.com/wyw14/cry-139/internal/quality"
	"github.com/wyw14/cry-139/internal/ribbon"
	"github.com/wyw14/cry-139/internal/tinbath"
)

type Runtime struct {
	Campaign   model.Campaign
	Ribbon     ribbon.RibbonState
	Furnace    furnace.Flow
	TinBath    tinbath.State
	Atmosphere atmosphere.Plan
	Edge       edge.Status
	Quality    quality.Window
	Journal    *journal.Store
	Interlocks *interlock.Coordinator
	Worker     *ribbon.SpeedWorker
	Persistent *journal.FileStore
	Snapshots  *journal.SnapshotStore
}

func New() *Runtime {
	runtime, err := NewPersistent("")
	if err != nil {
		panic(err)
	}
	return runtime
}

func NewPersistent(dataDir string) (*Runtime, error) {
	c := campaign.Create("floatline-standard", 4.2)
	campaign.Start(&c)
	r := ribbon.New(c)
	store := journal.NewStore()
	ic := interlock.NewCoordinator()
	ic.Set("furnace", interlock.Granted("stable flow"))
	ic.Set("tinbath", interlock.Granted("nitrogen stable"))
	runtime := &Runtime{Campaign: c, Ribbon: r, Furnace: furnace.Establish(c, 12), TinBath: tinbath.Start(c), Atmosphere: atmosphere.NewPlan(), Edge: edge.NewStatus(c.Width), Quality: quality.NewWindow(c.Revision, c.Width), Journal: store, Interlocks: ic, Worker: ribbon.NewSpeedWorker(context.Background())}
	if dataDir == "" {
		return runtime, nil
	}
	persistent, err := journal.OpenFileStore(filepath.Join(dataDir, "events.jsonl"))
	if err != nil {
		return nil, err
	}
	snapshots, err := journal.OpenSnapshotStore(filepath.Join(dataDir, "snapshot.json"))
	if err != nil {
		return nil, err
	}
	runtime.Persistent = persistent
	runtime.Snapshots = snapshots
	return runtime, nil
}

func (r *Runtime) Start() error {
	event := journal.AppendOperation(r.Journal, r.Campaign.ID, "runtime-start", r.Campaign.Revision)
	if r.Persistent != nil {
		if err := r.Persistent.Append(event); err != nil {
			return err
		}
	}
	r.Furnace.Stable = true
	r.Quality.RecordThickness()
	r.Quality.RecordStress()
	return r.SaveRecovery()
}

func (r *Runtime) Snapshot() model.Snapshot {
	return model.Snapshot{Campaign: r.Campaign, Ribbon: model.Ribbon{ID: r.Campaign.ID, Generation: r.Ribbon.Generation, Width: r.Ribbon.Width, Speed: r.Ribbon.Speed, State: string(r.Campaign.State)}, Equipment: []model.Equipment{{Name: "furnace", State: "stable", Healthy: true}, {Name: "tinbath", State: r.TinBath.Atmosphere, Healthy: true}, {Name: "edge-rolls", State: "ready", Healthy: r.Edge.Active()}}, Interlocks: interlock.Snapshot(*r.Interlocks), Incidents: r.Journal.Events()}
}

func (r *Runtime) Probe() map[string]any {
	probe := map[string]any{"campaign": r.Campaign.ID, "state": r.Campaign.State, "revision": r.Campaign.Revision, "journal_events": r.EventCount(), "quality": r.Quality.ReleaseReady("ready")}
	diagnostics, err := r.Diagnostics(time.Now().UTC())
	if err != nil {
		probe["diagnostics_error"] = err.Error()
	} else {
		probe["diagnostics"] = diagnostics
	}
	journalStatus, err := r.journalDiagnostics()
	if err != nil {
		probe["journal_error"] = err.Error()
	} else {
		probe["journal"] = journalStatus
	}
	if r.Persistent != nil {
		probe["journal_path"] = r.Persistent.Path()
		result, err := r.Persistent.ReadAll()
		if err != nil {
			probe["persistence_error"] = err.Error()
		} else {
			probe["checkpoint"] = journal.BuildCheckpointIndex(result.Events).Summary()
			probe["journal_bytes"] = result.BytesRead
		}
		if last, found, err := r.Persistent.Last("runtime-start"); err != nil {
			probe["journal_last_error"] = err.Error()
		} else if found {
			probe["journal_last_runtime_start"] = last.At
		}
		if size, err := r.Persistent.Size(); err != nil {
			probe["journal_size_error"] = err.Error()
		} else {
			probe["journal_size"] = size
		}
		if err := r.Persistent.Verify(); err != nil {
			probe["journal_verify_error"] = err.Error()
		} else {
			probe["journal_verified"] = true
		}
	}
	if r.Snapshots != nil {
		probe["snapshot_path"] = r.Snapshots.Path()
		exists, err := r.Snapshots.Exists()
		if err != nil {
			probe["snapshot_error"] = err.Error()
		} else {
			probe["snapshot_exists"] = exists
			if exists {
				state, err := r.Snapshots.Load()
				if err != nil {
					probe["snapshot_load_error"] = err.Error()
				} else {
					probe["snapshot_revision"] = state.Campaign.Revision
					probe["snapshot_generation"] = state.Ribbon.Generation
				}
			}
		}
	}
	return probe
}

func (r *Runtime) Stop() {
	r.Worker.Stop()
	r.Edge.Stop()
	campaign.Stop(&r.Campaign, "operator")
}

func (r *Runtime) Resume() error {
	return campaign.Resume(&r.Campaign)
}

func (r *Runtime) Controller() *lehr.FanController {
	return lehr.NewFanController(r.Campaign.Revision)
}

func (r *Runtime) RecoveryState() model.RecoveryState {
	return model.RecoveryState{Campaign: r.Campaign, Ribbon: model.Ribbon{ID: r.Campaign.ID, Generation: r.Ribbon.Generation, Width: r.Ribbon.Width, Speed: r.Ribbon.Speed, State: string(r.Campaign.State)}, FurnaceState: "stable", TinBathState: r.TinBath.Atmosphere, EdgeReady: r.Edge.Active(), GenerationReady: r.Ribbon.Generation > 0}
}

func (r *Runtime) SaveRecovery() error {
	if r.Snapshots == nil {
		return nil
	}
	if err := r.Snapshots.Save(r.RecoveryState()); err != nil {
		return fmt.Errorf("save runtime recovery state: %w", err)
	}
	return nil
}
