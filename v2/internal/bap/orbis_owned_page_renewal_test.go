package bap

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestOrbisIdleOrbitRenewsOnlyReleasedOwnedPages(t *testing.T) {
	for _, test := range []struct {
		name  string
		build bapwire.ClientBuild
	}{{"Orbis", bapwire.ClientBuildOrbis56578}, {"PS3", bapwire.ClientBuildPS3}} {
		t.Run(test.name, func(t *testing.T) {
			session, account, character := newOwnedPageRenewalTrial(t, test.build)
			world, compact := uint8(ResourceParentWorld), uint8(ResourceParentCompactActivity)
			// Build the actual original pair through the login participation gate.
			session.markAckGateResourcesPending()
			ownedPageRequest(t, session, 0x0c, world, account, 0, false)
			baseline := ownedPageRequest(t, session, 0x0c, compact, account, 2, false)
			// The observed sequence is P2 release, P0 release, P0 subscribe, P2
			// subscribe. Changing the owner of a request must not consume the
			// actual account's pending snapshot.
			sequenceKey := publicResourceKey{Type: ResourceParentCompactActivity, Account: account}
			compactSequence := session.resourceSequences[sequenceKey]
			ownedPageRequest(t, session, 0x0e, compact, account, 0, false)
			ownedPageRequest(t, session, 0x0e, world, account, 0, false)
			ownedPageRequest(t, session, 0x0c, world, account+1, 0, false)
			if test.build == bapwire.ClientBuildPS3 {
				ownedPageRequest(t, session, 0x0c, world, account, 0, false)
				ownedPageRequest(t, session, 0x0c, compact, account, 0, false)
				return
			}
			if session.resourceSequences[sequenceKey] != compactSequence {
				t.Fatal("self release discarded the current compact resource sequence")
			}
			worldPage := ownedPageRequest(t, session, 0x0c, world, account, 1, false)[0]
			compactPage := ownedPageRequest(t, session, 0x0c, compact, account, 1, false)[0]
			verifyRenewedOrbitPage(t, worldPage, baseline[1], account, character)
			verifyRenewedOrbitPage(t, compactPage, baseline[0], account, character)
			ownedPageRequest(t, session, 0x0c, world, account, 0, false)
			ownedPageRequest(t, session, 0x0c, compact, account, 0, false)
			// A wrong owner's unsubscribe cannot arm renewal of our page.
			ownedPageRequest(t, session, 0x0e, compact, account+1, 0, false)
			ownedPageRequest(t, session, 0x0c, compact, account, 0, false)
		})
	}
}

func TestOrbisOwnedPageRenewalRequiresWholeWriteAndCurrentSelection(t *testing.T) {
	session, account, _ := newOwnedPageRenewalTrial(t, bapwire.ClientBuildOrbis56578)
	session.ackGateResourcesSent = true
	compact := uint8(ResourceParentCompactActivity)
	ownedPageRequest(t, session, 0x0e, compact, account, 0, false)
	failed := ownedPageRequest(t, session, 0x0c, compact, account, 1, true)[0]
	retried := ownedPageRequest(t, session, 0x0c, compact, account, 1, false)[0]
	if retried.Sequence <= failed.Sequence || retried.Children[1].Key != failed.Children[1].Key {
		t.Fatal("retry did not publish the same owned page with a later sequence")
	}
	ownedPageRequest(t, session, 0x0c, compact, account, 0, false)
	ownedPageRequest(t, session, 0x0e, compact, account, 0, false)
	// Change Character leaves the DB selected until a new native selection.
	session.resourceActivity.CharacterDeselected = true
	ownedPageRequest(t, session, 0x0c, compact, account, 0, false)
}

func newOwnedPageRenewalTrial(t *testing.T, build bapwire.ClientBuild) (*Session, uint64, uint64) {
	t.Helper()
	root, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "owned-pages.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	account, err := root.ResolveRPCNAccount(t.Context(), "owned-pages", "42", "Owned pages")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(t.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(t.Context(), db.CreateCharacterInput{
		Class: "hunter", Race: "human", Gender: "masculine", OrbisNativeDefaults: build == bapwire.ClientBuildOrbis56578,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().ExecContext(t.Context(), `UPDATE characters SET level=40, light=300 WHERE id=?`, created.Character.ID); err != nil {
		t.Fatal(err)
	}
	session := &Session{id: "owned-page-renewal", role: "main", authenticatedAccountID: account.ID,
		server: &Server{Store: store, clientBuild: build}, conn: &storyPartialWriteConn{},
		outbound: make(chan outboundBatch, 4), cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()),
		resourceActivity: activityResourceState{Generation: 1, Activity: bapwire.ActivitySelection{ActivityIndex: 430}},
	}
	if _, err := store.UpsertActivitySession(t.Context(), db.ActivitySessionInput{
		ID: session.id, AccountID: account.ID, CharacterID: created.Character.ID, Kind: session.role,
	}); err != nil {
		t.Fatal(err)
	}
	return session, mustHexKey(t, account.ParentKeyHex), mustHexKey(t, created.Character.RuntimeKeyHex)
}

func ownedPageRequest(t *testing.T, session *Session, opcode uint16, kind uint8, key uint64, wantPages int, partialWrite bool) []ResourceParent {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	request := ResourceSubscriptionRequest{ParentKind: kind, ParentKey: key}
	done := make(chan error, 1)
	go func() {
		done <- session.handleEncrypted(ctx, Plaintext{ID: opcode, Context: 77, Payload: request.Marshal()})
	}()
	ack := nextStoryBatch(t, ctx, session)
	if len(ack.messages) != 1 || ack.messages[0].msgID != opcode+1 || ack.messages[0].context != 77 ||
		string(ack.messages[0].payload) != "\x00\xc8" {
		t.Fatal("native status must precede any resource publication")
	}
	if err := session.writeMessages(ack.messages); err != nil {
		t.Fatal(err)
	}
	var pages []ResourceParent
	if wantPages > 0 {
		batch := nextStoryBatch(t, ctx, session)
		if len(batch.messages) != wantPages {
			t.Fatalf("got %d page messages, want %d", len(batch.messages), wantPages)
		}
		for _, message := range batch.messages {
			list, err := ParseResourceListPayload(message.payload)
			if message.msgID != MsgResourceList || err != nil || len(list.Parents) != 1 {
				t.Fatalf("invalid resource publication: %+v %v", list, err)
			}
			pages = append(pages, list.Parents[0])
		}
		connection := session.conn.(*storyPartialWriteConn)
		connection.fail = partialWrite
		if batch.done != nil {
			_ = finishStoryBatch(session, batch)
		} else if err := session.writeMessages(batch.messages); err != nil {
			t.Fatal(err)
		}
		connection.fail = false
	}
	select {
	case err := <-done:
		if partialWrite && !errors.Is(err, io.ErrClosedPipe) || !partialWrite && err != nil {
			t.Fatalf("unexpected subscription result %v", err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if len(session.outbound) != 0 {
		t.Fatal("subscription published an unexpected resource batch")
	}
	return pages
}

func verifyRenewedOrbitPage(t *testing.T, page, baseline ResourceParent, account, character uint64) {
	t.Helper()
	if page.Type != baseline.Type || page.Sequence <= baseline.Sequence || page.Key != account || page.Flags != 1 || len(page.Children) != 2 {
		t.Fatalf("renewal did not publish a new complete page: %+v", page)
	}
	if page.Children[0].Key != account || page.Children[1].Key != character ||
		page.Children[0].Token != baseline.Children[0].Token || page.Children[1].Token != baseline.Children[1].Token {
		t.Fatal("resource link or selected character identity changed")
	}
	linkSchema := uint32(0x80801921)
	if page.Type == ResourceParentCompactActivity {
		linkSchema = 0x808018b7
		compact := orbisInvestmentSpans(t, page.Children[1].Body, schemaPublicCompactActivity)
		display := compact[4].Children
		if compact[0].Value != character || !compact[1].Present || compact[1].Value != 0x7fff ||
			len(display) < 2 || display[0].Value != 0x80000028 || display[1].Value != 0x8000012c {
			t.Fatal("native orbit card lacks its selected character, Orbit index, level or Light")
		}
	} else {
		world := orbisInvestmentSpans(t, page.Children[1].Body, SchemaWorldCharacter)
		if !world[0].Present || world[0].Value != character || len(page.Children[1].Body) != len(baseline.Children[1].Body) {
			t.Fatal("renewal lost the native world character baseline")
		}
	}
	link := orbisInvestmentSpans(t, page.Children[0].Body, linkSchema)
	if link[0].Value != account || link[1].Value != character {
		t.Fatal("renewal omitted the selected character link")
	}
}
