package bap

import "fmt"

// Family 1 uses schema 80800357. Names remain structural until the client
// controller semantics are established. Quantized values are raw codes, not
// inferred health or normalized fractions. Only complete supported batches
// are returned; an unknown family or nested state rejects the entire message.
type ControllerSenseRecord struct {
	Sensor      StorySensorKey
	Fields      [6]*uint32
	Mode, State int
	Flags       [2]bool
	Values      [24]*uint8
	Sequence    uint32
}

func DecodeControllerSense(data []byte) ([]ControllerSenseRecord, error) {
	r := newBubbleReader(data)
	if r.u(10) != 0 {
		return nil, fmt.Errorf("unsupported controller prefix")
	}
	var out []ControllerSenseRecord
	limit := sensedRecordLimit(len(data))
	for r.bit() && r.err == nil {
		if len(out) >= limit {
			return nil, fmt.Errorf("controller record count exceeds message framing")
		}
		x := ControllerSenseRecord{Sensor: StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}}
		if x.Sensor.Variant != 1 || !r.bit() {
			return nil, fmt.Errorf("unsupported controller record")
		}
		for n, width := range []int{31, 31, 31, 6, 7, 31} {
			if r.bit() {
				v := uint32(r.u(width))
				x.Fields[n] = &v
			}
		}
		x.Mode, x.State = int(r.u(2))-1, int(r.u(3))-1
		x.Flags = [2]bool{r.bit(), r.bit()}
		if r.bit() {
			return nil, fmt.Errorf("unsupported controller nested 80804252")
		}
		if r.bit() {
			for n := range x.Values {
				if r.bit() {
					v := uint8(r.u(7))
					x.Values[n] = &v
				}
			}
		}
		x.Sequence = uint32(r.u(32))
		out = append(out, x)
	}
	if err := storyPadding(r, len(data)); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty controller update")
	}
	return out, nil
}
