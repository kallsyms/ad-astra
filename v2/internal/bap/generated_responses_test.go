package bap

import (
	"context"
	"encoding/binary"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestGuardianSelectionPublishesOwnedItemsOnceAndWorldBaseline(t *testing.T) {
	s := newPeerPublicationSession(t, NewRegistry(), nil, "selection-publication")
	s.server.clientBuild = bapwire.ClientBuildOrbis56578
	s.outbound = make(chan outboundBatch, 16)
	ctx := context.Background()
	_, character, err := s.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	key := mustHexKey(t, character.RuntimeKeyHex)
	payload := make([]byte, 11)
	binary.BigEndian.PutUint16(payload, GeneratedTokenSelectCharacter)
	binary.BigEndian.PutUint64(payload[2:], key)
	if err := s.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 73, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	items := map[uint64]bool{}
	world, investment, completions := 0, 0, 0
	for len(s.outbound) > 0 {
		for _, message := range (<-s.outbound).messages {
			if message.msgID == MsgGeneratedResponse {
				completions++
				if message.context != 73 {
					t.Fatal("selection completion lost request context")
				}
				continue
			}
			if message.msgID != MsgResourceList {
				continue
			}
			list, err := ParseResourceListPayload(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			for _, parent := range list.Parents {
				if parent.Type == ResourceParentInvestment {
					investment++
				}
				for _, child := range parent.Children {
					switch child.Token {
					case orbisItemChecksum:
						if items[child.Key] {
							t.Fatalf("selection published item %x twice", child.Key)
						}
						items[child.Key] = true
					case orbisProfileChecksum:
						fields := orbisInvestmentSpans(t, child.Body, SchemaSelectedCharacter)
						if child.Key != key || !fields[3].Present || !fields[5].Present {
							t.Fatal("selection omitted native membership or equipment")
						}
					case orbisWorldCharacterChecksum:
						if child.Key != key || parent.Type != ResourceParentWorld {
							t.Fatal("world baseline belongs to another character")
						}
						world++
					}
				}
			}
		}
	}
	owned, err := s.server.Store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if investment != 1 || world != 1 || completions != 1 || len(items) != len(owned) {
		t.Fatalf("selection publication: investment=%d world=%d completions=%d items=%d/%d", investment, world, completions, len(items), len(owned))
	}
}

func TestGeneratedRepliesWithoutCaptureWorkingDirectory(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "state.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	missing := &Session{server: &Server{Store: store}}
	for _, tok := range []uint16{GeneratedTokenProfileGate, GeneratedTokenCharacterRoster} {
		if _, err := missing.generatedCompletionMessage(tok, 1); err == nil {
			t.Fatal("generated reply invented an account")
		}
	}
	token, err := store.IssueLogin(ctx, "issuer", "different-player", "Fresh", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	accountID, err := store.AuthenticateLogin(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	view, err := store.WithAccount(ctx, accountID)
	if err != nil {
		t.Fatal(err)
	}
	account, err := view.Account(ctx, accountID)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	s := &Session{server: &Server{Store: view}, nextGeneratedSeq: 0x1230}
	before := uint64(time.Now().Unix())
	nextSequence := uint64(0x123)
	for _, tok := range []uint16{GeneratedTokenProfileGate, GeneratedTokenSummary, GeneratedTokenCharacterRoster, GeneratedTokenActivityParticipation, 0x0068, GeneratedTokenSummary, GeneratedTokenProfileGate} {
		msg, err := s.generatedCompletionMessage(tok, 852)
		if err != nil {
			t.Fatal(err)
		}
		if msg.context != 852 || msg.msgID != MsgGeneratedResponse {
			t.Fatal("lost response context")
		}
		switch tok {
		case GeneratedTokenProfileGate:
			if got := readMSBUintBits(msg.payload, 36, 32) - 0x80000000; got != nextSequence {
				t.Fatalf("profile sequence %x, want %x", got, nextSequence)
			}
			nextSequence++
			if got := readMSBUintBits(msg.payload, 68, 64); got != mustHexKey(t, account.ParentKeyHex) {
				t.Fatalf("profile key %x", got)
			}
			if got := readMSBUintBits(msg.payload, 262, 64); got < before {
				t.Fatal("stale profile time")
			}
		case GeneratedTokenSummary:
			// The summary includes a variable-length availability vector.
			if len(msg.payload) < 36 || readMSBUintBits(msg.payload, 102, 64) < before {
				t.Fatal("incomplete or stale summary")
			}
		case GeneratedTokenCharacterRoster:
			assertRosterKeys(t, msg.payload, nil)
		default:
			if got := readMSBUintBits(msg.payload, 36, 32) - 0x80000000; got != nextSequence {
				t.Fatalf("completion sequence %x, want %x", got, nextSequence)
			}
			nextSequence++
			if len(msg.payload) != 9 {
				t.Fatal("participation/preparation is not native completion")
			}
		}
	}
	chars, err := view.ListCharacters(ctx)
	if err != nil || len(chars) != 0 {
		t.Fatal("bootstrap created character", err)
	}
}

func TestCreateCharacterResponsePreservesFullIdentity(t *testing.T) {
	const key uint64 = 0x2123456789abcdef
	body := NewCreateCharacterStatus(GeneratedTokenCreateCharacter, 0x1230, key)
	if got := readMSBUintBits(body, 68, 64); got != key {
		t.Fatalf("character key lost bits: %x", got)
	}
	if got := readMSBUintBits(body, 36, 32) - 0x80000000; got != 0x123 {
		t.Fatalf("native sequence %x", got)
	}
}
