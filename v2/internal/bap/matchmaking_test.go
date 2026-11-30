package bap

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestStrikeSoloSearchAllowsClientLaunch(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	srv := &Server{Registry: r}
	now := time.Now()
	var sessions []*Session
	for i := range strikeFireteamSize {
		s := &Session{
			id: fmt.Sprint(i), authenticatedAccountID: fmt.Sprint(i),
			role: "main", server: srv, outbound: make(chan outboundBatch, 1),
		}
		sessions = append(sessions, s)
		r.matchmaker.enter(s, devilsLairSelection, now)
		r.matchmaker.publish(s, bytes.Repeat([]byte{byte(i + 1)}, 60), s.id)
	}
	// Concurrent searches remain independent until shared strike replication is supported.
	for _, guest := range sessions[1:] {
		if _, name := r.matchmaker.candidate(guest); name != guest.id {
			t.Fatal("solo search offered another account")
		}
	}
	// The native client requests launch when ready. The server must acknowledge
	// it even though the incomplete-fireteam fallback deadline is still ahead.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := sessions[0].handleDirector(ctx, Plaintext{Context: 42, Payload: []byte{0x08, 2, 0x10, 3, 0x18, 123}})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case batch := <-sessions[0].outbound:
		if len(batch.messages) != 1 {
			t.Fatalf("launch responses: %d", len(batch.messages))
		}
		msg := batch.messages[0]
		if msg.msgID != MsgDirectorActivityResp || msg.context != 42 || !bytes.Equal(msg.payload, []byte{0, 0xc8, 8, 3, 0x10, 123, 0x2a, 0}) {
			t.Fatal("early launch did not receive the native success response")
		}
	default:
		t.Fatal("launch acknowledgement deferred")
	}
	if deadline := r.matchmaker.groups[0].deadline; !deadline.Equal(now.Add(strikeMatchmakingWait)) || !time.Now().Before(deadline) {
		t.Fatal("launch waited for or changed the search deadline")
	}
}

func TestStrikeConcurrentSearchCleanup(t *testing.T) {
	t.Parallel()
	m := new(strikeMatchmaker)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := &Session{id: fmt.Sprint(i), authenticatedAccountID: fmt.Sprint(i)}
			for range 10 {
				now := time.Now()
				m.enter(s, devilsLairSelection, now)
				m.publish(s, make([]byte, 60), s.id)
				m.candidate(s)
				m.count(now)
				m.launching(s)
				m.remove(s)
			}
		}()
	}
	wg.Wait()
	if players, groups := m.count(time.Now()); players != 0 || groups != 0 {
		t.Fatalf("searches leaked: %d %d", players, groups)
	}
}
func TestStrikeSearchCompatibilityAndCancellation(t *testing.T) {
	t.Parallel()
	m := new(strikeMatchmaker)
	now := time.Now()
	a := &Session{authenticatedAccountID: "a"}
	b := &Session{authenticatedAccountID: "b"}
	duplicate := &Session{authenticatedAccountID: "a"}
	m.enter(a, devilsLairSelection, now)
	m.publish(a, make([]byte, 60), "a")
	variant := append([]byte(nil), devilsLairSelection...)
	variant[1]++
	m.enter(b, variant, now)
	m.publish(b, make([]byte, 60), "b")
	if _, name := m.candidate(b); name != "b" {
		t.Fatal("different difficulty/activity matched")
	}
	m.enter(duplicate, devilsLairSelection, now)
	if g, _ := m.findLocked(duplicate); g != nil {
		t.Fatal("account queued twice")
	}
	m.remove(a)
	m.enter(b, devilsLairSelection, now)
	m.publish(b, make([]byte, 60), "b")
	if len(m.groups) != 1 {
		t.Fatal("cancel left stale search")
	}
	a.closed.Store(true)
	m.enter(a, devilsLairSelection, now)
	m.remove(a)
	if _, name := m.candidate(b); name != "b" {
		t.Fatal("departure lost survivor")
	}
}

func TestStrikeSearchSelectionFields(t *testing.T) {
	t.Parallel()
	hash, kind, ok := directorActivityHash(devilsLairSelection)
	if !ok || hash != devilsLairHash || kind != 4110605575 {
		t.Fatal("strike selection decode", hash, kind, ok)
	}
	for _, raw := range [][]byte{nil, {8, 1}, {8, 0x80}, {8, 1, 16, 0}} {
		if _, _, ok := directorActivityHash(raw); ok {
			t.Fatalf("invalid selector accepted %x", raw)
		}
	}
}
