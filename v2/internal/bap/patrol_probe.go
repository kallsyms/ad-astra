package bap

// Opt-in file-based experiment harness for this local preservation server.
// It never changes inventory or ownership. The supplied fixed
// S05 record body is re-enveloped with the active stream's epoch and sequence.
import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
)

type patrolSensorProbe struct {
	ID      string  `json:"id"`
	Role    int     `json:"role"`
	Bubble  int     `json:"bubble"`
	Phase   string  `json:"phase,omitempty"`
	RowKind uint32  `json:"row_kind,omitempty"`
	Tick    *uint32 `json:"tick,omitempty"`
	BodyHex string  `json:"body_hex"`
}

func decodePatrolSensorProbe(data []byte) (patrolSensorProbe, []byte, error) {
	var p patrolSensorProbe
	if len(data) > 2<<20 {
		return p, nil, fmt.Errorf("probe exceeds limit")
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return p, nil, err
	}
	if len(p.ID) == 0 || len(p.ID) > 128 || p.Role < 1 || p.Role > 3 || p.Bubble != 48 {
		return p, nil, fmt.Errorf("invalid probe scope")
	}
	if p.Phase != "" && !(p.Phase == "scene" && p.Role == 3) && !(p.Phase == "scene-add" && p.Role == 1) && !(p.Phase == "bootstrap-choice" && p.Role == 1) {
		return p, nil, fmt.Errorf("invalid probe phase")
	}
	if p.Tick != nil && (p.Phase != "" || p.RowKind == 1 || *p.Tick == 0 || *p.Tick > 0x7ffffffe) {
		return p, nil, fmt.Errorf("tick override requires live sensor records and a bounded positive tick")
	}
	b, err := hex.DecodeString(p.BodyHex)
	if err != nil {
		return p, nil, err
	}
	if p.RowKind == 1 {
		// Only the two complete Cosmodrome descriptor layouts used by this
		// experiment. This never accepts membership or inventory rows.
		want := 195
		if p.Role == 1 {
			want = 351
		}
		if p.Phase != "" || len(b) != want || readMSBUintBits(b, globalActivityBubbleCountBit, 32) != 0x80000016 {
			return p, nil, fmt.Errorf("invalid global descriptor probe")
		}
		return p, b, nil
	}
	if p.RowKind != 0 && p.RowKind != 5 {
		return p, nil, fmt.Errorf("unsupported probe row")
	}
	if _, _, err = filterSensorRecordKeys(b, nil); err != nil {
		return p, nil, err
	}
	if p.Phase == "bootstrap-choice" {
		_, err = patrolChoiceProbeFields(b)
		if err != nil {
			return p, nil, err
		}
	}
	return p, b, nil
}

// These three family-16 records differ only in field 7 in the September 11
// Patrol bootstrap. That field feeds a client weighted choice; the chosen
// objects' gameplay meaning is not established. Keep all other fields live.
type patrolChoiceField struct {
	start int
	value uint64
}

func patrolChoiceProbeFields(body []byte) (map[[2]uint64]patrolChoiceField, error) {
	if _, _, err := filterSensorRecordKeys(body, nil); err != nil {
		return nil, err
	}
	r := newBubbleReader(body)
	r.u(42)
	fields := make(map[[2]uint64]patrolChoiceField)
	for r.bit() {
		key, variant, index, n := r.u(32), r.u(7), r.u(16), r.u(32)
		id := [2]uint64{key, index}
		_, duplicate := fields[id]
		allowed := key == 0x4786c0e0 && index == 32771 || key == 0x0ec11855 && (index == 32948 || index == 32950)
		start := r.BitOffset()
		if !allowed || duplicate || variant != 17 || n != 341 || readMSBUintBits(body, start, 2) != 3 {
			return nil, fmt.Errorf("choice probe requires unique, complete captured family-16 records")
		}
		fields[id] = patrolChoiceField{start, readMSBUintBits(body, start+112, 32)}
		for ; n > 0; n-- {
			r.bit()
		}
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("empty choice probe")
	}
	return fields, nil
}

func (s *Session) patrolBootstrapChoiceProbe(base []byte) ([]byte, error) {
	if s.server == nil || s.server.PatrolSensorProbeFile == "" || s.restorationSocket != 1 {
		return base, nil
	}
	f, err := os.Open(s.server.PatrolSensorProbeFile)
	if os.IsNotExist(err) {
		return base, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	if err != nil {
		return nil, err
	}
	p, body, err := decodePatrolSensorProbe(data)
	if err != nil {
		return nil, err
	}
	if p.Phase != "bootstrap-choice" {
		return base, nil
	}
	fields, err := patrolChoiceProbeFields(body)
	if err != nil {
		return nil, err
	}
	if _, _, err := filterSensorRecordKeys(base, nil); err != nil {
		return base, nil
	}
	out := append([]byte(nil), base...)
	r := newBubbleReader(base)
	r.u(42)
	for r.bit() {
		key, variant, index, n := r.u(32), r.u(7), r.u(16), r.u(32)
		start := r.BitOffset()
		if field, ok := fields[[2]uint64{key, index}]; ok && variant == 17 && n == 341 && readMSBUintBits(base, start, 2) == 3 {
			writeMSBUintBits(out, start+112, 32, field.value)
			slog.Info("Patrol bootstrap choice probe", "id", p.ID, "key", fmt.Sprintf("%08x", key), "index", int(index)-32768, "decoded_value", int64(field.value)-0x80000000)
		}
		for ; n > 0; n-- {
			r.bit()
		}
	}
	return out, nil
}

// Caller holds the activity lock; only a completed first Mothyards entry may
// consume this diagnostic. Invalid input is logged and leaves the game alone.
func (s *Session) sendPatrolSensorProbe(ctx context.Context, req SelectedAccountRequest) error {
	if s.server == nil || s.server.PatrolSensorProbeFile == "" {
		return nil
	}
	s.mu.Lock()
	active := s.mothyardsHandoff.crossed && s.mothyardsHandoff.current != nil && s.mothyardsHandoff.current.Index == 48
	role := s.restorationSocket
	s.mu.Unlock()
	if !active {
		return nil
	}
	f, err := os.Open(s.server.PatrolSensorProbeFile)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	f.Close()
	if err != nil {
		return err
	}
	p, body, err := decodePatrolSensorProbe(data)
	if err != nil {
		slog.Warn("Patrol sensor probe rejected", "error", err)
		return nil
	}
	if p.Role != role || p.Phase != "" {
		return nil
	}
	s.mu.Lock()
	key := "diagnostic-probe:" + p.ID
	if s.restorationSent[key] {
		s.mu.Unlock()
		return nil
	}
	if p.Tick != nil && *p.Tick <= s.restorationWire().sensorSequence {
		s.mu.Unlock()
		slog.Warn("Patrol sensor probe rejected", "id", p.ID, "error", "tick would rewind active stream")
		return nil
	}
	if s.restorationSent == nil {
		s.restorationSent = make(map[string]bool)
	}
	s.restorationSent[key] = true
	var response SelectedAccountResponse
	if p.RowKind == 1 {
		response = s.restorationWire().response(req.ServiceToken, SAGlobalActivityState, body)
	} else {
		if p.Tick != nil {
			s.restorationWire().sensorSequence = *p.Tick - 1
		}
		response = s.restorationWire().sensorResponse(req.ServiceToken, body)
	}
	s.mu.Unlock()
	slog.Info("Patrol sensor probe", "id", p.ID, "role", role, "row_kind", response.RowKind, "body_bytes", len(body))
	return s.sendSelectedAccountResponsesAndWait(ctx, []SelectedAccountResponse{response})
}

// A separate initial-scene experiment distinguishes initialization-only fields
// from updates applied after entry. Primary additions preserve live player state.
func (s *Session) patrolSceneProbe(base []byte) ([]byte, error) {
	if s.server == nil || s.server.PatrolSensorProbeFile == "" || !s.patrolProfileActive() {
		return base, nil
	}
	f, err := os.Open(s.server.PatrolSensorProbeFile)
	if os.IsNotExist(err) {
		return base, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	if err != nil {
		return nil, err
	}
	p, body, err := decodePatrolSensorProbe(data)
	if err != nil {
		slog.Warn("Patrol sensor probe rejected", "error", err)
		return base, nil
	}
	if p.Phase == "bootstrap-choice" {
		return s.patrolBootstrapChoiceProbe(base)
	}
	if p.Role != s.restorationSocket || (p.Phase != "scene" && p.Phase != "scene-add") {
		return base, nil
	}
	if p.Phase == "scene-add" {
		body, err = appendPatrolProbeRecords(base, body)
		if err != nil {
			return nil, err
		}
	}
	slog.Info("Patrol initial scene probe", "id", p.ID, "role", p.Role, "body_bytes", len(body))
	return body, nil
}

// Preserve the live common/player records while adding a disjoint captured
// primary resource set. The diagnostic cannot replace family 4786c0e0 here.
func appendPatrolProbeRecords(base, extra []byte) ([]byte, error) {
	if _, _, err := filterSensorRecordKeys(base, nil); err != nil {
		return nil, err
	}
	var w SchemaBitWriter
	for i := 0; i < 42; i++ {
		w.WriteBit(readMSBUintBits(base, i, 1) != 0)
	}
	seen := make(map[[3]uint64]bool)
	for part, body := range [][]byte{base, extra} {
		if _, _, err := filterSensorRecordKeys(body, nil); err != nil {
			return nil, err
		}
		r := newBubbleReader(body)
		r.u(42)
		for r.bit() {
			key, variant, index, n := r.u(32), r.u(7), r.u(16), r.u(32)
			id := [3]uint64{key, variant, index}
			if seen[id] || part == 1 && key == 0x4786c0e0 {
				return nil, fmt.Errorf("overlapping probe record")
			}
			seen[id] = true
			w.WriteBit(true)
			w.WriteUint(key, 32)
			w.WriteUint(variant, 7)
			w.WriteUint(index, 16)
			w.WriteUint(n, 32)
			for ; n > 0; n-- {
				w.WriteBit(r.bit())
			}
		}
	}
	w.WriteBit(false)
	return w.Bytes(), nil
}
