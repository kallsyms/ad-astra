//go:build lockorder

package bap

import (
	"strings"
	"testing"
)

func TestStoryPublicationLocksDistinctGroupsInBothGuardOrders(t *testing.T) {
	first := roiRaidFoundryStationGuard{Group: &missionGroup{}}
	second := roiRaidFoundryStationGuard{Group: &missionGroup{}}
	for _, pair := range [][2]storyPublicationGuard{{first, second}, {second, first}} {
		unlock := lockStoryPublicationGroups(pair[:], []storyPublicationGuard{pair[0]})
		unlock()
	}
}

func assertLockOrderPanics(t *testing.T, wantSubstr string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected lockorder panic containing %q, but did not panic", wantSubstr)
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, wantSubstr) {
			t.Fatalf("unexpected panic value: %v (want substring %q)", r, wantSubstr)
		}
	}()
	fn()
}

func TestLockOrderDetectsViolations(t *testing.T) {
	t.Run("cross-tier Session.mu to missionGroup.mu", func(t *testing.T) {
		var s Session
		var g missionGroup
		s.mu.Lock()
		defer s.mu.Unlock()
		assertLockOrderPanics(t, "lock hierarchy violation", func() {
			g.mu.Lock()
			g.mu.Unlock()
		})
	})

	t.Run("cross-tier leaf Registry.mu to Session.mu", func(t *testing.T) {
		var r Registry
		var s Session
		r.mu.RLock()
		defer r.mu.RUnlock()
		assertLockOrderPanics(t, "lock hierarchy violation", func() {
			s.mu.Lock()
			s.mu.Unlock()
		})
	})

	t.Run("same-tier inversion activityInstance.mu to resourcePublishMu", func(t *testing.T) {
		var a activityInstance
		var s Session
		a.mu.Lock()
		defer a.mu.Unlock()
		assertLockOrderPanics(t, "lock hierarchy violation", func() {
			s.resourcePublishMu.Lock()
			s.resourcePublishMu.Unlock()
		})
	})

	t.Run("same-rank unordered Session.mu to Session.mu", func(t *testing.T) {
		var s1, s2 Session
		s1.mu.Lock()
		defer s1.mu.Unlock()
		assertLockOrderPanics(t, "same-rank lock order violation", func() {
			s2.mu.Lock()
			s2.mu.Unlock()
		})
	})

	t.Run("same-rank LockOrdered descending order", func(t *testing.T) {
		var s1, s2 Session
		s1.id, s2.id = "sess-a", "sess-b"
		s1.role, s2.role = "main", "main"
		s2.resourcePublishMu.LockOrdered(sessionLockOrderKey(&s2))
		defer s2.resourcePublishMu.Unlock()
		assertLockOrderPanics(t, "same-rank lock order violation", func() {
			s1.resourcePublishMu.LockOrdered(sessionLockOrderKey(&s1))
			s1.resourcePublishMu.Unlock()
		})
	})

	t.Run("re-entrant self lock", func(t *testing.T) {
		var s Session
		s.mu.Lock()
		defer s.mu.Unlock()
		assertLockOrderPanics(t, "re-entrant lock acquisition", func() {
			s.mu.Lock()
			s.mu.Unlock()
		})
	})
}
