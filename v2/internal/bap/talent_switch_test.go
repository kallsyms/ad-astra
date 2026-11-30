package bap

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func worldSwitchPattern(t *testing.T, body []byte, slot int) int8 {
	t.Helper()
	r := newBubbleReader(body)
	root, err := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Position = root[3].Start + 1
	build, err := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Position = build[4].Start + 1
	patterns, err := scanSelectedSchema(r, 0x80805513, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Position = patterns[slot].Start
	if !r.bit() {
		t.Fatal("ordinary World omitted selected pattern")
	}
	return int8(r.u(8) ^ 128)
}

func worldSwitchHasPerk(t *testing.T, body []byte, want int16) bool {
	t.Helper()
	r := newBubbleReader(body)
	root, err := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Position = root[3].Start + 1
	build, err := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Position = build[9].Start + 1
	found := false
	for range 16 {
		if !r.bit() {
			t.Fatal("ordinary World omitted perk slot")
		}
		found = int16(uint16(r.u(16))^0x8000) == want || found
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	return found
}

func TestOrdinarySubclassSwitchPublishesCurrentItemAndWorld(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, _, character := newQuestMutationTestStore(t, ctx)
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var item db.Item
	for _, candidate := range items {
		if candidate.RawBAPKind == 0x82c6 {
			item = candidate
		}
	}
	if item.ID == "" {
		t.Fatal("owned Striker missing")
	}
	state, err := store.ItemTalents(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	state.XP[0] = 31000
	state.Nodes[15] = 1
	state.Abilities[0] = [3]int8{15, 0, 0}
	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), item.ID); err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "ordinary-subclass-switch", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
	request := func(node int) []byte {
		p := make([]byte, 12)
		binary.BigEndian.PutUint16(p, GeneratedTokenTalentNodeSwitch)
		binary.BigEndian.PutUint64(p[2:], key)
		p[10] = byte(node + 128)
		return p
	}
	for _, leg := range []struct {
		context uint32
		node    int
		pattern int8
	}{{1, 16, 23}, {2, 15, 32}, {1, 16, 32}} {
		batch := runGeneratedMutationRequest(t, ctx, main, leg.context, request(leg.node), nil)
		if leg.context == 1 && leg.pattern == 23 {
			state.Nodes[15], state.Nodes[16] = 0, 1
			state.Abilities[0] = [3]int8{16, 0, 0}
		}
		if leg.node == 15 {
			state.Nodes[15], state.Nodes[16] = 1, 0
			state.Abilities[0] = [3]int8{15, 0, 0}
		}
		assertNativeTalentUpgradePublication(t, batch, key, state)
		world := false
		for _, message := range batch.messages {
			if message.msgID != MsgResourceList {
				continue
			}
			list, err := ParseResourceListPayload(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			for _, parent := range list.Parents {
				for _, child := range parent.Children {
					if parent.Type == ResourceParentWorld && child.Token == BAP7BTokenCharacterState {
						world = true
						for slot, want := range [5]int8{leg.pattern, -1, 7, -1, 13} {
							if got := worldSwitchPattern(t, child.Body, slot); got != want {
								t.Fatalf("ordinary/replayed World slot%d pattern%d want%d", slot, got, want)
							}
						}
						if worldSwitchHasPerk(t, child.Body, 208) != (leg.pattern == 32) {
							t.Fatal("ordinary World lost the source-declared passive coeffect")
						}
					}
				}
			}
		}
		if !world {
			t.Fatal("ordinary switch published no World companion")
		}
		select {
		case completion := <-main.outbound:
			if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse || binary.BigEndian.Uint16(completion.messages[0].payload[2:4]) != GeneratedTokenTalentNodeSwitch {
				t.Fatal("lost normal0322 completion")
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func TestCapturedSubclassSwitchRequestsAndSparseNodeBodies(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Cases []struct {
			RequestHex string   `json:"request_hex"`
			BeforeBody string   `json:"before_body_hex"`
			AfterBody  string   `json:"after_body_hex"`
			Before     [36]byte `json:"before_nodes"`
			After      [36]byte `json:"after_nodes"`
		} `json:"cases"`
	}
	raw, err := os.ReadFile("../db/testdata/subclass_switch_retail.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, trial := range fixture.Cases {
		p, err := hex.DecodeString(trial.RequestHex)
		if err != nil {
			t.Fatal(err)
		}
		r, ok := parseTalentNodeRequest(p, GeneratedTokenTalentNodeSwitch)
		if !ok || r.ItemKey != 0x60000019d42416a9 {
			t.Fatal("captured normal0322 request changed")
		}
		for _, record := range []struct {
			body  string
			nodes [36]byte
		}{{trial.BeforeBody, trial.Before}, {trial.AfterBody, trial.After}} {
			body, err := hex.DecodeString(record.body)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := DecodeRuntimeItemState(body); err == nil {
				t.Fatal("sparse captured record accepted as complete item")
			}
			reader := newBubbleReader(body)
			roots, err := scanSelectedSchema(reader, 0x80801732, -1, 0)
			if err != nil || storyPadding(reader, len(body)) != nil {
				t.Fatal("incomplete captured sparse item", err)
			}
			for index, field := range roots {
				if field.Present != (index == 4) {
					t.Fatal("captured item gained another field")
				}
			}
			reader.Position = roots[4].Start + 1
			talents, err := scanSelectedSchema(reader, 0x80801846, -1, 0)
			if err != nil {
				t.Fatal(err)
			}
			for index, field := range talents {
				if field.Present != (index == 3) {
					t.Fatal("captured talent delta gained another field")
				}
			}
			reader.Position = talents[3].Start + 1
			var nodes [36]byte
			for index := range nodes {
				nodes[index] = byte(reader.u(8))
			}
			if nodes != record.nodes || reader.err != nil {
				t.Fatal("captured sparse native vector differs", nodes, record.nodes, reader.err)
			}
		}
		if trial.Before[r.NodeIndex] != 0 || trial.After[r.NodeIndex] != 1 {
			t.Fatal("captured switch target did not activate")
		}
	}
}
