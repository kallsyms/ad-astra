package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"testing"
	"time"
)

var nexusServitorSenseKey = StorySensorKey{nexusRegistry, 1, 13}

type nexusCohortNativeEvent struct {
	Event      string  `json:"event"`
	Frame      int     `json:"frame"`
	Body       string  `json:"body_hex"`
	Digest     string  `json:"body_sha256"`
	Sequence   uint32  `json:"sequence"`
	Generation *uint32 `json:"generation"`
}

func nexusCohortNativeTimeline(t *testing.T) []nexusCohortNativeEvent {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-nexus-sparse-generation/native-servitor1-all-report-bodies.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "3a2420033c205d43036e788cf2d4fffac306c5278f6693b83a134b08baafcd91" {
		t.Fatal("independent complete native timeline changed")
	}
	var fixture struct {
		Events []nexusCohortNativeEvent `json:"events"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, event := range fixture.Events {
		if event.Event != "sense" {
			continue
		}
		body, err := hex.DecodeString(event.Body)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != event.Digest {
			t.Fatal("full timeline native C06 body differs", event.Frame, err)
		}
		record := nexusCohortRecord(t, body)
		population, valid := record.SquadState()
		if !valid || record.Sequence != event.Sequence || !reflect.DeepEqual(population.Generation, event.Generation) {
			t.Fatal("canonical native record differs from serving decoder", event.Frame)
		}
		count++
	}
	if count != 142 || len(fixture.Events) != 147 {
		t.Fatal("complete native timeline lost reports/authority boundaries", count, len(fixture.Events))
	}
	return fixture.Events
}

func nexusCohortNativeBodies(t *testing.T) map[int][]byte {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-nexus-sparse-generation/native-reentry-generation-chronology.json")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "d1fbbb02c87d3561f04c67fd90577005757ddc5da35174e16874519a118043df" {
		t.Fatal("independent native chronology fixture changed")
	}
	var fixture struct {
		Frames []struct {
			Frame  int    `json:"frame"`
			Body   string `json:"body_hex"`
			Digest string `json:"body_sha256"`
		} `json:"selected_c06_frames"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	result := map[int][]byte{}
	for _, frame := range fixture.Frames {
		body, err := hex.DecodeString(frame.Body)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != frame.Digest {
			t.Fatal("native C06 body hash differs", frame.Frame, err)
		}
		if _, err := DecodeStorySense(body); err != nil {
			t.Fatal("native C06 failed to decode", frame.Frame, err)
		}
		result[frame.Frame] = body
	}
	if len(result) != 8 {
		t.Fatal("native chronology lost a selected C06", len(result))
	}
	return result
}

func nexusCohortRecord(t *testing.T, body []byte) StorySenseRecord {
	t.Helper()
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range update.Records {
		if record.Sensor == nexusServitorSenseKey {
			return record
		}
	}
	t.Fatal("native batch lacks required Servitor13")
	return StorySenseRecord{}
}

// A published, primary-owned authored scene, with ordinary mission transport.
// The sensor admission and write receipts below use production handlers.
func newNexusCohortSession(t *testing.T) (*Session, *activityInstance) {
	t.Helper()
	policy := nexusDefinition()
	scene, err := destinationPackageScene(policy.Catalog, nexusEngineeringScene)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: policy.Catalog, Selection: installedStrikeActivities[306].Selection,
		Role: SelectedAccountPrimaryStream, Definition: policy.Global, Admission: &layout,
		Join:               SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: 42}},
		PlayerCharacterKey: 42, ClientSceneInitialized: true}
	if _, err := core.buildDestinationSensorSnapshot(nexusEngineeringScene, true, true); err != nil {
		t.Fatal(err)
	}
	core.Published = true
	activity := &activityInstance{kind: policy.Kind, policy: &policy}
	session := &Session{selectedCore: core, activity: activity, restorationSocket: 1,
		serviceToken: [8]byte{7: 9}, outbound: make(chan outboundBatch, 8),
		conn: &storyPartialWriteConn{}, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.current = &bubbleReference{Index: nexusEngineeringScene, Hash: EmptyDefinitionHash}
	activity.sockets[0] = session
	activity.streams[0] = session.towerBubble
	return session, activity
}

func admitNexusCohortBody(t *testing.T, session *Session, body []byte) StorySenseUpdate {
	t.Helper()
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := session.destinationCoreSensorFeedback(SelectedAccountRequest{Kind: SAKind06,
		ServiceToken: session.serviceToken, Body: body}); err != nil {
		t.Fatal("native C06 ownership/sequence commit", err)
	}
	return update
}

func retainNexusCohortDemand(core *selectedAccountCore, generation uint32) {
	for _, index := range []int{13, 14, 15} {
		core.retainMissionSensorState(StorySensorKey{nexusRegistry, 1, index},
			SquadSensorState{Generation: resourcePointer(generation), DesiredMemberCounts: resourcePointer([]int16{1})})
	}
}

func TestSquadSenseNativeCohortRestartResetsSequenceOnlyAtReceivedSeed(t *testing.T) {
	bodies := nexusCohortNativeBodies(t)
	session, _ := newNexusCohortSession(t)
	core := session.selectedCore
	retainNexusCohortDemand(core, 1)
	admitNexusCohortBody(t, session, bodies[5350])
	admitNexusCohortBody(t, session, bodies[5526])
	if core.Senses[nexusServitorSenseKey].Sequence != 39 || core.squadGenerationProofs[nexusServitorSenseKey].Generation != 1 {
		t.Fatal("original native cohort did not establish sequence39")
	}
	retainNexusCohortDemand(core, 2)
	if core.Senses[nexusServitorSenseKey].Sequence != 39 || len(core.squadGenerationProofs) != 0 {
		t.Fatal("retained authority invented a native sequence reset or retained old proof")
	}
	// A sparse high sequence and late old-generation seed before the new seed
	// may not poison its highwater or supply identity from authority.
	admitNexusCohortBody(t, session, bodies[5992])
	admitNexusCohortBody(t, session, bodies[5350])
	if core.Senses[nexusServitorSenseKey].Sequence != 39 || len(core.squadGenerationProofs) != 0 {
		t.Fatal("preseed sparse/old report established the new cohort")
	}
	admitNexusCohortBody(t, session, bodies[5829])
	if core.Senses[nexusServitorSenseKey].Sequence != 1 || core.squadGenerationProofs[nexusServitorSenseKey].Generation != 2 {
		t.Fatal("explicit generation2 sequence1 was lost behind old sequence39")
	}
	// A late explicit old generation must not revoke an established new proof.
	admitNexusCohortBody(t, session, bodies[5350])
	admitNexusCohortBody(t, session, bodies[5829])
	if core.squadGenerationProofs[nexusServitorSenseKey].Generation != 2 || len(core.freshSquadSenseGenerations) != 0 {
		t.Fatal("late old or duplicate seed replaced fresh cohort identity")
	}
	for _, frame := range []int{5830, 5987, 5992, 6801, 6963} {
		update := admitNexusCohortBody(t, session, bodies[frame])
		fresh := core.committedStrikeSquadSenses(update, core.MissionAuthority)
		record := nexusCohortRecord(t, bodies[frame])
		var projected StorySenseRecord
		present := false
		for position, native := range update.Records {
			if native.Sensor == record.Sensor {
				projected, present = fresh[committedSquadSenseKey{record.Sensor, record.Sequence, position}]
			}
		}
		if !present || projected.NativeFields[0] != 2 {
			t.Fatal("new-cohort sparse delta lost its received generation", frame)
		}
		if _, invented := record.NativeFields[0]; invented {
			t.Fatal("native sparse fixture was mutated", frame)
		}
		if frame == 6963 {
			population, valid := projected.SquadState()
			if !valid || !reflect.DeepEqual(population.ConsumedByTemplate, []int32{1}) {
				t.Fatal("real terminal quota was discarded or replaced", population)
			}
		}
	}
	if core.Senses[nexusServitorSenseKey].Sequence != 103 {
		t.Fatal("real generation2 sequence did not reach final quota103")
	}
}

func TestSquadSenseCohortAdmissionBatchOrderAndUnrelatedLifetimes(t *testing.T) {
	bodies := nexusCohortNativeBodies(t)
	seed, sparse := nexusCohortRecord(t, bodies[5829]), nexusCohortRecord(t, bodies[5830])
	for _, order := range []struct {
		name string
		rows []StorySenseRecord
	}{
		{"seed then sparse", []StorySenseRecord{seed, sparse}},
		{"preseed sparse then seed then sparse", []StorySenseRecord{sparse, seed, sparse}},
		{"duplicate seed", []StorySenseRecord{seed, seed, sparse}},
	} {
		t.Run(order.name, func(t *testing.T) {
			core := &selectedAccountCore{}
			retainNexusCohortDemand(core, 2)
			commitSquadSenseForGenerationTest(core, order.rows...)
			if core.Senses[seed.Sensor].Sequence != sparse.Sequence || len(core.freshSquadSenseGenerations) != 2 {
				t.Fatal("batch order lost seed or admitted duplicate/preseed delta")
			}
			old := seed
			old.Sequence = 1000
			old.NativeFields = maps.Clone(seed.NativeFields)
			old.NativeFields[0] = 1
			commitSquadSenseForGenerationTest(core, old)
			if core.Senses[seed.Sensor].Sequence != sparse.Sequence || core.squadGenerationProofs[seed.Sensor].Generation != 2 {
				t.Fatal("late old explicit generation poisoned current sequence/proof")
			}
		})
	}
	// Default/unowned Family1 and other sensor families retain normal sequence
	// admission. This change adds no generation requirement to their codecs.
	for _, family := range []int{1, 2, 4, 12} {
		core := &selectedAccountCore{}
		record := StorySenseRecord{Sensor: StorySensorKey{7, family, 9}, Sequence: 1}
		if !core.admitSenseSequence(record) {
			t.Fatal("unowned sensor acquired a squad generation prerequisite", family)
		}
		core.Senses = map[StorySensorKey]StorySenseRecord{record.Sensor: record}
		if core.admitSenseSequence(record) {
			t.Fatal("unrelated duplicate sequence was admitted", family)
		}
	}
}

func TestSquadSenseCohortWholeBatchValidationPrecedesNativeIdentity(t *testing.T) {
	bodies := nexusCohortNativeBodies(t)
	for _, invalid := range []string{"foreign sensor", "malformed tail", "foreign service"} {
		t.Run(invalid, func(t *testing.T) {
			session, _ := newNexusCohortSession(t)
			core := session.selectedCore
			retainNexusCohortDemand(core, 2)
			before := maps.Clone(core.Senses)
			body := bytes.Clone(bodies[5829])
			token := session.serviceToken
			switch invalid {
			case "foreign sensor":
				// The C06 prefix is10 bits, then its linked-record bit. Change
				// only the first sensor registry; a later valid seed in this
				// same native batch may not be partially committed.
				for bit := 11; bit < 43; bit++ {
					body[bit/8] |= 1 << (7 - bit%8)
				}
			case "malformed tail":
				body = append(body, 0)
			case "foreign service":
				token[7]++
			}
			if _, err := session.destinationCoreSensorFeedback(SelectedAccountRequest{Kind: SAKind06,
				ServiceToken: token, Body: body}); err == nil {
				t.Fatal("invalid whole native report was accepted")
			}
			if !reflect.DeepEqual(before, core.Senses) || len(core.squadGenerationProofs) != 0 || len(core.freshSquadSenseGenerations) != 0 {
				t.Fatal("failed ownership/framing installed native cohort evidence")
			}
		})
	}
}

func TestPublicSquadNativeInitialGenerationSeed(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261009-nexus-sparse-generation/public-squad-initial-generation.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Body   string           `json:"body_hex"`
		Digest string           `json:"body_sha256"`
		Record StorySenseRecord `json:"record"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.Body)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != fixture.Digest {
		t.Fatal("physical public squad body changed", err)
	}
	update, err := DecodeStorySense(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range update.Records {
		if record.Sensor == (StorySensorKey{0xb9d50318, 1, 26}) {
			state, valid := record.SquadState()
			if !reflect.DeepEqual(record, fixture.Record) || !valid || record.Sequence != 1 || state.Generation == nil || *state.Generation != 1 {
				t.Fatal("independent public initial seed differs from serving decode", record)
			}
			return
		}
	}
	t.Fatal("physical public squad generation seed missing")
}

func TestSquadSenseCohortFailedPublicationCannotCreateNativeProof(t *testing.T) {
	for _, acknowledged := range []bool{false, true} {
		t.Run(fmt.Sprintf("native acknowledgement before retry=%v", acknowledged), func(t *testing.T) {
			bodies := nexusCohortNativeBodies(t)
			session, activity := newNexusCohortSession(t)
			core := session.selectedCore
			retainNexusCohortDemand(core, 1)
			admitNexusCohortBody(t, session, bodies[5350])
			admitNexusCohortBody(t, session, bodies[5526])
			command := nexusCommand("engineering_phase.sq_objective01", 1, SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{1})})
			command.Restart = true
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- activity.projectStoryCommands(ctx, "cohort-retry", []storySensorCommand{command}) }()
			failed := nextStoryBatch(t, ctx, session)
			connection := session.conn.(*storyPartialWriteConn)
			connection.fail = true
			if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("partial write did not fail", err)
			}
			if err := <-done; !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
			if _, proof := core.squadGenerationProofs[nexusServitorSenseKey]; core.Senses[nexusServitorSenseKey].Sequence != 39 || proof {
				t.Fatal("failed authority write established a new native cohort")
			}
			admitNexusCohortBody(t, session, bodies[5992])
			if core.Senses[nexusServitorSenseKey].Sequence != 39 {
				t.Fatal("unacknowledged sparse delta poisoned sequence")
			}
			if acknowledged {
				// A partial write can have delivered the cohort record. Only
				// this actual native getter proves its accepted generation.
				admitNexusCohortBody(t, session, bodies[5829])
				admitNexusCohortBody(t, session, bodies[5830])
			}
			connection.fail = false
			go func() { done <- activity.projectStoryCommands(ctx, "cohort-retry", []storySensorCommand{command}) }()
			retry := nextStoryBatch(t, ctx, session)
			if len(failed.messages) != len(retry.messages) {
				t.Fatal("retry changed frozen burst length")
			}
			for index, message := range failed.messages {
				if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
					t.Fatal("retry changed frozen cohort publication")
				}
			}
			if err := finishStoryBatch(session, retry); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if generation := *core.MissionAuthority[nexusServitorSenseKey].(SquadSensorState).Generation; generation != 2 {
				t.Fatal("frozen retry restarted cohort again", generation)
			}
			if acknowledged {
				if core.Senses[nexusServitorSenseKey].Sequence != 2 || core.squadGenerationProofs[nexusServitorSenseKey].Generation != 2 {
					t.Fatal("retry erased independently acknowledged native cohort")
				}
			} else if _, proof := core.squadGenerationProofs[nexusServitorSenseKey]; core.Senses[nexusServitorSenseKey].Sequence != 39 || proof {
				t.Fatal("successful write substituted for an explicit native seed")
			}
		})
	}
}
