package bap

import (
	"bytes"
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestRestorationDirectorAndReturnToTower(t *testing.T) {
	t.Parallel()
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
	if !(activity.generatedStoryActive()) || activity.serviceSelectLocator() != "ad-astra@"+activity.id+"@tiger.service" {
		t.Fatal("Restoration incorrectly classified")
	}
	selectActivity(towerDirectorSelectionRaw)
	if (activity.generatedStoryActive()) || activity.serviceSelectLocator() != "ad-astra@"+activity.id+"@tiger.service" {
		t.Fatal("Restoration leaked into next Tower launch")
	}
	selectActivity(venusIshtarDirectorSelectionRaw)
	venus := s.missionInstance()
	if !activity.generatedStoryActive() || venus == nil ||
		venus.kind != "ishtar-collective" || venus.selection != venusIshtarActivity ||
		venus.policy == nil || !venus.policy.StoryProtocol || venus.policy.Adapter == nil {
		t.Fatal("ordinary184 did not bind its registered Venus mission adapter")
	}
	// Another Earth story node must not silently become Venus.
	selectActivity([]byte{0x08, 0xc2, 0x95, 0xf3, 0xcf, 0x0b, 0x10, 0xf4, 0xb3, 0xa6, 0xa4, 0x06})
	if current := s.missionInstance(); current != nil && current.kind == "ishtar-collective" {
		t.Fatal("unknown story selection retained the Venus mission")
	}
}
