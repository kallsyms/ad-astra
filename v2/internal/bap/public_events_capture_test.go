package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestObjectCaptureSenseUsesIndependentHardwareFields(t *testing.T) {
	t.Parallel()
	path, err := resolveRepoRelativePath("captures/ps3/analysis/peer-parity-20260929/dynamic-value-244d.json")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		BodyHex string `json:"body_hex"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, record := range update.Records {
		object, _ := record.ObjectState()
		sense, present := object.Capture()
		if !present {
			continue
		}
		if found || sense.OwnerTeam != -2 || !sense.HoldReset || sense.ResetRevision != 1 || sense.AppliedCommandRevision != 1 || sense.FractionCode == nil || *sense.FractionCode != 0 {
			t.Fatal("typed capture response changed independent native fields", sense)
		}
		found = true
	}
	if !found {
		t.Fatal("hardware capture response absent")
	}
}

func TestObjectCaptureSenseAppliedCommandRevisionLegacyJSON(t *testing.T) {
	t.Parallel()
	const legacy = `{"OwnerTeam":-2,"HoldReset":true,"ResetRevision":7,"OwnerResetRevision":13}`
	var sense ObjectCaptureSense
	if err := json.Unmarshal([]byte(legacy), &sense); err != nil {
		t.Fatal(err)
	}
	if sense.ResetRevision != 7 || sense.AppliedCommandRevision != 13 {
		t.Fatalf("legacy fields changed or were conflated: %+v", sense)
	}
	encoded, err := json.Marshal(sense)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["OwnerResetRevision"]) != "13" || string(fields["ResetRevision"]) != "7" {
		t.Fatalf("legacy JSON keys changed: %s", encoded)
	}
	if _, present := fields["AppliedCommandRevision"]; present {
		t.Fatalf("current Go name leaked into legacy JSON: %s", encoded)
	}
}

func warsatCaptureTrial(t *testing.T) (*Session, *Session, publicEventSite, *patrolPublicEvent, time.Time) {
	t.Helper()
	main, source, site := admittedWarsatProgressSession(t)
	core := source.selectedCore
	if core.PlayerCharacterKey == 0 {
		t.Fatal("fixture lacks selected character")
	}
	core.MissionAuthority[StorySensorKey{0xeaaf16e2, 12, 0}] = missionPlayerState{initialPlayerSensorState(core.PlayerCharacterKey)}
	filter := site.Filter.key()
	core.MissionAuthority[site.Spawner.key()] = ObjectInitialState{Generation: 9, Enabled: true, Arguments: []ObjectInitialArgument{
		{Capture: &ObjectCaptureArgument{Revision: 1, ResetRevision: 3, Filter: &filter}},
	}}
	now := time.Now().Add(-time.Second)
	event := &patrolPublicEvent{SiteID: site.id(), Occurrence: 1, Phase: publicEventDefend, Deadline: now.Add(warsatDefenseLimit).UnixMilli(),
		owner: core, Participated: true, lastTick: now, Wave: 0}
	main.activity.publicEvents = &patrolPublicEvents{Events: map[int32]*patrolPublicEvent{8: event}}
	return main, source, site, event, now
}

func warsatCaptureRecord(site publicEventSite, sequence uint32, ownerTeam int32, code uint8) StorySenseRecord {
	return StorySenseRecord{Sensor: site.Spawner.key(), State: 9, Enabled: true, Sequence: sequence,
		Values: []StoryValue{{Schema: 0x8080244d, Integers: []int32{ownerTeam, 3, 0}, Unknown0CQuantized: resourcePointer(code)}}}
}

func observeWarsatCapture(core *selectedAccountCore, site publicEventSite, event *patrolPublicEvent, record StorySenseRecord, now time.Time) {
	core.Senses[record.Sensor] = record
	event.observe(core, site, []StorySenseRecord{record}, now)
}

func TestWarsatNativeCaptureOwnsProgressAcrossTrafficGaps(t *testing.T) {
	t.Parallel()
	_, source, site, event, now := warsatCaptureTrial(t)
	core := source.selectedCore
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 1, -2, 2), now)
	if event.Percent != 10 || event.ProgressMillis != 19285 || event.NativeCapture == nil || event.NativeCapture.FractionCode != 2 {
		t.Fatal("native quantized progress not retained", event)
	}
	event.advance(now.Add(20 * time.Second))
	if event.Percent != 10 || event.ProgressMillis != 19285 || event.Phase != publicEventDefend {
		t.Fatal("traffic gap changed native capture progress or invented completion", event)
	}
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 2, -2, 4), now.Add(21*time.Second))
	if event.Percent != 25 || event.ProgressMillis != 45000 || event.NativeCapture.FractionCode != 4 {
		t.Fatal("fresh native feedback failed to reconcile after traffic gap", event)
	}
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 3, -2, 15), now.Add(22*time.Second))
	if event.Phase != publicEventDefend || event.CompletedAt != 0 {
		t.Fatal("full fraction endpoint substituted for native ownership terminal", event)
	}
	terminal := now.Add(23 * time.Second)
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 4, 0, 0), terminal)
	if event.Phase != publicEventSuccess || event.CompletedAt != terminal.UnixMilli() || event.NativeCapture.OwnerTeam != 0 {
		t.Fatal("qualified current-life owner transition did not complete", event)
	}
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 5, 0, 15), terminal.Add(time.Second))
	if event.CompletedAt != terminal.UnixMilli() {
		t.Fatal("duplicate native terminal moved original completion clock")
	}
}

func TestObjectCaptureFractionMatchesNativeEndpointCodec(t *testing.T) {
	t.Parallel()
	// The independently recovered real32 codec reserves both endpoints.
	// These interior representatives also appear in the earlier native actor
	// scalar investigation recorded in notes/bap-schema-bitstream.md.
	for _, test := range []struct {
		code uint8
		want float64
	}{
		{0, 0}, {1, 0.03571428571428571}, {4, 0.25},
		{6, 0.39285714285714285}, {10, 0.6785714285714286},
		{14, 0.9642857142857143}, {15, 1},
	} {
		fraction, valid := decodeObjectCaptureFraction(test.code)
		if !valid || math.Abs(fraction.Estimate-test.want) > 1e-12 ||
			fraction.LowerBound > fraction.Estimate || fraction.Estimate > fraction.UpperBound {
			t.Fatalf("native code %d reconstructed incorrectly: %+v", test.code, fraction)
		}
	}
	if _, valid := decodeObjectCaptureFraction(16); valid {
		t.Fatal("accepted a value outside the native four-bit field")
	}
}

func TestWarsatWavesRequireCaptureBinLowerBound(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		tiers int
		code  uint8
		wave  int
	}{
		{4, 4, 0}, {4, 5, 1}, {4, 7, 1}, {4, 8, 2},
		{4, 11, 2}, {4, 12, 3}, {4, 14, 3}, {4, 15, 3},
		{8, 2, 0}, {8, 3, 1}, {8, 4, 1}, {8, 5, 2},
		{8, 6, 2}, {8, 7, 3}, {8, 8, 4}, {8, 9, 4},
		{8, 10, 5}, {8, 11, 5}, {8, 12, 6}, {8, 13, 6},
		{8, 14, 7}, {8, 15, 7},
	} {
		t.Run(fmt.Sprintf("tiers%d-code%d", test.tiers, test.code), func(t *testing.T) {
			_, source, site, event, now := warsatCaptureTrial(t)
			observeWarsatCapture(source.selectedCore, site, event, warsatCaptureRecord(site, 1, -2, test.code), now)
			if got := event.captureWave(test.tiers); got != test.wave {
				t.Fatalf("wave = %d, want %d for native code %d", got, test.wave, test.code)
			}
			if event.Phase != publicEventDefend || event.CompletedAt != 0 {
				t.Fatal("quantized wave progress authorized completion")
			}
		})
	}
	// Historical estimates cannot promote the current native generation.
	event := patrolPublicEvent{Percent: 100, ProgressMillis: 180000}
	if event.captureWave(4) != 0 || event.captureWave(8) != 0 || event.captureWave(0) != -1 {
		t.Fatal("wave gating used historical progress or invalid tier count")
	}
}

func TestWarsatCaptureRejectsStaleAndUnqualifiedFeedback(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		mutate func(*selectedAccountCore, *patrolPublicEvent, *StorySenseRecord)
	}{
		{"old generation", func(_ *selectedAccountCore, _ *patrolPublicEvent, r *StorySenseRecord) { r.State-- }},
		{"old reset revision", func(_ *selectedAccountCore, _ *patrolPublicEvent, r *StorySenseRecord) { r.Values[0].Integers[1]-- }},
		{"different owner reset", func(_ *selectedAccountCore, _ *patrolPublicEvent, r *StorySenseRecord) { r.Values[0].Integers[2]++ }},
		{"held reset", func(_ *selectedAccountCore, _ *patrolPublicEvent, r *StorySenseRecord) { r.Values[0].Bool = true }},
		{"missing object", func(_ *selectedAccountCore, _ *patrolPublicEvent, r *StorySenseRecord) { r.Enabled = false }},
		{"other occurrence", func(_ *selectedAccountCore, e *patrolPublicEvent, _ *StorySenseRecord) { e.Occurrence++ }},
		{"duplicate sequence", func(c *selectedAccountCore, e *patrolPublicEvent, _ *StorySenseRecord) {
			e.captureOwner = c
			e.lastCaptureSequence = 1
		}},
		{"no selected team", func(c *selectedAccountCore, _ *patrolPublicEvent, _ *StorySenseRecord) { c.PlayerCharacterKey = 0 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, source, site, event, now := warsatCaptureTrial(t)
			record := warsatCaptureRecord(site, 1, -2, 15)
			test.mutate(source.selectedCore, event, &record)
			observeWarsatCapture(source.selectedCore, site, event, record, now)
			if event.NativeCapture != nil || event.ProgressMillis != 0 || event.Percent != 0 || event.Phase != publicEventDefend {
				t.Fatal("unqualified feedback changed progress", event)
			}
		})
	}
	_, source, site, event, now := warsatCaptureTrial(t)
	observeWarsatCapture(source.selectedCore, site, event, warsatCaptureRecord(site, 1, 0, 0), now)
	if event.Phase != publicEventDefend {
		t.Fatal("local owner without nonlocal baseline completed capture")
	}
	record := warsatCaptureRecord(site, 2, -2, 2)
	event.observe(source.selectedCore, site, []StorySenseRecord{record}, now.Add(time.Second))
	if event.captureBaseline {
		t.Fatal("uncommitted report established completion baseline")
	}
}

func TestWarsatNativeCaptureReconnectRetainsHistoryWithoutInventingRestore(t *testing.T) {
	t.Parallel()
	_, source, site, event, now := warsatCaptureTrial(t)
	core := source.selectedCore
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 1, -2, 6), now)
	event.detachOwner()
	fresh := *core
	fresh.Senses = map[StorySensorKey]StorySenseRecord{}
	fresh.MissionAuthority = make(map[StorySensorKey]missionSensorState)
	for key, state := range core.MissionAuthority {
		fresh.MissionAuthority[key] = state
	}
	demand := fresh.MissionAuthority[site.Spawner.key()].(ObjectInitialState)
	demand.Generation = 10
	fresh.MissionAuthority[site.Spawner.key()] = demand
	event.owner = &fresh
	record := warsatCaptureRecord(site, 1, -2, 0)
	record.State = 10
	observeWarsatCapture(&fresh, site, event, record, now.Add(10*time.Second))
	if event.Percent != 0 || event.NativeCapture.FractionCode != 0 || event.ProgressMillis != 70714 || event.Phase != publicEventDefend {
		t.Fatal("fresh native clock was conflated with historical highwater", event)
	}
	stale := warsatCaptureRecord(site, 2, 0, 15)
	observeWarsatCapture(&fresh, site, event, stale, now.Add(11*time.Second))
	if event.Phase != publicEventDefend {
		t.Fatal("old native lifetime completed returning capture")
	}
	blob, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	var restored patrolPublicEvent
	if err := json.Unmarshal(blob, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.captureBaseline || restored.captureOwner != nil || restored.queuedCapture != nil || restored.ProgressMillis != 70714 || restored.NativeCapture.FractionCode != 0 {
		t.Fatal("checkpoint restored transient capture authority or erased history", restored)
	}
}

func TestWarsatFrozenCapturePreservesOrderedTerminalAndReceiptTime(t *testing.T) {
	t.Parallel()
	_, source, site, event, now := warsatCaptureTrial(t)
	core := source.selectedCore
	first := warsatCaptureRecord(site, 1, -2, 14)
	core.Senses[first.Sensor] = first
	event.queueCaptureObservations(core, site, []StorySenseRecord{first}, now)
	terminal := warsatCaptureRecord(site, 2, 0, 0)
	core.Senses[terminal.Sensor] = terminal
	event.queueCaptureObservations(core, site, []StorySenseRecord{terminal}, now.Add(time.Second))
	duplicate := warsatCaptureRecord(site, 3, 0, 0)
	core.Senses[duplicate.Sensor] = duplicate
	event.queueCaptureObservations(core, site, []StorySenseRecord{duplicate}, now.Add(2*time.Second))
	if event.Phase != publicEventDefend || event.NativeCapture != nil || len(event.queuedCapture) != 2 {
		t.Fatal("frozen publication applied or lost capture feedback", event)
	}
	event.applyQueuedCapture(core)
	if event.Phase != publicEventSuccess || event.CompletedAt != now.Add(time.Second).UnixMilli() {
		t.Fatal("queued baseline/terminal lost order or original receipt time", event)
	}
	event.advance(now.Add(time.Hour))
	if event.CompletedAt != now.Add(time.Second).UnixMilli() {
		t.Fatal("late publication changed native terminal clock")
	}
}

func TestWarsatFrozenCaptureKeepsLaterNonlocalBaseline(t *testing.T) {
	t.Parallel()
	_, source, site, event, now := warsatCaptureTrial(t)
	core := source.selectedCore
	for i, owner := range []int32{0, -2, 0, 0} {
		record := warsatCaptureRecord(site, uint32(i+1), owner, 0)
		core.Senses[record.Sensor] = record
		event.queueCaptureObservations(core, site, []StorySenseRecord{record}, now.Add(time.Duration(i)*time.Second))
	}
	if len(event.queuedCapture) != 2 || event.queuedCapture[0].sense.OwnerTeam != -2 {
		t.Fatal("irrelevant initial local owner displaced later capture baseline", event.queuedCapture)
	}
	event.applyQueuedCapture(core)
	if event.Phase != publicEventSuccess || event.CompletedAt != now.Add(2*time.Second).UnixMilli() {
		t.Fatal("later baseline and first terminal did not settle in order", event)
	}
}

func TestWarsatNativeTerminalUsesExistingOnceOnlyRewardLane(t *testing.T) {
	t.Parallel()
	main, source, site, event, now := warsatCaptureTrial(t)
	core := source.selectedCore
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 1, -2, 14), now)
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 2, 0, 0), now.Add(time.Millisecond))
	source.outbound = make(chan outboundBatch, 8)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	heartbeat := NewSelectedAccountRequest(source.serviceToken, SASendClientHeartbeat, nil, 0)
	go func() { done <- main.activity.publicEventInput(ctx, main, source, heartbeat) }()
	for {
		select {
		case batch := <-source.outbound:
			batch.done <- nil
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			goto rewarded
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
rewarded:
	if !event.Rewarded {
		t.Fatal("native terminal did not settle reward receipt")
	}
	owner := strings.SplitN(main.activity.owner, "/", 2)
	request := db.RelicWarsatCompletionRequest{AccountID: owner[0], CharacterID: owner[1], InstanceID: main.activity.id,
		EventID: fmt.Sprintf("warsat/%s/%d", event.SiteID, event.Occurrence), Planet: site.Planet, CompletedAtUnixMilli: event.CompletedAt}
	receipt, applied, err := source.server.Store.ApplyRelicWarsatCompletion(ctx, request)
	if err != nil || applied || len(receipt.GrantedKeys) != 0 {
		t.Fatal("duplicate native terminal did not reuse original empty receipt", receipt, applied, err)
	}
	terminalTime := event.CompletedAt
	observeWarsatCapture(core, site, event, warsatCaptureRecord(site, 3, 0, 0), now.Add(2*time.Millisecond))
	if event.CompletedAt != terminalTime || !event.Rewarded {
		t.Fatal("duplicate terminal reopened earned receipt", event)
	}
}
