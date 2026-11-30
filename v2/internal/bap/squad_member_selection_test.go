package bap

import (
	"bytes"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestSquadMemberSelectionMatchesNativeSchemaAndSurvivesRetarget(t *testing.T) {
	t.Parallel()
	// Independent 1.24 schema export: 8080071e optional field4 contains
	// 808015e1, four byte enums with bias1 and widths2/2/2/3.
	selection := SquadMemberSelection{CandidateSet: 1}
	state := SquadSensorState{MemberSelection: &selection}
	var actual SchemaBitWriter
	if err := state.write(&actual); err != nil {
		t.Fatal(err)
	}
	expected, err := (bapwire.SchemaRecord{Schema: 0x8080071e, Fields: bapwire.SchemaFields{
		4:  {Fields: bapwire.SchemaFields{0: {Scalar: 2}, 1: {Scalar: 1}, 2: {Scalar: 1}, 3: {Scalar: 1}}},
		15: {Scalar: 1}, 16: {Scalar: 1},
	}}).Marshal()
	if err != nil || !bytes.Equal(actual.Bytes(), expected) {
		t.Fatalf("member selection differs from native schema: %x != %x: %v", actual.Bytes(), expected, err)
	}
	core := &selectedAccountCore{}
	key := StorySensorKey{crotasEndFinaleRegistry, 1, 31}
	if _, _, err := core.applyMissionSensorCommand(key, state, true, 1); err != nil {
		t.Fatal(err)
	}
	if _, _, err := core.applyMissionSensorCommand(key, SquadSensorState{ObjectiveAttachment: resourcePointer(int32(5))}, false, 2); err != nil {
		t.Fatal(err)
	}
	retained := core.MissionAuthority[key].(SquadSensorState)
	if retained.MemberSelection == nil || *retained.MemberSelection != selection {
		t.Fatal("route delta lost the selected native candidate set")
	}
	state.MemberSelection = &SquadMemberSelection{CandidateSet: 3}
	if err := state.write(&SchemaBitWriter{}); err == nil {
		t.Fatal("accepted nonexistent fourth candidate array")
	}
}

func TestCrotaHardFollowupSelectsAuthoredWizardWithoutChangingGatekeeper(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"crotas-end", "crotas-end-hard"} {
		a := &activityInstance{kind: kind}
		for _, name := range []string{"finale-spawn-31", "finale-spawn-32", "finale-spawn-37"} {
			commands, ok, err := a.crotasEndFinaleCommands(name)
			if err != nil || !ok || len(commands) != 1 {
				t.Fatal(kind, name, err)
			}
			state := commands[0].State.(SquadSensorState)
			wizard := kind == "crotas-end-hard" && name != "finale-spawn-37"
			if wizard && (state.MemberSelection == nil || state.MemberSelection.CandidateSet != 1) {
				t.Fatal("Hard follow-up would spawn the normal Knight", name)
			}
			if !wizard && ((name == "finale-spawn-37" && state.MemberSelection != nil) ||
				(name != "finale-spawn-37" && (state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0))) {
				t.Fatal("normal Knight or Gatekeeper was replaced", kind, name)
			}
		}
	}
}
