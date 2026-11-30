package bap

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestWarsatNativeCaptureResetStartsOnlyAfterGhost(t *testing.T) {
	t.Parallel()
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range sites {
		t.Run(site.id(), func(t *testing.T) {
			event := &patrolPublicEvent{Occurrence: 3, Phase: publicEventDeploy}
			core := &selectedAccountCore{}
			capture := func(phaseChanged, cohortChanged bool) *ObjectCaptureArgument {
				t.Helper()
				for _, command := range site.commands(event, core, 100, time.Unix(1700000000, 0), phaseChanged, cohortChanged) {
					if command.controller != site.Spawner {
						continue
					}
					state := command.state.(ObjectInitialState)
					for _, argument := range state.Arguments {
						if argument.Capture != nil {
							return argument.Capture
						}
					}
				}
				return nil
			}
			deploy := capture(true, true)
			if deploy == nil || !deploy.HoldReset || deploy.ResetRevision != 6 || deploy.Revision != 3 || deploy.Filter == nil || *deploy.Filter != site.Filter.key() {
				t.Fatal("deployment contacts can advance native capture", deploy)
			}
			event.Phase = publicEventDefend
			defend := capture(true, true)
			if defend == nil || defend.HoldReset || defend.ResetRevision != deploy.ResetRevision+1 || defend.Revision != deploy.Revision {
				t.Fatal("Ghost start does not release the same native capture", defend)
			}
			if stable := capture(false, false); stable != nil {
				t.Fatal("stable progress needlessly reapplied capture authority", stable)
			}
			wave := capture(true, true)
			if !reflect.DeepEqual(defend, wave) {
				t.Fatal("wave publication resets native capture", defend, wave)
			}
			event.Phase, event.Occurrence = publicEventDeploy, 4
			next := capture(true, true)
			if next == nil || !next.HoldReset || next.ResetRevision <= defend.ResetRevision || next.Revision == defend.Revision {
				t.Fatal("next source occurrence inherited capture progress", next)
			}
		})
	}
}

func TestWarsatCaptureUsesInstalledDurationAndRates(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Component struct {
			DurationSeconds float64 `json:"duration_seconds"`
		} `json:"component"`
		Rates struct {
			Occupied []float64 `json:"occupied"`
			Empty    float64   `json:"empty"`
		} `json:"rates"`
	}
	blob, err := os.ReadFile("../../testdata/research/ps3/analysis/20261015-warsat-progress/native-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if warsatDownloadDuration != time.Duration(fixture.Component.DurationSeconds)*time.Second || fixture.Rates.Empty != 0 ||
		!reflect.DeepEqual(fixture.Rates.Occupied, []float64{1, 1.25, 1.5, 1.5, 1.5, 1.5}) {
		t.Fatal("installed capture source changed; requalify native clock and estimate conversion")
	}
}

func TestPublicEventCatalogQualifiesAllInstalledWarsatSites(t *testing.T) {
	t.Parallel()
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, site := range sites {
		counts[site.Planet]++
		if site.Spawner.Family != 4 || site.Monitor.Family != 28 || site.Objective.Family != 32 {
			t.Fatal("source family changed", site)
		}
		if len(site.Covers) != 5 || len(site.Waves) != 8 {
			t.Fatal("incomplete source site", site.id())
		}
	}
	if counts["earth"] != 4 || counts["moon"] != 6 || counts["mars"] != 3 {
		t.Fatal("source site coverage", counts)
	}
	// SABER has a different authored scenario and no public-event site.
	if publicEventPatrolActivity("fallen-saber") || publicEventPatrolActivity("sleeper-saber") {
		t.Fatal("strike Warsat admitted to patrol credit")
	}
}

func TestWarsatRequiresNativeGhostRevisionThenActualOccupancy(t *testing.T) {
	t.Parallel()
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	site := sites[0]
	now := time.Unix(1700000000, 0)
	event := &patrolPublicEvent{Occurrence: 2, Phase: publicEventDeploy, Deadline: now.Add(warsatDeployWindow).UnixMilli(), lastTick: now}
	spawner := site.Spawner.key()
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{spawner: ObjectInitialState{Generation: 3, Enabled: true}}, Senses: map[StorySensorKey]StorySenseRecord{}}
	object := func(sequence uint32, generation, revision int32, active bool) {
		record := StorySenseRecord{Sensor: spawner, Sequence: sequence, State: generation, Enabled: true, Values: []StoryValue{{Schema: 0x80802021, Bool: active, Integers: []int32{revision}}}}
		core.Senses[spawner] = record
		event.observe(core, site, []StorySenseRecord{record}, now)
	}
	object(1, 3, 2, true)
	if event.Phase != publicEventDeploy {
		t.Fatal("active echo without inactive baseline started event")
	}
	object(2, 3, 2, false)
	object(3, 2, 2, true)
	object(4, 3, 1, true)
	if event.Phase != publicEventDeploy {
		t.Fatal("stale generation/revision started event")
	}
	object(5, 3, 2, true)
	if event.Phase != publicEventDefend || !event.Participated {
		t.Fatal("real qualified Ghost input did not start", event)
	}
	monitor := func(sequence uint32, count int32, all bool, revision int32) {
		record := StorySenseRecord{Sensor: site.Monitor.key(), Sequence: sequence, NativeFields: map[int]uint64{0: 0, 1: 0, 2: uint64(uint32(count) ^ 0x80000000), 3: uint64(uint32(revision) ^ 0x80000000)}}
		if count > 0 {
			record.NativeFields[0] = 1
		}
		if all {
			record.NativeFields[1] = 1
		}
		core.Senses[record.Sensor] = record
		event.observe(core, site, []StorySenseRecord{record}, now)
	}
	monitor(1, 0, true, 2)
	now = now.Add(time.Second)
	event.advance(now)
	if event.ProgressMillis != 0 {
		t.Fatal("empty AllMatched earned progress")
	}
	monitor(2, 1, true, 1)
	now = now.Add(time.Second)
	event.advance(now)
	if event.ProgressMillis != 0 {
		t.Fatal("stale monitor revision earned progress")
	}
	monitor(3, 1, true, 2)
	now = now.Add(time.Second)
	event.advance(now)
	if !event.occupied || event.ProgressMillis != 0 {
		t.Fatal("ring occupancy must not manufacture native capture progress", event)
	}
	monitor(4, 0, false, 2)
	now = now.Add(time.Second)
	event.advance(now)
	if event.ProgressMillis != 0 {
		t.Fatal("outside ring earned progress")
	}
	monitor(5, 1, true, 2)
	now = now.Add(10 * time.Second)
	event.advance(now)
	if event.ProgressMillis != 0 || event.occupied {
		t.Fatal("disconnected interval earned progress")
	}
}

func TestWarsatDeadlineCannotSubstituteForNativeCompletion(t *testing.T) {
	t.Parallel()
	now := time.Unix(1700000000, 0)
	event := &patrolPublicEvent{Occurrence: 1, Phase: publicEventDefend, ProgressMillis: warsatDownloadDuration.Milliseconds(), Percent: 100,
		occupied: true, ringPlayers: 1, Participated: true, lastTick: now, Deadline: now.Add(time.Second).UnixMilli()}
	event.advance(now.Add(500 * time.Millisecond))
	if event.Phase != publicEventDefend || event.CompletedAt != 0 {
		t.Fatal("historical full progress completed capture", event)
	}
	event.advance(now.Add(2 * time.Second))
	if event.Phase != publicEventFailure || event.CompletedAt != now.Add(time.Second).UnixMilli() {
		t.Fatal("native terminal absent at deadline did not fail", event)
	}
	event.advance(now.Add(time.Hour))
	if event.CompletedAt != now.Add(time.Second).UnixMilli() {
		t.Fatal("retry changed failure terminal time", event)
	}
	for _, phase := range []publicEventPhase{publicEventDeploy, publicEventDefend} {
		failed := &patrolPublicEvent{Phase: phase, Deadline: now.UnixMilli(), lastTick: now}
		failed.advance(now.Add(time.Second))
		if failed.Phase != publicEventFailure || failed.CompletedAt != now.UnixMilli() {
			t.Fatal("expiry did not fail", failed)
		}
	}
}

func TestWarsatPresenceBeforeGhostNeedsNoRepeatedMonitorReport(t *testing.T) {
	t.Parallel()
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	site, ok := publicEventSiteByID(sites, "moon_world/1/25211add/pf_event_countdown_dropship[0]")
	if !ok {
		t.Fatal("native Moon fixture site absent")
	}
	for _, test := range []struct {
		name        string
		present     bool
		revision    int32
		gap         bool
		reconnect   bool
		wantPresent bool
	}{
		{name: "already inside", present: true, revision: 1, wantPresent: true},
		{name: "no report"},
		{name: "stale occurrence", present: true, revision: 2},
		{name: "empty all matched", revision: 1},
		{name: "traffic gap", present: true, revision: 1, gap: true},
		{name: "replacement admission", present: true, revision: 1, reconnect: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			now := time.Unix(1700000000, 0)
			event := &patrolPublicEvent{Occurrence: 1, Phase: publicEventDeploy, Deadline: now.Add(time.Minute).UnixMilli(), lastTick: now}
			core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{
				site.Spawner.key(): ObjectInitialState{Generation: 9, Enabled: true},
			}, Senses: map[StorySensorKey]StorySenseRecord{}}
			event.owner = core
			observe := func(record StorySenseRecord) {
				core.Senses[record.Sensor] = record
				event.observe(core, site, []StorySenseRecord{record}, now)
			}
			object := func(sequence uint32, active bool) {
				observe(StorySenseRecord{Sensor: site.Spawner.key(), Sequence: sequence, State: 9, Enabled: true,
					Values: []StoryValue{{Schema: 0x80802021, Bool: active, Integers: []int32{1}}}})
			}
			object(1, false)
			if test.revision != 0 {
				// Native 16:48:19 occupancy, before the 16:48:36 Ghost
				// report: Any=1, All=1, count=1, occurrence echo=1.
				fields := map[int]uint64{0: 0, 1: 1, 2: 0x80000000, 3: uint64(uint32(test.revision) ^ 0x80000000)}
				if test.present {
					fields[0], fields[2] = 1, 0x80000001
				}
				observe(StorySenseRecord{Sensor: site.Monitor.key(), Sequence: 2, NativeFields: fields})
			}
			// The real client kept sending owned heartbeat traffic between
			// presence and Ghost; it did not resend unchanged occupancy.
			for tick := 1; tick <= 17; tick++ {
				event.advance(now.Add(time.Duration(tick) * time.Second))
			}
			now = now.Add(17 * time.Second)
			if test.gap {
				now = now.Add(publicEventMaximumTickGap + time.Millisecond)
			}
			if test.reconnect {
				event.detachOwner()
				fresh := *core
				fresh.Senses = map[StorySensorKey]StorySenseRecord{}
				core = &fresh
				event.owner = core
				object(1, false)
			}
			object(3, true)
			if event.Phase != publicEventDefend || event.ProgressMillis != 0 {
				t.Fatal("Ghost did not start at zero earned deployment time", event)
			}
			// No repeated monitor record: ordinary owned traffic is enough
			// to advance the already observed presence after Ghost starts.
			event.advance(now.Add(time.Second))
			if event.occupied != test.wantPresent || event.ProgressMillis != 0 {
				t.Fatal("incorrect pre-start presence or invented native capture progress", event, test.wantPresent)
			}
		})
	}
}

func TestWarsatCheckpointNeverRestoresPresenceOrNativeAcknowledgement(t *testing.T) {
	t.Parallel()
	event := &patrolPublicEvent{SiteID: "source", Phase: publicEventDefend, Occurrence: 7, ProgressMillis: 1234, Participated: true,
		occupied: true, ringPresent: true, objectInactive: true, lastTick: time.Now(), owner: &selectedAccountCore{},
		queuedMonitor: &publicEventMonitorObservation{core: &selectedAccountCore{}, occurrence: 7, sense: PlayerMonitorSense{MatchedCount: 2}, receivedAt: time.Now()}}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	var restored patrolPublicEvent
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.occupied || restored.ringPresent || restored.queuedMonitor != nil || restored.monitorOwner != nil || restored.objectInactive || !restored.lastTick.IsZero() || restored.owner != nil {
		t.Fatal("native presence inherited across reload", restored)
	}
	if restored.ProgressMillis != 1234 || !restored.Participated || restored.Occurrence != 7 {
		t.Fatal("earned event state was not retained", restored)
	}
}

func TestPublicEventFailedWriteRetainsOneCohortAndFrozenRows(t *testing.T) {
	t.Parallel()
	_, source := admittedPublicWorldForTest(t, moonPatrolActivity)
	core := source.selectedCore
	reference := &worldReference{bubbleReference: bubbleReference{Index: 8, Kind: 1}, Peer: &worldPeer{Owner: core.Join.ServiceToken}}
	core.Membership.Slots[0].Authority = &worldAuthority{Current: reference}
	core.AuxiliaryScene = reference
	source.towerBubble.current = &reference.bubbleReference
	core.Published, core.ClientSceneInitialized = true, true
	if err := source.claimPublicScene(core, 8); err != nil {
		t.Fatal(err)
	}
	if _, err := core.destinationSensorSnapshot(8, true); err != nil {
		t.Fatal(err)
	}
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	var site publicEventSite
	for _, candidate := range sites {
		if candidate.Catalog == core.Catalog && candidate.MapBubble == 1 {
			site = candidate
			break
		}
	}
	event := &patrolPublicEvent{SiteID: site.id(), Occurrence: 1, Phase: publicEventDefend, Deadline: time.Now().Add(warsatDefenseLimit).UnixMilli(), Wave: 0, Pending: true}
	activity := &activityInstance{}
	source.outbound = make(chan outboundBatch, 2)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request := NewSelectedAccountRequest(source.serviceToken, SASendClientHeartbeat, nil, 0)
	done := make(chan error, 1)
	publish := func() { done <- activity.publishPublicEvent(ctx, source, request, core, 8, event, site, time.Now()) }
	go publish()
	var first outboundBatch
	select {
	case first = <-source.outbound:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	first.done <- io.ErrClosedPipe
	if err := <-done; err != io.ErrClosedPipe {
		t.Fatal("missing write failure", err)
	}
	if event.publication == nil || !event.Pending {
		t.Fatal("failed write consumed public event")
	}
	// The delivered selection belongs to the frozen rows, even if ownership
	// changes before retry. A later publication must then explicitly clear it.
	core.Membership.Counters[0] = resourcePointer(uint32(0))
	waveKey := site.Waves[0].Controller.key()
	before := core.MissionAuthority[waveKey].(SquadSensorState)
	go publish()
	var retry outboundBatch
	select {
	case retry = <-source.outbound:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if !reflect.DeepEqual(first.messages, retry.messages) {
		t.Fatal("retry changed frozen public-event output")
	}
	retry.done <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	after := core.MissionAuthority[waveKey].(SquadSensorState)
	if *before.Generation != *after.Generation || !reflect.DeepEqual(before.DesiredMemberCounts, after.DesiredMemberCounts) {
		t.Fatal("retry spawned another cohort")
	}
	if event.Pending || event.publication != nil {
		t.Fatal("whole write did not consume event publication")
	}
	if event.publishedPlayers != 1 {
		t.Fatal("retry did not retain the original frozen player selection", event.publishedPlayers)
	}
	go publish()
	var cleared outboundBatch
	select {
	case cleared = <-source.outbound:
	case <-ctx.Done():
		t.Fatal("changed eligibility did not publish without a progress change", ctx.Err())
	}
	cleared.done <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	objective := core.MissionAuthority[site.Objective.key()].(PlayerObjectiveState)
	if objective.PlayerMask == nil || *objective.PlayerMask != 0 || event.publishedPlayers != 0 || objective.Timer == nil || !objective.Timer.Running {
		t.Fatal("eligibility refresh retained stale players or changed the running countdown", objective)
	}
	final := core.MissionAuthority[waveKey].(SquadSensorState)
	if *after.Generation != *final.Generation || !reflect.DeepEqual(after.DesiredMemberCounts, final.DesiredMemberCounts) {
		t.Fatal("eligibility refresh spawned another cohort")
	}
}
