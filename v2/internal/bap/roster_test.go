package bap

import (
	"bytes"
	"context"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func mustHexKey(t *testing.T, value string) uint64 {
	t.Helper()
	key, err := strconv.ParseUint(value, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func assertRosterKeys(t *testing.T, payload []byte, want []uint64) ResourceList {
	t.Helper()
	list, err := ParseCharacterRoster(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Parents) != 1 || list.Parents[0].Type != 3 {
		t.Fatalf("roster parents: %+v", list.Parents)
	}
	p := list.Parents[0]
	if len(p.Children) != len(want)+1 || p.Children[0].Token != rosterAccountToken {
		t.Fatalf("wrong roster children: %d", len(p.Children))
	}
	r := newBubbleReader(p.Children[0].Body)
	if !r.bit() || r.u(64) != p.Key || !r.bit() || int(r.u(4)) != len(want) {
		t.Fatal("account roster header/count")
	}
	for i, key := range want {
		if r.u(64) != key || p.Children[i+1].Key != key || p.Children[i+1].Token != rosterCharacterToken {
			t.Fatalf("unexpected roster member %d", i)
		}
		card := newBubbleReader(p.Children[i+1].Body)
		if !card.bit() || card.u(64) != key {
			t.Fatal("card internal identity mismatch")
		}
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	return list
}

func TestRosterEnvelopeAgainstHardware(t *testing.T) {
	fixture, ok, err := LoadGeneratedResponseFixture(0x00ce)
	if err != nil || !ok {
		t.Fatalf("capture: %v", err)
	}
	assertRosterKeys(t, fixture.Payload, []uint64{0x200000000ef35ec8, 0x200000000ef38648})
	for _, p := range [][]byte{fixture.Payload[:len(fixture.Payload)-1], append(append([]byte{}, fixture.Payload...), 0)} {
		if _, err := ParseCharacterRoster(p); err == nil {
			t.Fatal("accepted malformed length")
		}
	}
	bad := append([]byte{}, fixture.Payload...)
	bad[len(bad)-1] |= 1
	if _, err := ParseCharacterRoster(bad); err == nil {
		t.Fatal("accepted bad padding")
	}
}

func TestRosterDatabaseMembershipAndIdentity(t *testing.T) {
	a := db.Account{ID: "a", ParentKeyHex: "4000000000000123"}
	chars := []db.Character{
		{ID: "t", AccountID: "a", RuntimeKeyHex: "2000000000000001", Class: "titan", Race: "exo", Gender: "masculine", Level: 1, Light: 5},
		{ID: "h", AccountID: "a", RuntimeKeyHex: "2000000000000002", Class: "hunter", Race: "awoken", Gender: "feminine", Level: 17, Light: 42},
		{ID: "w", AccountID: "a", RuntimeKeyHex: "2000000000000003", Class: "warlock", Race: "human", Gender: "masculine", Level: 40, Light: 300},
		{ID: "foreign", AccountID: "other", RuntimeKeyHex: "2000000000000004", Class: "titan", Race: "exo", Gender: "masculine", Level: 2},
	}
	for n := 0; n <= 3; n++ {
		p, err := BuildCharacterRoster(a, chars[:n], 7)
		if err != nil {
			t.Fatal(err)
		}
		keys := []uint64{}
		for _, c := range chars[:n] {
			keys = append(keys, mustHexKey(t, c.RuntimeKeyHex))
		}
		list := assertRosterKeys(t, p, keys)
		if list.Parents[0].Sequence != 7 || list.Parents[0].Key != 0x4000000000000123 {
			t.Fatal("account/sequence not synthesized")
		}
	}
	p, err := BuildCharacterRoster(a, chars, 8)
	if err != nil {
		t.Fatal(err)
	}
	list := assertRosterKeys(t, p, []uint64{0x2000000000000001, 0x2000000000000002, 0x2000000000000003})
	for i, want := range [][]uint64{{2, 0, 0}, {1, 1, 1}, {0, 0, 2}} {
		r := newBubbleReader(list.Parents[0].Children[i+1].Body)
		r.u(1)
		r.u(64)
		if !r.bit() {
			t.Fatal("missing identity")
		}
		got := []uint64{}
		for j := 0; j < 3; j++ {
			if !r.bit() {
				t.Fatal("absent identity value")
			}
			got = append(got, r.u(8)-128)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("identity %v want %v", got, want)
		}
		first, second, third, fourth := r.bit(), r.bit(), r.bit(), r.bit()
		if first || second || !third || !fourth {
			t.Fatal("invalid card fields")
		}
		if int(r.u(32)-0x80000000) != chars[i].Level {
			t.Fatal("level not from DB")
		}
		for j := 0; j < 3; j++ {
			if !r.bit() {
				t.Fatal("missing progression real")
			}
			r.u(32)
		}
		for j := 4; j < 12; j++ {
			if j == 6 {
				equipment := readRosterEquipment(t, r)
				for slot, e := range equipment {
					if slot == 9 || slot == 10 {
						if e.key != 0 {
							t.Fatal("default vehicle owns an item")
						}
						continue
					}
					if e.key != 0 || e.kind != 0x7fff || e.pattern != -1 || e.arrangement != -1 {
						t.Fatal("unexpected equipment")
					}
				}
			} else if j == 9 {
				assertEmptyRosterSelectors(t, r)
			} else if r.bit() {
				t.Fatal("unexpected fixture fields")
			}
		}
		if !r.bit() {
			t.Fatal("missing cached light stats")
		}
		for j := 0; j < 16; j++ {
			if !r.bit() {
				t.Fatal("missing stat identity")
			}
			id := int(r.u(8)) - 128
			if !r.bit() {
				t.Fatal("missing stat value")
			}
			value := int(r.u(32)) - 0x80000000
			if j == 0 {
				if id != 0 || value != chars[i].Light {
					t.Fatal("cached light is not from DB")
				}
			} else if id != -1 || value != 0 {
				t.Fatal("unexpected captured stat")
			}
		}
	}
}

func TestGuardianRosterUsesOnlyStoredCharactersOnEveryRequest(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "db.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s := &Session{server: &Server{Store: store}, outbound: make(chan outboundBatch, 1), generatedTokenCounts: make(map[uint16]int)}
	for i := 0; i < 2; i++ {
		if err := s.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 5, Payload: []byte{0, 0xce}}); err != nil {
			t.Fatal(err)
		}
		batch := <-s.outbound
		if len(batch.messages) != 1 {
			t.Fatal("unexpected response batch")
		}
		assertRosterKeys(t, batch.messages[0].payload, []uint64{0x200000000ef35ec8})
	}
	created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "warlock", Race: "human", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	msg, err := s.characterRosterMessage(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	characters, err := store.ListCharacters(ctx)
	if err != nil {
		t.Fatal(err)
	}
	keys := []uint64{}
	for _, c := range characters {
		keys = append(keys, mustHexKey(t, c.RuntimeKeyHex))
	}
	if len(keys) != 2 || created.Character.ID == "" {
		t.Fatal("create missing")
	}
	assertRosterKeys(t, msg.payload, keys)
}

func TestRosterFailsClosedWithoutDatabase(t *testing.T) {
	ctx := context.Background()
	s := &Session{}
	if _, err := s.generatedCompletionMessage(0x00ce, 1, 5); err == nil {
		t.Fatal("roster fell back without a DB")
	}
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "db.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	s.server = &Server{Store: store}
	if _, err := s.characterRosterMessage(ctx, 5); err == nil {
		t.Fatal("roster fell back after DB failure")
	}
}

func assertAccountSnapshotRoster(t *testing.T, payload []byte, want []uint64) ([]byte, int) {
	t.Helper()
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list.Parents {
		for _, c := range p.Children {
			if c.Token == BAP7BTokenAccountContainer {
				r := newBubbleReader(c.Body)
				if !r.bit() || r.u(64) != p.Key || !r.bit() || int(r.u(4)) != len(want) {
					t.Fatal("account snapshot roster count/key")
				}
				for _, key := range want {
					if r.u(64) != key {
						t.Fatal("account snapshot member")
					}
				}
				if r.err != nil {
					t.Fatal(r.err)
				}
				return c.Body, r.BitOffset()
			}
		}
	}
	t.Fatal("account snapshot missing")
	return nil, 0
}

func TestAccountSnapshotCannotRestoreCapturedRoster(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "db.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s := &Session{server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	fixture, ok, err := LoadNamedResourceFixture("guardian-bootstrap")
	if err != nil || !ok {
		t.Fatalf("fixture: %v", err)
	}
	original, _ := assertAccountSnapshotRoster(t, fixture.Payload, []uint64{0x200000000ef35ec8, 0x200000000ef38648})
	originalCopy := append([]byte{}, original...)
	if err := s.enqueue(ctx, outboundEncryptedMessage(MsgResourceList, 1, fixture.Payload)); err != nil {
		t.Fatal(err)
	}
	got := (<-s.outbound).messages[0].payload
	body, _ := assertAccountSnapshotRoster(t, got, []uint64{0x200000000ef35ec8})
	if !reflect.DeepEqual(original, originalCopy) {
		t.Fatal("mutated fixture")
	}
	// Membership/vault state is authoritative; unowned optional account
	// metadata must not survive the captured snapshot.
	before, e := schemaFieldSpans(original, 0x808018c7)
	if e != nil {
		t.Fatal(e)
	}
	after, e := schemaFieldSpans(body, 0x808018c7)
	if e != nil {
		t.Fatal(e)
	}
	for field := range before {
		if field == 14 {
			if !bytes.Equal(decodedAccountOffers(t, body, false), investment.DemoAccountOffers(true)) {
				t.Fatal("stored account offers were not projected")
			}
			continue
		}
		if field == 10 {
			if !bytes.Equal(decodedAccountHistory(t, body), investment.DemoAccountHistory(true)) {
				t.Fatal("stored account history was not projected")
			}
			continue
		}
		if field == 4 || field == 5 || field >= 7 {
			if after[field].Present {
				t.Fatal("captured account metadata survived", field)
			}
			continue
		}
		if field == 1 || field == 6 {
			continue
		}
		a, b := before[field], after[field]
		if a.End-a.Start != b.End-b.Start {
			t.Fatal("unrelated account field length", field)
		}
		for bit := 0; bit < a.End-a.Start; bit++ {
			if readMSBUintBits(original, a.Start+bit, 1) != readMSBUintBits(body, b.Start+bit, 1) {
				t.Fatal("unrelated account field changed", field)
			}
		}
	}

	// The account update must not reintroduce captured keys after another
	// character is created in this same DB/session.
	if _, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter", Race: "awoken", Gender: "feminine"}); err != nil {
		t.Fatal(err)
	}
	characters, err := store.ListCharacters(ctx)
	if err != nil {
		t.Fatal(err)
	}
	keys := []uint64{}
	for _, c := range characters {
		keys = append(keys, mustHexKey(t, c.RuntimeKeyHex))
	}
	got, err = s.projectAccountRosterMembership(ctx, fixture.Payload)
	if err != nil {
		t.Fatal(err)
	}
	assertAccountSnapshotRoster(t, got, keys)
	// Select the newly created character and exercise the complete outbound
	// pipeline, including fixture identity replacement. The original Titan's
	// legitimate key must remain in the roster exactly once.
	for _, c := range characters {
		if c.Class == "hunter" {
			if err := store.SelectCharacter(ctx, c.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.enqueue(ctx, outboundEncryptedMessage(MsgResourceList, 2, fixture.Payload)); err != nil {
		t.Fatal(err)
	}
	got = (<-s.outbound).messages[0].payload
	assertAccountSnapshotRoster(t, got, keys)
}
