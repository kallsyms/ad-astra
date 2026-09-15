package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsWritePersistsOnlyOwnedPreferences(t *testing.T) {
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
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "settings.sqlite"), "tower-solo-gold")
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
	if _, err = mergePreferences(settings, append(settings, 1), SchemaAccountPreferences); err == nil {
		t.Fatal("trailing data accepted")
	}
	// A newly opened connection reads the same account-owned value.
	saved, err := view.AccountPreferences(ctx)
	if err != nil || !bytes.Equal(saved, settings) {
		t.Fatal(err)
	}
}

func TestRetailHelmetDeltasDecodeAndPersistAppearance(t *testing.T) {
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
