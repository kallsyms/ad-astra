package bap

import "testing"

func TestInitialParticipationHasNoCapturedNetworkSession(t *testing.T) {
	var w SchemaBitWriter
	writeInitialParticipation(&w)
	r := newBubbleReader(w.Bytes())
	if !r.bit() {
		t.Fatal("missing selected field")
	}
	spans, err := scanSelectedSchema(r, SchemaActivityParticipation, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !spans[0].Present || spans[1].Present {
		t.Fatal("invalid initial participation")
	}
	r.Position = spans[0].Start + 1
	fields, err := scanSelectedSchema(r, 0x8080179e, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	r.Position = fields[2].Start + 1
	if r.u(32) != 0x3f800000 {
		t.Fatal("participation scale is not one")
	}
}

func syntheticParticipation(phase, state int, ready bool) []byte {
	var w SchemaBitWriter
	var emit func(uint32, int)
	emit = func(handle uint32, count int) {
		s := selectedSchemas[handle]
		n := 1
		if s.Capacity > 0 {
			n = s.Capacity
			if count >= 0 {
				n = count
			}
		}
		for range n {
			for i, f := range s.Fields {
				if f.Presence {
					w.WriteBit(true)
				}
				if f.Nested != 0 {
					count := -1
					if f.Counted {
						count = 0
					}
					emit(f.Nested, count)
				} else {
					v := uint64(0)
					if handle == 0x808018e5 && i == 1 {
						v = uint64(phase ^ 128)
					}
					if handle == 0x808018e5 && i == 3 {
						v = uint64(state)
					}
					if handle == 0x80801927 && i == 6 {
						v = 128
						if ready {
							v++
						}
					}
					w.WriteUint(v, f.Width)
				}
			}
		}
	}
	emit(SchemaActivityParticipation, -1)
	return w.Bytes()
}

func TestParticipationIgnoresHeartbeatCount(t *testing.T) {
	stage := 0
	for _, step := range []struct {
		phase, state, want, repeats int
		ready                       bool
	}{
		{0, 0, 1, 15, false}, // an arbitrarily long opening movie
		{5, 4, 2, 4, false},
		{0, 5, 3, 7, false},
		{0, 5, 4, 8, true},
		{2, 4, 5, 10, true},
	} {
		for range step.repeats {
			body := syntheticParticipation(step.phase, step.state, step.ready)
			report, err := DecodeActivityParticipation(body)
			if err != nil {
				t.Fatal(err)
			}
			stage = guardianParticipationStage(report, stage)
			if stage != step.want {
				t.Fatalf("stage %d want %d", stage, step.want)
			}
			if _, err := DecodeActivityParticipation(body[:len(body)-1]); err == nil {
				t.Fatal("accepted truncated report")
			}
		}
	}
}

func TestParticipationCatchesUpAfterWarmLoad(t *testing.T) {
	stage := guardianParticipationStage(ActivityParticipationReport{}, 0)
	stage = guardianParticipationStage(ActivityParticipationReport{Phase: 0, State: 5, Ready: true}, stage)
	if stage != 4 {
		t.Fatalf("skipped transient loading report: stage %d", stage)
	}
	if got := guardianParticipationStage(ActivityParticipationReport{Phase: 2, State: 4, Ready: true}, stage); got != 5 {
		t.Fatalf("ready stage %d", got)
	}
}
