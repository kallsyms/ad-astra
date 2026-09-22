package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestGuardianGhostStateAcknowledgment(t *testing.T) {
	// Hardware 1122 and live Z 1404 are identical, generated without input
	// after the server's family-4:0 state update.
	raw, _ := decodeEmbeddedHex("003f81c8b46160003000000038000000000000001000000007010054e900000001000000007f00000100000001000000000000000100000003000000007f00000000000004")
	if !guardianGhostStateAcknowledged(raw) {
		x, err := DecodeStorySense(raw)
		t.Fatalf("completion rejected: %+v %v", x, err)
	}
	for n := range len(raw) {
		if guardianGhostStateAcknowledged(raw[:n]) {
			t.Fatalf("accepted truncation %d", n)
		}
	}
	for _, bit := range []int{11, 43, 50, len(raw)*8 - 1} {
		bad := append([]byte(nil), raw...)
		bad[bit/8] ^= 1 << (7 - bit%8)
		if guardianGhostStateAcknowledged(bad) {
			t.Fatalf("accepted changed identity/padding at %d", bit)
		}
	}
}

func TestGuardianCombinedGhostAcknowledgment(t *testing.T) {
	// AB921: initial and final auth updates arrived in one client simulation
	// step, so its only acknowledgment is mixed with object87 and sequence1.
	raw, _ := decodeEmbeddedHex("003f81c8b460e015e2800000018000000108400000013f81c8b46160003000000038000000000000001000000007010054e900000001000000007f00000100000001000000000000000100000003000000007f00000000000002")
	if !guardianGhostStateAcknowledged(raw) {
		x, err := DecodeStorySense(raw)
		t.Fatalf("combined acknowledgment rejected: %+v %v", x, err)
	}
	// AA's additional short object77 record is independently framed and
	// sequenced. Inserting it must not hide the final acknowledgment.
	withAux := make([]byte, len(raw)+13)
	for bit := 0; bit < 178; bit++ {
		writeMSBUintBits(withAux, bit, 1, readMSBUintBits(raw, bit, 1))
	}
	aux, _ := decodeEmbeddedHex("fe0722d182804d80bc")
	for bit := 0; bit < 72; bit++ {
		writeMSBUintBits(withAux, 178+bit, 1, readMSBUintBits(aux, bit, 1))
	}
	writeMSBUintBits(withAux, 250, 32, 9)
	for bit := 178; bit < len(raw)*8; bit++ {
		writeMSBUintBits(withAux, bit+104, 1, readMSBUintBits(raw, bit, 1))
	}
	if !guardianGhostStateAcknowledged(withAux) {
		t.Fatal("bounded auxiliary record hid acknowledgment")
	}
	for n := range len(raw) {
		if guardianGhostStateAcknowledged(raw[:n]) {
			t.Fatalf("accepted truncated mixed report %d", n)
		}
	}
	for _, bit := range []int{43, 178 + 1, 178 + 33, 178 + 40, len(raw)*8 - 1} {
		bad := append([]byte(nil), raw...)
		bad[bit/8] ^= 1 << (7 - bit%8)
		if guardianGhostStateAcknowledged(bad) {
			t.Fatalf("accepted changed mixed framing at %d", bit)
		}
	}
}

func TestGuardianSceneWaitsForLivePhase(t *testing.T) {
	now := time.Unix(1000, 0)
	if got := guardianDueCues(now, time.Time{}, guardianLightCues); len(got) != 0 {
		t.Fatal("scene advanced before live completion")
	}
	if got := guardianDueCues(now.Add(12*time.Second), now, guardianLightCues); len(got) != 10 || got[len(got)-1] != "weapon-scene-5" {
		t.Fatalf("pickup armed prematurely: %v", got)
	}
	got := guardianDueCues(now.Add(12300*time.Millisecond), now, guardianLightCues)
	if len(got) != 11 || got[10] != "pickup-armed" {
		t.Fatal(got)
	}
}

func TestGuardianActiveTrafficAndActivationFrame(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s := &Session{server: &Server{}, outbound: make(chan outboundBatch, 8), restorationSent: map[string]bool{"guardian-gameplay-current": true}}
	s.restorationWire().sensorSequence = 1400
	received := make(chan []outboundMessage, 8)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-s.outbound:
				received <- batch.messages
				batch.done <- nil
			}
		}
	}()
	req := SelectedAccountRequest{ServiceToken: [8]byte{1, 2, 3}, Kind: SelectedAccountKind(6)}
	now := time.Unix(1000, 0)
	for _, at := range []time.Time{now, now.Add(time.Second), now.Add(2 * time.Second)} {
		if err := s.guardianSensedTrafficStatus(ctx, req, at); err != nil {
			t.Fatal(err)
		}
	}
	if len(received) != 2 {
		t.Fatalf("expected two paced status replies, got %d", len(received))
	}
	for range 2 {
		messages := <-received
		r, err := ParseSelectedAccountResponse(messages[0].payload)
		if err != nil || r.RowKind != SASensorAuthUpdate || len(r.Body) != 6 || r.ServiceToken != req.ServiceToken {
			t.Fatalf("invalid status: %+v %v", r, err)
		}
	}
	wrongKind := req
	wrongKind.Kind = SAIncident
	if err := s.guardianSensedTrafficStatus(ctx, wrongKind, now.Add(4*time.Second)); err != nil {
		t.Fatal(err)
	}
	s.closed.Store(true)
	if err := s.guardianSensedTrafficStatus(ctx, req, now.Add(6*time.Second)); err != nil {
		t.Fatal(err)
	}
	s.closed.Store(false)
	if len(received) != 0 {
		t.Fatal("status sent for unrelated request or closed stream")
	}
	if err := s.sendGuardianEffect(ctx, req, "pickup-armed"); err != nil {
		t.Fatal(err)
	}
	batch := <-received
	r, err := ParseSelectedAccountResponse(batch[0].payload)
	if err != nil || readMSBUintBits(r.Body, 9, 32) != 1733 {
		t.Fatalf("activation frame compressed below captured trigger1732: %+v %v", r, err)
	}
	if err := s.sendGuardianEffect(ctx, req, "pickup-armed"); err != nil {
		t.Fatal(err)
	}
	if len(received) != 0 {
		t.Fatal("duplicate activation resent")
	}
}

func TestGuardianIntroSeedAndBootstrap(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "intro.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if c.Level != 1 || c.RuntimeKeyHex != "200000000ef35ec8" {
		t.Fatalf("wrong intro character: %+v", c)
	}
	items, err := store.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 13 {
		t.Fatalf("starter item count = %d", len(items))
	}
	for _, item := range items {
		if isWeaponDBItem(item) {
			t.Fatal("intro started with weapon", item)
		}
	}
	if got := characterInventoryFixtureName(ctx, store, c.ID); got != "guardian-inventory" {
		t.Fatal(got)
	}
	for name := range selectedAccountFixtureDefs {
		if !strings.HasPrefix(name, "guardian-") {
			continue
		}
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Fatalf("%s: %v", name, err)
		}
		t.Logf("%s kind=%x body=%d responses=%d", name, f.RequestKind, f.RequestBodyLen, len(f.Responses))
		if len(f.Responses) == 0 {
			t.Fatalf("%s has no responses", name)
		}
	}
	for name := range resourceFixtureDefs {
		if !strings.HasPrefix(name, "guardian-") {
			continue
		}
		f, ok, err := LoadNamedResourceFixture(name)
		if err != nil || !ok {
			t.Fatalf("%s: %v", name, err)
		}
		if name == "guardian-inventory" {
			for _, p := range f.List.Parents {
				for _, child := range p.Children {
					if child.Token == runtimeItemChildToken {
						t.Logf("starter key=%016x kind=%04x", child.Key, readMSBUintBits(child.Body, itemKindBitOffset, itemKindBitWidth))
						if child.Key == 0x60000019d4579372 {
							t.Fatal("Khvostov present before pickup")
						}
					}
				}
			}
		}
	}
}

func TestGuardianPickupIncidentDecoder(t *testing.T) {
	// Hardware frame 1199, immediately before grant frames 1201/1202/1204.
	raw, err := decodeEmbeddedHex("0d3486214cb883a8800000003bcd7b20800000003bcd7b2030000f1346a30c87f07b6044fa8f275ee2664aed1c4f4011c08e4ee280")
	if err != nil {
		t.Fatal(err)
	}
	event, err := DecodeStoryIncident(raw)
	if err != nil {
		t.Fatal(err)
	}
	character, sensor, err := DecodeSensorIncident2665(event)
	if err != nil || character != 0x200000000ef35ec8 || sensor != (StorySensorKey{0x992bb471, 29, 35}) {
		t.Fatalf("%x %+v %v", character, sensor, err)
	}
	event.Events[0] = 2280
	if _, _, err := DecodeSensorIncident2665(event); err == nil {
		t.Fatal("wrong event accepted")
	}
	event.Events[0] = 2665
	event.Payload = event.Payload[:48]
	if _, _, err := DecodeSensorIncident2665(event); err == nil {
		t.Fatal("truncated event accepted")
	}
}

func TestGuardianObjectReport(t *testing.T) {
	// Hardware 1064 and live W 836 differ in the per-object sequence.
	for _, tc := range []struct {
		raw      string
		code     uint16
		sequence uint32
	}{
		{"003f81c8b460e016eb78108000000200", 222, 4},
		{"003f81c8b460e016eb78108000000180", 222, 3},
	} {
		b, _ := decodeEmbeddedHex(tc.raw)
		x, ok := decodeGuardianObjectReport(b)
		if !ok || x.Code != tc.code || x.Sequence != tc.sequence {
			t.Fatalf("%s: %+v, %v", tc.raw, x, ok)
		}
		for n := range len(b) {
			if _, ok := decodeGuardianObjectReport(b[:n]); ok {
				t.Fatalf("accepted truncation %d", n)
			}
		}
		for _, bit := range []int{11, 43, 50, 67, 78, 89 + 32, len(b)*8 - 1} {
			bad := append([]byte(nil), b...)
			bad[bit/8] ^= 1 << (7 - bit%8)
			if _, ok := decodeGuardianObjectReport(bad); ok {
				t.Fatalf("accepted changed key, shape or padding at bit %d", bit)
			}
		}
	}
}

func TestGuardianCombinedAuthorityPrefix(t *testing.T) {
	data, err := decodeEmbeddedHex("b00204727715fffffffd42026008e5d5d8466b00000000")
	if err != nil {
		t.Fatal(err)
	}
	d, ok := guardianAuthorityPrefix(data)
	if !ok || d.OtherFlags == nil || *d.OtherFlags != 1 || d.Current == nil || d.Current.Index != -1 {
		t.Fatalf("combined authority not decoded: %+v", d)
	}
	if _, ok := guardianAuthorityPrefix(data[:8]); ok {
		t.Fatal("truncated prefix accepted")
	}
}

func TestGuardianInitialSnapshotServiceReference(t *testing.T) {
	setup, ok, err := LoadSelectedAccountBurstFixture("guardian-setup")
	if err != nil || !ok {
		t.Fatal(err)
	}
	state, ok, err := LoadSelectedAccountBurstFixture("guardian-initial-state")
	if err != nil || !ok {
		t.Fatal(err)
	}
	live := append([]byte(nil), setup.CapturedRequestPayload...)
	copy(live[1:9], []byte{0, 0, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66})
	old, _ := parseSelectedAccountSetupDerivedFields(setup.CapturedRequestPayload)
	for _, response := range state.Responses {
		if response.RowKind != SASensorAuthUpdate {
			continue
		}
		got := rewriteSelectedAccountResponseWithSetup(response, setup.CapturedRequestPayload, live)
		probe := append([]byte(nil), got.Body...)
		if replaceAllEqualLengthBits(probe, old.serviceTokenSuffix, []byte{1, 2, 3, 4, 5, 6}) {
			t.Fatal("captured activity reference survives in initial sensor snapshot")
		}
	}
}

func TestGuardianAdmissionServiceReferences(t *testing.T) {
	setup, _, err := LoadSelectedAccountBurstFixture("guardian-setup")
	if err != nil {
		t.Fatal(err)
	}
	admission, _, err := LoadSelectedAccountBurstFixture("guardian-heartbeat-2")
	if err != nil {
		t.Fatal(err)
	}
	live := append([]byte(nil), setup.CapturedRequestPayload...)
	copy(live[1:9], []byte{0, 0, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66})
	old, _ := parseSelectedAccountSetupDerivedFields(setup.CapturedRequestPayload)
	count := 0
	for _, r := range admission.Responses {
		if r.RowKind != 0x12 {
			continue
		}
		count++
		got := rewriteSelectedAccountResponseWithSetup(r, setup.CapturedRequestPayload, live)
		probe := append([]byte(nil), got.Body...)
		if replaceAllEqualLengthBits(probe, old.serviceTokenSuffix, []byte{1, 2, 3, 4, 5, 6}) {
			t.Fatal("recorded activity reference survives admission")
		}
		if len(got.Body) != len(r.Body) {
			t.Fatal("admission length changed")
		}
	}
	if count != 1 {
		t.Fatalf("admission records=%d", count)
	}
}

func TestGuardianJoinReplyEchoesEntireLiveRequest(t *testing.T) {
	f, ok, err := LoadSelectedAccountBurstFixture("guardian-setup")
	if err != nil || !ok {
		t.Fatal(err)
	}
	live := append([]byte(nil), f.CapturedRequestPayload...)
	copy(live[1:9], []byte{0, 0, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66})
	live = bytes.ReplaceAll(live, f.CapturedToken[:], live[1:9])
	// Change both a known identity span and opaque peer data. Rewriting only
	// the known span before attempting the complete echo used to miss the latter.
	live[selectedAccountRequestBodyOffset+0x10] ^= 0x55
	live[selectedAccountRequestBodyOffset+0x61] ^= 0x37
	live[len(live)-1] ^= 0x12
	for _, r := range f.ResponsesForLiveRequest(live) {
		if r.RowKind != 0x04 {
			continue
		}
		want := live[selectedAccountRequestBodyOffset+4:]
		if !bytes.Equal(r.Body[:len(want)], want) {
			t.Fatal("join result retained captured peer fields")
		}
		return
	}
	t.Fatal("missing join result")
}

func TestGuardianPlayerAdmission(t *testing.T) {
	for _, name := range []string{"guardian-player-ready", "guardian-player-started"} {
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Fatal(err)
		}
		phase, ok := guardianPlayerAdmission(f.CapturedRequestPayload[21:])
		if !ok || name != "guardian-player-"+phase {
			t.Fatalf("%s %s %v", name, phase, ok)
		}
		bad := append([]byte(nil), f.CapturedRequestPayload[21:]...)
		bad[4] ^= 1
		if _, ok := guardianPlayerAdmission(bad); ok {
			t.Fatal("wrong player sensor accepted")
		}
	}
}

func TestGuardianGameplayTransitionPrefix(t *testing.T) {
	data, _ := decodeEmbeddedHex("b1c7abb08cd6000001c1480102393b8afffffffea1cc021c7abb08cd600000f600")
	d, ok := guardianAuthorityPrefix(data)
	if !ok || d.Current == nil || d.Current.Index != 112 || d.State == nil || *d.State != 5 {
		t.Fatalf("bad gameplay handoff: %+v", d)
	}
}

func TestGuardianPlayerAdmissionWhileLoading(t *testing.T) {
	data, _ := decodeEmbeddedHex("8028f0d81c03600170000001d02393b8b0a000000000000000000000000000060000080000000000000010")
	phase, ok := guardianPlayerAdmission(data)
	if !ok || phase != "ready" {
		t.Fatal(phase, ok)
	}
	writeMSBUintBits(data, 131, 1, 0)
	if _, ok := guardianPlayerAdmission(data); ok {
		t.Fatal("unready player accepted")
	}
}

func TestGuardianEffectRows(t *testing.T) {
	rows, err := loadGuardianRows()
	if err != nil {
		t.Fatal(err)
	}
	for name, keys := range guardianEffects {
		for _, key := range keys {
			r := rows[key]
			if len(r.Body) == 0 {
				t.Fatalf("%s empty %+v", name, key)
			}
		}
	}
}

func TestGuardianLoadGoalValue(t *testing.T) {
	for _, hex := range []string{
		"89021c7abb08cd600000f600",
		"8c021c7abb08cd6000037b80",
		"a8e3d5d8466b000000e0a40e056b021c7abb08cd6000037b40",
		"b1c7abb08cd6000001c1480102393b8afffffffea1cc021c7abb08cd6000037b40",
	} {
		data, _ := decodeEmbeddedHex(hex)
		g, ok := decodeGuardianLoadGoal(data)
		if !ok || g.Kind != 2 || g.Index != 112 || g.Hash != 0xeaec2335 {
			t.Fatalf("goal decode %s: %+v %v", hex, g, ok)
		}
		if _, ok := decodeGuardianLoadGoal(data[:len(data)-1]); ok {
			t.Fatal("truncated goal accepted")
		}
	}
	f, ok, err := LoadSelectedAccountBurstFixture("guardian-gameplay-ownership")
	if err != nil || !ok {
		t.Fatal(err)
	}
	changed := 0
	for _, r := range f.Responses {
		if r.RowKind != SAReplicateMembership {
			continue
		}
		out := rewriteGuardianGoalValue(r.Body, 0x80000dee)
		if !bytes.Equal(out, r.Body) {
			changed++
		}
		if len(out) != len(r.Body) {
			t.Fatal("goal rewrite changed framing")
		}
		if !bytes.Equal(rewriteGuardianGoalValue(r.Body, 0x800003d8), r.Body) {
			t.Fatal("identical goal was changed")
		}
	}
	if changed != 1 {
		t.Fatalf("rewritten membership goals: %d", changed)
	}
}

func TestGuardianFemalePlayerAdmission(t *testing.T) {
	data, _ := decodeEmbeddedHex("8028f0d81c03600170000001d02393b8b140fe000000000000000000000000060000080000000000000010")
	phase, ok := guardianPlayerAdmission(data)
	if !ok || phase != "ready" {
		t.Fatalf("female admission: %q %v", phase, ok)
	}
	writeMSBUintBits(data, 132, 1, 1)
	if phase, ok = guardianPlayerAdmission(data); !ok || phase != "started" {
		t.Fatalf("female started: %q %v", phase, ok)
	}
	writeMSBUintBits(data, 137, 2, 0)
	if _, ok := guardianPlayerAdmission(data); ok {
		t.Fatal("invalid metadata accepted")
	}
}

// The audited client requests 20 after its second 02be acknowledgement, while
// the old captured inventory caused 20 before that gate. Both orderings must
// leave intro preparation with the intro adapter, never the orbit snapshot.
func TestGuardianStatus20DoesNotInjectOrbitPreparation(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "intro.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, acknowledged := range []bool{false, true} {
		s := &Session{id: "intro-order", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2), ackGateResourcesSent: acknowledged}
		if !s.guardianIntro(ctx) {
			t.Fatal("intro seed missing")
		}
		if err := s.handleStatus20(ctx, Plaintext{ID: 0x20, Context: 44}); err != nil {
			t.Fatal(err)
		}
		if s.pendingDirectorStatus20 || s.directorResourcePushed {
			t.Fatal("intro entered orbit preparation")
		}
		b := <-s.outbound
		if len(b.messages) != 1 || b.messages[0].msgID != 0x21 || !bytes.Equal(b.messages[0].payload, []byte{0, 200, 32, 0}) {
			t.Fatal("unexpected intro status response")
		}
		if err := s.handleStatus12(ctx, Plaintext{ID: 0x12, Context: 46, Payload: []byte{0, 0x4c, 0x54, 0x86, 0xfb, 0x7e, 0x3c, 0}}); err != nil {
			t.Fatal(err)
		}
		b = <-s.outbound
		if len(b.messages) != 1 || b.messages[0].msgID != 0x13 {
			t.Fatal("status12 injected orbit state")
		}
	}
}

func TestLiveResourceSequenceOmitsUnusedCaptureRevisions(t *testing.T) {
	s := &Session{}
	ctx := context.Background()
	key := uint64(0x4000000000000123)
	// Initial snapshot may start at its seed; subsequent pages are contiguous
	// even if the capture included an activity-preparation page we did not send.
	if got := s.nextResourceSeqForParent(ctx, ResourceParentCompactActivity, key, 36); got != 36 {
		t.Fatal(got)
	}
	if got := s.nextResourceSeqForParent(ctx, ResourceParentCompactActivity, key, 37); got != 37 {
		t.Fatal(got)
	}
	if got := s.nextResourceSeqForParent(ctx, ResourceParentCompactActivity, key, 39); got != 38 {
		t.Fatalf("captured revision gap survived: %d", got)
	}
}

func TestGuardianGhostAcknowledgmentWithOnlyAuxiliaryRecord(t *testing.T) {
	// Candidate30 frame1012: family1:77 followed by family4:0, no family2.
	raw, _ := decodeEmbeddedHex("003f81c8b460a013602f00000002bf81c8b46160003000000038000000000000001000000007010054e900000001000000007f00000100000001000000000000000100000003000000007f00000000000002")
	if !guardianGhostStateAcknowledged(raw) {
		t.Fatal("independent auxiliary record hid Ghost acknowledgment")
	}
	for n := range len(raw) {
		if guardianGhostStateAcknowledged(raw[:n]) {
			t.Fatalf("accepted truncated report %d", n)
		}
	}
	for _, bit := range []int{43, 114 + 1, 114 + 33, 114 + 40, len(raw)*8 - 1} {
		bad := append([]byte(nil), raw...)
		bad[bit/8] ^= 1 << (7 - bit%8)
		if guardianGhostStateAcknowledged(bad) {
			t.Fatalf("accepted altered auxiliary/identity/padding bit %d", bit)
		}
	}
}

func TestGuardianInitializedWarlockAdmission(t *testing.T) {
	// a3950x candidate33 frame166: P0 had arrived before this report. Earlier
	// successful trials admitted the player before P0, with auxiliary enum1.
	data, _ := decodeEmbeddedHex("8028f0d81c03600170000001d02393b8b240fe000000000000000000000000060000080000000000000010")
	if phase, ok := guardianPlayerAdmission(data); !ok || phase != "ready" {
		t.Fatalf("initialized Warlock: %q %v", phase, ok)
	}
	writeMSBUintBits(data, 132, 1, 1)
	if phase, ok := guardianPlayerAdmission(data); !ok || phase != "started" {
		t.Fatalf("initialized Warlock started: %q %v", phase, ok)
	}
	for n := range len(data) {
		if _, ok := guardianPlayerAdmission(data[:n]); ok {
			t.Fatalf("accepted truncation %d", n)
		}
	}
	for _, bit := range []int{15, 35, 92, 133, 140, 175, 300, 343} {
		changed := append([]byte(nil), data...)
		changed[bit/8] ^= 1 << (7 - bit%8)
		if _, ok := guardianPlayerAdmission(changed); ok {
			t.Fatalf("accepted changed framing/identity/opaque field %d", bit)
		}
	}
}

func TestGuardianAlternateAuxiliaryGhostAcknowledgment(t *testing.T) {
	// a3950x candidate35 frame1377: family1:86, compact family2:87, family4:0.
	raw, _ := decodeEmbeddedHex("003f81c8b460a015a1085e000000057f039168c1c02bc5000000020840000000ff81c8b46160003000000038000000000000001000000007010054e900000001000000007f00000100000001000000000000000100000003000000007f00000000000002")
	if !guardianGhostStateAcknowledged(raw) {
		t.Fatal("alternate auxiliary states hid Ghost acknowledgment")
	}
	for n := range len(raw) {
		if guardianGhostStateAcknowledged(raw[:n]) {
			t.Fatalf("accepted truncation %d", n)
		}
	}
	for _, bit := range []int{10, 43, 121, 258, 291, len(raw)*8 - 1} {
		bad := append([]byte(nil), raw...)
		bad[bit/8] ^= 1 << (7 - bit%8)
		if guardianGhostStateAcknowledged(bad) {
			t.Fatalf("accepted altered framing/state %d", bit)
		}
	}
	// Sequence changes cannot alter whether the typed Ghost state is acknowledged.
	changed := append([]byte(nil), raw...)
	writeMSBUintBits(changed, 89, 32, 12345)
	writeMSBUintBits(changed, 226, 32, 54321)
	if !guardianGhostStateAcknowledged(changed) {
		t.Fatal("auxiliary sequences treated as captured constants")
	}
}
