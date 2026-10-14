package bap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func shrineOryxRecordedCoreRequests(t *testing.T, primary *Session) map[string]SelectedAccountRequest {
	t.Helper()
	raw, err := os.ReadFile("testdata/shrine-oryx-core-terminal.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "2fec8e00f5f05f4621a549380364e728f7bec48e94d95cfc372422be93cd67f4" {
		t.Fatal("immutable actual core fixture changed")
	}
	var fixture struct {
		Rows []struct {
			Role string
			Kind SelectedAccountKind
			Hex  string `json:"inner_hex"`
			SHA  string `json:"inner_sha256"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Rows) != 3 {
		t.Fatal("incomplete actual core fixture", err)
	}
	requests := map[string]SelectedAccountRequest{}
	for _, row := range fixture.Rows {
		body, err := hex.DecodeString(row.Hex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != row.SHA {
			t.Fatal("complete actual core body changed", row.Role, err)
		}
		if row.Role == "terminal" && primary != nil {
			// Rebase only the two selected-player keys to the authenticated
			// fixture lease. All native class, serial, map and tail bits remain.
			bits := ""
			for _, value := range body {
				bits += fmt.Sprintf("%08b", value)
			}
			captured := fmt.Sprintf("%064b", uint64(0x2000000011f35ec8))
			if strings.Count(bits, captured) != 2 {
				t.Fatal("selected subject/attacker keys are not unique")
			}
			bits = strings.ReplaceAll(bits, captured, fmt.Sprintf("%064b", primary.selectedCore.Join.Identity.CharacterKey))
			for i := range body {
				value, err := strconv.ParseUint(bits[8*i:8*i+8], 2, 8)
				if err != nil {
					t.Fatal(err)
				}
				body[i] = byte(value)
			}
		}
		requests[row.Role] = SelectedAccountRequest{Kind: row.Kind, Body: body}
		if primary != nil {
			requests[row.Role] = NewSelectedAccountRequest(primary.serviceToken, row.Kind, body, 0)
		}
	}
	return requests
}

func TestShrineOryxCoreTerminalActualClassAndRemoval(t *testing.T) {
	requests := shrineOryxRecordedCoreRequests(t, nil)
	incident, err := DecodeStoryIncident(requests["terminal"].Body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || !theDreadnaughtBareObjectTerminal(incident, report) || report.Context.Header.Serial != 950377961 ||
		report.Context.Header.Subject.Key != 0x2000000011f35ec8 || authoredStrikeObjectDestructionReport(incident, report) {
		t.Fatal("actual bare-object class acquired a named object identity", report, err)
	}
	for _, role := range []string{"birth", "removal"} {
		batch, err := DecodeStorySense(requests[role].Body)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, record := range batch.Records {
			if record.Sensor != shrineOryxCoreKey {
				continue
			}
			found++
			object, valid := record.ObjectState()
			bound, getter := object.BoundEntity()
			if !valid || object.Generation != 1 || object.HasLiveEntity != (role == "birth") || !getter || bound.HasParent || bound.ParentCharacterKey != 0 {
				t.Fatal("actual current core allocation/getter changed", role, record)
			}
		}
		if found != 1 {
			t.Fatal("actual core is not unique", role)
		}
	}
}

func shrineOryxCoreHandlerInput(t *testing.T, primary *Session, request SelectedAccountRequest) {
	t.Helper()
	err := primary.handleGeneratedStory(primary.lifetime, request)
	if err == nil {
		return
	}
	state := primary.activity.game.Snapshot()
	// The leased protocol fixture does not initialize character progression.
	// Its exact ordinary award guard leaves the real once-only command pending;
	// the separately owned central fixture validates actual DB awards.
	if err.Error() == "mission progression world level baseline unavailable" && state.State["completed"] == true &&
		len(state.Pending) == 1 && state.Pending[0].Type == "activity.complete" {
		return
	}
	if err.Error() == "destination observation outside current authored resource scope" &&
		primary.restorationWire().current.Index != 72 && state.State["completed"] != true {
		return // The deliberate foreign-current control hit its ordinary guard.
	}
	t.Fatal(err)
}

func TestShrineOryxCoreTerminalThroughNormalHandler(t *testing.T) {
	for _, scenario := range []string{"actual ordered", "no live", "removal alone", "terminal alone", "removal first", "before Sardok", "rejected before boss replay", "Ready only", "publication pending", "foreign current", "disabled authority", "wrong generation", "foreign retained join", "foreign runtime owner", "copied replacement", "new join", "Resume", "missing getter", "duplicate getter", "rejected then ready replay", "rejected pending drain replay"} {
		t.Run(scenario, func(t *testing.T) {
			trial := newShrineCoreWitnessTrial(t)
			primary, activity := trial.primary, trial.activity
			requests := shrineOryxRecordedCoreRequests(t, primary)
			if scenario != "no live" {
				shrineOryxCoreHandlerInput(t, primary, requests["birth"])
			}
			if scenario != "before Sardok" && scenario != "rejected before boss replay" {
				trial.defeatSardok(t)
			}
			core := primary.selectedCore
			switch scenario {
			case "Ready only", "rejected then ready replay":
				core.Story.Started = false
			case "publication pending", "rejected pending drain replay":
				core.MissionPublishing = true
			case "foreign current":
				primary.restorationWire().current.Index = 88
			case "disabled authority":
				demand := core.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
				demand.Enabled = false
				core.MissionAuthority[shrineOryxCoreKey] = demand
			case "wrong generation":
				demand := core.MissionAuthority[shrineOryxCoreKey].(ObjectInitialState)
				demand.Generation++
				core.MissionAuthority[shrineOryxCoreKey] = demand
			case "foreign retained join":
				primary.resourceJoin.Identity.CharacterKey++
			case "foreign runtime owner":
				activity.owner = "foreign-owner"
			case "removal first":
				shrineOryxCoreHandlerInput(t, primary, requests["removal"])
			}
			if scenario == "rejected pending drain replay" {
				ordinary := activity.policy.Mission.Input
				failure := errors.New("ordinary pending write failed")
				input := shrineOryxCoreTerminalInput(func(context.Context, *activityInstance, *Session, SelectedAccountRequest) error { return failure })
				if err := input(t.Context(), activity, primary, requests["terminal"]); !errors.Is(err, failure) {
					t.Fatal("ordinary failure was lost", err)
				}
				core.MissionPublishing = false
				if err := ordinary(t.Context(), activity, primary, requests["terminal"]); err != nil {
					t.Fatal(err)
				}
			} else if scenario != "removal alone" {
				shrineOryxCoreHandlerInput(t, primary, requests["terminal"])
			}
			if scenario == "rejected then ready replay" {
				core.Story.Started = true
				shrineOryxCoreHandlerInput(t, primary, requests["terminal"])
			}
			if scenario == "rejected before boss replay" {
				trial.defeatSardok(t)
				shrineOryxCoreHandlerInput(t, primary, requests["terminal"])
			}
			switch scenario {
			case "copied replacement":
				copy := *core
				primary.selectedCore = &copy
			case "new join":
				primary.resourceJoinGeneration++
			case "Resume":
				if err := activity.policy.Mission.Resume(t.Context(), activity, "terminal-before-Resume"); err != nil {
					t.Fatal(err)
				}
			case "missing getter", "duplicate getter":
				batch, err := DecodeStorySense(requests["removal"].Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, record := range batch.Records {
					if record.Sensor != shrineOryxCoreKey {
						continue
					}
					if scenario == "missing getter" {
						record.Values = nil
					} else {
						record.Values = append(record.Values, record.Values...)
					}
					body := carryRecoverySenseBatch(record)
					shrineOryxCoreHandlerInput(t, primary, NewSelectedAccountRequest(primary.serviceToken, SAKind06, body, 0))
				}
			}
			if scenario != "terminal alone" {
				shrineOryxCoreHandlerInput(t, primary, requests["removal"])
			}
			state := activity.game.Snapshot().State
			want := scenario == "actual ordered"
			if (state["completed"] == true) != want {
				t.Fatal("wrong actual terminal correlation", state)
			}
			if want {
				pending := activity.game.Snapshot().Pending
				if len(pending) != 1 || pending[0].Type != "activity.complete" {
					t.Fatal("normal completion did not reach the existing DB guard", pending)
				}
				revision := activity.game.Snapshot().Revision
				shrineOryxCoreHandlerInput(t, primary, requests["terminal"])
				shrineOryxCoreHandlerInput(t, primary, requests["removal"])
				if activity.game.Snapshot().Revision != revision {
					t.Fatal("duplicate native pair emitted another completion")
				}
			}
		})
	}
}
