package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestROINativeFreshDefaultsMatchCompleteInstalledInitializer(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-native-scalar-defaults.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Entries int `json:"scalar_entries"`
		Offset  int `json:"scalar_offset"`
		Bytes   int `json:"scalar_bytes"`
		Value   int `json:"fresh_scalar_value"`
		Program struct {
			Count  int `json:"write_count"`
			Writes []struct {
				Offset int `json:"offset"`
				Bytes  int `json:"bytes"`
			} `json:"writes"`
		} `json:"default_program"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if source.Entries != 1024 || source.Offset != 0x5dc0 || source.Bytes != 4096 || source.Value != 0 || source.Program.Count != 247 || len(source.Program.Writes) != source.Program.Count {
		t.Fatal("incomplete native default initialization source")
	}
	for _, write := range source.Program.Writes {
		if write.Offset < source.Offset+source.Bytes && write.Offset+write.Bytes > source.Offset {
			t.Fatal("installed nonzero default overrides the scalar baseline", write)
		}
	}
}

func TestROINativeGeneratedCreationPublishesCompleteOwnDefaults(t *testing.T) {
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "native-create.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveRPCNAccount(t.Context(), "native-create-fixture", "native-create-owner", "native-create")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := store.WithAccount(t.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{id: "native-create", authenticatedAccountID: account.ID, server: &Server{Store: scoped, clientBuild: bapwire.ClientBuildOrbis56578},
		outbound: make(chan outboundBatch, 1), nextGeneratedSeq: 1, nextResourceSequence: 1,
		generatedTokenCounts: make(map[uint16]int)}
	// This fixed generated creation shape supplies ordinary customization.
	// The build-specific persistent/default and resource publication paths are
	// under test; no native UI creation acceptance is claimed by this fixture.
	payload, err := hex.DecodeString("01f5c0603050491010101125b127f111712d912db12dcfffeffff12a3122502393b8af9f877f7f5fcd6f7f1fa77f87af9da58400")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handleGenerated(t.Context(), Plaintext{ID: MsgGeneratedRequest, Context: 30, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	batch := <-session.outbound
	if len(batch.messages) != 2 || batch.messages[0].msgID != MsgResourceList || batch.messages[1].msgID != MsgGeneratedResponse {
		t.Fatal("native creation changed resource/completion ordering")
	}
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil {
		t.Fatal(err)
	}
	profiles := 0
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token != orbisProfileChecksum {
				continue
			}
			profiles++
			span := orbisInvestmentSpans(t, child.Body, SchemaSelectedCharacter)[12]
			if !span.Present || span.End-span.Start != 1+1024*32 {
				t.Fatal("native creation omitted or sparsified the mandatory scalar array", span)
			}
			reader := newBubbleReader(child.Body)
			reader.Position = span.Start + 1
			for slot := range 1024 {
				if value := int32(uint32(reader.u(32)) ^ 0x80000000); value != 0 {
					t.Fatal("fresh native wire scalar differs from its installed default", slot, value)
				}
			}
		}
	}
	_, character, err := scoped.SelectedAccount(t.Context())
	if err != nil || profiles != 1 {
		t.Fatal("native generated creation lost its selected profile", profiles, err)
	}
	if values, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON); err != nil || len(values) != 1024 {
		t.Fatal("native creation did not persist its source baseline", err)
	}
}
