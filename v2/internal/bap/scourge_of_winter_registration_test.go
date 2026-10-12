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
func scourgeRequiredScenes(t *testing.T) []packageSceneDefinition {
	t.Helper()
	blob, err := os.ReadFile("testdata/scourge-of-winter-required-scenes.json.gz")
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
	if source.SourceSHA256 != "57c0bcf778f63309adfee77b60e02b9914b68eafc87959bf826be5de3f539453" || len(source.Scenario.Scenes) != 27 {
		t.Fatal("required registrations lost their installed export provenance")
	}
	for index := range source.Scenario.Scenes {
		source.Scenario.Scenes[index].PackageName = source.Scenario.Name
	}
	return source.Scenario.Scenes
}

func TestScourgeOfWinterGeneratedCatalogRetainsEveryInstalledScene(t *testing.T) {
	catalogs, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	source := scourgeRequiredScenes(t)
	if !reflect.DeepEqual(catalogs["scourge-of-winter"], source) {
		t.Fatal("generated catalog omitted or changed installed scene registrations")
	}
}

// Expected ownership comes from raw resource-group/public metadata, independent
// of the runtime collectors. Group0 is shared, group2 is primary, and this
// activity explicitly hosts group1 resources in private areas. Private globals
// remain resident when the current scene changes.
func scourgeRequiredPrimaryRegistrations(t *testing.T, current int32) map[StorySensorKey]bool {
	t.Helper()
	required := map[StorySensorKey]bool{}
	if current == 24 {
		blob, err := os.ReadFile("testdata/scourge-of-winter-required-cold-registration.json.gz")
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
		if len(raw.Initial) != 92 || len(raw.Globals) != 2 || len(raw.Spans) != 54 {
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
	for _, scene := range scourgeRequiredScenes(t) {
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

func scourgeAssertRequiredPublication(t *testing.T, rows []SelectedAccountResponse, current int32) {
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
	required := scourgeRequiredPrimaryRegistrations(t, current)
	for key := range required {
		if !found[key] {
			t.Fatalf("source-required cold registration missing: %+v", key)
		}
	}
	if current == 24 && (len(required) != 94 || len(found) != 94) {
		t.Fatal("initial private scene must publish its 92 registrations and two resident global timers", len(required), len(found))
	}
}

func TestScourgeOfWinterSceneConstructorPublishesSourceRegistrations(t *testing.T) {
	for _, current := range []int32{24, 72, 184, 48, 88} {
		t.Run(fmt.Sprint(current), func(t *testing.T) {
			definition := activityDefinitions[scourgeOfWinterSelection]
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: scourgeOfWinterSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream, PlayerCharacterKey: 0x2000000011f35ec8}
			body, err := core.destinationSensorSnapshot(current, true)
			if err != nil {
				t.Fatal("normal scene constructor refused source registrations", err)
			}
			scourgeAssertRequiredPublication(t, []SelectedAccountResponse{{RowKind: SASensorAuthUpdate, Body: body}}, current)
		})
	}
}

func TestScourgeOfWinterNormalColdRegistrationsSurviveWriteRetryAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		main := newPeerPublicationSession(t, NewRegistry(), nil, "scourge-registration")
		_, _ = main.resourceActivity.selectActivity(scourgeOfWinterSelection)
		if err := main.selectMissionInstance(ctx, true, 1, scourgeOfWinterSelection); err != nil {
			t.Fatal(err)
		}
		activity := main.missionInstance()
		t.Cleanup(activity.cancelMissionDeadline)
		primary, join := admitGeneratedMissionForTest(t, main, "scourge-primary", scourgeOfWinterSelection)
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
		scourgeAssertRequiredPublication(t, rows, 24)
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
		scourgeAssertRequiredPublication(t, drivePhaseSceneInput(t, ctx, primary, current), 24)
		primary.mu.Lock()
		core.Publication.stopScheduling()
		primary.mu.Unlock()
		primary.closed.Store(true)
		replacement, nextJoin := admitGeneratedMissionForTest(t, main, "scourge-replacement", scourgeOfWinterSelection, 5678)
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
		scourgeAssertRequiredPublication(t, rows, 24)
	})
}
