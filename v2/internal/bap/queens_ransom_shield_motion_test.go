package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Use normal authenticated C03 and a service lease. The request runner owns
// whole writes so it can inspect the acknowledged shield publication exactly.
func admitQueensShieldPrimary(t *testing.T, main *Session, name string, connection uint64) (*Session, SelectedAccountRequest) {
	t.Helper()
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{id: name, role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID, lifetime: t.Context(), outbound: make(chan outboundBatch, 8)}
	main.server.Registry.register(session)
	t.Cleanup(session.retireSelectedAccountCore)
	if err := session.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := session.currentServiceToken()
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: connection}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := session.observeResourceJoin(t.Context(), request.Marshal()); err != nil {
		t.Fatal(err)
	}
	runCheckpointExpiryRequest(t, session, request)
	if session.selectedCore == nil || !session.selectedCoreOwned {
		t.Fatal("normal C03 did not construct an owned selected core")
	}
	return session, request
}

func queensShieldB1Fixture(t *testing.T) (map[string]any, []storySensorCommand) {
	t.Helper()
	data, err := os.ReadFile("testdata/queens-ransom-earned-shield-b1.json")
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(data)
	if hex.EncodeToString(hash[:]) != "790ecf59f38dce8aa3bfcf5b10d0f47bf66642c5d3e6221c315fe765d48a8a3b" {
		t.Fatal("independent source/native B1 fixture changed")
	}
	var fixture struct {
		Scope    map[string]any `json:"scope"`
		Commands []struct {
			Role           int                   `json:"role"`
			Registry       uint32                `json:"registry"`
			Name           string                `json:"name"`
			Family         int                   `json:"family"`
			TriggerEnabled *bool                 `json:"trigger_enabled"`
			Targets        []DeviceChannelTarget `json:"targets"`
		} `json:"commands"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Commands) != 7 {
		t.Fatal("B1 effect fixture lost unrelated commands")
	}
	commands := make([]storySensorCommand, 0, len(fixture.Commands))
	for _, row := range fixture.Commands {
		command := storySensorCommand{Role: row.Role, Registry: row.Registry, Name: row.Name, Family: row.Family, DeviceTargets: row.Targets}
		if row.TriggerEnabled != nil {
			command.State = TriggerInitialState{Enabled: *row.TriggerEnabled}
		}
		commands = append(commands, command)
	}
	return fixture.Scope, commands
}

func TestQueensRansomEarnedShieldMatchesWholePrivateB1Effect(t *testing.T) {
	snapshot, wanted := queensShieldB1Fixture(t)
	commands, err := queensRansomEffects(game.Command{Type: "encounter.activate", Objective: "ascend"}, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	// The original B1 trial retained a live enabled console. A fresh checkpoint
	// must additionally reconstruct that entity; all seven original motion,
	// power and trigger effects remain identical to the independent fixture.
	var originalEffects []storySensorCommand
	enables := 0
	for _, command := range commands {
		if command.Registry == queensRansomLower && command.Name == "pf_tower_elevator._object" && command.Family == 4 && command.State != nil {
			state, ok := command.State.(ObjectInitialState)
			if !ok || !state.Enabled || command.DeviceTargets != nil {
				t.Fatal("checkpoint enable changed console authority", command)
			}
			enables++
			continue
		}
		originalEffects = append(originalEffects, command)
	}
	if enables != 1 || !reflect.DeepEqual(originalEffects, wanted) {
		t.Fatal("earned ascent changed the original complete B1 effects", enables, originalEffects, wanted)
	}
}

func TestQueensRansomShieldOpeningRequiresOwnEarnedAscend(t *testing.T) {
	for _, test := range []struct {
		name, key string
		value     any
	}{
		{"wrong-phase", "phase", "lift"},
		{"uncleared-lower", "lowerCleared", false},
		{"unactivated-lift", "liftActivated", false},
		{"already-ascended", "ascended", true},
		{"completed", "completed", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			snapshot, wanted := queensShieldB1Fixture(t)
			snapshot[test.key] = test.value
			wanted[4].DeviceTargets[0].Target = 0
			commands, err := queensRansomEffects(game.Command{Type: "encounter.activate", Objective: "ascend"}, snapshot)
			if err != nil || !reflect.DeepEqual(commands, wanted) {
				t.Fatal("unearned ascent changed own shield or unrelated effects", err, commands, wanted)
			}
		})
	}
	t.Run("other-scene", func(t *testing.T) {
		snapshot, wanted := queensShieldB1Fixture(t)
		snapshot["scene"] = "terminus"
		commands, err := queensRansomEffects(game.Command{Type: "encounter.activate", Objective: "ascend"}, snapshot)
		if err != nil || !reflect.DeepEqual(commands, wanted[:4]) {
			t.Fatal("upper ascent changes old local devices", err, commands)
		}
	})
	t.Run("lift-interaction", func(t *testing.T) {
		snapshot, _ := queensShieldB1Fixture(t)
		commands, err := queensRansomEffects(game.Command{Type: "encounter.activate", Objective: "lift"}, snapshot)
		wanted := []storySensorCommand{queensRansomLift(true), {Role: 1, Registry: 0x253d3c66, Name: "o_gravlift_shield_controller", Family: 4, DeviceTargets: []DeviceChannelTarget{{Channel: 2, Target: 0}}}}
		if err != nil || !reflect.DeepEqual(commands, wanted) {
			t.Fatal("lift interaction prematurely opens shield", err, commands)
		}
	})
}
