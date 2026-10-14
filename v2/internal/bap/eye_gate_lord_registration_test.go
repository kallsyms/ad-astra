package bap

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

// This fixture is the installed export before mission binding selection. Keeping
// it separate from the generated catalog catches lost ambient registrations.
func gateLordRequiredScenes(t *testing.T) []packageSceneDefinition {
	t.Helper()
	blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-source-scenes.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source struct {
		SourceSHA256 string `json:"source_sha256"`
		Scenario     struct {
			Name   string                   `json:"name"`
			Scenes []packageSceneDefinition `json:"scenes"`
		} `json:"scenario"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	if source.SourceSHA256 != "a76cc0a119deff5737f2a9f359ad8c5c3a0937e8377b36f2690fa8ae569a5cb3" || len(source.Scenario.Scenes) != 27 {
		t.Fatal("required registrations lost their installed export provenance")
	}
	for index := range source.Scenario.Scenes {
		source.Scenario.Scenes[index].PackageName = source.Scenario.Name
	}
	return source.Scenario.Scenes
}

func TestEyeGateLordGeneratedCatalogRetainsEveryInstalledScene(t *testing.T) {
	catalogs, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	source := gateLordRequiredScenes(t)
	if !reflect.DeepEqual(catalogs["eye-of-a-gate-lord"], source) {
		t.Fatal("generated catalog omitted or changed installed scene registrations")
	}
}

// Expected ownership comes from raw resource-group/public metadata, independent
// of the runtime collectors. Group0 is shared, group2 is primary, and this
// activity explicitly hosts group1 resources in private areas. Private globals
// remain resident when the current scene changes.
func gateLordRequiredPrimaryRegistrations(t *testing.T, current int32) map[StorySensorKey]bool {
	t.Helper()
	required := map[StorySensorKey]bool{}
	if current == 24 {
		blob, err := os.ReadFile("testdata/eye-of-a-gate-lord-required-cold-registration.json.gz")
		if err != nil {
			t.Fatal(err)
		}
		reader, err := gzip.NewReader(bytes.NewReader(blob))
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		var raw struct {
			Initial []SensorInitialDefinition `json:"required_initial_rows"`
			Globals []SensorInitialDefinition `json:"required_private_globals"`
			Spans   []struct {
				Key     string `json:"key"`
				Variant int    `json:"variant"`
				Index   int    `json:"index"`
				RawHex  string `json:"raw_hex"`
			} `json:"raw_descriptor_spans"`
		}
		if err := json.NewDecoder(reader).Decode(&raw); err != nil {
			t.Fatal(err)
		}
		if len(raw.Initial) != 84 || len(raw.Globals) != 2 || len(raw.Spans) != 86 {
			t.Fatal("independent raw-span fixture lost required source rows")
		}
		for _, span := range raw.Spans {
			body, err := hex.DecodeString(span.RawHex)
			if err != nil || len(body) != 64 || binary.BigEndian.Uint32(body[36:40]) != archiveHex(t, span.Key) ||
				int(body[40]) != span.Variant || int(binary.BigEndian.Uint16(body[42:44])) != span.Index {
				t.Fatal("required registration differs from its raw descriptor span", span.Key, span.Index, err)
			}
		}
		for _, def := range append(raw.Initial, raw.Globals...) {
			key, err := def.sensorKey()
			if err != nil || required[key] {
				t.Fatal("invalid/duplicate independent source registration", key, err)
			}
			required[key] = true
		}
		return required
	}
	for _, scene := range gateLordRequiredScenes(t) {
		if scene.Public == nil {
			t.Fatal("installed scene lacks its authored public/private field")
		}
		for _, def := range scene.Sensors {
			resident := scene.MapBubble*8+scene.StateIndex == current
			for _, group := range def.ResourceGroups {
				if resident && (group == 0 || group == 2 || group == 1 && !*scene.Public) ||
					def.Global && group == 1 && !*scene.Public {
					key, err := def.sensorKey()
					if err != nil {
						t.Fatal(err)
					}
					required[key] = true
				}
			}
		}
	}
	return required
}

func gateLordAssertRequiredPublication(t *testing.T, rows []SelectedAccountResponse, current int32) {
	t.Helper()
	found := map[StorySensorKey]bool{}
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			found[record.Key] = true
		}
	}
	required := gateLordRequiredPrimaryRegistrations(t, current)
	for key := range required {
		if !found[key] {
			t.Fatalf("source-required cold registration missing: %+v", key)
		}
	}
	if current == 24 && (len(required) != 86 || len(found) != 86) {
		t.Fatal("initial private scene must publish its 84 registrations and two resident global timers", len(required), len(found))
	}
}

func TestEyeGateLordSceneConstructorPublishesSourceRegistrations(t *testing.T) {
	for _, current := range []int32{24, 72, 32, 224, 168, 104} {
		t.Run(fmt.Sprint(current), func(t *testing.T) {
			definition := gateLordTestDefinition(t)
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: eyeGateLordSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream, PlayerCharacterKey: 0x2000000011f35ec8}
			body, err := core.destinationSensorSnapshot(current, true)
			if err != nil {
				t.Fatal("normal scene constructor refused source registrations", err)
			}
			gateLordAssertRequiredPublication(t, []SelectedAccountResponse{{RowKind: SASensorAuthUpdate, Body: body}}, current)
		})
	}
}

func TestEyeGateLordNormalColdRegistrationsSurviveWriteRetryAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gateLordTestDefinition(t)
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		main := newPeerPublicationSession(t, NewRegistry(), nil, "gateLord-registration")
		_, _ = main.resourceActivity.selectActivity(eyeGateLordSelection)
		if err := main.selectMissionInstance(ctx, true, 1, eyeGateLordSelection); err != nil {
			t.Fatal(err)
		}
		activity := main.missionInstance()
		t.Cleanup(activity.cancelMissionDeadline)
		primary, join := admitGeneratedMissionForTest(t, main, "gateLord-primary", eyeGateLordSelection)
		if err := primary.attachGeneratedMission(activity.kind); err != nil {
			t.Fatal(err)
		}
		core := primary.selectedCore
		t.Cleanup(func() {
			primary.mu.Lock()
			primary.selectedCore.Publication.stopScheduling()
			primary.mu.Unlock()
		})
		primary.conn = &storyPartialWriteConn{fail: true}
		primary.cryptoReady, primary.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		primary.outbound = make(chan outboundBatch, 8)
		main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.resourceJoin.ServiceToken)
		heartbeat := NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0)
		done := make(chan error, 1)
		go func() { _, err := primary.handleSelectedAccountCore(ctx, heartbeat); done <- err }()
		batch := nextStoryBatch(t, ctx, primary)
		rows := feedbackBatchRows(t, batch)
		gateLordAssertRequiredPublication(t, rows, 24)
		if core.Story.Ready || core.Story.Started || core.Startup.Complete {
			t.Fatal("cold registrations invented native readiness")
		}
		if err := finishStoryBatch(primary, batch); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("partial-write control did not fail", err)
		}
		if err := <-done; !errors.Is(err, io.ErrClosedPipe) || core.Publication.loadBaseline == nil {
			t.Fatal("failed actual heartbeat consumed the cold baseline", err)
		}
		retry, err := primary.publishSelectedAccountCore(join)
		if err != nil || len(rows) != len(retry) {
			t.Fatal("failed cold publication lost its retry", err)
		}
		for index := range rows {
			if !bytes.Equal(rows[index].Marshal(), retry[index].Marshal()) {
				t.Fatal("cold retry changed frozen registration bytes", index)
			}
		}
		primary.conn = &storyPartialWriteConn{}
		if err := primary.writeMessages(selectedAccountResponseBatch(retry)); err != nil {
			t.Fatal(err)
		}
		primary.outbound = make(chan outboundBatch, 8)
		var body SchemaBitWriter
		body.WriteBit(true)
		writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24, Ordinal: 24, Hash: 0x2ea8fb98}}})
		current := NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
		gateLordAssertRequiredPublication(t, drivePhaseSceneInput(t, ctx, primary, current), 24)
		primary.mu.Lock()
		core.Publication.stopScheduling()
		primary.mu.Unlock()
		primary.closed.Store(true)
		replacement, nextJoin := admitGeneratedMissionForTest(t, main, "gateLord-replacement", eyeGateLordSelection, 5678)
		primary = replacement
		if err := replacement.attachGeneratedMission(activity.kind); err != nil {
			t.Fatal(err)
		}
		if !replacement.selectedCore.ResumedMission || replacement.selectedCore.Startup.Complete {
			t.Fatal("replacement bypassed cold native admission")
		}
		rows, err = replacement.publishSelectedAccountCore(nextJoin)
		if err != nil {
			t.Fatal(err)
		}
		gateLordAssertRequiredPublication(t, rows, 24)
	})
}
