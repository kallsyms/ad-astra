package bap

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type devilsSceneBinding struct {
	devilsSceneIdentity
	squads          map[StorySensorKey]string
	console         StorySensorKey
	cageRetirements map[StorySensorKey]string
	meshRetirements map[StorySensorKey]devilsMeshRetirement
}

type devilsMeshRetirement struct {
	wave int
	name string
}

var devilsBindings = sync.OnceValues(func() (map[string]devilsSceneBinding, error) {
	out := map[string]devilsSceneBinding{}
	for _, id := range []string{"refinery", "blast", "lair"} {
		b := devilsSceneBinding{devilsSceneIdentity: devilsSceneIdentities[id]}
		scene, err := packageScene("devils-lair", b.state)
		if err != nil {
			return nil, err
		}
		b.squads = map[StorySensorKey]string{}
		for _, d := range scene.Sensors {
			if d.Key != fmt.Sprintf("%08x", b.registry) || d.Variant != 1 {
				continue
			}
			key, err := d.sensorKey()
			if err != nil {
				return nil, err
			}
			b.squads[key] = d.Name
		}
		if id == "refinery" {
			b.meshRetirements = map[StorySensorKey]devilsMeshRetirement{}
			for wave, names := range map[int][]string{
				1: {"o_laserweb01", "o_laserweb_behavior0101", "o_laserweb_behavior0102"},
				2: {"o_laserweb02", "o_laserweb_behavior0201", "o_laserweb_behavior0202", "o_laserweb_behavior0203"},
			} {
				for index, authored := range names {
					definition, err := scene.sensorNamed(fmt.Sprintf("%08x", b.registry), authored, 4)
					if err != nil {
						return nil, err
					}
					key, err := definition.sensorKey()
					if err != nil {
						return nil, err
					}
					name := "laser"
					if index > 0 {
						name = fmt.Sprintf("behavior%d", index)
					}
					b.meshRetirements[key] = devilsMeshRetirement{wave: wave, name: name}
				}
			}
			b.cageRetirements = map[StorySensorKey]string{}
			for name, authored := range map[string]string{"orb": "o_ghost_scan_cage_orb", "cylinder": "o_ghost_scan_cage_cyln"} {
				definition, err := scene.sensorNamed(fmt.Sprintf("%08x", b.registry), authored, 4)
				if err != nil {
					return nil, err
				}
				key, err := definition.sensorKey()
				if err != nil {
					return nil, err
				}
				b.cageRetirements[key] = name
			}
			d, err := scene.sensorNamed(fmt.Sprintf("%08x", b.registry), "sp_placement_array._object", 4)
			if err != nil {
				return nil, err
			}
			b.console, err = d.sensorKey()
			if err != nil {
				return nil, err
			}
		}
		out[id] = b
	}
	return out, nil
})

type devilsInteractionEvidence struct {
	epoch                      float64
	started, completed, sensed bool
}

func (a *activityInstance) devilsInteractionState(epoch float64) *devilsInteractionEvidence {
	evidence := getActivityExtension[devilsInteractionEvidence](&a.extensions)
	if evidence == nil || evidence.epoch != epoch {
		evidence = &devilsInteractionEvidence{epoch: epoch}
		setActivityExtension(&a.extensions, evidence)
	}
	return evidence
}

// Only a completely decoded owned primary stream can advance the strike.
// Scene lifetime is a monotonic server value, never the wrapping sensor byte.
func (a *activityInstance) devilsObjectiveInput(ctx context.Context, s *Session, req SelectedAccountRequest) error {
	if s.restorationSocket != 1 || a.game == nil {
		return nil
	}
	bindings, err := devilsBindings()
	if err != nil {
		return err
	}
	snapshot := a.game.Snapshot().State
	sceneID, _ := snapshot["scene"].(string)
	epoch, _ := snapshot["sceneEpoch"].(float64)
	phase, _ := snapshot["phase"].(string)
	if req.Kind == SAKind06 {
		in, err := DecodeStorySense(req.Body)
		if err != nil {
			return nil
		}
		// A committed first-entry scene must produce its own local sensed records
		// before arrival is delivered to the script. Preload alone is insufficient.
		arrival := ""
		if phase == "reach_refinery" || phase == "reach_blast" || phase == "reach_lair" {
			s.mu.Lock()
			wire := s.restorationWire()
			if wire.current != nil && wire.pendingScene == nil && wire.purgeReceived {
				for _, id := range []string{"refinery", "blast", "lair"} {
					binding := bindings[id]
					if phase == "reach_"+id && wire.current.Index == binding.index && wire.current.Hash == binding.hash {
						arrival = id
					}
				}
			}
			s.mu.Unlock()
		}

		if arrival != "" {
			for _, r := range in.Records {
				if _, ok := bindings[arrival].squads[r.Sensor]; !ok {
					continue
				}
				epoch++
				if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("strike/arrival/%s/%g", arrival, epoch), Type: "strike.route.arrived", Data: map[string]any{"id": arrival, "epoch": epoch}}); err != nil {
					return err
				}
				sceneID = arrival
				setActivityExtension(&a.extensions, &devilsInteractionEvidence{epoch: epoch})
				break
			}
		}
		b, ok := bindings[sceneID]
		if !ok {
			return a.drain(ctx)
		}
		var committedObjects map[committedObjectSenseKey]time.Time
		if sceneID == "refinery" {
			committedObjects = a.devilsLairCommittedObjects(s, in, b.index)
		}
		for recordIndex, r := range in.Records {
			if retirement, known := b.meshRetirements[r.Sensor]; sceneID == "refinery" && known {
				_, fresh := committedObjects[committedObjectSenseKey{r.Sensor, r.Sequence, recordIndex}]
				if fresh && a.devilsPublishedRetirement(s, b, r) {
					if err := a.game.Dispatch(ctx, game.Event{
						ID:   fmt.Sprintf("strike/mesh-retired/%g/%d/%s/%d/%d", epoch, retirement.wave, retirement.name, r.State, r.Sequence),
						Type: "strike.refinery.mesh.retired",
						Data: map[string]any{"epoch": epoch, "wave": retirement.wave, "name": retirement.name, "generation": r.State, "sequence": r.Sequence},
					}); err != nil {
						return err
					}
				}
			}
			if name, known := b.cageRetirements[r.Sensor]; sceneID == "refinery" && known {
				_, fresh := committedObjects[committedObjectSenseKey{r.Sensor, r.Sequence, recordIndex}]
				if fresh {
					if event, accepted := a.devilsCageRetirementEvent(s, b, epoch, name, r); accepted {
						if err := a.game.Dispatch(ctx, event); err != nil {
							return err
						}
					}
				}
			}
			if event, ok := devilsSepiksVitalityEvent(s.restorationSocket, sceneID, epoch, r); ok {
				if err := a.game.Dispatch(ctx, event); err != nil {
					return err
				}
			}
			if sceneID == "blast" && r.Sequence > 0 {
				name, field := "", 2
				switch r.Sensor {
				case StorySensorKey{0x634863c2, 37, 21}:
					name, field = "skiff_passenger", 0
				case StorySensorKey{0x634863c2, 2, 6}:
					name = "walker_dropship"
				case StorySensorKey{0x634863c2, 2, 4}:
					name = "walker_tank"
				}
				if value, present := r.NativeFields[field]; name != "" && present {
					if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("strike/walker/%g/%s/%d", epoch, name, r.Sequence), Type: "strike.walker.report", Data: map[string]any{"scene": sceneID, "epoch": epoch, "name": name, "sequence": r.Sequence, "value": value}}); err != nil {
						return err
					}
				}
			}
			if name, ok := b.squads[r.Sensor]; ok && r.Sequence > 0 {
				if state, present := r.NativeFields[7]; present && state <= 7 {
					if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("strike/%g/%s/%d", epoch, name, r.Sequence), Type: "strike.squad.state", Data: devilsSquadStateData(sceneID, epoch, name, r)}); err != nil {
						return err
					}
				}
			}
			if sceneID == "refinery" && r.Sensor == b.console && devilsBarrierInteractionSenseForGeneration(r, a.publishedObjectGeneration(s, r.Sensor)) {
				a.devilsInteractionState(epoch).sensed = true
			}
		}
	} else if req.Kind == SAIncident && sceneID == "refinery" {
		in, err := DecodeStoryIncident(req.Body)
		if err != nil || len(in.Events) != 1 || len(in.Arguments) != 0 {
			return nil
		}
		tag := in.Events[0]
		if !(tag == 2665 && len(in.Payload) == 49 || phase == "barrier" && (tag == 2934 && len(in.Payload) == 13 || tag == 2805 && len(in.Payload) == 58)) {
			return nil
		}
		ownerAccount, ownerCharacter, ownerKnown := a.ownerIdentity()
		if !ownerKnown || s.server == nil || s.server.Store == nil {
			return nil
		}
		c, err := s.server.Store.Character(ctx, ownerCharacter)
		if err != nil {
			return err
		}
		if c.AccountID != ownerAccount || c.RuntimeKeyHex != fmt.Sprintf("%016x", readMSBUintBits(in.Payload, 35, 64)) {
			return nil
		}
		if tag == 2665 {
			player, key, err := DecodeSensorIncident2665(in)
			if err != nil || c.RuntimeKeyHex != fmt.Sprintf("%016x", player) {
				return nil
			}
			// Do not consume the epoch's stable trigger event ID while suspended.
			if interrupted, _ := snapshot["interrupted"].(bool); phase == "reach_blast" && interrupted {
				return nil
			}
			if event, accepted, err := devilsBlastApproachEvent(s.restorationSocket, sceneID, phase, epoch, player, in); err != nil {
				return err
			} else if accepted {
				if err := a.game.Dispatch(ctx, event); err != nil {
					return err
				}
				return a.drain(ctx)
			}
			scene, err := packageScene("devils-lair", bindings["refinery"].state)
			if err != nil {
				return err
			}
			for name, authored := range map[string]string{"refinery_trash": "phase01.pt_wake_trash01", "refinery_playfight": "phase01.pt_wake_playfight01"} {
				def, err := scene.sensorNamed("3c3ec728", authored, 29)
				if err != nil {
					return err
				}
				bound, err := def.sensorKey()
				if err != nil {
					return err
				}
				if key == bound {
					if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("strike/trigger/%g/%s", epoch, name), Type: "strike.sensor.signal", Data: map[string]any{"name": name, "epoch": epoch}}); err != nil {
						return err
					}
				}
			}
			return a.drain(ctx)
		}
		evidence := a.devilsInteractionState(epoch)
		if tag == 2934 {
			evidence.started = true
		}
		if tag == 2805 {
			evidence.completed = true
		}
	}
	evidence := getActivityExtension[devilsInteractionEvidence](&a.extensions)
	if evidence != nil && evidence.epoch == epoch && evidence.started && evidence.completed && evidence.sensed {
		if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("strike/barrier/%g", epoch), Type: "strike.interaction.completed", Data: map[string]any{"id": "barrier", "epoch": epoch}}); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}

// Mesh and Ghost feedback can be a one-shot while unrelated output is frozen.
// Consume only this admitted player's newly committed records, and qualify
// each object against whole-written authority before passing it to a producer.
// The stricter legacy squad and other missions' object paths stay independent.
func (a *activityInstance) devilsLairCommittedObjects(session *Session, update StorySenseUpdate, sceneIndex int32) map[committedObjectSenseKey]time.Time {
	if session == nil || session.closed.Load() || a.sockets[0] != session || session.restorationSocket != 1 {
		return nil
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	core, wire := session.selectedCore, session.restorationWire()
	if !session.selectedCoreOwned || core == nil || core.Catalog != "devils-lair" || core.Selection != a.selection ||
		wire.current == nil || wire.current.Index != sceneIndex || core.Load.Epoch != wire.sensorEpoch ||
		!missionAdmittedPlayerReady(core, wire) {
		return nil
	}
	committed := core.committedStrikeObjectSenses(update)
	for key := range committed {
		record := update.Records[key.RecordIndex]
		object, published := a.publishedObjectState(session, core, record.Sensor)
		if !published || object.Generation <= 0 || object.Generation != record.State || record.LoadEpoch != wire.sensorEpoch {
			delete(committed, key)
		}
	}
	return committed
}

// A missing live entity is not a completed animation. This accepts only the
// current published disabled object lifetime, matching original8399 and
// excluding original8395's still-enabled lifetime. The script owns the final
// Refinery milestone; this optional presentation feedback never gates travel.
func (a *activityInstance) devilsCageRetirementEvent(s *Session, binding devilsSceneBinding, epoch float64, name string, record StorySenseRecord) (game.Event, bool) {
	if bound, known := binding.cageRetirements[record.Sensor]; !known || bound != name {
		return game.Event{}, false
	}
	if !a.devilsPublishedRetirement(s, binding, record) {
		return game.Event{}, false
	}
	return game.Event{
		ID:   fmt.Sprintf("strike/cage-retired/%g/%s/%d/%d", epoch, name, record.State, record.Sequence),
		Type: "strike.refinery.cage.retired",
		Data: map[string]any{"epoch": epoch, "name": name, "generation": record.State, "sequence": record.Sequence},
	}, true
}

// Callers separately require the exact upstream accepted record in this C06.
// The same source and whole-written lifetime guard applies to all three earned
// retirement cohorts; no entity count or merely disabled request is an ACK.
func (a *activityInstance) devilsPublishedRetirement(s *Session, binding devilsSceneBinding, record StorySenseRecord) bool {
	if record.Enabled || record.State <= 0 || record.Sequence == 0 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	core, wire := s.selectedCore, s.restorationWire()
	if s.restorationSocket != 1 || core == nil || !s.selectedCoreOwned || !core.Published ||
		wire.current == nil || wire.current.Index != binding.index || wire.current.Hash != binding.hash ||
		wire.pendingScene != nil || wire.handoff && !wire.purgeReceived || record.LoadEpoch != wire.sensorEpoch {
		return false
	}
	object, published := a.publishedObjectState(s, core, record.Sensor)
	if !published || object.Enabled || object.Generation <= 0 || object.Generation != record.State {
		return false
	}
	return true
}

// July27 primary4141: owned2934 +2805 incidents and console66 false->true
// with the two typed Ghost values, before native4142 barrier activation.
func devilsBarrierInteractionSense(r StorySenseRecord) bool {
	return devilsBarrierInteractionSenseForGeneration(r, 1) // Original capture lifetime.
}

func devilsBarrierInteractionSenseForGeneration(r StorySenseRecord, generation int32) bool {
	return ghostObjectInteractionSense(r, generation) && r.Counter == 0 && r.Words == [2]uint32{1, 0}
}
