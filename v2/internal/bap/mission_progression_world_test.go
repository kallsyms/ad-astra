package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func missionWorldLevels(t *testing.T, body []byte, integer bool) (float32, float32) {
	t.Helper()
	r := newBubbleReader(body)
	roots, err := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for field, span := range roots {
		if span.Present != (field == 3 || field == 4) {
			t.Fatalf("unexpected root field %d presence", field)
		}
	}
	r.Position = roots[3].Start + 1
	build, err := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for field, span := range build {
		if span.Present != (field == 1 || field == 2 || field == 0 && integer) {
			t.Fatalf("changed unrelated build field %d", field)
		}
	}
	fractional := math.Float32frombits(uint32(readMSBUintBits(body, build[1].Start+1, 32)))
	if readMSBUintBits(body, build[1].Start+1, 32) != readMSBUintBits(body, build[2].Start+1, 32) {
		t.Fatal("fractional levels disagree")
	}
	r.Position = roots[4].Start + 1
	display, err := scanSelectedSchema(r, 0x80801923, -1, 0)
	if err != nil || !display[0].Present || display[1].Present || display[2].Present {
		t.Fatal("unexpected display fields", err)
	}
	fraction := math.Float32frombits(uint32(readMSBUintBits(body, display[0].Start+1, 32)))
	return fractional, fraction
}

func TestMissionProgressionWorldMatchesNativeSparseFields(t *testing.T) {
	// June16 main3165: p0/30d274d2, immediately after public-path combat XP.
	// Match the native sparse float/display fields exactly, including absent
	// integer level. Do not add an unrelated integer refresh on each award.
	native, _ := hex.DecodeString("15010bc6aa8085e354000cf4f1a9fc")
	values := make([][3]int32, 127)
	d, _ := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	values[d.Slot][0] = 5230 // rank3 +230/5000.
	body, err := buildMissionProgressionWorldBody(db.Character{Level: 3}, values, false)
	if err != nil {
		t.Fatal(err)
	}
	fractional, fraction := missionWorldLevels(t, body, false)
	if fractional != float32(3.046) || fraction != float32(.046) {
		t.Fatal(fractional, fraction)
	}
	if !bytes.Equal(body, native) {
		t.Fatalf("native sparse body mismatch: %x != %x", body, native)
	}
}

func TestMissionProgressionWorldRefreshesCommittedLevelAndRetry(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "mission.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	d, _ := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if err = store.InitializeRewardProgression(ctx, c.ID, db.RewardProgression{EntryCount: 37, Slot: d.Slot, Values: [3]int32{890, 0, 0}}); err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "guardian-intro"})
	if err = store.CommitGameState(ctx, "level-test", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := db.ActivityAward{InstanceID: "level-test", EventID: "kill", AccountID: a.ID, CharacterID: c.ID,
		Progressions: []db.ActivityProgressionAward{{Slot: d.Slot, Amount: 35}}}
	conn := &missionLevelWriteConn{}
	s := &Session{role: "main", server: &Server{Store: store}, conn: conn}
	var uninitialized ResourceList
	if err := s.appendMissionProgressionWorld(ctx, c.ID, &uninitialized); err == nil || len(uninitialized.Parents) != 0 {
		t.Fatal("unknown wire baseline inferred from DB")
	}
	parentKey, _ := parseHexUint64(a.ParentKeyHex)
	characterKey, _ := parseHexUint64(c.RuntimeKeyHex)
	initial, err := buildMissionProgressionWorldBody(c, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	write := func(list ResourceList) error {
		payload, err := list.MarshalPayload()
		if err != nil {
			return err
		}
		return s.writeMessages([]outboundMessage{{frameKind: FrameKindClear, msgID: MsgResourceList, payload: payload}})
	}
	if err := write(ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: parentKey, Children: []ResourceChild{{Token: BAP7BTokenCharacterState, Key: characterKey, Body: initial}}}}}); err != nil {
		t.Fatal(err)
	}
	for attempt := range 3 {
		if _, applied, err := store.ApplyActivityAward(ctx, award); err != nil || applied != (attempt == 0) {
			t.Fatal("award/retry", applied, err)
		}
		list := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Sequence: 77}}}
		if err := s.appendMissionProgressionWorld(ctx, c.ID, &list); err != nil {
			t.Fatal(err)
		}
		if len(list.Parents) != 2 || list.Parents[0].Sequence != 77 {
			t.Fatal("investment state changed")
		}
		p := list.Parents[1]
		if p.Type != ResourceParentWorld || p.Sequence != uint32(attempt+1) || len(p.Children) != 1 {
			t.Fatal("world publication", p)
		}
		fractional, fraction := missionWorldLevels(t, p.Children[0].Body, attempt < 2)
		if fraction != float32(25.0/4100) || fractional != 2+float32(25.0/4100) {
			t.Fatal("stale committed level", fractional, fraction)
		}
		if level, present := missionWorldIntegerLevel(p.Children[0].Body); present != (attempt < 2) || present && level != 2 {
			t.Fatal("integer crossing/retry", level, present, attempt)
		}
		// The central persisted metadata pass must not re-add an omitted integer.
		payload, err := list.MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		payload, err = ProjectStoredProgression(ctx, store, c.ID, payload)
		if err != nil {
			t.Fatal(err)
		}
		projected, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		if _, present := missionWorldIntegerLevel(projected.Parents[1].Children[0].Body); present != (attempt < 2) {
			t.Fatal("central projection changed integer presence")
		}
		conn.fail = attempt == 0
		if err := write(list); (err != nil) != conn.fail {
			t.Fatal("write result", err)
		}
		want := 2
		if attempt == 0 {
			want = c.Level
		}
		if got, known := s.publishedMissionLevel(missionWorldLevelKey{parentKey, characterKey}); !known || got != want {
			t.Fatal("publication marked before success", got, known)
		}
	}
	// Later committed XP must win even when the caller retries the old award.
	later := award
	later.EventID = "later"
	later.Progressions = []db.ActivityProgressionAward{{Slot: d.Slot, Amount: 4100}}
	if _, _, err := store.ApplyActivityAward(ctx, later); err != nil {
		t.Fatal(err)
	}
	if _, applied, err := store.ApplyActivityAward(ctx, award); err != nil || applied {
		t.Fatal("old award repeated", applied, err)
	}
	var current ResourceList
	if err := s.appendMissionProgressionWorld(ctx, c.ID, &current); err != nil {
		t.Fatal(err)
	}
	if fractional, _ := missionWorldLevels(t, current.Parents[0].Children[0].Body, true); fractional != 3+float32(25.0/5000) {
		t.Fatal("retry restored old level", fractional)
	}
	var list ResourceList
	if err := s.appendMissionProgressionWorld(ctx, "foreign", &list); err == nil || len(list.Parents) != 0 {
		t.Fatal("foreign character publication accepted")
	}
}

// A failed transport leaves the integer baseline unchanged, even though the
// award and outgoing resource sequence have already been committed.
type missionLevelWriteConn struct {
	net.Conn
	fail bool
}

func (c *missionLevelWriteConn) Write(p []byte) (int, error) {
	if c.fail {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func TestMissionProgressionWorldNativeIntegerCrossingsAndInitialBaseline(t *testing.T) {
	path, err := resolveRepoRelativePath(restorationFixtureSource)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), 4<<20)
	// Initial Restoration rank3; noncrossing rewards; real Dark/Warmind crossings.
	wanted := map[int]int{1613: 3, 3165: 0, 5331: 0, 5340: 0, 48638: 4, 60771: 5}
	seen := map[int]bool{}
	s := &Session{role: "main", conn: &missionLevelWriteConn{}}
	for sc.Scan() {
		frame, err := parseFixtureFrame(sc.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		want, ok := wanted[frame.FrameOrder]
		if !ok || frame.ID != int(MsgResourceList) {
			continue
		}
		list, err := ParseResourceListPayload(frame.Payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range list.Parents {
			for _, c := range p.Children {
				if p.Type != ResourceParentWorld || c.Token != BAP7BTokenCharacterState {
					continue
				}
				level, present := missionWorldIntegerLevel(c.Body)
				if present != (want != 0) || present && level != want {
					t.Fatal(frame.FrameOrder, level, present, want)
				}
				seen[frame.FrameOrder] = true
				if frame.FrameOrder == 1613 {
					if err := s.writeMessages([]outboundMessage{{frameKind: FrameKindClear, msgID: MsgResourceList, payload: frame.Payload}}); err != nil {
						t.Fatal(err)
					}
					if got, known := s.publishedMissionLevel(missionWorldLevelKey{p.Key, c.Key}); !known || got != 3 {
						t.Fatal("real full initial body did not seed baseline", got, known)
					}
					if _, known := s.publishedMissionLevel(missionWorldLevelKey{p.Key + 1, c.Key}); known {
						t.Fatal("foreign parent leaked baseline")
					}
					if _, known := s.publishedMissionLevel(missionWorldLevelKey{p.Key, c.Key + 1}); known {
						t.Fatal("foreign character leaked baseline")
					}
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if len(seen) != len(wanted) {
		t.Fatal("missing native level records", seen)
	}
}

// These isolated award tests bypass login. Publish its required world rank
// through the actual successful-write observer before invoking mission awards.
func publishInitialMissionLevelForTest(t *testing.T, s *Session, a db.Account, c db.Character) {
	t.Helper()
	body, err := buildMissionProgressionWorldBody(c, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	parentKey, err := parseHexUint64(a.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(c.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: parentKey, Children: []ResourceChild{{Token: BAP7BTokenCharacterState, Key: characterKey, Body: body}}}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	s.conn = &missionLevelWriteConn{}
	if err := s.writeMessages([]outboundMessage{{frameKind: FrameKindClear, msgID: MsgResourceList, payload: payload}}); err != nil {
		t.Fatal(err)
	}
}

func TestMissionProgressionWorldBaselineScopesAndRefresh(t *testing.T) {
	s := &Session{role: "main", conn: &missionLevelWriteConn{}}
	key := missionWorldLevelKey{10, 20}
	write := func(parentType uint32, parent, character uint64, token uint32, level int) {
		t.Helper()
		body, err := buildMissionProgressionWorldBody(db.Character{Level: level}, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		payload, err := (ResourceList{Parents: []ResourceParent{{Type: parentType, Key: parent, Children: []ResourceChild{{Token: token, Key: character, Body: body}}}}}).MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		if err := s.writeMessages([]outboundMessage{{frameKind: FrameKindClear, msgID: MsgResourceList, payload: payload}}); err != nil {
			t.Fatal(err)
		}
	}
	write(ResourceParentWorld, 10, 20, BAP7BTokenCharacterState, 3)
	write(ResourceParentWorld, 11, 20, BAP7BTokenCharacterState, 4)
	write(ResourceParentWorld, 10, 21, BAP7BTokenCharacterState, 4)
	write(ResourceParentInvestment, 10, 20, BAP7BTokenCharacterState, 4)
	write(ResourceParentWorld, 10, 20, BAP7BTokenRuntimeItem, 4)
	if got, known := s.publishedMissionLevel(key); !known || got != 3 {
		t.Fatal("unrelated resource changed selected baseline", got, known)
	}
	// A real full initialization for the same wire key refreshes old selection state.
	write(ResourceParentWorld, 10, 20, BAP7BTokenCharacterState, 5)
	if got, known := s.publishedMissionLevel(key); !known || got != 5 {
		t.Fatal("new initialization did not replace baseline", got, known)
	}
}
