package bap

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
)

// These two world prefabs have independent source-volume bindings and repeated
// hardware monitor-entry -> F1 demand brackets. This is a bounded reconstruction
// of their producer, not a name-based ambush scheduler. The respawn timers are
// deliberately outside this policy: their original producer remains unresolved.
type publicMonitorAmbushBinding struct {
	Name, DefinitionTag, DefinitionSHA256 string
	ObjectiveName, ObjectiveConfigSHA256  string
	MonitorName                           string
	MonitorConfigTag, MonitorConfigSHA256 string
	Squad, Objective, Monitor             StorySensorKey
	Increment                             []int16
}

var steppesMonitorAmbushBindings = []publicMonitorAmbushBinding{
	{
		Name: "amb_ambush_comms01._squad[0]", DefinitionTag: "80ccab05",
		DefinitionSHA256:      "9fc666f31fe0dbbff02a59ed2a9dc820575cb06690993f778deb155f471b587f",
		ObjectiveName:         "amb_ambush_comms01._objective",
		ObjectiveConfigSHA256: "1c5592e2f3beec3f76399a76e75d7e478b449aa12643cd7578a66446606b2d0c",
		MonitorName:           "amb_ambush_comms01._player_monitor",
		MonitorConfigTag:      "80ccaa75", MonitorConfigSHA256: "b576c60085227d7cfdaa7feba25a32e911d6115b3b80af8a59b7543882006a15",
		Squad: StorySensorKey{0xd7f68da0, 1, 30}, Objective: StorySensorKey{0xd7f68da0, 3, 31},
		Monitor: StorySensorKey{0xd7f68da0, 28, 63}, Increment: []int16{1, 2},
	},
	{
		Name: "amb_ambush_cablehive01._squad[0]", DefinitionTag: "80ccab0e",
		DefinitionSHA256:      "4e6fa6ad76593a60811391546329a6a67634e143b91e028d23d36aaa1533d515",
		ObjectiveName:         "amb_ambush_cablehive01._objective",
		ObjectiveConfigSHA256: "4997138849798a227ad7cbc4a124c3c2f3c989f24b6549eda1246e53fe16e1c7",
		MonitorName:           "amb_ambush_cablehive01._player_monitor",
		MonitorConfigTag:      "80ccaa74", MonitorConfigSHA256: "b8449b54d3052d51333c9b0792c92a662dd2e4ce75f31814ea0e80b8c2f68c81",
		Squad: StorySensorKey{0xd7f68da0, 1, 46}, Objective: StorySensorKey{0xd7f68da0, 3, 47},
		Monitor: StorySensorKey{0xd7f68da0, 28, 61}, Increment: []int16{1, 2},
	},
}

type publicMonitorAmbushState struct {
	Binding    publicMonitorAmbushBinding
	Generation uint32
	Inside     bool
	Consumed   []int32 // Depleted quota, including retired/failed spawns; never kills.
	Published  publicMonitorAmbushPublished
}

// Entry/quota progress belongs to the world. A successful authority baseline
// belongs to one simulator admission and load epoch, and cannot transfer with it.
type publicMonitorAmbushPublished struct {
	Owner   publicSceneOwner
	Join    uint64
	Epoch   byte
	Monitor initialSensorRecord
	Squad   initialSensorRecord
}

func publicMonitorAmbushScene(catalog string, scene packageSceneDefinition) bool {
	return catalog == "patrol_world" && scene.MapBubble == 7 && scene.StateIndex == 0 && scene.StateHash == "15adf7d2"
}

func (core *selectedAccountCore) initializePublicMonitorAmbushes(scene packageSceneDefinition, state *publicSceneState, seed uint64) error {
	if !publicMonitorAmbushScene(core.Catalog, scene) {
		return nil
	}
	catalogs, err := publicEncounterCatalogs()
	if err != nil {
		return err
	}
	data, err := readEmbeddedContentJSON(sensorCatalogFiles, "content/patrol_world_sensor_catalog.json.gz")
	if err != nil {
		return err
	}
	var provenance struct {
		Provenance struct {
			SourceHashes map[string]string `json:"source_hashes"`
		} `json:"provenance"`
	}
	if err := json.Unmarshal(data, &provenance); err != nil {
		return err
	}
	state.Ambushes = make(map[StorySensorKey]*publicMonitorAmbushState)
	owned := &selectedAccountCore{Catalog: core.Catalog, Role: core.Role, MissionSeed: seed, MissionAuthority: state.Authority}
	for _, binding := range steppesMonitorAmbushBindings {
		if provenance.Provenance.SourceHashes[binding.MonitorConfigTag] != binding.MonitorConfigSHA256 {
			return fmt.Errorf("public monitor ambush source monitor changed: %s", binding.MonitorName)
		}
		var matches []publicSquadDefinition
		for _, candidate := range catalogs[core.Catalog] {
			if candidate.MapBubble != scene.MapBubble || candidate.StateIndex != scene.StateIndex || candidate.StateHash != scene.StateHash {
				continue
			}
			for _, squad := range candidate.Squads {
				if squad.Key == "d7f68da0" && squad.Index == binding.Squad.Index {
					matches = append(matches, squad)
				}
			}
		}
		if len(matches) != 1 {
			return fmt.Errorf("public monitor ambush source is missing or ambiguous: %s", binding.Name)
		}
		squad := matches[0]
		if squad.Name != binding.Name || squad.DefinitionTag != binding.DefinitionTag || squad.DefinitionSHA256 != binding.DefinitionSHA256 ||
			len(squad.Members) != len(binding.Increment) || squad.AIObjective == nil ||
			squad.AIObjective.Name != binding.ObjectiveName || squad.AIObjective.Index != binding.Objective.Index ||
			squad.AIObjective.ConfigSHA256 != binding.ObjectiveConfigSHA256 {
			return fmt.Errorf("public monitor ambush source changed: %s", binding.Name)
		}
		for _, category := range squad.Members {
			if len(category.Alternatives[0]) == 0 {
				return fmt.Errorf("public monitor ambush lacks an ordinary candidate: %s", binding.Name)
			}
		}
		for _, expected := range []struct {
			key  StorySensorKey
			name string
		}{{binding.Squad, binding.Name}, {binding.Objective, binding.ObjectiveName}, {binding.Monitor, binding.MonitorName}} {
			definition, err := scene.sensorNamed("d7f68da0", expected.name, expected.key.Variant)
			if err != nil || definition.Index != expected.key.Index || len(definition.ResourceGroups) != 1 || definition.ResourceGroups[0] != 1 {
				return fmt.Errorf("public monitor ambush resource is outside its world scope: %s", expected.name)
			}
		}
		// Both original positive demands attach authored policy row0. The
		// first member arrays are identical across the three difficulty tiers.
		if len(squad.AIObjective.Policies) == 0 || squad.AIObjective.Policies[0].Row != 0 {
			return fmt.Errorf("public monitor ambush policy row changed: %s", binding.Name)
		}
		counts := make([]int16, len(binding.Increment))
		command := SquadSensorState{
			AIObjective:         resourcePointer(SensorReference{binding.Objective.Key, 3, int16(binding.Objective.Index)}),
			DesiredMemberCounts: &counts, MemberSelection: &SquadMemberSelection{CandidateSet: 0},
			ObjectiveAttachment: resourcePointer(int32(0)),
			// Source row0 selects ordinal2 for comms and1 for cable. These
			// typed values also match independent raw capture values3/2 after
			// removing the field's +1 wire bias; its remaining behavior stays opaque.
			Unknown68: resourcePointer(int32(squad.AIObjective.Policies[0].Selector)),
		}
		_, application, err := owned.applyMissionSensorCommand(binding.Squad, command, true, core.MissionClock)
		if err != nil {
			return err
		}
		initial := application.Retained.(SquadSensorState)
		state.Ambushes[binding.Monitor] = &publicMonitorAmbushState{
			Binding: binding, Generation: *initial.Generation, Consumed: make([]int32, len(counts)),
		}
	}
	return nil
}

// Caller holds Session.mu and world.mu, following public_mission_authority.go's
// actual-Current ownership model. Never call back into Session while world.mu is held.
func (s *Session) ownsPublicMonitorAmbush(core *selectedAccountCore, world *publicWorldState, scene int32) bool {
	if s.selectedCore != core || core.Role != SelectedAccountCurrentWorldStream || core.PublicWorld != world ||
		s.closed.Load() || core.PeerWithdrawn || !core.Published || !core.ClientSceneInitialized {
		return false
	}
	reference, committed := core.auxiliarySceneReference(nil)
	return committed && reference != nil && reference.Index == scene && world.Owners[scene].matches(s, core)
}

// Only the common serialized S05 writer creates these immutable snapshots.
type publicMonitorAmbushWrite struct {
	World   *publicWorldState
	Scene   int32
	Epoch   byte
	Records map[StorySensorKey]initialSensorRecord
}

// Caller holds Session.mu. Snapshot actual encoded rows, not mutable prepared
// authority. A failed/partial batch cannot install any of these publications.
func (s *Session) capturePublicMonitorAmbushWrite(messages []outboundMessage) *publicMonitorAmbushWrite {
	core := s.selectedCore
	if core == nil || core.PublicWorld == nil {
		return nil
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	reference, committed := core.auxiliarySceneReference(nil)
	if !committed || reference == nil || !s.ownsPublicMonitorAmbush(core, world, reference.Index) {
		return nil
	}
	scene := world.Scenes[reference.Index]
	if scene == nil || len(scene.Ambushes) == 0 {
		return nil
	}
	keys := make(map[StorySensorKey]bool)
	for key, state := range scene.Ambushes {
		keys[key], keys[state.Binding.Squad] = true, true
	}
	snapshot := captureSensorPublicationSnapshot(messages, s.serviceToken, s.restorationWire().sensorEpoch, keys)
	if snapshot == nil {
		return nil
	}
	return &publicMonitorAmbushWrite{World: world, Scene: reference.Index, Epoch: snapshot.Epoch, Records: snapshot.Records}
}

// Caller holds Session.mu after successful whole-write acknowledgement.
func (s *Session) commitPublicMonitorAmbushWrite(core *selectedAccountCore, write *publicMonitorAmbushWrite) {
	if write == nil || write.Epoch != s.restorationWire().sensorEpoch {
		return
	}
	world := write.World
	world.mu.Lock()
	defer world.mu.Unlock()
	if !s.ownsPublicMonitorAmbush(core, world, write.Scene) {
		return
	}
	scene := world.Scenes[write.Scene]
	if scene == nil {
		return
	}
	for monitor, state := range scene.Ambushes {
		published := &state.Published
		if !published.Owner.matches(s, core) || published.Join != s.resourceJoinGeneration || published.Epoch != write.Epoch {
			*published = publicMonitorAmbushPublished{Owner: publicSceneOwner{s, core}, Join: s.resourceJoinGeneration, Epoch: write.Epoch}
		}
		if record, present := write.Records[monitor]; present {
			published.Monitor = record
		}
		if record, present := write.Records[state.Binding.Squad]; present {
			published.Squad = record
		}
	}
}

// Called only for newly admitted records after whole-packet ownership validation.
// Record order matters: later quota feedback cannot retroactively earn an entry.
func (core *selectedAccountCore) observePublicMonitorAmbush(s *Session, index int32, record StorySenseRecord) (StorySensorKey, bool) {
	if core.PublicWorld == nil || record.Sensor.Variant != 1 && record.Sensor.Variant != 28 {
		return StorySensorKey{}, false
	}
	world := core.PublicWorld
	world.mu.Lock()
	defer world.mu.Unlock()
	if !s.ownsPublicMonitorAmbush(core, world, index) {
		return StorySensorKey{}, false
	}
	scene := world.Scenes[index]
	if scene == nil {
		return StorySensorKey{}, false
	}
	for _, state := range scene.Ambushes {
		binding, published := state.Binding, state.Published
		if record.Sensor != binding.Monitor && record.Sensor != binding.Squad ||
			!published.Owner.matches(s, core) || published.Join != s.resourceJoinGeneration || published.Epoch != record.LoadEpoch {
			continue
		}
		monitor, valid := core.MissionAuthority[binding.Monitor].(PlayerMonitorState)
		if !valid || monitor.Filter != nullSensorReference() || monitor.Unknown08 != 0 ||
			!sensorPublicationAuthorityMatches(published.Monitor, monitor) {
			continue
		}
		if record.Sensor == binding.Monitor {
			observed, valid := playerMonitorSense(record)
			if !valid || observed.Unknown08 != monitor.Unknown08 || observed.MatchedCount < 0 || observed.MatchedCount > 32 ||
				observed.AnyMatched != (observed.MatchedCount > 0) {
				continue
			}
			inside := observed.AnyMatched && observed.MatchedCount > 0
			entered := inside && !state.Inside
			state.Inside = inside
			if !entered {
				continue
			}
		}
		current, valid := core.MissionAuthority[binding.Squad].(SquadSensorState)
		retained, retainedOK := scene.Authority[binding.Squad].(SquadSensorState)
		if !valid || !retainedOK || current.Generation == nil || *current.Generation != state.Generation ||
			current.DesiredMemberCounts == nil || !sensorPublicationAuthorityMatches(published.Squad, current) ||
			!sensorPublicationAuthorityMatches(published.Squad, retained) {
			continue
		}
		proof, acknowledged := core.squadGenerationProofs[binding.Squad]
		if !acknowledged || proof.Generation != state.Generation || proof.AuthorityGeneration != state.Generation {
			continue
		}
		counts := *current.DesiredMemberCounts
		if len(counts) != len(binding.Increment) || len(state.Consumed) != len(counts) {
			continue
		}
		if record.Sensor == binding.Squad {
			observed, valid := record.SquadState()
			if !valid || len(observed.ConsumedByTemplate) != len(counts) {
				continue
			}
			valid = true
			for i, spent := range observed.ConsumedByTemplate {
				if spent < state.Consumed[i] || spent > int32(counts[i]) {
					valid = false
				}
			}
			if valid {
				state.Consumed = slices.Clone(observed.ConsumedByTemplate)
			}
			continue
		}
		next := make([]int16, len(counts))
		needed := 0
		for i, count := range counts {
			if int32(count) != state.Consumed[i] || binding.Increment[i] <= 0 ||
				int32(count)+int32(binding.Increment[i]) > math.MaxInt16 {
				return StorySensorKey{}, false
			}
			next[i] = count + binding.Increment[i]
			needed += int(binding.Increment[i])
		}
		if publicMonitorAmbushReserved(scene)+needed > world.PopulationBudget {
			return StorySensorKey{}, false // This entry is spent; capacity alone cannot create another entry.
		}
		current.DesiredMemberCounts = &next
		// Keep generation and seed. Native counters are cumulative within that
		// cohort; restarting it on every entry would contradict the capture.
		scene.Authority[binding.Squad] = current
		core.MissionAuthority[binding.Squad] = current
		return binding.Squad, true
	}
	return StorySensorKey{}, false
}

// The existing world budget applies per retained scene. Ordinary quota remains
// reserved conservatively until its existing policy retires it. Only qualified
// same-generation ambush consumption can release this policy's own reservation.
func publicMonitorAmbushReserved(scene *publicSceneState) int {
	reserved := 0
	for key, state := range scene.Authority {
		squad, valid := state.(SquadSensorState)
		if !valid || squad.DesiredMemberCounts == nil {
			continue
		}
		var consumed []int32
		for _, ambush := range scene.Ambushes {
			if ambush.Binding.Squad == key && squad.Generation != nil && *squad.Generation == ambush.Generation {
				consumed = ambush.Consumed
			}
		}
		for i, count := range *squad.DesiredMemberCounts {
			spent := int32(0)
			if i < len(consumed) {
				spent = min(int32(count), max(int32(0), consumed[i]))
			}
			reserved += max(0, int(count)-int(spent))
		}
	}
	return reserved
}
