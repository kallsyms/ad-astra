package bap

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type devilsSceneBinding struct {
	id, state, registry string
	index               int32
	hash                uint32
	squads              map[StorySensorKey]string
	console             StorySensorKey
}

var devilsBindings = sync.OnceValues(func() (map[string]devilsSceneBinding, error) {
	out := map[string]devilsSceneBinding{}
	for _, b := range []devilsSceneBinding{
		{id: "refinery", state: "aa58dac2", registry: "4c63792c", index: 152, hash: 0x3b7ef6f6},
		{id: "blast", state: "e54193d4", registry: "634863c2", index: 16, hash: 0xf70c9918},
		{id: "lair", state: "9c04bad4", registry: "fe8501fa", index: 168, hash: 0x37565730},
	} {
		scene, err := packageScene("devils-lair", b.state)
		if err != nil {
			return nil, err
		}
		b.squads = map[StorySensorKey]string{}
		for _, d := range scene.Sensors {
			if d.Key != b.registry || d.Variant != 1 {
				continue
			}
			key, err := d.sensorKey()
			if err != nil {
				return nil, err
			}
			b.squads[key] = d.Name
		}
		if b.id == "refinery" {
			d, err := scene.sensorNamed(b.registry, "sp_placement_array._object", 4)
			if err != nil {
				return nil, err
			}
			b.console, err = d.sensorKey()
			if err != nil {
				return nil, err
			}
		}
		out[b.id] = b
	}
	return out, nil
})

type devilsInteractionEvidence struct {
	epoch                      float64
	started, completed, sensed bool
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
		in, err := DecodeStorySense(req.Marshal()[21:])
		if err != nil {
			return nil
		}
		// A committed first-entry scene must produce its own local sensed records
		// before arrival is delivered to the script. Preload alone is insufficient.
		arrival := ""
		if phase == "reach_refinery" && s.lunarTransition.crossed {
			arrival = "refinery"
		} else if phase == "reach_blast" || phase == "reach_lair" {
			s.mu.Lock()
			wire := s.restorationWire()
			if wire.current != nil && wire.pendingScene == nil && wire.purgeReceived {
				for _, id := range []string{"blast", "lair"} {
					b := bindings[id]
					if phase == "reach_"+id && wire.current.Index == b.index && wire.current.Hash == b.hash {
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
				a.devilsInteraction = devilsInteractionEvidence{epoch: epoch}
				break
			}
		}
		b, ok := bindings[sceneID]
		if !ok {
			return a.drain(ctx)
		}
		for _, r := range in.Records {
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
			if sceneID == "refinery" && r.Sensor == b.console && devilsBarrierInteractionSense(r) {
				if a.devilsInteraction.epoch != epoch {
					a.devilsInteraction = devilsInteractionEvidence{epoch: epoch}
				}
				a.devilsInteraction.sensed = true
			}
		}
	} else if req.Kind == SAIncident && sceneID == "refinery" {
		in, err := DecodeStoryIncident(req.Marshal()[21:])
		if err != nil || len(in.Events) != 1 || len(in.Arguments) != 0 {
			return nil
		}
		tag := in.Events[0]
		if !(tag == 2665 && len(in.Payload) == 49 || phase == "barrier" && (tag == 2934 && len(in.Payload) == 13 || tag == 2805 && len(in.Payload) == 58)) {
			return nil
		}
		owner := strings.SplitN(a.owner, "/", 2)
		if len(owner) != 2 || s.server == nil || s.server.Store == nil {
			return nil
		}
		c, err := s.server.Store.Character(ctx, owner[1])
		if err != nil {
			return err
		}
		if c.AccountID != owner[0] || c.RuntimeKeyHex != fmt.Sprintf("%016x", readMSBUintBits(in.Payload, 35, 64)) {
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
		if a.devilsInteraction.epoch != epoch {
			a.devilsInteraction = devilsInteractionEvidence{epoch: epoch}
		}
		if tag == 2934 {
			a.devilsInteraction.started = true
		}
		if tag == 2805 {
			a.devilsInteraction.completed = true
		}
	}
	evidence := a.devilsInteraction
	if evidence.epoch == epoch && evidence.started && evidence.completed && evidence.sensed {
		if err := a.game.Dispatch(ctx, game.Event{ID: fmt.Sprintf("strike/barrier/%g", epoch), Type: "strike.interaction.completed", Data: map[string]any{"id": "barrier", "epoch": epoch}}); err != nil {
			return err
		}
	}
	return a.drain(ctx)
}

// July27 primary4141: owned2934 +2805 incidents and console66 false->true
// with the two typed Ghost values, before native4142 barrier activation.
func devilsBarrierInteractionSense(r StorySenseRecord) bool {
	return r.Sequence > 0 && r.State == 1 && r.Enabled && r.Counter == 0 && r.Words == [2]uint32{1, 0} && len(r.Values) == 2 && r.Values[0].Schema == 0x80802021 && r.Values[0].Bool && r.Values[1].Schema == 0x80802a74
}
