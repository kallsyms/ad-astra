package bap

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

const roiTempleTorchRegistry uint32 = 0x2d745a7a

// Persisted ownership supplies availability at admission. Distinct native
// accepted-use messages are qualified separately in roi_iron_temple_use.go.
type roiTempleQuestAdmission struct {
	State db.ROITempleQuestState
}

func prepareROIIronTempleQuestAdmission(ctx context.Context, session *Session, core *selectedAccountCore) error {
	if core.Catalog != roiIronTempleCatalog || core.Role != SelectedAccountPrimaryStream {
		return nil
	}
	if session == nil || session.server == nil || session.server.Store == nil || core.Globals.Descriptor.Build != bapwire.ClientBuildOrbis56578 {
		return fmt.Errorf("native Temple admission lacks its store/build")
	}
	main := session.associatedMain()
	if main == nil {
		return errStoryStreamPending
	}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		return err
	}
	if character.RuntimeKeyHex != fmt.Sprintf("%016x", core.Join.Identity.CharacterKey) {
		return fmt.Errorf("native Temple admission selected character mismatch")
	}
	state, err := session.server.Store.ROITempleQuestState(ctx, account.ID, character.ID)
	if err != nil {
		return err
	}
	setActivityExtension(&core.extensions, &roiTempleQuestAdmission{State: state})
	return nil
}

func roiTempleTorchState(available, lit bool, revision int32) ObjectInitialState {
	mode := ObjectFilterRequireExternal // Null external reference closes use.
	if available {
		mode = ObjectFilterIntrinsicOnly // Preserve the authored distance/view checks.
	}
	return ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{Filter: &ObjectFilterArgument{
		Field0: mode, Field2: revision, Field3: lit,
	}}}}
}

func initializeROIIronTempleScene(core *selectedAccountCore, scene packageSceneDefinition) error {
	if core.Catalog != roiIronTempleCatalog || core.Role != SelectedAccountPrimaryStream || scene.MapBubble != 1 || scene.StateIndex != 0 {
		return nil
	}
	admission := getActivityExtension[roiTempleQuestAdmission](&core.extensions)
	var state db.ROITempleQuestState
	if admission != nil {
		state = admission.State
	}
	var annotations []namedSensorInitialState
	for index := range 3 {
		object := roiTempleTorchState(state.Active && !state.Lit[index], state.Lit[index], 1)
		annotations = append(annotations, namedSensorInitialState{Registry: "2d745a7a", Name: fmt.Sprintf("torch_%d_interactable", index+1), Family: 4, State: SensorInitialState{Object: &object}})
	}
	annotations = append(annotations, roiTempleNPCInitialAnnotations()...)
	return core.initializeMissionScene(scene, annotations, roiTempleDoorInitialCommands())
}

// An actual accepted-use C12 identifies both the distinct placed torch and its
// initiating player. Native F4 sensing is disabled in these installed objects.
// C06 still reconciles persisted state after normal admission/publication.
func (activity *activityInstance) roiIronTempleQuestInput(ctx context.Context, session *Session, request SelectedAccountRequest) error {
	if session == nil || session.server == nil || session.server.Store == nil ||
		session.closed.Load() || activity.selection != roiIronTempleSelection || activity.sockets[0] != session {
		return nil
	}
	if request.Kind == SAKind06 {
		return activity.reconcileROIIronTempleQuest(ctx, session)
	}
	if request.Kind != SAIncident {
		return nil
	}
	incident, err := DecodeStoryIncident(request.Body)
	if err != nil {
		return nil
	}
	use, err := decodeROITempleUse(incident)
	if err != nil {
		return nil
	}
	account, character, known := activity.ownerIdentity()
	if !known {
		return nil
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	admitted := core != nil && session.selectedCoreOwned && session.restorationSocket == 1 && request.ServiceToken == session.serviceToken &&
		core.Globals.Descriptor.Build == bapwire.ClientBuildOrbis56578 && core.Catalog == roiIronTempleCatalog &&
		core.Selection == roiIronTempleSelection && missionInteractionPlayerReady(core, wire) && wire.current.Index == 8 &&
		core.Load.Epoch == wire.sensorEpoch && core.combatAdmissionIdentity != ([32]byte{}) && session.resourceJoinGeneration != 0 &&
		use.ownedBy(core.Join.Identity.CharacterKey)
	var witness *db.ROITempleBrazierRequest
	if admitted {
		state := getActivityExtension[roiTempleQuestAdmission](&core.extensions)
		demand, published := activity.publishedObjectState(session, core, StorySensorKey{roiTempleTorchRegistry, 4, use.Slot})
		if state != nil && state.State.Active && published && roiTempleUseAuthority(demand) {
			witness = &db.ROITempleBrazierRequest{AccountID: account, CharacterID: character, InstanceID: activity.id,
				StepKey: state.State.StepKey, Slot: use.Slot, Generation: demand.Generation, Revision: demand.Arguments[0].Filter.Field2,
				PayloadSHA256: fmt.Sprintf("%x", sha256.Sum256(request.Body)), NativeUse: &db.ROITempleBrazierNativeUse{
					NativeEvent: use.NativeEvent, PublicHash: use.PublicHash, Serial: use.Header.Serial,
					SourceAdmission: fmt.Sprintf("%x", core.combatAdmissionIdentity), SourceJoin: session.resourceJoinGeneration,
				}}
		}
	}
	session.mu.Unlock()
	if witness == nil {
		return nil
	}
	changes, _, err := session.server.Store.RecordROITempleBrazier(ctx, *witness)
	if err != nil {
		return err
	}
	main := session.associatedMain()
	if main == nil || main.missionInstance() != activity {
		return errStoryStreamPending
	}
	if err := main.pushPersistedQuestMutation(ctx, character, changes); err != nil {
		return err
	}
	return activity.reconcileROIIronTempleQuest(ctx, session)
}

func (activity *activityInstance) reconcileROIIronTempleQuest(ctx context.Context, session *Session) error {
	if session == nil || session.server == nil || session.server.Store == nil || activity.selection != roiIronTempleSelection || activity.sockets[0] != session {
		return nil
	}
	account, character, known := activity.ownerIdentity()
	if !known {
		return nil
	}
	state, err := session.server.Store.ROITempleQuestState(ctx, account, character)
	if err != nil {
		return err
	}
	session.mu.Lock()
	core, wire := session.selectedCore, session.restorationWire()
	if core == nil || core.Catalog != roiIronTempleCatalog || !missionAdmittedPlayerReady(core, wire) || wire.current.Index != 8 {
		session.mu.Unlock()
		return nil
	}
	setActivityExtension(&core.extensions, &roiTempleQuestAdmission{State: state})
	var commands []storySensorCommand
	for index := range 3 {
		key := StorySensorKey{roiTempleTorchRegistry, 4, index + 9}
		current, published := activity.publishedObjectState(session, core, key)
		if !published || len(current.Arguments) != 1 || current.Arguments[0].Filter == nil {
			continue
		}
		filter := current.Arguments[0].Filter
		desired := roiTempleTorchState(state.Active && !state.Lit[index], state.Lit[index], filter.Field2)
		if *desired.Arguments[0].Filter == *filter {
			continue
		}
		if filter.Field2 == math.MaxInt32 {
			session.mu.Unlock()
			return fmt.Errorf("native Temple interaction revision exhausted")
		}
		desired.Generation = current.Generation
		desired.Arguments[0].Filter.Field2++
		commands = append(commands, storySensorCommand{Role: 1, Registry: roiTempleTorchRegistry, Name: fmt.Sprintf("torch_%d_interactable", index+1), Family: 4, State: desired})
	}
	join := session.resourceJoinGeneration
	session.mu.Unlock()
	if len(commands) == 0 {
		return nil
	}
	id := fmt.Sprintf("roi-temple/%s/%t/%t%t%t/%d", state.StepKey, state.Active, state.Lit[0], state.Lit[1], state.Lit[2], join)
	return activity.projectStoryCommands(ctx, id, commands)
}
