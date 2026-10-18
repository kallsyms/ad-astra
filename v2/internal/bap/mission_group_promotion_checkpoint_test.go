package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type promotionCheckpointTrial struct {
	trials             []darknessParticipantTrial
	host, guest        darknessParticipantTrial
	hostMain, main     *Session
	hostIdentity       SelectedAccountJoinIdentity
	guestIdentity      SelectedAccountJoinIdentity
	group              *missionGroup
	room               *missionReplicationRoom
	initialPublication towerMembership
}

func promotionCheckpointSetup(t *testing.T) promotionCheckpointTrial {
	t.Helper()
	trials := earnedAsymmetricCheckpointPair(t)
	p := promotionCheckpointTrial{trials: trials, host: trials[0], guest: trials[1]}
	p.hostMain, p.main = p.host.session.associatedMain(), p.guest.session.associatedMain()
	for _, main := range []*Session{p.hostMain, p.main} {
		account, character, err := main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := main.server.Store.UpsertActivitySession(t.Context(), db.ActivitySessionInput{
			ID: main.id, AccountID: account.ID, CharacterID: character.ID, Kind: "main"}); err != nil {
			t.Fatal(err)
		}
		main.outbound = make(chan outboundBatch, 16)
		startTriggerAdmissionWriter(t, main)
	}
	p.host.session.mu.Lock()
	p.hostIdentity = p.host.session.selectedCore.Join.Identity
	p.host.session.mu.Unlock()
	p.guest.session.mu.Lock()
	p.guestIdentity = p.guest.session.selectedCore.Join.Identity
	p.guest.session.mu.Unlock()
	p.report(t, p.guestIdentity.AccountKey, p.hostIdentity.AccountKey)
	// Ordinary recipient-local identity echoes reproduce the observed clock
	// separation without editing any room or receipt counter.
	for range 6 {
		if err := p.identityEcho(t); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile("testdata/production24-promotion-input.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Source  string  `json:"source_prefix_sha256"`
		Payload string  `json:"change_character_payload_hex"`
		SHA256  string  `json:"change_character_payload_sha256"`
		Context uint32  `json:"change_character_context"`
		Header  uint32  `json:"release_unknown_header"`
		DeathAt float64 `json:"death_at"`
		SoleAt  float64 `json:"later_sole_participation_at"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	payload, err := hex.DecodeString(fixture.Payload)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(payload)) != fixture.SHA256 ||
		fixture.Source != "5b8ce3e0e0da0b5e228372e22fc7232039b4512d979dcbe7b3e53abac3a962e6" ||
		fixture.Header != 1 || fixture.DeathAt >= fixture.SoleAt {
		t.Fatal("native promotion provenance changed", err)
	}
	if err := p.hostMain.handleEncrypted(t.Context(), Plaintext{ID: MsgGeneratedRequest, Context: fixture.Context, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	// The observed primary sends no C0e. Model the ordinary serving EOF cleanup,
	// rather than calling selectMissionInstance(false) or pruning the group.
	retireSnapshotTransport(p.host.session)
	p.group = p.guest.activity.group
	waitCheckpointMembershipPublisher(t, p.group)
	p.group.mu.Lock()
	p.room = p.group.rooms["primary"]
	connected, reserved := *p.room.state.Counters[0], *p.room.state.Counters[1]
	p.group.mu.Unlock()
	p.initialPublication = p.written(t)
	if connected != 2 || reserved != 3 || p.initialPublication.Counters[0] == nil || *p.initialPublication.Counters[0] != 2 {
		t.Fatal("normal departure did not produce the captured solo-connected/reserved-peer boundary")
	}
	return p
}

func (p promotionCheckpointTrial) identityEcho(t *testing.T) error {
	t.Helper()
	req := NewSelectedAccountRequest(p.guest.session.currentServiceToken(), SAClientIdentityUpdate, p.guestIdentity.Marshal(), 0)
	return p.guest.session.handleSelectedAccount(t.Context(), Plaintext{Payload: req.Marshal()})
}

func (p promotionCheckpointTrial) report(t *testing.T, accounts ...uint64) {
	t.Helper()
	members := new([20]bapwire.ParticipationMember)
	for slot := range members {
		key := uint64(0)
		if slot < len(accounts) {
			key = accounts[slot]
		}
		members[slot].AccountKey = &key
	}
	var w SchemaBitWriter
	w.WriteBit(false) // transform absent
	w.WriteBit(true)  // network present
	w.WriteBit(false) // public join omitted
	w.WriteBit(true)  // actual native roster projection
	if err := (bapwire.ParticipationRoster{Members: members}).WriteTo(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteBit(false)
	w.WriteUint(0, 2)
	if err := p.main.handleEncrypted(t.Context(), Plaintext{ID: MsgGeneratedRequest, Payload: append([]byte{2, 0xbe}, w.Bytes()...)}); err != nil {
		t.Fatal(err)
	}
}

func (p promotionCheckpointTrial) written(t *testing.T) towerMembership {
	t.Helper()
	p.guest.conn.mu.Lock()
	defer p.guest.conn.mu.Unlock()
	if len(p.guest.conn.memberships) == 0 {
		t.Fatal("no actual membership write")
	}
	return cloneMembershipDelta(p.guest.conn.memberships[len(p.guest.conn.memberships)-1])
}

func (p promotionCheckpointTrial) release(t *testing.T, membership towerMembership) error {
	t.Helper()
	body := make([]byte, 16)
	binary.BigEndian.PutUint32(body, membership.Groups)
	binary.BigEndian.PutUint32(body[4:], membership.Revision)
	copy(body[8:], p.hostIdentity.HardwareID[:])
	req := NewSelectedAccountRequest(p.guest.session.currentServiceToken(), SAReleasePeerReservation, body, 1)
	return p.guest.session.handleSelectedAccount(t.Context(), Plaintext{Payload: req.Marshal()})
}

func (p promotionCheckpointTrial) solo() bool {
	p.guest.activity.mu.Lock()
	defer p.guest.activity.mu.Unlock()
	return p.guest.activity.checkpointSolo(p.guest.session)
}

func TestMissionPromotionWrittenReleaseAllowsRemainingCheckpoint(t *testing.T) {
	p := promotionCheckpointSetup(t)
	if p.solo() {
		t.Fatal("unreleased reservation permitted solo recovery")
	}
	if err := p.release(t, p.initialPublication); err != nil {
		t.Fatal(err)
	}
	if !p.solo() {
		t.Fatal("actual written revision/released former account did not permit remaining admitted player")
	}
	p.main.mu.Lock()
	stillReported := p.main.participationRoster.Members[1].AccountKey
	p.main.mu.Unlock()
	if stillReported == nil || *stillReported != p.hostIdentity.AccountKey {
		t.Fatal("server erased the earlier client report")
	}
	driveCapturedPairDeathSlot(t, p.trials, 1)
	localTargetStopCountdown(t, p.guest)
	p.guest.activity.mu.Lock()
	c := &p.guest.activity.checkpoint
	armed := c.state != nil && c.party == nil && c.countdownPublished
	p.guest.activity.mu.Unlock()
	events := fallbackLifecycleTrial(t, p.guest).events(t, "combat.report")
	if !armed || len(events) != 1 || events[0].Data["solo"] != true || events[0].Data["teamWipe"] != false ||
		events[0].Data["checkpointWipe"] != true || p.guest.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("remaining player's authentic owned death did not arm exactly one solo checkpoint", events)
	}
	// The eventual explicit sole report and duplicate release cannot create a
	// second death or checkpoint operation.
	p.report(t, p.guestIdentity.AccountKey)
	if err := p.release(t, p.initialPublication); err != nil {
		t.Fatal(err)
	}
	if len(fallbackLifecycleTrial(t, p.guest).events(t, "combat.report")) != 1 ||
		len(fallbackLifecycleTrial(t, p.guest).events(t, "strike.checkpoint.retry")) != 0 {
		t.Fatal("late membership input invented a second lifecycle or retry")
	}
}

func TestMissionPromotionUnknownAndRenewedRosterRemainVetoes(t *testing.T) {
	for _, renewed := range []bool{false, true} {
		t.Run(fmt.Sprintf("renewed=%t", renewed), func(t *testing.T) {
			p := promotionCheckpointSetup(t)
			if err := p.release(t, p.initialPublication); err != nil {
				t.Fatal(err)
			}
			if renewed {
				_, template := missionNativeLaunchRequests(t)
				p.group.mu.Lock()
				generation := p.room.state.Groups
				p.group.mu.Unlock()
				req := missionGroupReservation(t, p.guest.session, template, generation, p.hostIdentity)
				if err := p.guest.session.handleSelectedAccount(t.Context(), Plaintext{Payload: req.Marshal()}); err != nil {
					t.Fatal(err)
				}
				if err := p.release(t, p.initialPublication); err != nil {
					t.Fatal(err)
				}
				p.group.mu.Lock()
				intact := *p.room.state.Counters[1] == 3
				p.group.mu.Unlock()
				if !intact || p.solo() {
					t.Fatal("old release or departure fact crossed a renewed reservation")
				}
				return
			}
			p.report(t, p.guestIdentity.AccountKey, p.hostIdentity.AccountKey, 0x4000000000001234)
			if p.solo() {
				t.Fatal("unknown reported account borrowed the former participant's departure")
			}
			p.report(t, p.guestIdentity.AccountKey, p.hostIdentity.AccountKey)
			if !p.solo() {
				t.Fatal("explicitly removing only the unknown report lost valid departure proof")
			}
		})
	}
}

func TestMissionPromotionReleaseRejectsUnwrittenAndFutureRevision(t *testing.T) {
	p := promotionCheckpointSetup(t)
	p.guest.conn.mu.Lock()
	p.guest.conn.fail = true
	p.guest.conn.mu.Unlock()
	if err := p.identityEcho(t); err == nil {
		t.Fatal("intentional partial write succeeded")
	}
	unwritten := p.written(t)
	if unwritten.Revision <= p.initialPublication.Revision {
		t.Fatal("failed output did not reserve a newer serial")
	}
	for _, revision := range []uint32{unwritten.Revision, unwritten.Revision + 100, math.MaxUint32} {
		request := unwritten
		request.Revision = revision
		if err := p.release(t, request); err != nil {
			t.Fatal(err)
		}
		p.group.mu.Lock()
		reserved := *p.room.state.Counters[1]
		p.group.mu.Unlock()
		if reserved != 3 || p.solo() {
			t.Fatal("unwritten/future serial authorized release or solo recovery")
		}
	}
}

func TestMissionPromotionPreparedReleaseCannotCrossRenewal(t *testing.T) {
	p := promotionCheckpointSetup(t)
	entered, unblock := make(chan struct{}), make(chan struct{})
	var release sync.Once
	t.Cleanup(func() { release.Do(func() { close(unblock) }) })
	p.guest.conn.mu.Lock()
	p.guest.conn.entered, p.guest.conn.release = entered, unblock
	p.guest.conn.mu.Unlock()
	p.group.mu.Lock()
	snapshot := cloneMembershipDelta(p.room.state)
	p.group.mu.Unlock()
	done := make(chan error, 1)
	go func() { done <- p.group.publishMissionMembership(t.Context(), p.room, snapshot, nil) }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("ordinary serial writer did not reach prepared output")
	}
	prepared := p.written(t)
	_, template := missionNativeLaunchRequests(t)
	p.group.mu.Lock()
	generation := p.room.state.Groups
	p.group.mu.Unlock()
	renewed := make(chan error, 1)
	go func() {
		req := missionGroupReservation(t, p.guest.session, template, generation, p.hostIdentity)
		renewed <- p.guest.session.handleSelectedAccount(t.Context(), Plaintext{Payload: req.Marshal()})
	}()
	deadline := time.Now().Add(5 * time.Second)
	var floor uint32
	for time.Now().Before(deadline) {
		p.group.mu.Lock()
		floor = p.room.reservationRevision[0]
		p.group.mu.Unlock()
		if floor > prepared.Revision {
			break
		}
		time.Sleep(time.Millisecond)
	}
	release.Do(func() { close(unblock) })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := <-renewed; err != nil {
		t.Fatal(err)
	}
	if floor <= prepared.Revision {
		t.Fatal("renewal did not start above the older prepared native serial")
	}
	if err := p.release(t, prepared); err != nil {
		t.Fatal(err)
	}
	p.group.mu.Lock()
	reserved := *p.room.state.Counters[1]
	p.group.mu.Unlock()
	if reserved != 3 || p.solo() {
		t.Fatal("late completed old output authorized a release across renewal")
	}
}
