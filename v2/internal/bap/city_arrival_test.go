package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestCityArrivalHardwareLifecycle(t *testing.T) {
	for _, split := range []bool{false, true} {
		name := "native"
		if split {
			name = "split-and-coalesced-authority"
		}
		t.Run(name, func(t *testing.T) { testCityArrivalLifecycle(t, split, false) })
	}
}
func TestCityArrivalNaturalMovieRetirement(t *testing.T) {
	testCityArrivalLifecycle(t, true, true)
}

func testCityArrivalLifecycle(t *testing.T, split, natural bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, e := db.Open(ctx, filepath.Join(t.TempDir(), "city.sqlite"), "guardian-intro")
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	server := &Server{Store: store, Registry: NewRegistry()}
	main := &Session{id: "main-city", role: "main", server: server, outbound: make(chan outboundBatch, 32)}
	server.Registry.register(main)
	if e = main.selectStoryInstance(ctx, true, 1, "city-arrival"); e != nil {
		t.Fatal(e)
	}
	a := main.missionInstance()
	s := &Session{id: "activity-city", role: "activity", server: server, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 32)}
	a.sockets[0] = s
	server.Registry.register(s)
	for _, v := range []*Session{main, s} {
		go func(v *Session) {
			for {
				select {
				case <-ctx.Done():
					return
				case b := <-v.outbound:
					if b.done != nil {
						b.done <- nil
					}
				}
			}
		}(v)
	}
	// Completion incidents cannot advance an instance before its movie runs.
	for _, name := range []string{"city-movie-0-ended", "city-movie-1-retired"} {
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Fatal(err)
		}
		req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.handleCityArrival(ctx, Plaintext{Payload: f.CapturedRequestPayload}, req, 1); err != nil {
			t.Fatal(err)
		}
		if s.restorationSent[name] {
			t.Fatalf("premature transition %s", name)
		}
	}
	p, e := resolveRepoRelativePath(cityArrivalSource)
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), 4<<20)
	ord := map[SelectedAccountKind]int{}
	for sc.Scan() {
		r, e := parseFixtureFrame(sc.Bytes())
		if e != nil {
			t.Fatal(e)
		}
		if r.ConnIndex != 2 || r.ID != int(MsgSelectedAccountReq) {
			continue
		}
		if split && r.FrameOrder == 3577 && r.Context == 20 {
			// RPCS3's warm load sends Current and OtherFlags independently.
			r.Payload = append(bytes.Clone(r.Payload[:21]), 0xa2, 0x02, 0x00)
			binary.BigEndian.PutUint32(r.Payload[13:17], 3)
		}
		if split && r.FrameOrder == 3662 && r.Context == 47 {
			continue
		}
		if split && r.FrameOrder == 3660 && r.Context == 45 {
			// Live trial I reports Current26 and goal3 in a single C15.
			d, ok := decodeWorldAuthority(r.Payload[21:])
			if !ok {
				t.Fatal("invalid reference current")
			}
			goal, ok, err := LoadSelectedAccountBurstFixture("city-second-goal")
			if err != nil || !ok {
				t.Fatal(err)
			}
			g, ok := decodeWorldAuthority(goal.CapturedRequestPayload[21:])
			if !ok {
				t.Fatal("invalid reference goal")
			}
			d.GoalState = g.GoalState
			var w SchemaBitWriter
			w.WriteBit(true)
			writeWorldDelta(&w, d)
			r.Payload = append(bytes.Clone(r.Payload[:21]), w.Bytes()...)
			binary.BigEndian.PutUint32(r.Payload[13:17], uint32(len(w.Bytes())))
		}
		req, e := ParseSelectedAccountRequest(r.Payload)
		if e != nil {
			t.Fatal(e)
		}
		if natural && req.Kind == SAIncident {
			_, event, ok := cityMovieIncident(r.Payload[21:], selectedCharacterResourceKey)
			if ok && event == 1393 {
				continue
			}
		}
		ord[req.Kind]++
		if e = s.handleCityArrival(ctx, Plaintext{Payload: r.Payload, Context: r.Context}, req, ord[req.Kind]); e != nil {
			t.Fatalf("frame%d: %v", r.FrameOrder, e)
		}
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	for _, phase := range []string{"setup", "heartbeat-2", "first-content", "player-started", "movie-0-ended", "movie-0-retired", "second-snapshot", "second-ownership", "second-loaded", "second-current", "second-goal", "second-ready", "second-start", "movie-1-retired", "unload"} {
		if natural && phase == "movie-0-ended" {
			continue
		}
		if !s.restorationSent["city-"+phase] {
			t.Errorf("missing phase %s", phase)
		}
	}
	_, c, e := store.SelectedAccount(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var pstate struct {
		History []uint8 `json:"native_history"`
	}
	if e = json.Unmarshal([]byte(c.ProgressionJSON), &pstate); e != nil {
		t.Fatal(e)
	}
	if len(pstate.History) <= 41 || pstate.History[41] != 3 {
		t.Fatal("City history41 not persisted")
	}
	if pstate.History[40] == 3 {
		t.Fatal("cinematic completion fabricated combat completion")
	}
}

func TestCityArrivalRejectsForeignAndTruncatedMovieEvents(t *testing.T) {
	f, ok, e := LoadSelectedAccountBurstFixture("city-movie-0-ended")
	if e != nil || !ok {
		t.Fatal(e)
	}
	index, event, ok := cityMovieIncident(f.CapturedRequestPayload[21:], selectedCharacterResourceKey)
	if !ok || index != 0 || event != 1393 {
		t.Fatalf("native incident %d %d %v", index, event, ok)
	}
	if _, _, ok = cityMovieIncident(f.CapturedRequestPayload[21:], selectedCharacterResourceKey+1); ok {
		t.Fatal("accepted foreign player")
	}
	for n := 0; n < len(f.CapturedRequestPayload)-21; n++ {
		if _, _, ok = cityMovieIncident(f.CapturedRequestPayload[21:21+n], selectedCharacterResourceKey); ok {
			t.Fatal("accepted truncated event")
		}
	}
}

func TestActivityPrepClocksPreserveVariableLengthSchemas(t *testing.T) {
	for _, name := range []string{"city-prep-2", "guardian-prep-2", ResourceFixtureVenusMissionActivityPrepTwo} {
		f, ok, e := LoadNamedResourceFixture(name)
		if e != nil || !ok {
			t.Fatal(e)
		}
		got, changed := rewriteVenusActivityPrepTimes(f.Payload, venusActivityPrepClocks{Unix: 1800000001, GlobalTicks: 0x12345678, SelectedTicks: 0x456789ab, RewriteTicks: true})
		if !changed {
			t.Fatalf("%s not projected", name)
		}
		list, e := ParseResourceListPayload(got)
		if e != nil {
			t.Fatal(e)
		}
		c, ok := findResourceChild(list, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
		if !ok {
			t.Fatal("missing character")
		}
		spans, e := selectedFieldSpans(c.Body)
		if e != nil {
			t.Fatalf("%s corrupt schema: %v", name, e)
		}
		original, _ := findResourceChild(f.List, BAP7BTokenSelectedActivity, selectedCharacterResourceKey)
		old, e := selectedFieldSpans(original.Body)
		if e != nil {
			t.Fatal(e)
		}
		for i, span := range spans {
			if span.Start != old[i].Start || span.End != old[i].End || span.Present != old[i].Present {
				t.Fatalf("%s changed presence/width of field%d", name, i)
			}
			if i != 9 && i != 14 {
				for b := span.Start; b < span.End; b++ {
					if bitAt(c.Body, b) != bitAt(original.Body, b) {
						t.Fatalf("changed non-clock field%d", i)
					}
				}
			}
		}
	}
}

func TestCityFlyInStartsAfterSceneAcknowledgement(t *testing.T) {
	f, ok, err := LoadSelectedAccountBurstFixture("city-second-start")
	if err != nil || !ok {
		t.Fatal(err)
	}
	found := false
	for _, response := range f.Responses {
		if response.RowKind != SASensorAuthUpdate {
			continue
		}
		records, err := readInitialSensorRecords(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		record, ok := records[StorySensorKey{0x2fe7dbe6, 6, 1}]
		if ok && record.Bits == 169 && readMSBUintBits(record.Data, 34, 32) == 2 {
			found = true
		}
	}
	if !found {
		t.Fatal("missing fly-in movie start after C24")
	}
}
