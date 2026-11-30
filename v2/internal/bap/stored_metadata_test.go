package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestWorldBuildUsesOwnedTalentsAndClearsPreviousAbilities(t *testing.T) {
	t.Parallel()
	fixture, ok, err := LoadNamedResourceFixture("guardian-ack-2")
	if err != nil || !ok {
		t.Fatal(err)
	}
	var body []byte
	for _, p := range fixture.List.Parents {
		for _, ch := range p.Children {
			if ch.Token == BAP7BTokenCharacterState {
				body = ch.Body
			}
		}
	}
	if len(body) == 0 {
		t.Fatal("missing hardware world record")
	}
	c := db.Character{Level: 1, Class: "warlock", ProgressionJSON: "{}"}
	items := []db.Item{{RuntimeKeyHex: "6000000000000001", Container: "equipped", Bucket: "subclass"}}
	talents := []db.ItemTalentState{{RuntimeKeyHex: items[0].RuntimeKeyHex, State: investment.InitialTalentState(0x82c9)}}
	// A legacy alternate-subclass row was marked equipped in its own fake
	// bucket. It must not override the selected subclass's gameplay ability.
	items = append(items, db.Item{RuntimeKeyHex: "6000000000000002", Container: "equipped", Bucket: "class_ability"})
	talents = append(talents, db.ItemTalentState{RuntimeKeyHex: items[1].RuntimeKeyHex, State: investment.InitialTalentState(0x82c6)})
	out, err := projectStoredWorldMetadata(body, c, nil, items, talents)
	if err != nil {
		t.Fatal(err)
	}
	ability := func(b []byte, slot int) int8 {
		r := newBubbleReader(b)
		roots, e := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
		if e != nil {
			t.Fatal(e)
		}
		r.Position = roots[3].Start + 1
		build, e := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
		if e != nil {
			t.Fatal(e)
		}
		r.Position = build[4].Start + 1
		values, e := scanSelectedSchema(r, 0x80805513, -1, 0)
		if e != nil {
			t.Fatal(e)
		}
		r.Position = values[slot].Start
		if !r.bit() {
			t.Fatal("missing ability")
		}
		return int8(r.u(8) ^ 128)
	}
	if ability(out, 2) != 16 {
		t.Fatal("retained Titan melee instead of owned Warlock melee")
	}
	cleared, err := projectStoredWorldMetadata(out, c, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ability(cleared, 2) != -1 {
		t.Fatal("unequipped ability survived in world cache")
	}
}

func TestOwnedWeaponStatsMatchHardwareGrant(t *testing.T) {
	t.Parallel()
	f, ok, err := LoadNamedResourceFixture("guardian-grant-p0")
	if err != nil || !ok {
		t.Fatal(err)
	}
	var body []byte
	for _, p := range f.List.Parents {
		for _, c := range p.Children {
			if c.Token == BAP7BTokenCharacterState {
				body = c.Body
			}
		}
	}
	decode := func(b []byte, field int) map[int]int32 {
		t.Helper()
		r := newBubbleReader(b)
		roots, e := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
		if e != nil {
			t.Fatal(e)
		}
		r.Position = roots[3].Start + 1
		fields, e := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
		if e != nil {
			t.Fatal(e)
		}
		out := map[int]int32{}
		if !fields[field].Present {
			return out
		}
		r.Position = fields[field].Start + 1
		for range 16 {
			index := -1
			if r.bit() {
				index = int(r.u(8)) - 128
			}
			value := int32(0)
			if r.bit() {
				value = int32(uint32(r.u(32)) ^ 0x80000000)
			}
			if index >= 0 {
				out[index] = value
			}
		}
		if r.err != nil {
			t.Fatal(r.err)
		}
		return out
	}
	c := db.Character{Level: 1, Class: "warlock", ProgressionJSON: "{}"}
	items := []db.Item{{RuntimeKeyHex: "6000000000000001", RawBAPKind: 0x8e0e, PowerLevel: 5, Container: "equipped", Bucket: "primary"}}
	talents := []db.ItemTalentState{{RuntimeKeyHex: items[0].RuntimeKeyHex, State: investment.InitialTalentState(0x8e0e)}}
	out, err := projectStoredWorldMetadata(body, c, nil, items, talents)
	if err != nil {
		t.Fatal(err)
	}
	want, got := decode(body, 13), decode(out, 13)
	if len(want) != 12 || len(got) != len(want) {
		t.Fatalf("stats %v / %v", want, got)
	}
	for id, v := range want {
		if got[id] != v {
			t.Fatalf("stat %d: got%d want%d", id, got[id], v)
		}
	}
	// An API grant starts with an equipment-only delta, so its stat leaves
	// must be inserted rather than merely replacing fields already present.
	equipment, err := buildGameplayEquipmentBody(items)
	if err != nil {
		t.Fatal(err)
	}
	grant, err := projectStoredWorldMetadata(equipment, c, nil, items, talents, true)
	if err != nil {
		t.Fatal(err)
	}
	grantStats := decode(grant, 13)
	if len(grantStats) != len(want) {
		t.Fatalf("grant omitted stats: %v", grantStats)
	}
	for id, value := range want {
		if grantStats[id] != value {
			t.Fatalf("grant stat %d: got %d want %d", id, grantStats[id], value)
		}
	}

	items[0].PowerLevel = 37
	out, err = projectStoredWorldMetadata(out, c, nil, items, talents)
	if err != nil {
		t.Fatal(err)
	}
	if decode(out, 13)[int(investment.NativeStatAttack)] != 37 {
		t.Fatal("restored capture Attack")
	}
	out, err = projectStoredWorldMetadata(out, c, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []int{13, 14, 15} {
		if len(decode(out, field)) != 0 {
			t.Fatal("unequipped weapon retained gameplay stats")
		}
	}
}
