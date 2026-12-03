package bap

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryNativeFourContactSquareCapture(t *testing.T) {
	roiRaidNativeStationCapture(t, "roi-foundry-native-station-use.json", 1360)
}

func TestROIRaidFoundryNativeTimedSquareCapture(t *testing.T) {
	roiRaidNativeStationCapture(t, "roi-foundry-native-timed-station-use.json", 6221)
}

func TestROIRaidFoundryNativeEarnedQuarterSquareCapture(t *testing.T) {
	roiRaidNativeStationCapture(t, "roi-foundry-native-station-quarter.json", 1784)
}

func TestROIRaidFoundryNativeFullDeviceCapture(t *testing.T) {
	raw, err := os.ReadFile("testdata/roi-foundry-native-station-full.json")
	if err != nil {
		t.Fatal(err)
	}
	type sample struct {
		Frame      int    `json:"frame_order"`
		Body       string `json:"sense_body_hex"`
		Occurrence int    `json:"record_index"`
		Sequence   uint32 `json:"sequence"`
	}
	var capture struct {
		Build         int    `json:"build"`
		FirstPositive sample `json:"first_positive"`
		FirstFull     sample `json:"first_full"`
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	if capture.Build != 56578 || capture.FirstPositive.Frame != 443 || capture.FirstFull.Frame != 607 {
		t.Fatal("independent native full-endpoint capture lost its binding")
	}
	for _, test := range []struct {
		name string
		data sample
		full bool
	}{{"moving", capture.FirstPositive, false}, {"full", capture.FirstFull, true}} {
		t.Run(test.name, func(t *testing.T) {
			body, err := hex.DecodeString(test.data.Body)
			if err != nil {
				t.Fatal(err)
			}
			update, err := DecodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
			if err != nil || test.data.Occurrence < 0 || test.data.Occurrence >= len(update.Records) {
				t.Fatal("original native full-endpoint getter failed", err)
			}
			record := update.Records[test.data.Occurrence]
			code, present := record.NativeFields[0]
			value := math.Float32frombits(uint32(code))
			if record.Sensor != (StorySensorKey{roiRaidFoundryRegistry, 22, 70}) ||
				record.Sequence != test.data.Sequence || !present || !(value > 0 && value <= 1) ||
				(value == 1) != test.full {
				t.Fatal("native device motion was replaced by a policy counter", record)
			}
		})
	}
}

func TestROIRaidFoundryCapturedCarryReceiptsNeedAnAuthorizedSource(t *testing.T) {
	sourceFile, err := os.Open("../../../progress_logs/ps4-port/roi-raid-carry-incident-source.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer sourceFile.Close()
	reader, err := gzip.NewReader(sourceFile)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var source struct {
		Catalogue []struct {
			Event      uint16 `json:"native_event"`
			Identifier string `json:"identifier"`
			Selector   int    `json:"selector"`
		} `json:"catalogue"`
	}
	if err := json.NewDecoder(reader).Decode(&source); err != nil {
		t.Fatal(err)
	}
	want := map[uint16]struct {
		identifier string
		selector   int
	}{717: {"316c179f", 3}, 1920: {"7f697195", 3}, 843: {"3836bcb7", 0}}
	if len(source.Catalogue) != len(want) {
		t.Fatal("independent installed carry selector source is incomplete")
	}
	for _, entry := range source.Catalogue {
		expected, exists := want[entry.Event]
		if !exists || entry.Identifier != expected.identifier || entry.Selector != expected.selector {
			t.Fatal("installed carry selector source changed", entry)
		}
		delete(want, entry.Event)
	}
	raw, err := os.ReadFile("testdata/roi-foundry-native-station-full.json")
	if err != nil {
		t.Fatal(err)
	}
	var capture struct {
		Character string `json:"selected_character_key"`
		Incidents []struct {
			Frame  int      `json:"frame_order"`
			Body   string   `json:"incident_body_hex"`
			Events []uint16 `json:"native_events"`
		} `json:"incidents"`
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	character, err := strconv.ParseUint(capture.Character, 16, 64)
	if err != nil || len(capture.Incidents) != 4 {
		t.Fatal("incomplete native pickup/R2 comparison", err)
	}
	for _, sample := range capture.Incidents {
		t.Run(fmt.Sprint(sample.Frame), func(t *testing.T) {
			body, err := hex.DecodeString(sample.Body)
			if err != nil {
				t.Fatal(err)
			}
			incident, err := DecodeStoryIncident(body)
			if err != nil || len(incident.Events) != 1 || incident.Events[0] != sample.Events[0] {
				t.Fatal("original carry-episode incident changed", err)
			}
			// The installed selectors are3/player for717 and1920, and0/header
			// for843. This validates the original witness schema without adding
			// a named-action permission or inventing a carried-object identity.
			reader := newBubbleReader(incident.Payload)
			header := readIncidentHeader(reader)
			if header.Subject.Kind != 1 || header.Subject.Key != character {
				t.Fatal("native carry-episode subject is not its actual player")
			}
			if incident.Events[0] == 717 || incident.Events[0] == 1920 {
				person := readIncidentPlayer(reader)
				if len(incident.Payload) != 38 || person.CharacterKey != character {
					t.Fatal("native selector3 did not retain its explicit player")
				}
			} else if incident.Events[0] != 843 || len(incident.Payload) != 13 {
				t.Fatal("native companion was cast to a player payload")
			}
			if err := storyPadding(reader, len(incident.Payload)); err != nil {
				t.Fatal(err)
			}
			canonical, err := fromOrbisIncident.translate(body)
			if err != nil {
				t.Fatal(err)
			}
			activity, session := roiRaidInputFixture(t, "foundry")
			session.selectedCore.Join.Identity.CharacterKey = character
			session.selectedCore.MissionAuthority[session.selectedCore.primaryPlayerSensorKey()] =
				missionPlayerState{initialPlayerSensorState(character)}
			roiRaidAdmitPlayerFixture(activity, session)
			roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAIncident, canonical, 0))
			state := activity.game.Snapshot().State
			if len(state["pickups"].(map[string]any)) != 0 {
				t.Fatal("an unattributed receipt manufactured an allocation")
			}
			for _, quarter := range state["foundry"].(map[string]any)["stations"].([]any) {
				if quarter != float64(0) {
					t.Fatal("a carry receipt manufactured a generator deposit")
				}
			}
		})
	}
}

func roiRaidNativeStationCapture(t *testing.T, fixture string, expectedFrame int) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	var capture struct {
		Build        int    `json:"build"`
		Frame        int    `json:"frame_order"`
		Body         string `json:"incident_body_hex"`
		PayloadHash  string `json:"payload_sha256"`
		CharacterKey string `json:"selected_character_key"`
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(capture.Body)
	if err != nil {
		t.Fatal(err)
	}
	character, err := strconv.ParseUint(capture.CharacterKey, 16, 64)
	if err != nil || character == 0 || capture.Build != 56578 || capture.Frame != expectedFrame {
		t.Fatal("independent native station capture lost its trial binding", err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil || len(incident.Events) != 1 || incident.Events[0] != ROIRaidNativeStationUsed ||
		fmt.Sprintf("%x", sha256.Sum256(incident.Payload)) != capture.PayloadHash {
		t.Fatal("original native station incident differs from retained capture", err)
	}
	canonical, err := fromOrbisIncident.translate(body)
	if err != nil {
		t.Fatal(err)
	}
	incident, err = DecodeStoryIncident(canonical)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeROIRaidNamedPlayerIncident(incident, ROIRaidNativeStationUsed)
	if err != nil || !report.ownedBy(character) || report.ownedBy(character+1) {
		t.Fatal("actual native854 did not retain its admitted player identity", err)
	}

	for _, matchingOwner := range []bool{true, false} {
		t.Run(fmt.Sprintf("matching-owner-%t", matchingOwner), func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "foundry")
			if matchingOwner {
				session.selectedCore.Join.Identity.CharacterKey = character
				session.selectedCore.MissionAuthority[session.selectedCore.primaryPlayerSensorKey()] =
					missionPlayerState{initialPlayerSensorState(character)}
			}
			roiRaidAdmitPlayerFixture(activity, session)
			session.resourceJoinGeneration = 1
			roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0))
			// The fixture isolates the independently captured use after ordinary
			// admission; earlier objective publication has separate writer tests.
			if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			request := NewSelectedAccountRequest(session.serviceToken, SAIncident, canonical, 0)
			roiRaidDispatchInput(t, activity, session, request)
			foundry := activity.game.Snapshot().State["foundry"].(map[string]any)
			uses, _ := foundry["nativeStationUses"].(map[string]any)
			if (len(uses) == 1) != matchingOwner {
				t.Fatal("captured use was not fenced to its current authenticated player", uses)
			}
			if matchingOwner {
				for _, raw := range uses {
					use := raw.(map[string]any)
					if use["serial"] != float64(report.Header.Serial) || use["status"] != "pending" ||
						use["player"] != capture.CharacterKey || use["station"] != nil || use["nativeChargeCriterion"] != "22ea417b" {
						t.Fatal("captured receipt invented a station or changed the native serial", use)
					}
				}
			}
			for _, charge := range foundry["stations"].([]any) {
				if charge != float64(0) {
					t.Fatal("native player-only incident manufactured a generator increment")
				}
			}
		})
	}
}

func TestROIRaidFoundryNativePersonalQueryAndRestoreCapture(t *testing.T) {
	roiRaidNativePersonalQueryAndRestoreCapture(t, "roi-foundry-native-timed-station-use.json", 6224, 6227)
}

func TestROIRaidFoundryNativeQuarterQueryAndRestoreCapture(t *testing.T) {
	roiRaidNativePersonalQueryAndRestoreCapture(t, "roi-foundry-native-station-quarter.json", 1788, 1794)
}

func roiRaidNativePersonalQueryAndRestoreCapture(t *testing.T, fixture string, queryFrame, restoredFrame int) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	type nativeBatch struct {
		Frame         int      `json:"frame_order"`
		Body          string   `json:"sense_body_hex"`
		Counts        []uint64 `json:"counts"`
		Echo          uint64   `json:"echo"`
		Sequence      uint32   `json:"sequence"`
		RecordIndices []int    `json:"record_indices"`
	}
	var capture struct {
		Query    nativeBatch `json:"query"`
		Restored nativeBatch `json:"restored"`
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	if capture.Query.Frame != queryFrame || capture.Restored.Frame != restoredFrame ||
		capture.Query.Echo != 0x40000001 || capture.Restored.Echo != 1 {
		t.Fatal("native query/restoration source binding changed")
	}
	for _, sample := range []struct {
		name  string
		batch nativeBatch
	}{
		{"query", capture.Query}, {"restored", capture.Restored},
	} {
		t.Run(sample.name, func(t *testing.T) {
			body, err := hex.DecodeString(sample.batch.Body)
			if err != nil {
				t.Fatal(err)
			}
			update, err := DecodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
			if err != nil {
				t.Fatal(err)
			}
			if len(sample.batch.RecordIndices) != 3 || len(sample.batch.Counts) != 3 {
				t.Fatal("incomplete three-station native fixture")
			}
			for station, occurrence := range sample.batch.RecordIndices {
				if occurrence < 0 || occurrence >= len(update.Records) {
					t.Fatal("original native record occurrence missing", occurrence)
				}
				record := update.Records[occurrence]
				if record.Sensor != (StorySensorKey{roiRaidFoundryRegistry, 27, 89 + station}) ||
					record.Sequence != sample.batch.Sequence ||
					record.NativeFields[0] != 0x80000000+sample.batch.Counts[station] ||
					record.NativeFields[1] != 0x80000000+sample.batch.Echo {
					t.Fatal("actual native count/echo/sequence tuple changed", station, record)
				}
			}
		})
	}
}

func TestROIRaidFoundryNativeQuarterDeviceFeedbackCapture(t *testing.T) {
	raw, err := os.ReadFile("testdata/roi-foundry-native-station-quarter.json")
	if err != nil {
		t.Fatal(err)
	}
	type nativeSample struct {
		Frame      int            `json:"frame_order"`
		Body       string         `json:"sense_body_hex"`
		Occurrence int            `json:"record_index"`
		Sequence   uint32         `json:"sequence"`
		Fields     map[int]uint64 `json:"native_fields"`
	}
	var capture struct {
		Ack    nativeSample   `json:"device_ack"`
		Motion []nativeSample `json:"device_motion"`
	}
	if err := json.Unmarshal(raw, &capture); err != nil {
		t.Fatal(err)
	}
	if capture.Ack.Frame != 1794 || len(capture.Motion) != 3 || capture.Motion[2].Frame != 1836 {
		t.Fatal("original earned-quarter observation lost its chronological binding")
	}
	demand := DeviceControllerState{}
	demand.Channels[deviceControllerMotionChannel] = DeviceControllerChannel{Target: 0.25, Revision: 2}
	decode := func(sample nativeSample) map[string]any {
		t.Helper()
		body, err := hex.DecodeString(sample.Body)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
		if err != nil || sample.Occurrence < 0 || sample.Occurrence >= len(update.Records) {
			t.Fatal("original native quarter batch cannot be decoded", sample.Frame, err)
		}
		record := update.Records[sample.Occurrence]
		if record.Sensor != (StorySensorKey{roiRaidFoundryRegistry, 22, 70}) || record.Sequence != sample.Sequence {
			t.Fatal("native quarter report was associated with a different device/lifetime", sample.Frame, record)
		}
		for field, value := range sample.Fields {
			if actual, present := record.NativeFields[field]; !present || actual != value {
				t.Fatal("original native field differs", sample.Frame, field, value, record.NativeFields)
			}
		}
		data, ok := deviceControllerMotionSenseData(record, demand)
		if !ok {
			t.Fatal("actual native feedback did not reach the shared device translator", sample.Frame)
		}
		return data
	}
	ack := decode(capture.Ack)
	if ack["appliedRevision"] != int32(2) || ack["motionCurrent"] != nil {
		t.Fatal("revision acknowledgement invented a position", ack)
	}
	previous := float32(0)
	for _, sample := range capture.Motion {
		data := decode(sample)
		current, ok := data["motionCurrent"].(float32)
		if !ok || current <= previous || current > 0.25 || math.IsNaN(float64(current)) || data["appliedRevision"] != nil {
			t.Fatal("sparse native interpolation was not retained independently of its earlier ACK", sample.Frame, data)
		}
		previous = current
	}
	if previous != 0.25 {
		t.Fatal("native physical device never reached the earned quarter", previous)
	}
}
