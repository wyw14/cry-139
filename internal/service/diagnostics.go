package service

import (
	"context"
	"fmt"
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
	"github.com/wyw14/cry-139/internal/sensor"
	"github.com/wyw14/cry-139/internal/tinbath"
)

type DiagnosticSnapshot struct {
	Campaign   map[string]any `json:"campaign"`
	Furnace    map[string]any `json:"furnace"`
	TinBath    map[string]any `json:"tin_bath"`
	Ribbon     map[string]any `json:"ribbon"`
	Edge       map[string]any `json:"edge"`
	Lehr       map[string]any `json:"lehr"`
	Quality    map[string]any `json:"quality"`
	Provenance map[string]any `json:"provenance"`
	Interlock  map[string]any `json:"interlock"`
	Generated  time.Time      `json:"generated"`
}

func (r *Runtime) Diagnostics(at time.Time) (DiagnosticSnapshot, error) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	campaignEvidence, err := r.campaignDiagnostics(at)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	furnaceEvidence, err := r.furnaceDiagnostics(at)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	tinBathEvidence, err := r.tinBathDiagnostics(at)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	ribbonEvidence, err := r.ribbonDiagnostics(at)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	edgeEvidence, err := r.edgeDiagnostics(at)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	lehrEvidence, err := r.lehrDiagnostics(at)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	qualityEvidence, err := r.qualityDiagnostics(at)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	provenanceEvidence, sourceCount, err := r.provenanceDiagnostics()
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	interlockEvidence, err := r.interlockDiagnostics(sourceCount)
	if err != nil {
		return DiagnosticSnapshot{}, err
	}
	return DiagnosticSnapshot{Campaign: campaignEvidence, Furnace: furnaceEvidence, TinBath: tinBathEvidence, Ribbon: ribbonEvidence, Edge: edgeEvidence, Lehr: lehrEvidence, Quality: qualityEvidence, Provenance: provenanceEvidence, Interlock: interlockEvidence, Generated: at}, nil
}

func (r *Runtime) campaignDiagnostics(at time.Time) (map[string]any, error) {
	if err := model.ValidateCampaign(r.Campaign); err != nil {
		return nil, err
	}
	ribbonState := model.Ribbon{ID: r.Campaign.ID, Generation: r.Ribbon.Generation, Width: r.Ribbon.Width, Speed: r.Ribbon.Speed, State: string(r.Campaign.State)}
	if err := model.ValidateRibbon(ribbonState); err != nil {
		return nil, err
	}
	event := model.Event{ID: model.NewID(), CampaignID: r.Campaign.ID, Type: "campaign-snapshot", Epoch: r.Campaign.Revision, Data: map[string]string{"recipe": r.Campaign.Recipe, "width": fmt.Sprintf("%.3f", r.Campaign.Width), "state": string(r.Campaign.State)}, At: at}
	plan, err := campaign.BuildRestorePlan([]model.Event{event})
	if err != nil {
		return nil, err
	}
	restored, err := plan.Campaign()
	if err != nil {
		return nil, err
	}
	operation := campaign.Operation(r.Campaign, "diagnostic-snapshot")
	window := model.QualityWindow{Revision: r.Quality.Revision, Start: at.Add(-2 * time.Minute), End: at, ThicknessDurable: r.Quality.ThicknessDurable, WidthProof: r.Edge.Active()}
	return map[string]any{"id": restored.ID, "description": campaign.Describe(r.Campaign), "fencing_token": campaign.FencingToken(r.Campaign), "revision": campaign.Revision(restored), "state": restored.State, "state_name": model.StateName(restored.State), "width": restored.Width, "revision_count": plan.RevisionCount(), "has_revision": plan.HasRevision(r.Campaign.Revision), "accepting": campaign.CanAccept(r.Campaign, r.Campaign.Revision), "operation": operation, "quality_window": window, "complete": plan.Complete}, nil
}

func (r *Runtime) furnaceDiagnostics(at time.Time) (map[string]any, error) {
	flow := r.Furnace
	stabilized := furnace.Stabilize(&flow, []float64{r.Furnace.Rate, r.Furnace.Rate + 0.1, r.Furnace.Rate + 0.05})
	recovery := furnace.Load(r.RecoveryState())
	recovery.MarkStable(r.Furnace.Rate)
	readings := []furnace.ZoneReading{{Zone: "melter", CampaignID: r.Campaign.ID, Epoch: r.Campaign.Revision, Flow: r.Furnace.Rate, Temperature: 1550, At: at.Add(-4 * time.Second)}, {Zone: "refiner", CampaignID: r.Campaign.ID, Epoch: r.Campaign.Revision, Flow: r.Furnace.Rate + 0.2, Temperature: 1548, At: at.Add(-2 * time.Second)}, {Zone: "spout", CampaignID: r.Campaign.ID, Epoch: r.Campaign.Revision, Flow: r.Furnace.Rate + 0.1, Temperature: 1547, At: at}}
	balance, err := furnace.AnalyzeThermalBalance(readings, 3*time.Second)
	if err != nil {
		return nil, err
	}
	evidence := balance.Evidence()
	evidence["flow_summary"] = furnace.Summary(flow)
	evidence["flow_stabilized"] = stabilized
	evidence["recovery_ready"] = recovery.Ready()
	return evidence, nil
}

func (r *Runtime) tinBathDiagnostics(at time.Time) (map[string]any, error) {
	plan := r.Atmosphere
	plan.Purge()
	plan.CompletePurge()
	switched := plan.Switch("nitrogen-hydrogen", 0.08)
	if err := atmosphere.Validate(plan); err != nil {
		return nil, err
	}
	bath := r.TinBath
	bath.MarkPurgeStable()
	canIncrease := bath.CanIncreaseHydrogen(0.08)
	setHydrogen := bath.SetHydrogen(0.08)
	recovered := tinbath.Recover(r.RecoveryState())
	window := tinbath.NewAtmosphereWindow(r.Campaign.Revision, 3*time.Second)
	readings := []tinbath.GasReading{{AnalyzerID: "bath-a", Epoch: r.Campaign.Revision, Nitrogen: 0.92, Hydrogen: 0.08, OxygenPPM: 4, At: at.Add(-4 * time.Second)}, {AnalyzerID: "bath-a", Epoch: r.Campaign.Revision, Nitrogen: 0.91, Hydrogen: 0.09, OxygenPPM: 5, At: at.Add(-2 * time.Second)}, {AnalyzerID: "bath-b", Epoch: r.Campaign.Revision, Nitrogen: 0.91, Hydrogen: 0.09, OxygenPPM: 5, At: at}}
	for _, reading := range readings {
		if err := window.Observe(reading); err != nil {
			return nil, err
		}
	}
	evidence, err := window.Evaluate()
	if err != nil {
		return nil, err
	}
	summary := evidence.Summary()
	summary["command"] = atmosphere.Command(plan, "nitrogen-hydrogen")
	summary["plan_safe"] = atmosphere.Safe(plan)
	summary["switched"] = switched
	summary["can_increase_hydrogen"] = canIncrease
	summary["hydrogen_set"] = setHydrogen
	summary["safe_to_cut"] = bath.SafeToCut()
	summary["recovery_isolated"] = recovered.Isolated()
	return summary, nil
}

func (r *Runtime) ribbonDiagnostics(at time.Time) (map[string]any, error) {
	state := r.Ribbon
	applied := ribbon.ApplyWidth(&state, r.Ribbon.Width+0.01, r.Campaign.Revision)
	recovery := ribbon.LoadRecovery(r.Ribbon.Generation, r.Ribbon.Width)
	recovery.MarkLoaded(r.Ribbon.Generation, r.Ribbon.Width)
	controller := ribbon.NewTransitionController()
	controller.Observe(recovery.Proof())
	speeding := controller.SpeedLehr()
	worker := ribbon.NewSpeedWorker(context.Background())
	steps := worker.Run(2)
	worker.Stop()
	samples := []ribbon.IntervalSample{{Generation: r.Ribbon.Generation, Revision: r.Campaign.Revision, Width: r.Ribbon.Width, Thickness: 4.0, Speed: r.Ribbon.Speed, Stress: 8, At: at.Add(-4 * time.Second)}, {Generation: r.Ribbon.Generation, Revision: r.Campaign.Revision, Width: r.Ribbon.Width + 0.01, Thickness: 4.01, Speed: r.Ribbon.Speed + 0.02, Stress: 9, At: at.Add(-2 * time.Second)}, {Generation: r.Ribbon.Generation, Revision: r.Campaign.Revision, Width: r.Ribbon.Width, Thickness: 4.0, Speed: r.Ribbon.Speed + 0.01, Stress: 8.5, At: at}}
	evidence, err := ribbon.BuildIntervalEvidence(samples, 3*time.Second)
	if err != nil {
		return nil, err
	}
	summary := evidence.Summary()
	summary["interval"] = ribbon.Interval(r.Ribbon)
	summary["width_applied"] = applied
	summary["transition_ready"] = controller.CanSpeed()
	summary["transition_speeding"] = speeding && controller.Speeding()
	summary["transition_proof"] = controller.Proof()
	summary["recovery_ready"] = recovery.Ready()
	summary["worker_steps"] = steps
	summary["worker_stopped"] = worker.Stopped()
	return summary, nil
}

func (r *Runtime) edgeDiagnostics(at time.Time) (map[string]any, error) {
	book, err := edge.NewAllocationBook(3)
	if err != nil {
		return nil, err
	}
	if err := book.Reserve("runtime-width-control", r.Ribbon.Generation, 2, at); err != nil {
		return nil, err
	}
	if err := book.Reserve("runtime-width-preview", r.Ribbon.Generation, 1, at); err != nil {
		return nil, err
	}
	cancelled := book.Cancel("runtime-width-preview")
	if err := book.Commit("runtime-width-control", r.Ribbon.Generation, at); err != nil {
		return nil, err
	}
	lease := edge.NewCapacityLease()
	acquired := edge.Acquire(lease, "runtime-width-control")
	owner := lease.Owner()
	released := edge.Release(lease, owner)
	proof := edge.WidthProofFor(r.Ribbon.Generation, r.Ribbon.Width, r.Edge.Active())
	rollRecovery := edge.NewRollRecovery()
	recoveryStarted := rollRecovery.Start(r.Ribbon.Generation > 0)
	recoveryReady := rollRecovery.Ready()
	rollRecovery.Reset()
	merged := edge.MergeResults(edge.ResultForStable(), edge.ResultForStable())
	summary := book.Summary()
	summary["preview_cancelled"] = cancelled
	summary["lease_acquired"] = acquired
	summary["lease_released"] = released
	summary["width_proof_ready"] = proof.Ready()
	summary["recovery_started"] = recoveryStarted
	summary["recovery_ready"] = recoveryReady
	summary["recovery_reset"] = !rollRecovery.Ready()
	summary["combined_status"] = merged.Status
	return summary, nil
}

func (r *Runtime) lehrDiagnostics(at time.Time) (map[string]any, error) {
	profile := lehr.NewProfile(650, 120)
	profile.Extend(1)
	window := lehr.NewAnnealWindow(profile)
	window.Observe(650, 60, true)
	dwellReady := window.Observe(651, 61, true)
	controller := r.Controller()
	controller.SetEpoch(r.Campaign.Revision)
	ack := lehr.FanAck{Epoch: controller.Epoch(), Stable: true}
	fanReady := lehr.FanReady(controller, ack)
	speedProof := lehr.SpeedProof(r.Ribbon, ack)
	temperatureOK := lehr.Permit(profile, []float64{650, 651, 649})
	combined := lehr.CombineEdgeAndLehr(edge.ResultForStable(), temperatureOK)
	failure := lehr.FailureReason(lehr.CombineEdgeAndLehr(edge.ResultForJam("left"), temperatureOK))
	readings := []lehr.ThermocoupleReading{{SensorID: "lehr-tc-a", Generation: r.Ribbon.Generation, Zone: "anneal", Value: 650, At: at.Add(-120 * time.Second)}, {SensorID: "lehr-tc-a", Generation: r.Ribbon.Generation, Zone: "anneal", Value: 651, At: at.Add(-60 * time.Second)}, {SensorID: "lehr-tc-b", Generation: r.Ribbon.Generation, Zone: "anneal", Value: 650, At: at}}
	proof, err := lehr.BuildZoneProof(readings, 650, 2, 120*time.Second, 61*time.Second)
	if err != nil {
		return nil, err
	}
	summary := proof.Summary()
	summary["profile_valid"] = profile.Valid()
	summary["dwell_elapsed"] = window.Elapsed()
	summary["dwell_ready"] = dwellReady
	summary["fan_ready"] = fanReady
	summary["speed_proof_accepted"] = ribbon.AcceptSpeedProof(r.Ribbon, speedProof)
	summary["combined_status"] = combined.Status
	summary["failure_reason"] = failure
	return summary, nil
}

func (r *Runtime) qualityDiagnostics(at time.Time) (map[string]any, error) {
	bundle, err := quality.NewEvidenceBundle(r.Ribbon.Generation, r.Campaign.Revision, map[string]int{"thickness": 1, "stress": 1, "width": 1})
	if err != nil {
		return nil, err
	}
	records := []quality.EvidenceRecord{{ID: model.NewID(), Kind: "thickness", SourceID: "gauge-a", Generation: r.Ribbon.Generation, Revision: r.Campaign.Revision, Durable: true, Valid: true, At: at}, {ID: model.NewID(), Kind: "stress", SourceID: "polarimeter-a", Generation: r.Ribbon.Generation, Revision: r.Campaign.Revision, Durable: true, Valid: true, At: at}, {ID: model.NewID(), Kind: "width", SourceID: "edge-camera-a", Generation: r.Ribbon.Generation, Revision: r.Campaign.Revision, Durable: true, Valid: true, At: at}}
	for _, record := range records {
		if err := bundle.Add(record); err != nil {
			return nil, err
		}
	}
	decision := bundle.Decide()
	status := quality.Ready(r.Campaign.Revision)
	window := r.Quality
	coordinator := quality.NewCoordinator(window)
	committed := coordinator.Commit("ready")
	released := coordinator.Released()
	currentWindow := coordinator.Window()
	coordinator.Replace(quality.NewWindow(r.Campaign.Revision, r.Ribbon.Width))
	recovery := quality.LoadRecovery(r.Campaign.Revision, false)
	recovery.MarkTrace()
	priorWindow := quality.NewWindow(r.Campaign.Revision-1, r.Ribbon.Width)
	failed := quality.Failed(r.Campaign.Revision, "diagnostic-sample")
	failed.Reset(r.Campaign.Revision)
	summary := decision.Summary()
	summary["status_revision_matches"] = status.SameRevision(r.Campaign.Revision)
	summary["coordinator_committed"] = committed
	summary["coordinator_released"] = released
	summary["release_ribbon"] = quality.ReleaseRibbon(r.Ribbon, currentWindow, status)
	summary["trace_complete"] = quality.TraceComplete(currentWindow)
	summary["revision_boundary"] = quality.RevisionBoundary(priorWindow, currentWindow)
	summary["recovery_ready"] = recovery.CanRelease()
	summary["recovery_summary"] = recovery.Summary()
	summary["reset_state_ready"] = failed.IsReady()
	return summary, nil
}

func (r *Runtime) provenanceDiagnostics() (map[string]any, int, error) {
	graph := sensor.NewProvenanceGraph()
	nodes := []sensor.ProvenanceNode{{ID: "pyrometer-a", Physical: true}, {ID: "thermocouple-b", Physical: true}, {ID: "estimated-ribbon-temperature", Parents: []string{"pyrometer-a"}}}
	for _, node := range nodes {
		if err := graph.Add(node); err != nil {
			return nil, 0, err
		}
	}
	sources := graph.Resolve([]string{"estimated-ribbon-temperature", "thermocouple-b"})
	first := sensor.Receive("pyrometer-a", "temperature", 650)
	second := sensor.Receive("thermocouple-b", "temperature", 651)
	second.At = first.At.Add(time.Second)
	measurements := []model.Measurement{first, second}
	if !sensor.Valid(first) || !sensor.Valid(second) {
		return nil, 0, fmt.Errorf("diagnostic measurements are invalid")
	}
	recovery := sensor.LoadRecovery(measurements[:1])
	recovery.Append(second)
	latest, found := recovery.Latest()
	thermal := []sensor.ThermalSample{{Measurement: first}, {Measurement: second}}
	permit := interlock.ThermalPermit(thermal)
	summary := sources.Summary()
	summary["stable"] = sensor.Stable(measurements, 2)
	summary["continuous"] = sensor.Gap(first, second, 2)
	summary["latest_found"] = found
	summary["latest_source"] = latest.SourceID
	summary["thermal_sources"] = len(sensor.Sources(thermal))
	summary["thermal_quality"] = sensor.Quality(thermal)
	summary["thermal_permit"] = permit
	return summary, sources.IndependentCount(), nil
}

func (r *Runtime) interlockDiagnostics(sourceCount int) (map[string]any, error) {
	inputs := []interlock.Input{{Name: "thermal_sources", Generation: r.Campaign.Revision, Available: true, Value: float64(sourceCount)}, {Name: "furnace_flow", Generation: r.Campaign.Revision, Available: r.Furnace.Stable, Value: r.Furnace.Rate}}
	rules := []interlock.Rule{{Name: "anneal-release", Required: []string{"thermal_sources", "furnace_flow"}, MinimumValues: map[string]float64{"thermal_sources": 2, "furnace_flow": 1}, MaximumValues: map[string]float64{"furnace_flow": 20}}}
	evaluation, err := interlock.Evaluate(r.Campaign.Revision, inputs, rules)
	if err != nil {
		return nil, err
	}
	permit := evaluation.Permit("anneal-release")
	summary := evaluation.Summary()
	summary["permit"] = permit
	summary["permit_status"] = interlock.Status(permit)
	summary["permit_safe"] = permit.Safe()
	summary["configured_safe"] = r.Interlocks.AllSafe()
	summary["required_safe"] = interlock.Require(*r.Interlocks, "furnace", "tinbath")
	return summary, nil
}

func (r *Runtime) journalDiagnostics() (map[string]any, error) {
	events := r.Journal.Events()
	index := journal.BuildCheckpointIndex(events)
	if err := index.Validate(); err != nil {
		return nil, err
	}
	latestEpoch, found := index.LatestEpoch(r.Campaign.ID)
	plan := journal.NewPlan()
	plan.Append("quality_evidence")
	state := journal.State{}
	recovered := Recover(&state)
	customState := journal.State{}
	customRecovered := RecoverWithPlan(&customState, journal.NewPlan())
	summary := index.Summary()
	summary["latest_epoch"] = latestEpoch
	summary["latest_epoch_found"] = found
	summary["runtime_start_count"] = index.CountKind(r.Campaign.ID, "runtime-start")
	summary["has_runtime_start"] = journal.HasKind(events, "runtime-start")
	summary["replayed_events"] = len(journal.Replay(events, r.Campaign.Revision))
	summary["epoch_counts"] = journal.Epochs(events)
	summary["recovery_order"] = RecoveryOrder()
	summary["recovery_before_edge"] = plan.Before("ribbon_generation", "edge_rolls")
	summary["process_ready"] = state.ProcessReady()
	summary["recovered"] = recovered
	summary["custom_recovered"] = customRecovered
	return summary, nil
}
