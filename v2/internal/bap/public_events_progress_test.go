package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func nativeWarsatRingReport(t *testing.T) ([]byte, StorySenseRecord) {
	t.Helper()
	var fixture struct {
		BodyHex    string `json:"c06_sense_body_hex"`
		BodySHA256 string `json:"c06_sense_body_sha256"`
	}
	data, err := os.ReadFile("../../testdata/research/rpcs3/analysis/20261015-warsat-linked-players/native-f28-count-negative.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	if hex.EncodeToString(digest[:]) != fixture.BodySHA256 {
		t.Fatal("native monitor body changed")
	}
	update, err := DecodeStorySense(body)
	if err != nil || len(update.Records) != 1 {
		t.Fatal("native monitor body did not decode exactly", err)
	}
	record := update.Records[0]
	sense, valid := playerMonitorSense(record)
	if !valid || sense.MatchedCount != 1 || !sense.AnyMatched || !sense.AllMatched || sense.Unknown08 != 1 || record.Sequence != 3 {
		t.Fatal("independent native count fixture lost its original values", record)
	}
	return body, record
}

func admittedWarsatProgressSession(t *testing.T) (*Session, *Session, publicEventSite) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "public-event-count")
	_, _ = main.resourceActivity.selectActivity(moonPatrolActivity)
	if err := main.selectMissionInstance(t.Context(), true, 1, moonPatrolActivity); err != nil {
		t.Fatal(err)
	}
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", moonPatrolActivity)
	if err := primary.attachGeneratedMission(main.activity.kind); err != nil {
		t.Fatal(err)
	}
	source, _ := admitGeneratedMissionForTest(t, main, "ambient", moonPatrolActivity)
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
	// Some state-boundary controls install an already accepted native record
	// directly; the real C06 adapter initializes this map on first feedback.
	if core.Senses == nil {
		core.Senses = map[StorySensorKey]StorySenseRecord{}
	}
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	site, found := publicEventSiteByID(sites, "moon_world/1/25211add/pf_event_countdown_dropship[0]")
	if !found {
		t.Fatal("native Moon event site absent")
	}
	return main, source, site
}

func TestWarsatProgressSourceUsesInstalledObjectInterface(t *testing.T) {
	var fixture struct {
		Sites []struct {
			Spawner  string `json:"spawner"`
			Template string `json:"placement_template"`
		} `json:"sites"`
		Entities map[string]struct {
			Exports []struct {
				GUID      string `json:"guid"`
				Component string `json:"component_resource"`
				Metadata  string `json:"interface_metadata"`
			} `json:"interface_exports"`
		} `json:"entities"`
	}
	data, err := os.ReadFile("../../testdata/research/rpcs3/analysis/20261015-warsat-linked-players/warsat-progress-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	sites, err := publicEventSites()
	if err != nil {
		t.Fatal(err)
	}
	if len(fixture.Sites) != 13 || len(sites) != len(fixture.Sites) {
		t.Fatal("installed progress-source coverage changed")
	}
	now := time.Unix(1700000000, 0)
	for _, source := range fixture.Sites {
		var expected SensorReference
		if n, err := fmt.Sscanf(source.Spawner, "%x:%d:%d", &expected.Registry, &expected.Family, &expected.Index); err != nil || n != 3 {
			t.Fatal("invalid independent spawner reference", source.Spawner, err)
		}
		exports := fixture.Entities[source.Template].Exports
		if len(exports) != 1 || exports[0].GUID != "d868ec81" || exports[0].Component != "80aa856a" || exports[0].Metadata != "80aaaa6d" {
			t.Fatal("installed source no longer exports the qualified progress receiver", source)
		}
		found := false
		for _, site := range sites {
			key := site.Spawner.key()
			if key.Key != expected.Registry || key.Variant != int(expected.Family) || key.Index != int(expected.Index) {
				continue
			}
			found = true
			for _, phase := range []publicEventPhase{publicEventScheduled, publicEventDeploy, publicEventDefend, publicEventSuccess, publicEventFailure} {
				event := &patrolPublicEvent{Phase: phase, Deadline: now.Add(time.Minute).UnixMilli()}
				objective := site.commands(event, nil, 100, now, false, false)[0].state.(PlayerObjectiveState)
				want := nullSensorReference()
				if phase == publicEventDeploy || phase == publicEventDefend {
					want = expected
				}
				if objective.ProgressSource == nil || *objective.ProgressSource != want {
					t.Fatal("objective used fallback or another controller instead of its installed progress source", site.id(), phase, objective.ProgressSource)
				}
				if objective.ObjectiveCount == nil || *objective.ObjectiveCount != 0 {
					t.Fatal("Warsat rewrote the latched integer property instead of querying live progress", objective)
				}
			}
		}
		if !found {
			t.Fatal("installed spawner missing from runtime catalog", source.Spawner)
		}
	}
}

func TestWarsatNativeRingReportControlsOccupancy(t *testing.T) {
	body, record := nativeWarsatRingReport(t)
	_, source, site := admittedWarsatProgressSession(t)
	core := source.selectedCore
	request := NewSelectedAccountRequest(source.serviceToken, SAKind06, body, 0)
	if _, err := source.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1700000000, 0)
	event := &patrolPublicEvent{Phase: publicEventDefend, Occurrence: 1, Deadline: now.Add(warsatDefenseLimit).UnixMilli(), lastTick: now}
	event.observe(core, site, []StorySenseRecord{record}, now)
	if !event.ringPresent || !event.occupied || event.ProgressMillis != 0 {
		t.Fatal("real native ring report failed to establish current occupancy", event)
	}
	event.advance(now.Add(time.Second))
	if event.ProgressMillis != 0 {
		t.Fatal("ring occupancy manufactured progress without capture feedback", event)
	}
}

func TestWarsatConnectedOwnerStillObservesRingWithUnrepresentableHUDMask(t *testing.T) {
	body, _ := nativeWarsatRingReport(t)
	main, source, site := admittedWarsatProgressSession(t)
	core := source.selectedCore
	duplicateHardware := core.Join
	duplicateHardware.Identity.CharacterKey++
	core.Membership.Slots[1] = newSelectedAccountGroup(duplicateHardware)
	*core.Membership.Counters[1] |= 1 << 1
	if core.localObjectivePlayerMask() != 0 || core.publicEventOwnerDisconnected() {
		t.Fatal("control did not separate ambiguous presentation from connected ownership")
	}
	now := time.Now()
	event := &patrolPublicEvent{SiteID: site.id(), Phase: publicEventDefend, Occurrence: 1,
		Deadline: now.Add(warsatDefenseLimit).UnixMilli(), lastTick: now, owner: core, Wave: 0}
	main.activity.publicEvents = &patrolPublicEvents{Events: map[int32]*patrolPublicEvent{8: event}}
	request := NewSelectedAccountRequest(source.serviceToken, SAKind06, body, 0)
	if _, err := source.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	source.outbound = make(chan outboundBatch, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- main.activity.publicEventInput(ctx, main, source, request) }()
	select {
	case batch := <-source.outbound:
		batch.done <- nil
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	objective := core.MissionAuthority[site.Objective.key()].(PlayerObjectiveState)
	if *objective.PlayerMask != 0 || !event.occupied {
		t.Fatal("HUD eligibility became a gameplay or occupancy prerequisite", objective, event)
	}
}

func TestWarsatBothMembershipMasksRemovedRetirePresence(t *testing.T) {
	main, source, site := admittedWarsatProgressSession(t)
	core := source.selectedCore
	now := time.Now()
	event := &patrolPublicEvent{SiteID: site.id(), Phase: publicEventDefend, Occurrence: 1,
		Deadline: now.Add(warsatDefenseLimit).UnixMilli(), lastTick: now, owner: core,
		ringPresent: true, occupied: true}
	main.activity.publicEvents = &patrolPublicEvents{Events: map[int32]*patrolPublicEvent{8: event}}
	core.Membership.Counters[0] = resourcePointer(uint32(0))
	core.Membership.Counters[1] = resourcePointer(uint32(0))
	if !core.publicEventOwnerDisconnected() {
		t.Fatal("explicit removal of both masks lost the retained admission identity")
	}
	heartbeat := NewSelectedAccountRequest(source.serviceToken, SASendClientHeartbeat, nil, 0)
	if err := main.activity.publicEventInput(t.Context(), main, source, heartbeat); err != nil {
		t.Fatal(err)
	}
	if event.owner != nil || event.ringPresent || event.occupied || event.ProgressMillis != 0 {
		t.Fatal("unowned scene retained linked presence or earned time", event)
	}
}

func TestWarsatPresenceQueueExpiresAndCannotResurrectAfterDetach(t *testing.T) {
	_, record := nativeWarsatRingReport(t)
	_, source, site := admittedWarsatProgressSession(t)
	core := source.selectedCore
	core.Senses[record.Sensor] = record
	now := time.Unix(1700000000, 0)
	event := &patrolPublicEvent{Phase: publicEventDefend, Occurrence: 1, Deadline: now.Add(warsatDefenseLimit).UnixMilli(), lastTick: now}
	event.queueMonitorObservations(core, site, []StorySenseRecord{record}, now)
	event.queueMonitorObservations(core, site, []StorySenseRecord{record}, now.Add(2*time.Second))
	if event.queuedMonitor == nil || event.queuedMonitor.receivedAt != now {
		t.Fatal("duplicate monitor renewed queued presence")
	}
	event.applyQueuedMonitor(core, now.Add(4*time.Second))
	if event.ringPresent || event.occupied || event.ProgressMillis != 0 {
		t.Fatal("expired queue restored presence or earned retry time", event)
	}
	event.observe(core, site, []StorySenseRecord{record}, now.Add(4*time.Second))
	if event.ringPresent {
		t.Fatal("expired queued sequence resurrected through retained raw sense")
	}
	record.Sequence++
	core.Senses[record.Sensor] = record
	event.observe(core, site, []StorySenseRecord{record}, now.Add(4*time.Second))
	if !event.ringPresent {
		t.Fatal("fresh native presence failed after expired queue")
	}
	event.detachOwner()
	event.observe(core, site, []StorySenseRecord{record}, now.Add(4*time.Second))
	if event.ringPresent {
		t.Fatal("same-core reentry inherited old report")
	}
	fresh := *core
	fresh.Senses = map[StorySensorKey]StorySenseRecord{}
	record.Sequence = 1
	fresh.Senses[record.Sensor] = record
	event.observe(&fresh, site, []StorySenseRecord{record}, now.Add(4*time.Second))
	if !event.ringPresent {
		t.Fatal("new admission could not begin its own monitor sequence")
	}
	event.advance(now.Add(8 * time.Second))
	if event.ringPresent || event.occupied {
		t.Fatal("traffic gap retained a ring presence")
	}
}

func TestWarsatPresenceQueueRejectsReplacedOwnerAndOccurrence(t *testing.T) {
	_, record := nativeWarsatRingReport(t)
	_, source, site := admittedWarsatProgressSession(t)
	core := source.selectedCore
	core.Senses[record.Sensor] = record
	now := time.Unix(1700000000, 0)
	for _, replacedOwner := range []bool{false, true} {
		event := &patrolPublicEvent{Phase: publicEventDefend, Occurrence: 1, Deadline: now.Add(warsatDefenseLimit).UnixMilli(), lastTick: now}
		event.queueMonitorObservations(core, site, []StorySenseRecord{record}, now)
		publicationCore := core
		if replacedOwner {
			fresh := *core
			publicationCore = &fresh
		} else {
			event.Occurrence++
		}
		event.applyQueuedMonitor(publicationCore, now.Add(time.Second))
		if event.ringPresent || event.occupied || event.ProgressMillis != 0 {
			t.Fatal("queued observation crossed owner/occurrence boundary", replacedOwner, event)
		}
	}
}

func TestWarsatPresenceArrivalDuringFrozenInputSurvivesRetry(t *testing.T) {
	body, _ := nativeWarsatRingReport(t)
	main, source, site := admittedWarsatProgressSession(t)
	core := source.selectedCore
	now := time.Now()
	deadline := now.Add(warsatDefenseLimit).UnixMilli()
	event := &patrolPublicEvent{SiteID: site.id(), Phase: publicEventDefend, Occurrence: 1,
		Deadline: deadline, lastTick: now, owner: core, Wave: 0, Pending: true}
	activity := main.activity
	activity.publicEvents = &patrolPublicEvents{Events: map[int32]*patrolPublicEvent{8: event}}
	source.outbound = make(chan outboundBatch, 2)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	call := func(request SelectedAccountRequest) outboundBatch {
		t.Helper()
		go func() { done <- activity.publicEventInput(ctx, main, source, request) }()
		select {
		case batch := <-source.outbound:
			return batch
		case err := <-done:
			t.Fatal("event input returned without required publication", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		return outboundBatch{}
	}
	heartbeat := NewSelectedAccountRequest(source.serviceToken, SASendClientHeartbeat, nil, 0)
	first := call(heartbeat)
	first.done <- io.ErrClosedPipe
	if err := <-done; err != io.ErrClosedPipe {
		t.Fatal("missing first publication failure", err)
	}
	request := NewSelectedAccountRequest(source.serviceToken, SAKind06, body, 0)
	if _, err := source.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	retry := call(request)
	if !reflect.DeepEqual(first.messages, retry.messages) {
		t.Fatal("new presence changed frozen wire rows")
	}
	retry.done <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if event.queuedMonitor == nil || event.occupied {
		t.Fatal("accepted native presence disappeared or bypassed frozen retry")
	}
	if err := activity.publicEventInput(ctx, main, source, heartbeat); err != nil {
		t.Fatal(err)
	}
	if !event.ringPresent || !event.occupied || event.queuedMonitor != nil || event.ProgressMillis != 0 || event.Percent != 0 || event.Deadline != deadline {
		t.Fatal("post-retry presence failed or earned the uncertain interval", event)
	}
	select {
	case <-source.outbound:
		t.Fatal("presence alone created an unnecessary objective publication")
	default:
	}
	event.advance(event.lastTick.Add(time.Second))
	if event.ProgressMillis != 0 || event.Deadline != deadline {
		t.Fatal("fresh occupancy failed to resume ordinary elapsed progress", event)
	}
}
