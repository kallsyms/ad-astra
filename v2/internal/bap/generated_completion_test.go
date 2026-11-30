package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"
	"time"
)

func assertGeneratedFailure(t *testing.T, payload []byte, token uint16) {
	t.Helper()
	reader := newBubbleReader(payload)
	status, method := reader.u(16), reader.u(16)
	result := int(reader.u(4)) - 1
	version := int32(uint32(reader.u(32)) ^ 0x80000000)
	if len(payload) != 9 || status != StatusOK || method != uint64(token) || result != 1 || version != 0 || !reader.padding() {
		t.Fatalf("failure lacks a native application result/version/padding: %x", payload)
	}
}

func TestGeneratedCompletionSeparatesResultFromVersion(t *testing.T) {
	t.Parallel()
	for _, version := range []int32{0, 1, 67, 280} {
		var writer SchemaBitWriter
		writeGeneratedCompletionHeader(&writer, 0x0195, 0, version)
		if !bytes.Equal(writer.Bytes(), NewGeneratedStatus(0x0195, uint32(version)<<4).Marshal()) {
			t.Fatal("typed header changed ordinary successful completion", version)
		}
	}
	for _, token := range []uint16{0x0192, 0x0193, 0x0195, 0x0321, 0x0385, 0x0388} {
		assertGeneratedFailure(t, buildGeneratedFailure(token), token)
	}
	// The old pseudo-failure still decodes to success and puts1 in padding.
	legacy := newBubbleReader(NewGeneratedStatus(0x0388, 1).Marshal())
	legacy.u(32)
	if legacy.u(4) != 1 {
		t.Fatal("legacy input no longer demonstrates application success")
	}
	legacy.u(32)
	if legacy.padding() {
		t.Fatal("legacy sequence1 no longer demonstrates invalid padding")
	}
}

func TestGeneratedMutationDenialsCarryApplicationFailure(t *testing.T) {
	t.Parallel()
	for _, request := range []string{
		"019200000000000000004af14000000080",
		"0193", "0195", "0321", "0385", "0388",
	} {
		t.Run(request[:4], func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			payload, err := hex.DecodeString(request)
			if err != nil {
				t.Fatal(err)
			}
			session := &Session{id: "denied-mutation", role: "main", server: &Server{}, outbound: make(chan outboundBatch, 1)}
			batch := runGeneratedMutationRequest(t, ctx, session, 321, payload, nil)
			token, valid := GeneratedRequestToken(payload)
			if !valid || len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse || batch.messages[0].context != 321 {
				t.Fatal("denial lost its operation or request context")
			}
			assertGeneratedFailure(t, batch.messages[0].payload, token)
		})
	}
}
