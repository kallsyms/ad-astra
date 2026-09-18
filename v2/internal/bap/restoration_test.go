package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestRestorationDirectorAndReturnToTower(t *testing.T) {
	registry := NewRegistry()
	s := &Session{id: "main-1", role: "main", server: &Server{Registry: registry}, outbound: make(chan outboundBatch, 2)}
	registry.register(s)
	activity := &Session{server: s.server, role: "activity"}
	selectActivity := func(raw []byte) []byte {
		t.Helper()
		e := wire.NewEncoder()
		e.Varint(1, 2)
		e.Varint(2, 4)
		e.Varint(3, 0x1234)
		e.Bytes(11, raw)
		if err := s.handleDirector(context.Background(), Plaintext{ID: MsgDirectorActivityReq, Context: 44, Payload: e.BytesValue()}); err != nil {
			t.Fatal(err)
		}
		batch := <-s.outbound
		if len(batch.messages) != 1 || batch.messages[0].context != 44 {
			t.Fatal("unexpected Director response")
		}
		return batch.messages[0].payload
	}
	got := selectActivity(restorationDirectorSelectionRaw)
	f, ok, err := LoadDirectorActivityStatusFixture(directorFixtureRestoration)
	if err != nil || !ok {
		t.Fatalf("load: %v %v", ok, err)
	}
	want, ok := RewriteDirectorActivityStatusToken(f.Payload, encodeProtoVarint(0x1234))
	if !ok || !bytes.Equal(got, want) {
		t.Fatal("Restoration Director payload/token mismatch")
	}
	if s.worldMissionSelected || !activity.restorationSelectionActive() || activity.serviceSelectLocator() != "ad-astra@"+activity.id+"@tiger.service" {
		t.Fatal("Restoration incorrectly classified")
	}
	for from, to := range restorationResourceNames {
		if names := s.resourceFixtureNamesForProfile("", from); len(names) != 1 || names[0] != to {
			t.Fatalf("wrong resource profile: %v", names)
		}
	}
	selectActivity(towerDirectorSelectionRaw)
	if activity.restorationSelectionActive() || activity.serviceSelectLocator() != "ad-astra@"+activity.id+"@tiger.service" {
		t.Fatal("Restoration leaked into next Tower launch")
	}
	selectActivity(venusIshtarDirectorSelectionRaw)
	if !s.worldMissionSelected || activity.restorationSelectionActive() {
		t.Fatal("explicit Venus research launch regressed")
	}
	// Another Earth story node must not silently become Venus.
	selectActivity([]byte{0x08, 0xc2, 0x95, 0xf3, 0xcf, 0x0b, 0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06})
	if s.worldMissionSelected {
		t.Fatal("unknown story selection became Venus")
	}
}

func TestRestorationBootstrapCaptureAndLiveToken(t *testing.T) {
	for name, def := range selectedAccountFixtureDefs {
		if def.source != restorationFixtureSource || strings.HasPrefix(name, "warmind-") || strings.HasPrefix(name, "dark-within-") {
			continue
		}
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok || len(fixture.Responses) == 0 {
			t.Fatalf("%s: ok=%v err=%v", name, ok, err)
		}
	}
	f, _, err := LoadSelectedAccountBurstFixture("restoration-heartbeat-1")
	if err != nil {
		t.Fatal(err)
	}
	b := f.Responses[0].Body
	if len(b) != 342 {
		t.Fatalf("global state len %d", len(b))
	}
	for _, field := range []struct {
		offset, width int
		want          uint64
	}{
		{globalActivityBubbleCountBit, 32, 0x80000016},
		{globalActivityInsertionPointBit, 10, 57},
		{globalActivitySpawnHashBit, 32, 0x2ea8fb98},
		{globalActivityChecksumBit, 32, 0x31429b32},
		{venusActivityDescriptorResolvedIndexBit, 16, 0x80a3},
	} {
		if got := readMSBUintBits(b, field.offset, field.width); got != field.want {
			t.Fatalf("global field %x: %x != %x", field.offset, got, field.want)
		}
	}
	scenario := encodeBiasedU8String("act_cosmo_m0_5_hangar", 40)
	for i, want := range scenario {
		if got := readMSBUintBits(b, venusScenarioIdentifierBit+i*8, 8); got != uint64(want) {
			t.Fatal("wrong scenario")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s := &Session{restorationSelected: true, outbound: make(chan outboundBatch, 1)}
	run := func(name string) []SelectedAccountResponse {
		t.Helper()
		f, _, err := LoadSelectedAccountBurstFixture(name)
		if err != nil {
			t.Fatal(err)
		}
		req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		req.ServiceToken = [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
		done := make(chan error, 1)
		go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Context: 88, Payload: req.Marshal()}) }()
		var batch outboundBatch
		select {
		case batch = <-s.outbound:
		case err := <-done:
			t.Fatalf("no burst: %v", err)
		}
		batch.done <- nil
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		var out []SelectedAccountResponse
		for _, m := range batch.messages {
			r, err := ParseSelectedAccountResponse(m.payload)
			if err != nil {
				t.Fatal(err)
			}
			if r.ServiceToken != req.ServiceToken {
				t.Fatal("captured token leaked")
			}
			out = append(out, r)
		}
		return out
	}
	if got := run("restoration-setup"); len(got) != 4 {
		t.Fatalf("join responses %d", len(got))
	}
	if got := run("restoration-heartbeat-1"); len(got) != 3 {
		t.Fatalf("heartbeat responses %d", len(got))
	}
	unknown := NewSelectedAccountRequest([8]byte{}, SelectedAccountKind(6), []byte{1, 2, 3}, [4]byte{})
	if err := s.handleSelectedAccount(ctx, Plaintext{Context: 90, Payload: unknown.Marshal()}); err != nil {
		t.Fatal(err)
	}
	if len(s.outbound) != 0 {
		t.Fatal("unsupported story sense leaked Tower response")
	}
}

func TestRestorationPrepInterleaveAndLiveVersions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	registry := NewRegistry()
	server := &Server{Registry: registry}
	main := &Session{id: "main-1", role: "main", server: server, restorationSelected: true, outbound: make(chan outboundBatch, 2)}
	activity := &Session{id: "activity-2", role: "activity", server: server, outbound: make(chan outboundBatch, 3)}
	registry.register(main)
	registry.register(activity)
	setup, _, err := LoadSelectedAccountBurstFixture("restoration-setup")
	if err != nil {
		t.Fatal(err)
	}
	live := append([]byte(nil), setup.CapturedRequestPayload...)
	copy(live[1:9], []byte{1, 2, 3, 4, 5, 6, 7, 8})
	activity.noteSelectedAccountSetup(setup.CapturedRequestPayload, live)
	activity.restorationSent = map[string]bool{"restoration-setup": true, "restoration-heartbeat-1": true}
	f, _, err := LoadSelectedAccountBurstFixture("restoration-heartbeat-2")
	if err != nil {
		t.Fatal(err)
	}
	req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	req.ServiceToken = [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	done := make(chan error, 1)
	go func() {
		done <- activity.handleRestorationSelectedAccount(ctx, Plaintext{Context: 55, Payload: req.Marshal()}, req, 2)
	}()
	sequences := map[uint32]uint32{} // all live resource allocators start at revision one
	for _, step := range []struct {
		s     *Session
		kinds []SelectedAccountKind
		count int
	}{
		{activity, []SelectedAccountKind{5, 1, 2}, 3}, {main, nil, 3}, {activity, []SelectedAccountKind{11, 1, 2}, 3}, {main, nil, 1}, {activity, []SelectedAccountKind{18}, 1},
	} {
		var batch outboundBatch
		select {
		case batch = <-step.s.outbound:
		case <-ctx.Done():
			t.Fatal("interleave timed out")
		case err := <-done:
			t.Fatalf("early finish: %v", err)
		}
		if len(batch.messages) != step.count {
			t.Fatalf("batch size %d, want %d", len(batch.messages), step.count)
		}
		for i, m := range batch.messages {
			if step.s == activity {
				response, err := ParseSelectedAccountResponse(m.payload)
				if err != nil || response.RowKind != step.kinds[i] || response.ServiceToken != req.ServiceToken {
					t.Fatalf("activity response %v %v", response.RowKind, err)
				}
			} else {
				list, err := ParseResourceListPayload(m.payload)
				if err != nil {
					t.Fatal(err)
				}
				for _, parent := range list.Parents {
					if parent.Sequence != sequences[parent.Type]+1 {
						t.Fatalf("parent %d has captured sequence gap: %d", parent.Type, parent.Sequence)
					}
					sequences[parent.Type] = parent.Sequence
				}
			}
		}
		batch.done <- nil
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestRestorationAuthorityToleratesAdditionalClientReports(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s := &Session{restorationSelected: true, outbound: make(chan outboundBatch, 1)}
	s.restorationSent = map[string]bool{"restoration-setup": true, "restoration-heartbeat-1": true, "restoration-heartbeat-2": true}
	extra := NewSelectedAccountRequest([8]byte{}, SAClientAuthoritativeDataUpdate, make([]byte, 10), [4]byte{})
	for range 2 {
		if err := s.handleSelectedAccount(ctx, Plaintext{Payload: extra.Marshal()}); err != nil {
			t.Fatal(err)
		}
	}
	f, _, err := LoadSelectedAccountBurstFixture("restoration-authority-2")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.handleSelectedAccount(ctx, Plaintext{Payload: f.CapturedRequestPayload}) }()
	select {
	case batch := <-s.outbound:
		if len(batch.messages) != 3 {
			t.Fatalf("authority response count: %d", len(batch.messages))
		}
		batch.done <- nil
	case err := <-done:
		t.Fatalf("missed authority after extra reports: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := s.handleSelectedAccount(ctx, Plaintext{Payload: f.CapturedRequestPayload}); err != nil {
		t.Fatal(err)
	}
	if len(s.outbound) != 0 {
		t.Fatal("duplicate authority replayed old versions")
	}
}

func TestRestorationProfileBoundToActivityConnection(t *testing.T) {
	r := NewRegistry()
	server := &Server{Registry: r}
	main := &Session{id: "main", role: "main", server: server}
	r.register(main)
	tower := &Session{role: "activity", server: server}
	tower.bindRestorationProfile()
	main.restorationSelected = true
	if tower.restorationSelectionActive() {
		t.Fatal("outgoing Tower changed activity profile")
	}
	story := &Session{role: "activity", server: server}
	story.bindRestorationProfile()
	main.restorationSelected = false
	if !story.restorationSelectionActive() {
		t.Fatal("departing story lost its bound profile")
	}
	nextTower := &Session{role: "activity", server: server}
	nextTower.bindRestorationProfile()
	if nextTower.restorationSelectionActive() {
		t.Fatal("story profile leaked into next Tower")
	}
}

func TestRestorationSecondaryDoesNotReusePrimaryJoin(t *testing.T) {
	r := NewRegistry()
	server := &Server{Registry: r}
	main := &Session{id: "main", role: "main", server: server, restorationSelected: true}
	r.register(main)
	first := &Session{id: "activity-1", role: "activity", server: server}
	r.register(first)
	if err := first.bindRestorationProfile(); err != nil {
		t.Fatal(err)
	}
	second := &Session{id: "activity-2", role: "activity", server: server}
	r.register(second)
	if err := second.bindRestorationProfile(); err != nil {
		t.Fatal(err)
	}
	if second.restorationSocket != 2 || second.currentServiceToken() == first.currentServiceToken() || second.serviceSelectLocator() != "ad-astra@"+second.id+"@tiger.service" {
		t.Fatal("secondary did not receive distinct identity/profile")
	}
	first.closed.Store(true)
	if err := second.bindRestorationProfile(); err != nil {
		t.Fatalf("fresh retry after disconnect rejected: %v", err)
	}
}

func TestRestorationIgnoresAuthorityBeforeBootstrap(t *testing.T) {
	f, _, err := LoadSelectedAccountBurstFixture("restoration-authority-2")
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{restorationSelected: true, outbound: make(chan outboundBatch, 1)}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := s.handleSelectedAccount(ctx, Plaintext{Payload: f.CapturedRequestPayload}); err != nil {
		t.Fatal(err)
	}
	if len(s.outbound) != 0 || s.restorationSent["restoration-authority-2"] {
		t.Fatal("out-of-order authority advanced bootstrap")
	}
}

func TestRestorationOpeningRequestsAreContentKeyed(t *testing.T) {
	for _, name := range []string{
		"restoration-sense-start", "restoration-player-ready",
		"restoration-steppes-authority-1", "restoration-steppes-authority-2",
		"restoration-opening-objective",
	} {
		f, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			t.Fatalf("%s: %v", name, err)
		}
		r, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
		if err != nil {
			t.Fatal(err)
		}
		if got := restorationFixtureForRequest(r, 99); got != name {
			t.Fatalf("%s selected %q", name, got)
		}
		if name == "restoration-player-ready" {
			// Same byte length, different sensor: must not advance the opening.
			p := append([]byte(nil), f.CapturedRequestPayload...)
			p[23] ^= 0x10
			r, _ = ParseSelectedAccountRequest(p)
			if got := restorationFixtureForRequest(r, 99); got != "" {
				t.Fatalf("unrelated sensor selected %s", got)
			}
		}
	}
}

func TestRestorationSecondaryReadyUsesContentNotFragmentCount(t *testing.T) {
	// Hardware frame 2132 follows the variable-size initial sensed batches.
	schema, err := hex.DecodeString("003afed1b400a007a8000000104a0000000100")
	if err != nil || !restorationSecondarySenseReady(schema) {
		t.Fatal("captured local-state readiness report not recognized")
	}
	other := append([]byte(nil), schema...)
	writeMSBUintBits(other, 50, 16, 32768+34)
	if restorationSecondarySenseReady(other) || restorationSecondarySenseReady(schema[:18]) {
		t.Fatal("unrelated/truncated report accepted")
	}
}
