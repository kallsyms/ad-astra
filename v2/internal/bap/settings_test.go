package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestSettingsWritePersistsOnlyOwnedPreferences(t *testing.T) {
	t.Parallel()
	// Native first-login settings selected in the September 15 audit. No
	// identity, credentials, inventory or progression is present in this schema.
	raw, err := os.ReadFile("testdata/account_preferences.hex")
	if err != nil {
		t.Fatal(err)
	}
	settings, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	spans, err := schemaFieldSpans(settings, SchemaAccountPreferences)
	if err != nil || spans[1].End != 8718 {
		t.Fatal(spans, err)
	}
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "settings.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, _, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	view, err := store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{role: "main", server: &Server{Store: view}, outbound: make(chan outboundBatch, 1)}
	key, _ := parseHexUint64(a.ParentKeyHex)
	bootstrap, _ := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: key, Sequence: 63}}}).MarshalPayload()
	s.observeOutboundResourcePayload(ctx, bootstrap)
	for _, update := range [][]byte{settings, {0}} {
		err = s.handleSettingsWrite(ctx, Plaintext{Context: 9, Payload: append([]byte{2, 0xbd}, update...)})
		if err != nil {
			t.Fatal(err)
		}
		batch := <-s.outbound
		if len(batch.messages) < 2 || len(batch.messages) > 3 {
			t.Fatal("settings completion")
		}
		saved, err := view.AccountPreferences(ctx)
		if err != nil || !bytes.Equal(saved, settings) {
			t.Fatal("settings did not persist/merge", err)
		}
		list, err := ParseResourceListPayload(batch.messages[len(batch.messages)-2].payload)
		if err != nil {
			t.Fatal(err)
		}
		if list.Parents[0].Sequence <= 63 {
			t.Fatal("settings revision regressed behind bootstrap")
		}
		body := list.Parents[0].Children[0].Body
		fields, err := schemaFieldSpans(body, SchemaAccountInvestment)
		if err != nil {
			t.Fatal(err)
		}
		for i, f := range fields {
			if f.Present != (i == 5) {
				t.Fatal("settings changed another account field", i)
			}
		}
	}
	if _, err = mergeSparseSchema(settings, append(settings, 1), SchemaAccountPreferences); err == nil {
		t.Fatal("trailing data accepted")
	}
	// A newly opened connection reads the same account-owned value.
	saved, err := view.AccountPreferences(ctx)
	if err != nil || !bytes.Equal(saved, settings) {
		t.Fatal(err)
	}
}

func TestRetailHelmetDeltasDecodeAndPersistAppearance(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		hex  string
		mode uint8
	}{{"05403000000000", 2}, {"05402800000000", 1}} {
		body, _ := hex.DecodeString(tc.hex)
		fields, err := schemaFieldSpans(body, SchemaAccountInvestment)
		if err != nil {
			t.Fatal(err)
		}
		var w SchemaBitWriter
		copySchemaBits(&w, body, fields[5].Start+1, fields[5].End)
		mode, err := settingsHelmetMode(w.Bytes())
		if err != nil || len(mode) != 1 || mode[0] != tc.mode {
			t.Fatal(mode, err)
		}
	}
}

func TestSettingsAppearanceRequiresInstalledCharacter(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "settings.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	view, err := store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/account_preferences.hex")
	if err != nil {
		t.Fatal(err)
	}
	settings, err := hex.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	ak, _ := parseHexUint64(a.ParentKeyHex)
	ck, _ := parseHexUint64(c.RuntimeKeyHex)
	s := &Session{role: "main", server: &Server{Store: view, clientBuild: bapwire.ClientBuildOrbis56578}, outbound: make(chan outboundBatch, 1)}
	observe := func(parent uint32, token uint32, body []byte) {
		payload, err := (ResourceList{Parents: []ResourceParent{{Type: parent, Key: ak, Children: []ResourceChild{{Token: token, Key: ck, Body: body}}}}}).MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		s.observeOutboundResourcePayload(ctx, payload)
	}
	check := func(wantWorld, wantSelected bool) {
		t.Helper()
		if err := s.handleSettingsWrite(ctx, Plaintext{Context: 9, Payload: append([]byte{2, 0xbd}, settings...)}); err != nil {
			t.Fatal(err)
		}
		batch := <-s.outbound
		world, selected := false, false
		for _, msg := range batch.messages {
			if msg.msgID != MsgResourceList {
				continue
			}
			list, err := ParseResourceListPayload(msg.payload)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range list.Parents {
				for _, child := range p.Children {
					if child.Key != ck {
						continue
					}
					if child.Token == orbisProfileChecksum {
						if fields := orbisInvestmentSpans(t, child.Body, SchemaSelectedCharacter); !fields[2].Present {
							t.Fatal("missing native profile appearance")
						}
					}
					if child.Token == orbisWorldCharacterChecksum {
						if fields := orbisInvestmentSpans(t, child.Body, SchemaWorldCharacter); !fields[2].Present {
							t.Fatal("missing native world appearance")
						}
					}
					world = world || child.Token == orbisWorldCharacterChecksum
					selected = selected || child.Token == orbisProfileChecksum
				}
			}
		}
		if world != wantWorld || selected != wantSelected {
			t.Fatalf("appearance updates world=%v selected=%v; want %v/%v", world, selected, wantWorld, wantSelected)
		}
	}
	// Stored selection from a prior login is not an installed client record.
	check(false, false)
	observe(ResourceParentWorld, orbisWorldCharacterChecksum, []byte{0x80})
	check(true, false)
	observe(ResourceParentInvestment, orbisProfileChecksum, []byte{0x80})
	check(true, true)
	// Character-change invalidation must also prevent later sparse updates.
	observe(ResourceParentWorld, orbisWorldCharacterChecksum, nil)
	observe(ResourceParentInvestment, orbisProfileChecksum, nil)
	check(false, false)
	observe(ResourceParentWorld, orbisWorldCharacterChecksum, []byte{0x80})
	reset, err := (ResourceList{Parents: []ResourceParent{{Type: ResourceParentWorld, Key: ak, Flags: 1}}}).MarshalPayload()
	if err != nil {
		t.Fatal(err)
	}
	s.observeOutboundResourcePayload(ctx, reset)
	check(false, false)
}
