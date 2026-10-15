package bap

import (
	"context"
	"encoding/json"
	"io"
	"reflect"
	"testing"
	"time"
)

func TestPublicEventCatalogQualifiesAllInstalledWarsatSites(t *testing.T) {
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
	if event.ProgressMillis != 1000 {
		t.Fatal("real occupied ring failed to progress", event.ProgressMillis)
	}
	monitor(4, 0, false, 2)
	now = now.Add(time.Second)
	event.advance(now)
	if event.ProgressMillis != 1000 {
		t.Fatal("outside ring earned progress")
	}
	monitor(5, 1, true, 2)
	now = now.Add(10 * time.Second)
	event.advance(now)
	if event.ProgressMillis != 1000 || event.occupied {
		t.Fatal("disconnected interval earned progress")
	}
}

func TestWarsatDeadlineAndFrozenCompletionTime(t *testing.T) {
	now := time.Unix(1700000000, 0)
	event := &patrolPublicEvent{Occurrence: 1, Phase: publicEventDefend, ProgressMillis: warsatDownloadDuration.Milliseconds() - 500,
		occupied: true, Participated: true, lastTick: now, Deadline: now.Add(time.Second).UnixMilli()}
	event.advance(now.Add(2 * time.Second))
	if event.Phase != publicEventSuccess || event.CompletedAt != now.Add(500*time.Millisecond).UnixMilli() {
		t.Fatal("completion clock followed delayed publication", event)
	}
	event.advance(now.Add(time.Hour))
	if event.Phase != publicEventSuccess || event.CompletedAt != now.Add(500*time.Millisecond).UnixMilli() {
		t.Fatal("retry changed terminal clock", event)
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
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	site, ok := publicEventSiteByID(sites, "moon_world/1/25211add/pf_event_countdown_dropship[0]")
	if !ok {
		t.Fatal("native Moon fixture site absent")
	}
	for _, test := range []struct {
		name       string
		present    bool
		revision   int32
		gap        bool
		reconnect  bool
		wantEarned int64
	}{
		{name: "already inside", present: true, revision: 1, wantEarned: 1000},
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
			if event.ProgressMillis != test.wantEarned {
				t.Fatal("incorrect pre-start presence eligibility", event.ProgressMillis, test.wantEarned)
			}
		})
	}
}

func TestWarsatCheckpointNeverRestoresPresenceOrNativeAcknowledgement(t *testing.T) {
	event := &patrolPublicEvent{SiteID: "source", Phase: publicEventDefend, Occurrence: 7, ProgressMillis: 1234, Participated: true,
		occupied: true, ringPresent: true, objectInactive: true, lastTick: time.Now(), owner: &selectedAccountCore{}}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	var restored patrolPublicEvent
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.occupied || restored.ringPresent || restored.objectInactive || !restored.lastTick.IsZero() || restored.owner != nil {
		t.Fatal("native presence inherited across reload", restored)
	}
	if restored.ProgressMillis != 1234 || !restored.Participated || restored.Occurrence != 7 {
		t.Fatal("earned event state was not retained", restored)
	}
}

func TestPublicEventFailedWriteRetainsOneCohortAndFrozenRows(t *testing.T) {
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
