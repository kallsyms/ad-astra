package bap

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestStrikeSearchFIFOAndTimeout(t *testing.T) {
	m := new(strikeMatchmaker)
	now := time.Unix(1000, 0)
	var sessions []*Session
	for i := 0; i < 7; i++ {
		s := &Session{id: fmt.Sprint(i), authenticatedAccountID: fmt.Sprint(i)}
		sessions = append(sessions, s)
		m.enter(s, devilsLairSelection, now.Add(time.Duration(i)*time.Second))
		m.publish(s, bytes.Repeat([]byte{byte(i + 1)}, 60), s.id)
	}
	for i, s := range sessions {
		_, name := m.candidate(s, now.Add(20*time.Second), true)
		if want := fmt.Sprint(i / 3 * 3); name != want {
			t.Fatalf("%d matched %s, want %s", i, name, want)
		}
		if _, own := m.candidate(s, now.Add(20*time.Second), false); own != s.id {
			t.Fatalf("ordinary launch exposed an unsupported shared mission: %s -> %s", s.id, own)
		}
	}
	// Retrying the selection doesn't reset its deadline, and an unsuccessful
	// peer join falls back to self instead of retrying the host forever.
	m.enter(sessions[1], devilsLairSelection, now.Add(59*time.Second))
	_, name := m.candidate(sessions[1], now.Add(60*time.Second), true)
	if name != "1" {
		t.Fatal("timeout did not release peer", name)
	}
	m.launching(sessions[0])
	if p, _ := m.candidate(sessions[0], now, true); len(p) != 0 {
		t.Fatal("launched client still searching")
	}
}

func TestStrikeConcurrentSearchCleanup(t *testing.T) {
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
				m.candidate(s, now, true)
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
	if _, name := m.candidate(b, now, true); name != "b" {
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
	if _, name := m.candidate(b, now, true); name != "b" {
		t.Fatal("departure lost survivor")
	}
}
func TestStrikeConcurrentAccountsBindOwnStreams(t *testing.T) {
	r := NewRegistry()
	srv := &Server{Registry: r, RequireAuthentication: true}
	for _, id := range []string{"a", "b"} {
		main := &Session{id: id, role: "main", server: srv, authenticatedAccountID: id}
		r.register(main)
		if err := main.selectStoryInstance(context.Background(), true, 1, "devils-lair"); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"a", "b"} {
		stream := &Session{role: "activity", server: srv, authenticatedAccountID: id}
		a, n, err := stream.attachStoryInstance()
		if err != nil || n != 1 || a == nil || a.owner != id {
			t.Fatalf("account %s: %v %d %+v", id, err, n, a)
		}
	}
	unauth := &Session{role: "activity", server: srv}
	if a, _, err := unauth.attachStoryInstance(); err != nil || a != nil {
		t.Fatal("unverified stream attached")
	}
}

func TestStrikeSearchSelectionFields(t *testing.T) {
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
