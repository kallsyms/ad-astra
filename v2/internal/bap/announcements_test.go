package bap

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/changelog"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestAnnouncementDeliveryAcknowledgementAndReconnect(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	for _, args := range [][]string{{"init"}, {"-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "Test login announcement"}} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatal(string(out), err)
		}
	}
	history, err := changelog.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "state.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, _, _ := store.SelectedAccount(ctx)
	view, err := store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{Store: view, Changelog: history, Sandbox: true}
	s := &Session{role: "main", server: srv, authenticatedAccountID: account.ID}
	first := s.announcementPayload(ctx)
	fields, err := wire.Parse(first[2:])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(first, []byte("Welcome to Ad Astra")) || !bytes.Contains(first, []byte("Welcome Guardian.\n\nEnvironment: Sandbox\nServer commit: ")) || bytes.Contains(first, []byte("Test login announcement")) || len(fields) != 3 {
		t.Fatal(first)
	}
	if fields[2].Number != 4 || fields[2].Type != wire.TypeVarint || fields[2].Value != 0xbdd0284e {
		t.Fatal("wrong illustrated dialog template", fields[2])
	}
	if r, _ := view.AnnouncementRevision(ctx); r != "" {
		t.Fatal("marked before acknowledgement")
	}
	// Losing the first connection before dismissal must allow another delivery.
	s = &Session{role: "main", server: srv, authenticatedAccountID: account.ID}
	if !bytes.Equal(first, s.announcementPayload(ctx)) {
		t.Fatal("unacknowledged notice lost")
	}
	empty := []byte{0, 200, 32, 0}
	if !bytes.Equal(empty, s.announcementPayload(ctx)) {
		t.Fatal("dismissal repeated dialog")
	}
	if r, _ := view.AnnouncementRevision(ctx); r != history.Revision() {
		t.Fatal("ack not persisted")
	}
	s = &Session{role: "main", server: srv, authenticatedAccountID: account.ID}
	if !bytes.Equal(empty, s.announcementPayload(ctx)) {
		t.Fatal("reconnect repeated dialog")
	}
	// A later deployment offers only commits after the account checkpoint.
	cmd := exec.Command("git", "-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "Next deployment")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	srv.Changelog, err = changelog.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s = &Session{role: "activity", server: srv, authenticatedAccountID: account.ID}
	if !bytes.Equal(empty, s.announcementPayload(ctx)) {
		t.Fatal("activity stream offered main-stream dialog")
	}
	s = &Session{role: "main", server: srv, authenticatedAccountID: account.ID}
	payload := s.announcementPayload(ctx)
	if !bytes.Contains(payload, []byte("Next deployment")) || bytes.Contains(payload, []byte("Test login announcement")) {
		t.Fatal("deployment did not respect checkpoint", string(payload))
	}
	for _, deferred := range []bool{false, true} {
		s = &Session{
			role: "main", server: srv, authenticatedAccountID: account.ID,
			ackGateResourcesSent: deferred, outbound: make(chan outboundBatch, 4),
		}
		if err := s.handleStatus20(ctx, Plaintext{ID: MsgAnnouncementRequest, Context: 55}); err != nil {
			t.Fatal(err)
		}
		if deferred {
			if len(s.outbound) != 0 {
				t.Fatal("notice bypassed Director resource gate")
			}
			if err := s.handleClientConfig12(ctx, Plaintext{ID: 0x12, Context: 56}); err != nil {
				t.Fatal(err)
			}
		}
		select {
		case batch := <-s.outbound:
			got := batch.messages[0]
			if got.msgID != MsgAnnouncementResponse || got.context != 55 || !bytes.Equal(got.payload, payload) {
				t.Fatal("notice response lost payload or request context", got)
			}
		default:
			t.Fatal("notice response missing")
		}
	}
}
