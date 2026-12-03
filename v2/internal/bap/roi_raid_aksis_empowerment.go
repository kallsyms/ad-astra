package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidAksisEmpoweredPlayer struct {
	ID          string  `json:"id"`
	Life        float64 `json:"life"`
	Admission   string  `json:"admission"`
	Participant string  `json:"participant"`
}

type roiRaidAksisEmpowermentAssignment struct {
	Revision int                           `json:"revision"`
	Epoch    float64                       `json:"epoch"`
	Status   string                        `json:"status"`
	Players  []roiRaidAksisEmpoweredPlayer `json:"players"`
}

type roiRaidAksisEmpowermentPublication struct {
	Assignment roiRaidAksisEmpowermentAssignment
	DeliveryID string
	Bindings   []roiRaidPlayerProbeBinding
	Filter     ObjectFilterState
}

type roiRaidAksisEmpowermentGuard struct{ bindings []roiRaidPlayerProbeBinding }

func (guard roiRaidAksisEmpowermentGuard) validateStoryPublication(source *Session, core *selectedAccountCore) error {
	for _, binding := range guard.bindings {
		if err := binding.publicationGuard().validateStoryPublication(source, core); err != nil {
			return err
		}
	}
	return nil
}

func roiRaidAksisEmpowermentRevision(name string) (int, bool) {
	value, found := strings.CutPrefix(name, "aksis-empowerment-")
	revision, err := strconv.Atoi(value)
	return revision, found && err == nil && revision >= 1 && revision <= 15 && value == strconv.Itoa(revision)
}

func roiRaidAksisAssignment(state map[string]any, revision int) (roiRaidAksisEmpowermentAssignment, error) {
	aksis, _ := state["aksis"].(map[string]any)
	assignments, _ := aksis["empowermentAssignments"].(map[string]any)
	var result roiRaidAksisEmpowermentAssignment
	encoded, err := json.Marshal(assignments[strconv.Itoa(revision)])
	if err == nil {
		err = json.Unmarshal(encoded, &result)
	}
	if err != nil || result.Revision != revision || result.Epoch != state["sceneEpoch"] || len(result.Players) < 1 || len(result.Players) > 3 {
		return result, fmt.Errorf("aksis empowerment lacks its prepared assignment")
	}
	return result, nil
}

// Both native effects use the same frozen selected lives. Holder54 supplies
// charge_primed, which the real back interaction requires; holder55 supplies
// guardian_boost. Their original script assignment is unrecovered. Joining
// both to up to three distinct current Guardians is explicit normal-mode policy.
// Retail solo Aksis rules out a three-player minimum; the source filter itself
// accepts the exact selected references without imposing that minimum.
func roiRaidAksisEmpowermentNativeCommands(filter ObjectFilterState) []storySensorCommand {
	var commands []storySensorCommand
	for _, effect := range []struct {
		Filter string
		Index  int16
		Holder string
	}{
		{"of_charge_primed", 200, "ho_charge_normal_mode"},
		{"of_boost_filter", 201, "ho_boost_applier"},
	} {
		reference := nullSensorReference()
		if len(filter.Predicates) != 0 {
			reference = SensorReference{roiRaidAksisRegistry, 33, effect.Index}
		}
		commands = append(commands,
			primarySensorCommand(roiRaidAksisRegistry, effect.Filter, 33, filter),
			primarySensorCommand(roiRaidAksisRegistry, effect.Holder, 24, HolderSensorState{Filter: reference}))
	}
	return commands
}

func roiRaidAksisEmpowermentWithdrawal() []storySensorCommand {
	return roiRaidAksisEmpowermentNativeCommands(ObjectFilterState{})
}

func (activity *activityInstance) prepareROIRaidAksisEmpowerment(state map[string]any, assignment roiRaidAksisEmpowermentAssignment, deliveryID string) (roiRaidAksisEmpowermentPublication, []storySensorCommand, error) {
	publication := roiRaidAksisEmpowermentPublication{Assignment: assignment, DeliveryID: deliveryID}
	var commands []storySensorCommand
	source := activity.sockets[0]
	_, phase, _ := roiRaidPhase("guard-boss")
	if source == nil || !activity.roiRaidReporterCurrent(source, SelectedAccountRequest{ServiceToken: source.currentServiceToken()}, phase) {
		return publication, nil, fmt.Errorf("aksis empowerment source scene is not currently admitted")
	}
	seenPlayers := make(map[string]bool)
	seenReferences := make(map[SensorReference]bool)
	for _, target := range assignment.Players {
		if seenPlayers[target.ID] || len(target.ID) != 16 || len(target.Admission) != 64 || target.Participant == "" || target.Life <= 0 {
			return publication, nil, fmt.Errorf("aksis empowerment target identity is invalid")
		}
		seenPlayers[target.ID] = true
		var selected *activityInstance
		for _, member := range activity.missionParticipants() {
			if member.owner != target.Participant {
				continue
			}
			id, life, current := member.roiRaidCurrentPlayer(member.sockets[0], state)
			if !current || id != target.ID || life != target.Life || selected != nil {
				return publication, nil, fmt.Errorf("aksis empowerment target lost its prepared native life")
			}
			selected = member
		}
		if selected == nil {
			return publication, nil, fmt.Errorf("aksis empowerment target is no longer admitted")
		}
		character, err := strconv.ParseUint(target.ID, 16, 64)
		if err != nil || character == 0 {
			return publication, nil, fmt.Errorf("aksis empowerment target has no native character identity")
		}
		binding, playerCommand, qualified, err := activity.prepareROIRaidPlayerProbe(source, character, state, deliveryID)
		if err != nil {
			return publication, nil, err
		}
		if !qualified || binding.Player != target.ID || binding.Life != target.Life ||
			binding.TargetAdmission != target.Admission || seenReferences[binding.Reference] {
			return publication, nil, fmt.Errorf("aksis empowerment source lacks a unique prepared player binding")
		}
		seenReferences[binding.Reference] = true
		publication.Bindings = append(publication.Bindings, binding)
		publication.Filter.Predicates = append(publication.Filter.Predicates,
			PlayerSensorReferenceFilterPredicate{Player: binding.Reference})
		if playerCommand != nil {
			commands = append(commands, *playerCommand)
		}
	}
	return publication, commands, nil
}

func (activity *activityInstance) roiRaidAksisEmpowermentCommands(command game.Command, state map[string]any) ([]storySensorCommand, bool, error) {
	if prune := getActivityExtension[roiRaidAksisPermissionPrune](&activity.extensions); prune != nil && !prune.Projecting {
		// A newly earned durable command takes precedence over an uncommitted
		// removal-only maintenance plan. It contains no cold F12 writes and
		// cannot have granted a new owner. Retire it before the ordinary outbox
		// prepares its own frozen plan, without taking a nested Snapshot.
		activity.retireMissionPublication(prune.ID, roiRaidAksisPermissionKey)
		clearActivityExtension[roiRaidAksisPermissionPrune](&activity.extensions)
	}
	if command.Type == "encounter.activate" && command.Objective == "raid-player-lost" && state["phase"] == "guard-boss" {
		id := command.Type + "/" + command.Objective + "/" + command.ID
		commands, _, _, err := activity.prepareROIRaidAksisPermissionPrune(state, id)
		return commands, true, err
	}
	revision, recognized := roiRaidAksisEmpowermentRevision(command.Objective)
	if command.Type != "encounter.activate" || !recognized {
		return nil, false, nil
	}
	assignment, err := roiRaidAksisAssignment(state, revision)
	if err != nil {
		return nil, true, err
	}
	if assignment.Status == "cancelled" || state["interrupted"] == true {
		return nil, true, nil
	}
	if state["phase"] != "guard-boss" || assignment.Status != "prepared" {
		return nil, true, fmt.Errorf("aksis empowerment is outside its prepared final phase")
	}
	deliveryID := command.Type + "/" + command.Objective + "/" + command.ID
	publication, commands, err := activity.prepareROIRaidAksisEmpowerment(state, assignment, deliveryID)
	if err != nil {
		return nil, true, err
	}
	guard := roiRaidAksisEmpowermentGuard{bindings: publication.Bindings}
	boost := roiRaidAksisEmpowermentNativeCommands(publication.Filter)
	for index := range boost {
		boost[index].PublicationGuard = guard
	}
	setActivityExtension(&activity.extensions, &publication)
	return append(commands, boost...), true, nil
}

// This runs after the shared outbox is completely acknowledged by every
// participant. One recipient's successful write cannot assign shared ownership.
// A cancelled/replaced life cannot borrow a previously published target filter.
func (activity *activityInstance) roiRaidAksisPostDelivery(ctx context.Context) error {
	// Sensor writes can finish inside the runtime's locked command drain.
	// The outer activity drain invokes this again after releasing that lock.
	if activity.game == nil || activity.projectingCommands {
		return nil
	}
	if err := activity.roiRaidAksisPillarPostDelivery(ctx); err != nil {
		return err
	}
	snapshot := activity.game.Snapshot()
	state := snapshot.State
	if err := activity.reconcileROIRaidAksisPermissions(ctx, state, len(snapshot.Pending) != 0); err != nil {
		return err
	}
	if len(snapshot.Pending) != 0 || state["phase"] != "guard-boss" || state["interrupted"] == true || state["completed"] == true {
		return nil
	}
	aksis, _ := state["aksis"].(map[string]any)
	current, _ := aksis["empowermentRevision"].(float64)
	if current < 0 || current >= 15 || current != float64(int(current)) {
		return nil
	}
	assignment, err := roiRaidAksisAssignment(state, int(current)+1)
	if err != nil || assignment.Status != "prepared" {
		return nil
	}
	participants := activity.missionParticipants()
	if len(participants) == 0 {
		return nil
	}
	var filter ObjectFilterState
	for _, member := range participants {
		publication := getActivityExtension[roiRaidAksisEmpowermentPublication](&member.extensions)
		if publication == nil || !reflect.DeepEqual(publication.Assignment, assignment) ||
			!member.storyApplied[publication.DeliveryID] || len(publication.Bindings) != len(assignment.Players) {
			return nil
		}
		if len(filter.Predicates) == 0 {
			filter = publication.Filter
		} else if !reflect.DeepEqual(publication.Filter, filter) {
			return nil
		}
		session := member.sockets[0]
		if session == nil || session.closed.Load() {
			return nil
		}
		for _, binding := range publication.Bindings {
			if !member.publishedROIRaidPlayerProbe(session, binding, state) {
				return nil
			}
		}
		session.mu.Lock()
		core := session.selectedCore
		published := core != nil && core.Published && core.ClientSceneInitialized
		if published {
			for _, pair := range [][2]int{{200, 54}, {201, 55}} {
				actualFilter := member.publishedStrikeCaptureAuthority(session, core, StorySensorKey{roiRaidAksisRegistry, 33, pair[0]})
				actualHolder := member.publishedStrikeCaptureAuthority(session, core, StorySensorKey{roiRaidAksisRegistry, 24, pair[1]})
				wanted := HolderSensorState{Filter: SensorReference{roiRaidAksisRegistry, 33, int16(pair[0])}}
				published = published && reflect.DeepEqual(actualFilter, filter) && reflect.DeepEqual(actualHolder, wanted)
			}
		}
		session.mu.Unlock()
		if !published {
			return nil
		}
	}
	return activity.game.Dispatch(ctx, game.Event{
		ID: fmt.Sprintf("roi/aksis/empowerment/%v/%d/delivered", assignment.Epoch, assignment.Revision), Type: "roi.aksis.empowered",
		Data: map[string]any{"epoch": assignment.Epoch, "source": fmt.Sprintf("aksis/empowerment/%d", assignment.Revision),
			"generation": assignment.Revision, "sequence": assignment.Revision, "atUnixMilli": time.Now().UnixMilli(),
			"revision": assignment.Revision, "players": assignment.Players, "nativePublished": true},
	})
}
