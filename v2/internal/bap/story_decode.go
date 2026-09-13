package bap

import (
	"fmt"
	"math"
)

// The first supported C06 payload schema is family 4 (80800387). Other
// families are explicitly unsupported, including mixed batches containing one.
// Type 34 at native e45604 reads 80800046's optional schema handle, then
// decodes that schema at object+0x10. Do not treat it as fixed opaque bytes.
type StorySensorKey struct {
	Key     uint32 `json:"key"`
	Variant int    `json:"variant"`
	Index   int    `json:"index"`
}
type StoryValue struct {
	Schema   uint32    `json:"schema"`
	Bool     bool      `json:"bool,omitempty"`
	Integers []int32   `json:"integers,omitempty"`
	Reals    []float32 `json:"reals,omitempty"`
}
type StorySenseRecord struct {
	Sensor   StorySensorKey `json:"sensor"`
	State    int32          `json:"state"`
	Enabled  bool           `json:"enabled"`
	Counter  int32          `json:"counter"`
	Words    [2]uint32      `json:"words"`
	Values   []StoryValue   `json:"values"`
	Sequence uint32         `json:"sequence"`
}
type StorySenseUpdate struct {
	Prefix  uint16             `json:"prefix"`
	Records []StorySenseRecord `json:"records"`
}

func DecodeStorySense(data []byte) (StorySenseUpdate, error) {
	r := newBubbleReader(data)
	out := StorySenseUpdate{Prefix: uint16(r.u(10))}
	if out.Prefix != 0 && out.Prefix != 512 {
		return out, fmt.Errorf("unsupported sense prefix %d", out.Prefix)
	}
	return decodeStorySenseTail(r, len(data), out)
}

func decodeStorySenseTail(r *bubbleReader, size int, out StorySenseUpdate) (StorySenseUpdate, error) {
	for r.bit() && r.err == nil {
		if len(out.Records) >= 64 {
			return out, fmt.Errorf("too many sensed records")
		}
		x := StorySenseRecord{Sensor: StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}}
		if x.Sensor.Variant != 4 {
			return out, fmt.Errorf("unsupported sensed family %d", x.Sensor.Variant)
		}
		if !r.bit() {
			return out, fmt.Errorf("unsupported absent sensed state")
		}
		x.State = int32(r.u(32) - 0x80000000)
		x.Enabled = r.bit()
		x.Counter = int32(r.u(32) - 0x80000000)
		for i := range x.Words {
			x.Words[i] = uint32(r.u(32))
		}
		n := r.u(2)
		for range n {
			v := StoryValue{Schema: 0xffffffff}
			if r.bit() {
				v.Schema = uint32(r.u(32))
				switch v.Schema {
				case 0x80802021:
					v.Bool = r.bit()
					v.Integers = []int32{int32(r.u(32) - 0x80000000)}
				case 0x80802a74:
					for range 3 {
						v.Integers = append(v.Integers, int32(r.u(32)-0x80000000), int32(r.u(32)-0x80000000))
						f := math.Float32frombits(uint32(r.u(32)))
						if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
							return out, fmt.Errorf("non-finite sensed value")
						}
						v.Reals = append(v.Reals, f)
					}
				default:
					return out, fmt.Errorf("unsupported type-34 schema %08x", v.Schema)
				}
			}
			x.Values = append(x.Values, v)
		}
		x.Sequence = uint32(r.u(32))
		out.Records = append(out.Records, x)
	}
	if err := storyPadding(r, size); err != nil {
		return StorySenseUpdate{}, err
	}
	return out, nil
}

// 8080097d: up to 25 12-bit event IDs; optional argument list (25 u32s);
// a nine-bit byte length (capacity 500), and the event-specific payload.
// The payload is retained, not assigned guessed field names.
type StoryIncident struct {
	Events    []uint16 `json:"events"`
	Arguments []uint32 `json:"arguments,omitempty"`
	Payload   []byte   `json:"payload"`
}

func DecodeStoryIncident(data []byte) (StoryIncident, error) {
	r := newBubbleReader(data)
	var out StoryIncident
	n := r.u(5)
	if n > 25 {
		return out, fmt.Errorf("incident event count exceeds 25")
	}
	for range n {
		out.Events = append(out.Events, uint16(r.u(12)))
	}
	if r.bit() {
		n = r.u(5)
		if n > 25 {
			return out, fmt.Errorf("incident argument count exceeds 25")
		}
		for range n {
			out.Arguments = append(out.Arguments, uint32(r.u(32)))
		}
	}
	n = r.u(9)
	if n > 500 {
		return out, fmt.Errorf("incident payload exceeds 500")
	}
	for range n {
		out.Payload = append(out.Payload, byte(r.u(8)))
	}
	if err := storyPadding(r, len(data)); err != nil {
		return StoryIncident{}, err
	}
	return out, nil
}
func storyPadding(r *bubbleReader, size int) error {
	if r.err != nil {
		return r.err
	}
	left := size*8 - r.BitOffset()
	if left > 7 || r.u(left) != 0 {
		return fmt.Errorf("unexpected story message tail")
	}
	return r.err
}

// DecodeSensorIncident2665 supports the observed 49-byte form only. The
// leading event header is still opaque; these offsets identify the character
// and typed sensor in all examples from the original intro capture. Do not
// apply this layout to other incident IDs or payload sizes.
func DecodeSensorIncident2665(x StoryIncident) (uint64, StorySensorKey, error) {
	if len(x.Events) != 1 || x.Events[0] != 2665 || len(x.Arguments) != 0 || len(x.Payload) != 49 {
		return 0, StorySensorKey{}, fmt.Errorf("unsupported sensor incident shape")
	}
	p := x.Payload
	return readMSBUintBits(p, 35, 64), StorySensorKey{
		Key: uint32(readMSBUintBits(p, 303, 32)), Variant: int(readMSBUintBits(p, 335, 7)) - 1,
		Index: int(readMSBUintBits(p, 342, 16)) - 32768,
	}, nil
}
