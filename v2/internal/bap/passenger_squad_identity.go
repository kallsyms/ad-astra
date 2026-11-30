package bap

import "slices"

// missionPassengerSquadBinding is a source declaration, never a population
// default. Generation0 and Unknown75=3 are independently observed for the
// declared F1s; Source names the retained native constructor/callback evidence.
type missionPassengerSquadBinding struct {
	Scene  int32
	Pilot  StorySensorKey
	Squads []StorySensorKey
	Source string
}

// This proves a passenger allocation, not an explicit F1 generation receive.
// Native carrier retirement does not retire its already unloaded passengers.
// Scope changes and another live carrier allocation invalidate it.
type nativePassengerSquadProof struct {
	Join                   uint64
	Epoch                  byte
	Scene                  int32
	Occurrence             uint64
	Seed                   uint64
	Pilot                  StorySensorKey
	PilotGeneration        uint32
	PassengerGeneration    uint32
	AcknowledgmentSequence uint32
	Source                 string
	IdentitySource         string
	AllocationEpoch        string
}

func (core *selectedAccountCore) squadIdentityProof(key StorySensorKey, demand SquadSensorState) (nativeSquadGeneration, bool) {
	if explicit, ok := core.squadGenerationProofs[key]; ok {
		return explicit, true
	}
	if receipt, ok := core.passengerSquadProofs[key]; ok && demand.Generation != nil && *demand.Generation == 0 && demand.Unknown75 == 3 {
		return nativeSquadGeneration{Generation: 0, AuthorityGeneration: 0, Source: receipt.IdentitySource}, true
	}
	return nativeSquadGeneration{}, false
}

// Caller holds Session.mu after validating the complete C06's ownership/epoch.
// Preview uses the ordinary actor admission logic in native order, so a later
// rejected/stale actor row cannot authorize an earlier F1 row in the batch.
func (session *Session) qualifyPassengerSquadBatch(core *selectedAccountCore, update StorySenseUpdate, simulated map[StorySensorKey]bool, authored map[StorySensorKey]int32) {
	activity := session.activity
	wire := session.restorationWire()
	adapter := core.activityAdapter()
	if activity == nil || adapter == nil || len(adapter.PassengerSquads) == 0 {
		return
	}
	if core.Role != SelectedAccountPrimaryStream || !session.selectedCoreOwned || session.restorationSocket != 1 || activity.sockets[0] != session ||
		activity.selection != core.Selection || !core.Published || core.PeerWithdrawn || core.PendingMissionSceneLoad != nil ||
		core.Load.GoalPhase != 0 || core.Publication.loadPending() || wire.current == nil || !wire.active || wire.pendingScene != nil ||
		wire.handoff && !wire.purgeReceived || core.Load.Epoch != wire.sensorEpoch || !missionPresentationPlayerReady(session, core, wire) {
		clear(core.passengerSquadProofs)
		return
	}
	for key, row := range core.passengerSquadWritten {
		if row.Core != core || row.Join != session.resourceJoinGeneration || row.Epoch != wire.sensorEpoch || row.Scene != wire.current.Index ||
			row.Occurrence != core.PhaseScenes.occurrence || row.Seed != core.MissionSeed {
			delete(core.passengerSquadWritten, key)
		}
	}
	// Retained receipts are allocation facts, scoped independently of the
	// generic native-F1 receiver proof. Fresh admission starts with no receipt.
	for key, proof := range core.passengerSquadProofs {
		valid := proof.Join == session.resourceJoinGeneration && proof.Epoch == wire.sensorEpoch && proof.Scene == wire.current.Index &&
			proof.Occurrence == core.PhaseScenes.occurrence && proof.Seed == core.MissionSeed
		pilot, ok := core.publishedPassengerPilot(proof.Pilot)
		if ok && pilot.Enabled && pilot.Generation != nil && *pilot.Generation != proof.PilotGeneration {
			valid = false
		}
		demand, owned := core.MissionAuthority[key].(SquadSensorState)
		valid = valid && owned && demand.passengerAllocationEpoch == proof.AllocationEpoch
		if !valid {
			delete(core.passengerSquadProofs, key)
		}
	}
	session.qualifyRetainedPassengerInitializers(core, update, simulated, authored)
	preview := core.prepareMissionCommands().core
	preview.freshActorSenseGenerations = nil
	published := map[StorySensorKey]missionSensorState{}
	bindings := map[StorySensorKey]missionPassengerSquadBinding{}
	for _, binding := range adapter.PassengerSquads {
		if binding.Scene != wire.current.Index || binding.Source == "" || !simulated[binding.Pilot] || authored[binding.Pilot] != binding.Scene {
			continue
		}
		pilot, ok := core.publishedPassengerPilot(binding.Pilot)
		if !ok || !pilot.Enabled || pilot.Generation == nil || *pilot.Generation == 0 || pilot.Passengers == nil || pilot.Passengers.Generation == 0 {
			continue
		}
		published[binding.Pilot] = pilot
		preview.MissionAuthority[binding.Pilot] = pilot
		bindings[binding.Pilot] = binding
	}
	filtered := update
	filtered.Records = slices.Clone(update.Records)
	for i, record := range update.Records {
		filtered.Records[i] = StorySenseRecord{}
		if _, ok := bindings[record.Sensor]; !ok || !simulated[record.Sensor] || record.LoadEpoch != wire.sensorEpoch {
			continue
		}
		demand := published[record.Sensor].(ActorSensorState)
		if !preview.admitActorSenseSequence(record, demand) {
			continue
		}
		preview.Senses[record.Sensor] = record
		preview.noteCommittedActorSense(record, i)
		filtered.Records[i] = record
	}
	accepted := preview.committedStrikeActorSenses(filtered, published)
	for position, record := range filtered.Records {
		record, fresh := accepted[committedActorSenseKey{record.Sensor, record.Sequence, position}]
		if !fresh {
			continue
		}
		pilot := published[record.Sensor].(ActorSensorState)
		generation, identity := record.NativeFields[0]
		passengerGeneration, cohort := record.NativeFields[5]
		ack, acknowledged := record.NativeFields[7]
		retired, hasRetired := record.NativeFields[10]
		if !identity || generation != uint64(*pilot.Generation) || !cohort || passengerGeneration != uint64(pilot.Passengers.Generation) ||
			!acknowledged || ack == 0 || !hasRetired || retired != 0 {
			continue
		}
		binding := bindings[record.Sensor]
		for _, reference := range pilot.Passengers.Squads {
			key := StorySensorKey{reference.Registry, int(reference.Family), int(reference.Index)}
			if key.Variant != 1 || !slices.Contains(binding.Squads, key) || !simulated[key] || authored[key] != binding.Scene {
				continue
			}
			demand, ok := core.publishedPassengerSquad(key)
			if !ok || demand.Generation == nil || *demand.Generation != 0 || demand.Unknown75 != 3 || demand.DesiredMemberCounts == nil ||
				!slices.ContainsFunc(*demand.DesiredMemberCounts, func(n int16) bool { return n > 0 }) {
				continue
			}
			if core.passengerSquadProofs == nil {
				core.passengerSquadProofs = map[StorySensorKey]nativePassengerSquadProof{}
			}
			proof := nativePassengerSquadProof{Join: session.resourceJoinGeneration, Epoch: wire.sensorEpoch, Scene: binding.Scene,
				Occurrence: core.PhaseScenes.occurrence, Seed: core.MissionSeed, Pilot: record.Sensor, PilotGeneration: *pilot.Generation,
				PassengerGeneration: pilot.Passengers.Generation, AcknowledgmentSequence: record.Sequence, Source: binding.Source,
				IdentitySource: "native_carrier_ack_and_published_passenger_vector", AllocationEpoch: demand.passengerAllocationEpoch}
			if prior, exists := core.passengerSquadProofs[key]; !exists || prior.PilotGeneration != proof.PilotGeneration || prior.PassengerGeneration != proof.PassengerGeneration {
				// Only the qualified new attached cohort can open its sequence
				// domain. Old/unallocated sparse rows never advance highwater.
				delete(core.Senses, key)
			}
			allocation := &earnedPassengerSquadAllocation{Epoch: demand.passengerAllocationEpoch, Seed: core.MissionSeed,
				Pilot: record.Sensor, PilotGeneration: *pilot.Generation, PassengerGeneration: pilot.Passengers.Generation,
				AcknowledgmentSequence: record.Sequence, Source: binding.Source}
			demand.passengerAllocation = allocation
			core.retainMissionSensorState(key, demand)
			core.passengerSquadProofs[key] = proof
		}
	}
}

// earnedPassengerSquadAllocation is server reconstruction provenance. It is
// not a native sensed state, wire field, or a transferred receiver proof.
// Only a current native carrier ACK plus its successfully written exact vector
// can create it. An initializer on another recipient can later bind that same
// retained allocation to the new receiver's own generation0 sequence domain.
type earnedPassengerSquadAllocation struct {
	Epoch                                string
	Seed                                 uint64
	Pilot                                StorySensorKey
	PilotGeneration, PassengerGeneration uint32
	AcknowledgmentSequence               uint32
	Source                               string
}

type passengerSquadWrittenAuthority struct {
	Core             *selectedAccountCore
	Join             uint64
	Epoch            byte
	Scene            int32
	Occurrence, Seed uint64
	Record           initialSensorRecord
	Squad            *SquadSensorState
	Pilot            *ActorSensorState
	Initializer      bool
}

type passengerSquadWrite struct {
	Core             *selectedAccountCore
	Join             uint64
	Epoch            byte
	Scene            int32
	Occurrence, Seed uint64
	Records          map[StorySensorKey]passengerSquadWrittenAuthority
}

func (core *selectedAccountCore) declaredPassengerSquad(key StorySensorKey) bool {
	adapter := core.activityAdapter()
	if adapter == nil {
		return false
	}
	for _, binding := range adapter.PassengerSquads {
		if slices.Contains(binding.Squads, key) {
			return true
		}
	}
	return false
}

func (core *selectedAccountCore) preservePassengerSquadAllocation(key StorySensorKey, state missionSensorState) missionSensorState {
	next, ok := state.(SquadSensorState)
	if !ok || !core.declaredPassengerSquad(key) {
		return state
	}
	old, _ := core.MissionAuthority[key].(SquadSensorState)
	if next.passengerAllocationEpoch == "" {
		next.passengerAllocationEpoch = old.passengerAllocationEpoch
	}
	if next.passengerAllocation == nil && old.passengerAllocation != nil && old.passengerAllocation.Epoch == next.passengerAllocationEpoch {
		next.passengerAllocation = old.passengerAllocation
	}
	return next
}

func (core *selectedAccountCore) needsPassengerSquadInitializer(key StorySensorKey, state SquadSensorState, scene int32) bool {
	if core.Role != SelectedAccountPrimaryStream || !core.declaredPassengerSquad(key) || state.Generation == nil || *state.Generation != 0 {
		return false
	}
	declaredScene := false
	for _, binding := range core.activityAdapter().PassengerSquads {
		declaredScene = declaredScene || binding.Scene == scene && slices.Contains(binding.Squads, key)
	}
	if !declaredScene {
		return false
	}
	written, ok := core.passengerSquadWritten[key]
	return !ok || written.Core != core || written.Epoch != core.Load.Epoch || written.Seed != core.MissionSeed ||
		written.Scene != scene || written.Occurrence != core.PhaseScenes.occurrence || !written.Initializer
}

// Authority-only prefix comparison also supports F2's sparse typed command
// state. All nonomitted bits must exactly equal the actual written record.
func passengerActorPrefixMatches(record initialSensorRecord, state ActorSensorState) bool {
	expected, err := state.record(false)
	if err != nil || expected.Bits < 3 || record.Bits < expected.Bits {
		return false
	}
	for bit := 1; bit < expected.Bits-1; bit++ {
		if bitAt(record.Data, bit) != bitAt(expected.Data, bit) {
			return false
		}
	}
	return true
}

func passengerWrittenActor(record initialSensorRecord, current ActorSensorState, previous *ActorSensorState) (ActorSensorState, bool) {
	// Optional actor slots are independently sparse; mandatory flags still must
	// match. An omitted generation/passenger vector can only retain an earlier
	// successful write from this exact recipient, never prepared authority.
	for mask := 0; mask < 16; mask++ {
		candidate := current
		if mask&1 == 0 {
			candidate.Generation = nil
		}
		if mask&2 == 0 {
			candidate.Route = nil
		}
		if mask&4 == 0 {
			candidate.Commands = nil
		}
		if mask&8 == 0 {
			candidate.Passengers = nil
		}
		if !passengerActorPrefixMatches(record, candidate) {
			continue
		}
		result := ActorSensorState{Enabled: candidate.Enabled, Generation: candidate.Generation, Passengers: candidate.Passengers}
		reset := bitAt(record.Data, 0) != 0
		if result.Generation == nil && !reset && previous != nil {
			result.Generation = previous.Generation
		}
		if result.Generation == nil {
			return ActorSensorState{}, false
		}
		if result.Passengers == nil && !reset && previous != nil && previous.Generation != nil && *previous.Generation == *result.Generation {
			result.Passengers = previous.Passengers
		}
		return result, true
	}
	return ActorSensorState{}, false
}

func passengerInitializerIdentity(record initialSensorRecord, state SquadSensorState) bool {
	expected, err := state.record(false)
	if err != nil || !sensorPublicationAuthorityMatches(record, state) {
		return false
	}
	reader := newBubbleReader(record.Data)
	reader.Position = expected.Bits - 1
	if !reader.bit() {
		return false
	}
	reader.bit() // Native wrapper flag.
	sensedReset, sensedPresent := reader.bit(), reader.bit()
	if !sensedReset || !sensedPresent {
		return false
	}
	fields, err := scanSelectedSchemaState(reader, 0x80800357, -1, 0, true)
	if err != nil {
		return false
	}
	values := senseSchemaFields(fields)
	generation, present := values[0]
	sequence := reader.u(32)
	return present && generation.Value == 0 && sequence == 0 && reader.err == nil && reader.Position == record.Bits
}

// Caller holds Session.mu at the common serialized writer's capture point.
func (session *Session) capturePassengerSquadWrite(messages []outboundMessage) *passengerSquadWrite {
	core := session.selectedCore
	wire := session.restorationWire()
	if core == nil || core.Role != SelectedAccountPrimaryStream || wire.current == nil || core.activityAdapter() == nil {
		return nil
	}
	keys := map[StorySensorKey]bool{}
	for _, binding := range core.activityAdapter().PassengerSquads {
		if binding.Scene != wire.current.Index {
			continue
		}
		keys[binding.Pilot] = true
		for _, key := range binding.Squads {
			keys[key] = true
		}
	}
	snapshot := captureSensorPublicationSnapshot(messages, session.serviceToken, wire.sensorEpoch, keys)
	if snapshot == nil {
		return nil
	}
	receipt := &passengerSquadWrite{Core: core, Join: session.resourceJoinGeneration, Epoch: wire.sensorEpoch, Scene: wire.current.Index,
		Occurrence: core.PhaseScenes.occurrence, Seed: core.MissionSeed, Records: map[StorySensorKey]passengerSquadWrittenAuthority{}}
	for key, record := range snapshot.Records {
		row := passengerSquadWrittenAuthority{Core: core, Join: receipt.Join, Epoch: receipt.Epoch, Scene: receipt.Scene, Occurrence: receipt.Occurrence, Seed: receipt.Seed, Record: record}
		switch state := core.MissionAuthority[key].(type) {
		case SquadSensorState:
			if sensorPublicationAuthorityMatches(record, state) {
				copy := state
				row.Squad = &copy
				row.Initializer = passengerInitializerIdentity(record, state)
			}
		case ActorSensorState:
			previous := core.passengerSquadWritten[key]
			if previous.Core != core || previous.Join != receipt.Join || previous.Epoch != receipt.Epoch || previous.Scene != receipt.Scene {
				previous.Pilot = nil
			}
			if actual, ok := passengerWrittenActor(record, state, previous.Pilot); ok {
				row.Pilot = &actual
			}
		}
		receipt.Records[key] = row // Absent/unsupported later rows revoke old credit.
	}
	return receipt
}

// Only this successful whole-write hook installs publication evidence.
func (session *Session) commitPassengerSquadWrite(core *selectedAccountCore, receipt *passengerSquadWrite) {
	if receipt == nil || receipt.Core != core || session.selectedCore != core || session.resourceJoinGeneration != receipt.Join {
		return
	}
	wire := session.restorationWire()
	if wire.current == nil || wire.current.Index != receipt.Scene || wire.sensorEpoch != receipt.Epoch || core.MissionSeed != receipt.Seed || core.PhaseScenes.occurrence != receipt.Occurrence {
		return
	}
	if core.passengerSquadWritten == nil {
		core.passengerSquadWritten = map[StorySensorKey]passengerSquadWrittenAuthority{}
	}
	for key, row := range receipt.Records {
		// A later authority delta does not unsend this recipient's initializer.
		if prior := core.passengerSquadWritten[key]; prior.Core == row.Core && prior.Join == row.Join && prior.Epoch == row.Epoch && prior.Scene == row.Scene && prior.Occurrence == row.Occurrence && prior.Seed == row.Seed && prior.Initializer {
			row.Initializer = true
		}
		core.passengerSquadWritten[key] = row
	}
}

func (core *selectedAccountCore) publishedPassengerSquad(key StorySensorKey) (SquadSensorState, bool) {
	row, ok := core.passengerSquadWritten[key]
	current, owned := core.MissionAuthority[key].(SquadSensorState)
	if !ok || !owned || row.Core != core || row.Epoch != core.Load.Epoch || row.Seed != core.MissionSeed || row.Occurrence != core.PhaseScenes.occurrence || row.Squad == nil || !sensorPublicationAuthorityMatches(row.Record, current) {
		return SquadSensorState{}, false
	}
	return current, true
}
func (core *selectedAccountCore) publishedPassengerPilot(key StorySensorKey) (ActorSensorState, bool) {
	row, ok := core.passengerSquadWritten[key]
	current, owned := core.MissionAuthority[key].(ActorSensorState)
	if !ok || !owned || row.Core != core || row.Epoch != core.Load.Epoch || row.Seed != core.MissionSeed || row.Occurrence != core.PhaseScenes.occurrence || row.Pilot == nil || row.Pilot.Generation == nil || current.Generation == nil || *row.Pilot.Generation != *current.Generation ||
		row.Pilot.Enabled != current.Enabled || !samePassengerVector(row.Pilot.Passengers, current.Passengers) {
		return ActorSensorState{}, false
	}
	return *row.Pilot, true
}
func samePassengerVector(a, b *ActorPassengerState) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Generation == b.Generation && slices.Equal(a.Squads, b.Squads)
}

func (session *Session) qualifyRetainedPassengerInitializers(core *selectedAccountCore, update StorySenseUpdate, simulated map[StorySensorKey]bool, authored map[StorySensorKey]int32) {
	wire := session.restorationWire()
	for _, record := range update.Records {
		if record.Sensor.Variant != 1 || record.Sequence == 0 || !simulated[record.Sensor] || record.LoadEpoch != wire.sensorEpoch || authored[record.Sensor] != wire.current.Index {
			continue
		}
		observed, valid := record.SquadState()
		if !valid || observed.ConsumedByTemplate == nil || observed.Generation != nil && *observed.Generation != 0 {
			continue
		}
		state, published := core.publishedPassengerSquad(record.Sensor)
		allocation := state.passengerAllocation
		row := core.passengerSquadWritten[record.Sensor]
		if !published || !row.Initializer || row.Core != core || row.Join != session.resourceJoinGeneration || row.Epoch != wire.sensorEpoch ||
			row.Scene != wire.current.Index || row.Occurrence != core.PhaseScenes.occurrence || allocation == nil || allocation.Seed != core.MissionSeed ||
			allocation.Epoch == "" || allocation.Epoch != state.passengerAllocationEpoch || state.Generation == nil || *state.Generation != 0 || state.Unknown75 != 3 {
			continue
		}
		if core.passengerSquadProofs == nil {
			core.passengerSquadProofs = map[StorySensorKey]nativePassengerSquadProof{}
		}
		if _, exists := core.passengerSquadProofs[record.Sensor]; exists {
			continue
		}
		core.passengerSquadProofs[record.Sensor] = nativePassengerSquadProof{Join: session.resourceJoinGeneration, Epoch: wire.sensorEpoch,
			Scene: wire.current.Index, Occurrence: core.PhaseScenes.occurrence, Seed: core.MissionSeed, Pilot: allocation.Pilot,
			PilotGeneration: allocation.PilotGeneration, PassengerGeneration: allocation.PassengerGeneration,
			AcknowledgmentSequence: allocation.AcknowledgmentSequence, Source: allocation.Source, AllocationEpoch: allocation.Epoch,
			IdentitySource: "written_new_recipient_initializer_for_retained_native_attachment"}
	}
}
