package bap

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// C06 uses the sensed schemas declared by the native package descriptors.
// Structural metadata permits mixed batches without searching payload bytes.
// Type 34 at native e45604 reads 80800046's optional schema handle, then
// decodes that schema at object+0x10. Do not treat it as fixed opaque bytes.
type StorySensorKey struct {
	Key     uint32 `json:"key"`
	Variant int    `json:"variant"`
	Index   int    `json:"index"`
}

// compareStorySensorKeys orders keys by registry, family and index, giving
// map-derived sensor streams a deterministic wire order.
func compareStorySensorKeys(a, b StorySensorKey) int {
	return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.Variant, b.Variant), cmp.Compare(a.Index, b.Index))
}

func sortedStorySensorKeys[V any](m map[StorySensorKey]V) []StorySensorKey {
	return slices.SortedFunc(maps.Keys(m), compareStorySensorKeys)
}

type StoryValue struct {
	Schema   uint32    `json:"schema"`
	Bool     bool      `json:"bool,omitempty"`
	Integers []int32   `json:"integers,omitempty"`
	Reals    []float32 `json:"reals,omitempty"`
	// 8080244d's optional native+0c quantized real. Preserve its four-bit
	// code and presence; its gameplay meaning is not established.
	Unknown0CQuantized *uint8                       `json:"unknown0c_quantized,omitempty"`
	BoundEntity        *ObjectBoundEntitySenseState `json:"bound_entity,omitempty"`
}

// SenseSchemaField retains present scalar and nested fields, including fields
// whose semantics are still unknown. Array fields retain their schema order.
type SenseSchemaField struct {
	Value    uint64                   `json:"value,omitempty"`
	Children map[int]SenseSchemaField `json:"children,omitempty"`
}

func senseSchemaFields(spans []selectedFieldSpan) map[int]SenseSchemaField {
	fields := make(map[int]SenseSchemaField)
	for i, span := range spans {
		if !span.Present {
			continue
		}
		value := SenseSchemaField{Value: span.Value}
		if span.Children != nil {
			value.Children = senseSchemaFields(span.Children)
		}
		fields[i] = value
	}
	return fields
}

type StorySenseRecord struct {
	orbisPlayerWordBit int
	// LoadEpoch is the C06 manager byte copied from the committed native S05
	// load tail. It fences delayed records from the preceding true reset.
	LoadEpoch    byte                     `json:"load_epoch,omitempty"`
	SchemaFields map[int]SenseSchemaField `json:"schema_fields,omitempty"`
	// PlayerCore is schema80800540's72-bit live content/readiness metadata.
	PlayerCore  []byte             `json:"player_core,omitempty"`
	PlayerState *PlayerSensorState `json:"player_state,omitempty"`
	// NativeFields retains present scalar fields in schema order. For a
	// top-level array, indices continue across each repeated field group.
	// Values are raw encoded values.
	NativeFields map[int]uint64 `json:"native_fields,omitempty"`
	Sensor       StorySensorKey `json:"sensor"`
	State        int32          `json:"state"`
	Enabled      bool           `json:"enabled"`
	Counter      int32          `json:"counter"`
	Words        [2]uint32      `json:"words"`
	Values       []StoryValue   `json:"values"`
	Sequence     uint32         `json:"sequence"`
}
type StorySenseUpdate struct {
	Prefix  uint16             `json:"prefix"`
	Records []StorySenseRecord `json:"records"`
}

// Each linked C06 record contains a continuation bit, a 55-bit sensor key,
// a state-presence bit and a 32-bit sequence, before any schema state. Native
// 001decb0 walks the dirty sensor registries until the bitstream is full; it does
// not limit a message to 64 records. Bound allocation by the supplied framing,
// with room for the ten-bit prefix and final false continuation bit.
func sensedRecordLimit(size int) int {
	const prefixAndTerminatorBits = 11
	const recordFramingBits = 1 + 32 + 7 + 16 + 1 + 32
	if size < 2 {
		return 0
	}
	return (size*8 - prefixAndTerminatorBits) / recordFramingBits
}

func DecodeStorySense(data []byte) (StorySenseUpdate, error) {
	return decodeStorySenseForBuild(data, bapwire.ClientBuildPS3)
}

// DecodeStorySenseForBuild preserves the selected client's native schema and
// identities. Offline inspection must choose the captured build explicitly;
// this does not normalize Orbis records into the legacy mission dialect.
func DecodeStorySenseForBuild(data []byte, build bapwire.ClientBuild) (StorySenseUpdate, error) {
	if build != bapwire.ClientBuildPS3 && build != bapwire.ClientBuildOrbis56578 {
		return StorySenseUpdate{}, fmt.Errorf("unsupported story sense client build %q", build)
	}
	return decodeStorySenseForBuild(data, build)
}

func decodeStorySenseForBuild(data []byte, build bapwire.ClientBuild) (StorySenseUpdate, error) {
	r := newBubbleReader(data)
	r.build = build
	out := StorySenseUpdate{Prefix: uint16(r.u(10))}
	// Native builder001decb0 writes a Boolean, an eight-bit manager value
	// (+0x608), then a literal zero before the record chain. The middle byte
	// is MembershipLoadState.Epoch. Preserve the other Boolean without naming it.
	if out.Prefix&1 != 0 {
		return out, fmt.Errorf("unsupported sense prefix %d", out.Prefix)
	}
	return decodeStorySenseTail(r, len(data), out)
}

func decodeStorySenseTail(r *bubbleReader, size int, out StorySenseUpdate) (StorySenseUpdate, error) {
	schemas, err := loadSensedSchemas()
	if err != nil {
		return out, err
	}
	limit := sensedRecordLimit(size)
	for r.bit() && r.err == nil {
		if len(out.Records) >= limit {
			return out, fmt.Errorf("sensed record count exceeds message framing")
		}
		x := StorySenseRecord{Sensor: StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}, LoadEpoch: byte(out.Prefix >> 1)}
		if !r.bit() {
			return out, fmt.Errorf("unsupported absent sensed state")
		}
		if x.Sensor.Variant != 4 {
			handle := schemas[x.Sensor.Variant]
			if handle == 0 {
				return out, fmt.Errorf("unsupported sensed family %d", x.Sensor.Variant)
			}
			spans, err := scanSelectedSchemaState(r, handle, -1, 0, true)
			if err != nil {
				return StorySenseUpdate{}, err
			}
			x.SchemaFields = senseSchemaFields(spans)
			if x.Sensor.Variant == 12 {
				core := newBubbleReader(r.Data)
				core.build = r.build
				if r.build == bapwire.ClientBuildOrbis56578 {
					x.orbisPlayerWordBit = spans[1].Children[2].Start
				}
				core.Position = spans[0].Start
				x.PlayerCore = readOpaqueBits(core, 72)
				core.Position = spans[0].Start
				state := readPlayerSensorState(core)
				if core.err != nil {
					return out, core.err
				}
				x.PlayerState = &state
			}
			x.NativeFields = make(map[int]uint64)
			fields := selectedSchemas[handle].Fields
			for i, span := range spans {
				// The scanner flattens top-level array repetitions. Each group
				// uses the same descriptor fields; its flattened span index can
				// exceed the descriptor's field count.
				field := fields[i%len(fields)]
				if !span.Present || field.Nested != 0 {
					continue
				}
				start := span.Start
				if field.Presence {
					start++
				}
				x.NativeFields[i] = readMSBUintBits(r.Data, start, field.Width)
			}
			x.Sequence = uint32(r.u(32))
			out.Records = append(out.Records, x)
			continue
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
				case 0x80800478:
					v.BoundEntity = &ObjectBoundEntitySenseState{HasParent: r.bit(), ParentCharacterKey: r.u(64)}
				case 0x808014b3:
					// One mandatory six-bit scalar with bias3, from the
					// native descriptor at01179240. Numeric meaning unknown.
					v.Integers = []int32{int32(r.u(6)) - 3}
				case 0x80802021:
					v.Bool = r.bit()
					v.Integers = []int32{int32(r.u(32) - 0x80000000)}
				case 0x8080244d:
					// Native descriptor0115b6fc: mandatory scalar+00/bool+01,
					// signed scalars+04/+08, then optional quantized real+0c.
					v.Integers = []int32{int32(r.u(6)) - 3}
					v.Bool = r.bit()
					v.Integers = append(v.Integers, int32(r.u(32)-0x80000000), int32(r.u(32)-0x80000000))
					if r.bit() {
						code := uint8(r.u(4))
						v.Unknown0CQuantized = &code
					}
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
// Retail2934 fits header-only80800c87 (99 bits), with no target identity.
// Retail2805 fits80802f35 (463 bits): header, player at native+18, authored
// target token+40, vector+50 and unknown u32+60. These are native offsets,
// not fixed wire offsets. Independent package-token matches favor this layout
// over an equally consuming five-u32 tail; producer binding is unresolved.
// See notes/server-workaround-research.md for the target matches and limits.
type StoryIncident struct {
	Events    []uint16 `json:"events"`
	Arguments []uint32 `json:"arguments,omitempty"`
	Payload   []byte   `json:"payload"`
}

// Marshal encodes8080097d. Native00e2e9ec uses the same envelope for S12;
// the event producer supplies a separately typed payload.
func (in StoryIncident) Marshal() ([]byte, error) {
	if len(in.Events) > 25 || len(in.Arguments) > 25 || len(in.Payload) > 500 {
		return nil, fmt.Errorf("incident exceeds native capacity")
	}
	var w SchemaBitWriter
	w.WriteUint(uint64(len(in.Events)), 5)
	for _, event := range in.Events {
		if event >= 1<<12 {
			return nil, fmt.Errorf("incident event exceeds12 bits")
		}
		w.WriteUint(uint64(event), 12)
	}
	w.WriteBit(in.Arguments != nil)
	if in.Arguments != nil {
		w.WriteUint(uint64(len(in.Arguments)), 5)
		for _, argument := range in.Arguments {
			w.WriteUint(uint64(argument), 32)
		}
	}
	w.WriteUint(uint64(len(in.Payload)), 9)
	for _, b := range in.Payload {
		w.WriteUint(uint64(b), 8)
	}
	return w.Bytes(), nil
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
		out.Arguments = make([]uint32, 0, n)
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

// DecodeSensorIncident2665 reads808008b6: the shared typed incident context
// followed by native uint32+48. This field's intent remains unknown.
func DecodeSensorIncident2665(x StoryIncident) (uint64, StorySensorKey, error) {
	in, err := DecodeTriggerIncident(x)
	if err != nil {
		return 0, StorySensorKey{}, err
	}
	if !in.ownedBy(in.Header.Subject.Key) {
		return 0, StorySensorKey{}, fmt.Errorf("sensor incident subject/player mismatch")
	}
	return in.Header.Subject.Key, StorySensorKey{in.Sensor.Registry, int(in.Sensor.Family), int(in.Sensor.Index)}, nil
}
