package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

type combatAdmissionFixture struct {
	Admissions []struct {
		Correlation string `json:"correlation_id"`
		Identity    string `json:"fixed_prefix_sha256"`
	} `json:"admissions"`
	Prior   []combatAdmissionFixtureReport `json:"prior_reports"`
	Current []combatAdmissionFixtureReport `json:"current_reports"`
}

type combatAdmissionFixtureReport struct {
	Frame  int    `json:"frame"`
	Serial string `json:"serial"`
	Body   string `json:"incident_body_hex"`
	Hash   string `json:"incident_body_sha256"`
}

func loadCombatAdmissionFixture(t *testing.T) combatAdmissionFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-combat-admission-identity/native-serial-restart.json")
	if err != nil {
		t.Fatal(err)
	}
	if digest := sha256.Sum256(raw); hex.EncodeToString(digest[:]) != "fd20bce6ff5b95168500e4bdd5229b2132966d6ee6dd64953f8040df9d5d9c69" {
		t.Fatal("independent native admission/statistics fixture changed")
	}
	var fixture combatAdmissionFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Admissions) != 2 || len(fixture.Prior) != 9 || len(fixture.Current) != 14 ||
		fixture.Admissions[0].Correlation != "369db679" || fixture.Admissions[1].Correlation != "50b79e57" {
		t.Fatal("missing exact native admission restart or terminal cohort")
	}
	return fixture
}

func combatAdmissionRequest(t *testing.T, session *Session, report combatAdmissionFixtureReport) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(report.Body)
	if err != nil {
		t.Fatal(err)
	}
	if digest := sha256.Sum256(body); hex.EncodeToString(digest[:]) != report.Hash {
		t.Fatal("native incident body changed", report.Frame)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	kind, serial, _ := classifyMissionCombat(incident)
	if kind != "kill" || serial != report.Serial {
		t.Fatal("native owned terminal classification changed", report.Frame, kind, serial)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0)
}

func TestMissionCombatNativeSerialRestartCountsEveryOwnedTerminal(t *testing.T) {
	t.Parallel()
	fixture := loadCombatAdmissionFixture(t)
	store, err := dbfixture.Open(t.Context(), filepath.Join(t.TempDir(), "combat.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Only the disposable account fixture changes; all23 native C12 bodies stay
	// byte-identical to the independently decoded capture.
	const key uint64 = 0x2000000011f35ec8
	if _, err := store.DB().ExecContext(t.Context(), "UPDATE characters SET runtime_key_hex=? WHERE id=?", fmt.Sprintf("%016x", key), character.ID); err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), account.ID+"/"+character.ID, game.WillOfCrotaDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	policy := willOfCrotaDefinition()
	activity := &activityInstance{id: t.Name(), owner: account.ID + "/" + character.ID,
		kind: policy.Kind, policy: &policy, game: runtime}
	newReporter := func(admission int) *Session {
		identity, err := hex.DecodeString(fixture.Admissions[admission].Identity)
		if err != nil || len(identity) != 32 {
			t.Fatal("invalid opaque native C03 prefix", err)
		}
		session := &Session{id: fmt.Sprintf("native-admission-%d", admission), server: &Server{Store: store},
			activity: activity, restorationSocket: 1, selectedCoreOwned: true,
			resourceJoinGeneration: 1, serviceToken: [8]byte{1}, outbound: make(chan outboundBatch, 8)}
		session.selectedCore = &selectedAccountCore{Published: true, Catalog: policy.Catalog,
			Join: SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(session.serviceToken[:]),
				Identity: SelectedAccountJoinIdentity{CharacterKey: key}}}
		copy(session.selectedCore.combatAdmissionIdentity[:], identity)
		go func() {
			for {
				select {
				case batch := <-session.outbound:
					if batch.done != nil {
						batch.done <- nil
					}
				case <-t.Context().Done():
					return
				}
			}
		}()
		return session
	}
	stats := func() missionStats {
		raw, err := json.Marshal(runtime.Snapshot().State["stats"])
		if err != nil {
			t.Fatal(err)
		}
		var value missionStats
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	input := func(session *Session, report combatAdmissionFixtureReport) {
		request := combatAdmissionRequest(t, session, report)
		activity.mu.Lock()
		err := activity.missionCombatInput(t.Context(), session, request)
		activity.mu.Unlock()
		if err != nil {
			t.Fatal(report.Frame, err)
		}
	}
	old := newReporter(0)
	activity.sockets[0] = old
	for _, report := range fixture.Prior {
		input(old, report)
	}
	if got := stats().Kills; got != 9 {
		t.Fatal("prior real terminal receipts missing", got)
	}
	// A repeated body in the same admission remains idempotent.
	for _, report := range fixture.Prior {
		input(old, report)
	}
	before := stats()
	renewed := newReporter(1)
	activity.sockets[0] = renewed
	old.closed.Store(true)
	// Deliberately reorder the actual14 reports; serial is identity, not a
	// freshness high-water that can discard a legitimate late terminal.
	for index := len(fixture.Current) - 1; index >= 0; index-- {
		input(renewed, fixture.Current[index])
	}
	after := stats()
	if after.Kills-before.Kills != 14 || after.Primary-before.Primary != 4 || after.Deaths != before.Deaths {
		t.Fatalf("renewed admission statistics %+v -> %+v; wanted14 kills/four primary", before, after)
	}
	committedRevision := runtime.Snapshot().Revision
	for _, report := range fixture.Current {
		input(renewed, report)
	}
	// Transport replacement that repeats the same admitted prefix must use
	// exactly the existing receipts, even though its Go Session is different.
	reconnected := newReporter(1)
	activity.sockets[0] = reconnected
	renewed.closed.Store(true)
	for _, report := range fixture.Current {
		input(reconnected, report)
	}
	if runtime.Snapshot().Revision != committedRevision || stats() != after {
		t.Fatal("same-admission duplicate/reconnect changed durable statistics")
	}
	for _, reporter := range []*Session{old, renewed} {
		input(reporter, fixture.Current[0])
	}
	wrongToken := combatAdmissionRequest(t, reconnected, fixture.Current[0])
	wrongToken.ServiceToken[0] ^= 1
	if err := activity.missionCombatInput(t.Context(), reconnected, wrongToken); err != nil {
		t.Fatal(err)
	}
	reconnected.selectedCore.PeerWithdrawn = true
	input(reconnected, fixture.Current[0])
	reconnected.selectedCore.PeerWithdrawn = false
	reconnected.selectedCore.combatAdmissionIdentity = [32]byte{}
	input(reconnected, fixture.Current[0])
	if runtime.Snapshot().Revision != committedRevision || stats() != after {
		t.Fatal("old/closed/wrong-token/withdrawn/uninitialized reporter acquired new combat receipts")
	}
	persisted, err := store.LoadGameState(t.Context(), activity.id)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot game.Snapshot
	if err := json.Unmarshal(persisted, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.State["stats"].(map[string]any)["kills"] != float64(23) || len(snapshot.Pending) != 0 {
		t.Fatal("all23 admitted native terminals were not durably projected", string(persisted))
	}
}

func TestMissionCombatFirstAdmissionIdentitySurvivesRepeatedC03(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	if _, err := main.resourceActivity.selectActivity(restorationActivity); err != nil {
		t.Fatal(err)
	}
	session, request := admitGeneratedMissionForTest(t, main, "combat-c03", restorationActivity)
	core := session.selectedCore
	first := core.combatAdmissionIdentity
	generation := session.resourceJoinGeneration
	if first == ([32]byte{}) {
		t.Fatal("first admission has no immutable combat identity")
	}
	join, err := ParseSelectedAccountJoin(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	join.CorrelationID = 0x50b79e57
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request.Body = body
	if err := session.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	if _, err := session.admitSelectedAccountCore(t.Context(), request, restorationActivity); err != nil {
		t.Fatal(err)
	}
	if session.selectedCore != core || core.Join.CorrelationID != join.CorrelationID ||
		core.combatAdmissionIdentity != first || session.resourceJoinGeneration != generation {
		t.Fatal("correlation ACK changed the existing core's combat receipt namespace")
	}
	if missionCombatAdmissionIdentity(join) == first {
		t.Fatal("a genuinely new admission would fail to separate the renewed correlation")
	}
}

func TestMissionCombatAdmissionPrefixSerialization(t *testing.T) {
	t.Parallel()
	join := SelectedAccountJoin{CorrelationID: 0x01020304, ServiceToken: 0x05060708090a0b0c,
		Identity: SelectedAccountJoinIdentity{HardwareID: [8]byte{13, 14, 15, 16, 17, 18, 19, 20},
			Unknown08: [8]byte{21, 22, 23, 24, 25, 26, 27, 28}, AccountKey: 0x1d1e1f2021222324,
			CharacterKey: 0x25262728292a2b2c, ConnectionIdentity: 0x2d2e2f3031323334}}
	// Independent52-byte fixture: the native prefix is exactly01..34 in order.
	prefix := make([]byte, 52)
	for index := range prefix {
		prefix[index] = byte(index + 1)
	}
	if missionCombatAdmissionIdentity(join) != sha256.Sum256(prefix) {
		t.Fatal("admission prefix lost field order or stable network byte order")
	}
}
