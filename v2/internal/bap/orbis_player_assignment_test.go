package bap

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func wretchedNativeReadyBody(t *testing.T) []byte {
	t.Helper()
	blob, err := os.ReadFile("testdata/roi-wretched-native-ready.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		BodyHex string `json:"body_hex"`
		BodySHA string `json:"body_sha256"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	if hex.EncodeToString(digest[:]) != fixture.BodySHA {
		t.Fatal("native fixture digest mismatch")
	}
	return body
}

func nativePlayerFeedback(t *testing.T, key StorySensorKey, prefix uint16, sequence uint32, word int32, started bool) []byte {
	t.Helper()
	player := initialPlayerSensorState(0)
	player.Core = PlayerCore{ContentOrdinal: 3, DefinitionHash: EmptyDefinitionHash, Unknown08: true, Unknown09: started}
	player.OrbisUnknown28 = word
	var feedback SchemaBitWriter
	feedback.WriteUint(uint64(prefix), 10)
	feedback.WriteBit(true)
	feedback.WriteUint(uint64(key.Key), 32)
	feedback.WriteUint(uint64(key.Variant+1), 7)
	feedback.WriteUint(uint64(key.Index+32768), 16)
	feedback.WriteBit(true)
	if err := player.writeForBuild(&feedback, bapwire.ClientBuildOrbis56578); err != nil {
		t.Fatal(err)
	}
	feedback.WriteUint(uint64(sequence), 32)
	feedback.WriteBit(false)
	return feedback.Bytes()
}

func TestOrbisPlayerAssignmentPreservesActualReadyOccurrence(t *testing.T) {
	request := NewSelectedAccountRequest([8]byte{9}, SAKind06, wretchedNativeReadyBody(t), 0)
	normalized, err := normalizeOrbisSenseRequest(request)
	if err != nil {
		t.Fatal(err)
	}
	update, err := decodeSelectedSense(normalized)
	if err != nil || update.Prefix != 512 || len(update.Records) != 1 {
		t.Fatal("actual native Ready did not survive normalization", update, err)
	}
	record := update.Records[0]
	if record.Sensor != (StorySensorKey{0x4786c0e0, 12, 5}) || record.Sequence != 1 ||
		record.orbisPlayerWordBit <= 0 || record.PlayerState.OrbisUnknown28 != 0 ||
		!record.PlayerState.Core.Ready() || record.PlayerState.Core.Started() || record.PlayerState.CharacterKey != 0 || len(record.PlayerState.ObjectTokens) != 0 {
		t.Fatal("actual native Ready fields changed", record)
	}
	for _, alter := range []func(*SelectedAccountRequest){
		func(r *SelectedAccountRequest) { r.ServiceToken[0]++ },
		func(r *SelectedAccountRequest) { r.Body = append(append([]byte(nil), r.Body...), 0) },
	} {
		changed := normalized
		alter(&changed)
		if _, err := decodeSelectedSense(changed); err == nil {
			t.Fatal("native observation escaped its exact request binding")
		}
	}
	for _, word := range []int32{-128, -1, 0, 127, 128, -129} {
		request.Body = nativePlayerFeedback(t, record.Sensor, 512, 1, word, false)
		_, err := normalizeOrbisSenseRequest(request)
		if (err == nil) != (word >= -128 && word <= 127) {
			t.Fatalf("signed-byte producer bound for %d: %v", word, err)
		}
	}
}

func nativeAuthorityPlayerWord(t *testing.T, body []byte, key StorySensorKey) int32 {
	t.Helper()
	stream, err := parseSensorInitializationRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range stream.Records {
		if record.Key != key || record.Bits < 2 || bitAt(record.Data, 1) == 0 {
			continue
		}
		reader := newBubbleReader(record.Data)
		reader.build = bapwire.ClientBuildOrbis56578
		reader.bit()
		reader.bit()
		player := readPlayerSensorState(reader)
		if reader.err != nil {
			t.Fatal(reader.err)
		}
		return player.OrbisUnknown28
	}
	t.Fatal("native reply omitted player authority", key)
	return 0
}

func TestOrbisPlayerAssignmentAdmissionAndFrozenRetry(t *testing.T) {
	key := StorySensorKey{0x4786c0e0, 12, 5}
	normalized, err := normalizeOrbisSenseRequest(NewSelectedAccountRequest([8]byte{}, SAKind06, wretchedNativeReadyBody(t), 0))
	if err != nil {
		t.Fatal(err)
	}
	update, err := decodeSelectedSense(normalized)
	if err != nil {
		t.Fatal(err)
	}
	core := selectedAccountCore{Role: SelectedAccountPrimaryStream, Published: true, ClientSceneInitialized: true}
	core.Join.Identity.CharacterKey = 123
	wire := towerBubbleState{current: &bubbleReference{Index: 24, Ordinal: 24}}
	record := update.Records[0]
	for name, invalidate := range map[string]func(*selectedAccountCore, *towerBubbleState, *StorySenseRecord){
		"unpublished": func(c *selectedAccountCore, _ *towerBubbleState, _ *StorySenseRecord) { c.Published = false },
		"withdrawn":   func(c *selectedAccountCore, _ *towerBubbleState, _ *StorySenseRecord) { c.PeerWithdrawn = true },
		"uninitialized": func(c *selectedAccountCore, _ *towerBubbleState, _ *StorySenseRecord) {
			c.ClientSceneInitialized = false
		},
		"missing-owner": func(c *selectedAccountCore, _ *towerBubbleState, _ *StorySenseRecord) {
			c.Join.Identity.CharacterKey = 0
		},
		"missing-current": func(_ *selectedAccountCore, w *towerBubbleState, _ *StorySenseRecord) { w.current = nil },
		"epoch":           func(_ *selectedAccountCore, w *towerBubbleState, _ *StorySenseRecord) { w.sensorEpoch++ },
		"foreign-slot":    func(_ *selectedAccountCore, _ *towerBubbleState, r *StorySenseRecord) { r.Sensor.Index++ },
		"unproven-native": func(_ *selectedAccountCore, _ *towerBubbleState, r *StorySenseRecord) { r.orbisPlayerWordBit = 0 },
		"unready": func(_ *selectedAccountCore, _ *towerBubbleState, r *StorySenseRecord) {
			r.PlayerState.Core.Unknown08 = false
		},
		"other-scene": func(_ *selectedAccountCore, _ *towerBubbleState, r *StorySenseRecord) {
			r.PlayerState.Core.ContentOrdinal++
		},
	} {
		t.Run(name, func(t *testing.T) {
			c, w, r := core, wire, record
			player := *record.PlayerState
			r.PlayerState = &player
			invalidate(&c, &w, &r)
			if c.observeOrbisPlayerWord(&w, r) || len(w.orbisPlayerAssignments) != 0 {
				t.Fatal("unqualified observation changed the native assignment")
			}
		})
	}
	if !core.observeOrbisPlayerWord(&wire, record) || core.observeOrbisPlayerWord(&wire, record) {
		t.Fatal("current native assignment was not accepted once")
	}
	player := initialPlayerSensorState(0)
	player.CharacterKey = 123
	encoded, err := initialPlayerSensorRecord(player, true, true).marshal()
	if err != nil {
		t.Fatal(err)
	}
	body, err := marshalSensorStream(SensorStreamHeader{}, []orderedInitialSensorRecord{{Key: key, initialSensorRecord: encoded}})
	if err != nil {
		t.Fatal(err)
	}
	frozen := wire.sensorResponseAtCurrentSequence([8]byte{1}, body)
	changed := *record.PlayerState
	changed.OrbisUnknown28 = 1
	record.PlayerState = &changed
	if !core.observeOrbisPlayerWord(&wire, record) || frozen.orbisPlayerAssignments[123] != 0 {
		t.Fatal("new report changed an older reply plan")
	}
	connection := &storyPartialWriteConn{fail: true}
	session := Session{server: &Server{clientBuild: bapwire.ClientBuildOrbis56578}, conn: connection,
		cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	failed := selectedAccountResponseBatch([]SelectedAccountResponse{frozen})
	if err := session.writeMessages(failed); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("native retry fixture did not fail its actual writer", err)
	}
	connection.fail = false
	retried := selectedAccountResponseBatch([]SelectedAccountResponse{frozen})
	if err := session.writeMessages(retried); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(failed[0].payload, retried[0].payload) {
		t.Fatal("native retry changed its frozen authority")
	}
	response, err := ParseSelectedAccountResponse(retried[0].payload)
	if err != nil || nativeAuthorityPlayerWord(t, response.Body, key) != 0 {
		t.Fatal("actual retry did not acknowledge the admitted native zero", err)
	}
	for name, words := range map[string]map[uint64]int32{"bootstrap": nil, "foreign-character": {124: 0}} {
		converted, err := orbisSensorAuthorityWithPlayerWords(body, words)
		if err != nil || nativeAuthorityPlayerWord(t, converted, key) != -1 {
			t.Fatal(name, "lost the unobserved baseline", err)
		}
	}
}
