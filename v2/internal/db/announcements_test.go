package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAccountAnnouncementPersistenceAndCompareSwap(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "announcements.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	own, err := s.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := own.AnnouncementRevision(ctx); err != nil || got != "" {
		t.Fatal(got, err)
	}
	if err := own.AcknowledgeAnnouncement(ctx, "", "first"); err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: a.ID, Class: "warlock", Race: "awoken", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	if err := own.SelectCharacter(ctx, second.Character.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := own.AnnouncementRevision(ctx); got != "first" {
		t.Fatal("not account scoped", got)
	}
	if err := own.AcknowledgeAnnouncement(ctx, "first", "second"); err != nil {
		t.Fatal(err)
	}
	// Stale acknowledgements (including another initial login) cannot rewind it.
	for _, previous := range []string{"first", ""} {
		if err := own.AcknowledgeAnnouncement(ctx, previous, "stale"); err != nil {
			t.Fatal(err)
		}
	}
	other, err := s.ResolveShadNetAccount(ctx, "test", "other", "other")
	if err != nil {
		t.Fatal(err)
	}
	view, _ := s.WithAccount(ctx, other.ID)
	if got, _ := view.AnnouncementRevision(ctx); got != "" {
		t.Fatal("foreign revision leaked")
	}
	if err := own.SelectCharacter(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	own, _ = s.WithAccount(ctx, a.ID)
	if got, err := own.AnnouncementRevision(ctx); err != nil || got != "second" {
		t.Fatal("reopen lost revision", got, err)
	}
}
