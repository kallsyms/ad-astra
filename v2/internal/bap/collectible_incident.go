package bap

import (
	"fmt"
	"math"
)

const incidentCollectibleInteraction uint16 = 1504

// CollectibleActorSnapshot is the actor portion of the observed collectible
// report. The three name hashes and player fields correspond to 80800e70;
// its runtime reference codec remains unresolved. UnknownReference retains
// the complete 25-bit reference seen in hardware and emulator reports rather
// than interpreting it as a server-owned entity or inventory key.
type CollectibleActorSnapshot struct {
	UnknownReference                uint32
	Unknown08, Unknown09, Unknown0A bool
	Unknown0B                       int8
	NameHashes                      [3]uint32
	CharacterKey                    uint64
	Team                            int8
	Unknown28                       uint64
	Unknown30, Unknown31            int8
	Unknown38                       uint64
}

// CollectibleIncident carries an interaction target and its world position.
// The tail matches 80800cb6's native +58/+60/+70 fields. MapBubble is the
// unbiased map ordinal, not the selected-account insertion (ordinal * 8).
// Independent Spinmetal reports are 588 bits; the actor's reference codec
// must be recovered before accepting other wire forms.
// Target is the authored component's interaction token. Distinct Spinmetal
// nodes share it; it is not the actor reference or a unique node identity.
type CollectibleIncident struct {
	Header    SensorIncidentHeader
	Actor     CollectibleActorSnapshot
	Target    uint32
	Position  [3]float32
	MapBubble int32
}

func DecodeCollectibleIncident(in StoryIncident) (CollectibleIncident, error) {
	var x CollectibleIncident
	if len(in.Arguments) != 0 || !incidentHasEvent(in, incidentCollectibleInteraction) || len(in.Payload) != 74 {
		return x, fmt.Errorf("unsupported collectible incident")
	}
	return decodeCollectibleContext(in.Payload)
}

// Both source-qualified report classes use native80800cb6. Event applicability
// and mission/investment admission stay with their respective callers.
func decodeCollectibleContext(payload []byte) (CollectibleIncident, error) {
	var x CollectibleIncident
	if len(payload) != 74 {
		return x, fmt.Errorf("unsupported collectible context size")
	}
	r := newBubbleReader(payload)
	x.Header = readIncidentHeader(r)
	x.Actor.UnknownReference = uint32(r.u(25))
	x.Actor.Unknown08, x.Actor.Unknown09, x.Actor.Unknown0A = r.bit(), r.bit(), r.bit()
	x.Actor.Unknown0B = int8(r.u(2)) - 1
	for i := range x.Actor.NameHashes {
		x.Actor.NameHashes[i] = uint32(r.u(32))
	}
	x.Actor.CharacterKey = r.u(64)
	x.Actor.Team = int8(r.u(6)) - 3
	x.Actor.Unknown28 = r.u(64)
	x.Actor.Unknown30, x.Actor.Unknown31 = int8(r.u(3))-1, int8(r.u(2))-1
	x.Actor.Unknown38 = r.u(64)
	x.Target = uint32(r.u(32))
	for i := range x.Position {
		x.Position[i] = math.Float32frombits(uint32(r.u(32)))
		if math.IsNaN(float64(x.Position[i])) || math.IsInf(float64(x.Position[i]), 0) {
			return CollectibleIncident{}, fmt.Errorf("non-finite collectible position")
		}
	}
	x.MapBubble = int32(uint32(r.u(32)) ^ 0x80000000)
	if err := storyPadding(r, len(payload)); err != nil {
		return CollectibleIncident{}, err
	}
	if x.MapBubble < 0 || x.MapBubble > 255 {
		return CollectibleIncident{}, fmt.Errorf("collectible map ordinal out of range")
	}
	return x, nil
}

func (x CollectibleIncident) ownedBy(character uint64) bool {
	return character != 0 && x.Header.Subject.Kind == 1 && x.Header.Subject.Key == character && x.Actor.CharacterKey == character
}
