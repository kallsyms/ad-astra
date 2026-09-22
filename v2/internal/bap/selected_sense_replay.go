package bap

import (
	"fmt"
	"reflect"
	"sync"
)

// decodeSelectedSense validates the entire schema stream, including the bits
// historically exposed as SelectedAccountRequest.Trailer. Those bits include
// record sequence numbers; they are not an independent, ignorable trailer.
func decodeSelectedSense(req SelectedAccountRequest) (StorySenseUpdate, error) {
	if req.Kind != SAKind06 {
		return StorySenseUpdate{}, fmt.Errorf("not a sensor sense update")
	}
	word, data, ok := selectedAccountSchemaBody(req)
	if !ok || word != 0 {
		return StorySenseUpdate{}, fmt.Errorf("unsupported sensor sense word %08x", word)
	}
	return DecodeStorySense(data)
}

func selectedSensePayload(payload []byte) (SelectedAccountRequest, StorySenseUpdate, bool) {
	req, err := ParseSelectedAccountRequest(payload)
	if err != nil {
		return req, StorySenseUpdate{}, false
	}
	update, err := decodeSelectedSense(req)
	return req, update, err == nil
}

// Replay compatibility is deliberately separate from schema decoding. These
// rules retain the observed Tower policy, not a claim that two different
// sensor states universally require the same response. Numbered fields retain
// their native schema indices until their semantics are established.
const towerSenseKey uint32 = 0x8cc31436

type senseFields = map[int]SenseSchemaField

func towerSquadSense(index int, sequence uint32, fields senseFields) StorySenseRecord {
	state := senseFields{6: {Value: 1}, 7: {Value: 1}, 8: {}, 9: {Value: 1}}
	for field, value := range fields {
		state[field] = value
	}
	return StorySenseRecord{Sensor: StorySensorKey{towerSenseKey, 1, index}, Sequence: sequence, SchemaFields: state}
}

func towerSquadCounter(index int, counter uint64, sequence uint32) StorySenseRecord {
	return towerSquadSense(index, sequence, senseFields{4: {Value: counter}})
}

func towerSquadMembers(index int, sequence uint32, values ...uint64) StorySenseRecord {
	members := senseFields{}
	for i, value := range values {
		members[i] = SenseSchemaField{Value: value}
	}
	return towerSquadSense(index, sequence, senseFields{11: {Children: members}})
}

func towerActor38Sense(counter uint64, sequence uint32) StorySenseRecord {
	return StorySenseRecord{Sensor: StorySensorKey{towerSenseKey, 2, 38}, Sequence: sequence,
		SchemaFields: senseFields{3: {Children: senseFields{2: {Value: counter}, 3: {}}}, 6: {Value: 1}, 10: {}, 11: {Value: 1}}}
}

func towerObjectSense(index int) StorySenseRecord {
	// Schema80800830 contains 24 argument slots; the first Boolean is set.
	slots := senseFields{}
	for i := range 24 {
		slots[i] = SenseSchemaField{Children: senseFields{1: {}}}
	}
	slots[0] = SenseSchemaField{Children: senseFields{1: {Value: 1}}}
	return StorySenseRecord{Sensor: StorySensorKey{towerSenseKey, 3, index}, Sequence: 2,
		SchemaFields: senseFields{0: {Children: slots}}}
}

// Records from distinct sensors may be coalesced or reordered. Duplicate
// sensor keys remain ordered updates and are not interchangeable here.
func senseRecordsMatch(actual, expected []StorySenseRecord) bool {
	if len(actual) != len(expected) {
		return false
	}
	seen := make(map[StorySensorKey]bool, len(actual))
	for _, a := range actual {
		if seen[a.Sensor] {
			return false
		}
		seen[a.Sensor] = true
		found := false
		for _, e := range expected {
			if a.Sensor != e.Sensor {
				continue
			}
			if a.Sequence != e.Sequence {
				return false
			}
			if a.Sensor.Variant == 4 {
				if !reflect.DeepEqual(a, e) {
					return false
				}
			} else if !reflect.DeepEqual(a.SchemaFields, e.SchemaFields) {
				return false
			}
			found = true
			break
		}
		if !found {
			return false
		}
	}
	return true
}

func towerSensePayloadMatches(payload []byte, expected ...StorySenseRecord) bool {
	_, update, ok := selectedSensePayload(payload)
	return ok && update.Prefix == 0 && senseRecordsMatch(update.Records, expected)
}

func selectedAccountKind06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, captured, ok := selectedSensePayload(capturedPayload)
	if !ok {
		return false
	}
	liveReq, live, ok := selectedSensePayload(livePayload)
	if !ok || capturedReq.Variant != liveReq.Variant || captured.Prefix != live.Prefix {
		return false
	}
	if senseRecordsMatch(live.Records, captured.Records) {
		return true
	}
	// The early squad24 membership acknowledgment was observed at sequences3/4.
	if senseRecordsMatch(captured.Records, []StorySenseRecord{towerSquadMembers(24, 4, 2)}) &&
		senseRecordsMatch(live.Records, []StorySenseRecord{towerSquadMembers(24, 3, 2)}) {
		return true
	}
	if captured.Prefix != 0 {
		return false
	}
	for _, rule := range towerSenseReplayRules() {
		if senseRecordsMatch(captured.Records, rule.captured) && senseRecordsMatch(live.Records, rule.live) {
			return true
		}
	}
	return false
}

type senseReplayRule struct{ captured, live []StorySenseRecord }

func towerSenseWorldCounters() []StorySenseRecord {
	return []StorySenseRecord{towerSquadCounter(7, 9, 3), towerSquadCounter(17, 9, 4), towerSquadCounter(31, 3, 3), towerSquadCounter(37, 2, 3)}
}

var towerSenseReplayRules = sync.OnceValue(func() []senseReplayRule {
	world := towerSenseWorldCounters()
	venusCaptured := towerSquadMembers(26, 7, 1)
	venusCaptured.Sensor.Key = 0xb9d50318
	venusLive := venusCaptured
	venusLive.Sequence = 6
	rules := []senseReplayRule{
		{[]StorySenseRecord{venusCaptured}, []StorySenseRecord{venusLive}},
		{[]StorySenseRecord{towerSquadSense(24, 8, senseFields{3: {}})}, []StorySenseRecord{towerSquadSense(24, 10, senseFields{3: {}}), towerSquadSense(25, 7, senseFields{3: {Value: 1}})}},
		{world, append(towerSenseWorldCounters(), towerObjectSense(1))},
		{[]StorySenseRecord{towerSquadMembers(25, 8, 127, 2, 1)}, []StorySenseRecord{towerSquadMembers(25, 7, 127, 2)}},
		{[]StorySenseRecord{towerSquadCounter(33, 1, 4)}, []StorySenseRecord{towerSquadCounter(24, 8, 12)}},
	}
	for counter := uint64(8); counter <= 10; counter++ {
		rules = append(rules, senseReplayRule{world, []StorySenseRecord{towerSquadCounter(5, 9, 3), towerSquadCounter(12, counter, 5), towerSquadCounter(29, 6, 3), towerSquadCounter(35, 5, 3)}})
	}
	for sequence := uint32(5); sequence <= 8; sequence++ {
		rules = append(rules, senseReplayRule{[]StorySenseRecord{towerSquadCounter(20, 7, 5)}, []StorySenseRecord{towerSquadMembers(25, sequence, 127)}})
	}
	for _, sequence := range []uint32{7, 9} {
		rules = append(rules, senseReplayRule{[]StorySenseRecord{towerSquadCounter(33, 1, 4)}, []StorySenseRecord{towerSquadCounter(25, 7, sequence)}})
	}
	// The extended batch carries the same player record as the captured player
	// update, with schema field1.2 cleared and the next sequence. Decode the
	// capture rather than embedding its nested player bytes in this policy.
	if fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureTowerSoloKind06_18); err == nil && ok {
		_, player, valid := selectedSensePayload(fixture.CapturedRequestPayload)
		if valid && len(player.Records) == 1 {
			record := player.Records[0]
			record.Sequence = 4
			record.SchemaFields[1].Children[2] = SenseSchemaField{}
			extended := []StorySenseRecord{towerSquadCounter(5, 9, 3), towerSquadCounter(7, 9, 3), towerSquadCounter(12, 8, 5), towerSquadCounter(17, 9, 4), towerSquadCounter(29, 6, 3), towerSquadCounter(31, 3, 3), towerSquadCounter(35, 5, 3), towerSquadCounter(37, 2, 3), towerSquadCounter(47, 5, 3), record, towerSquadCounter(25, 6, 6)}
			rules = append(rules, senseReplayRule{world, extended})
		}
	}
	return rules
})

func selectedAccountLateWorldCounters(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerSquadCounter(24, 7, 7))
}
func selectedAccountCombinedSquadAndObject(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerSquadSense(31, 4, senseFields{8: {Value: 1}}), towerObjectSense(2))
}
func selectedAccountCombinedSquadAndActor(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerSquadSense(31, 4, senseFields{8: {Value: 1}}), towerActor38Sense(4, 5))
}
func selectedAccountShortWorldCounters(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerSquadCounter(25, 7, 7)) || towerSensePayloadMatches(payload, towerSquadCounter(25, 7, 9))
}
func selectedAccountLateShortWorldCounters(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerSquadCounter(25, 7, 8))
}
func selectedAccountWorldCountersAuthTrigger(payload []byte) bool {
	return selectedAccountShortWorldCounters(payload) || selectedAccountLateShortWorldCounters(payload)
}
func selectedAccountDelayedActorAuthRelease(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerActor38Sense(9, 10))
}
func selectedAccountLateActorAuthRelease(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerActor38Sense(8, 10)) || selectedAccountDelayedActorAuthRelease(payload)
}
func selectedAccountActorPostAuthHeartbeat(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerActor38Sense(10, 11))
}
func selectedAccountActorPostWorldHeartbeat(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerActor38Sense(9, 11)) || towerSensePayloadMatches(payload, towerActor38Sense(9, 11), towerSquadMembers(25, 10, 1, 127))
}
func selectedAccountActorTerminal(payload []byte) bool {
	return towerSensePayloadMatches(payload, towerActor38Sense(10, 12)) || towerSensePayloadMatches(payload, towerActor38Sense(11, 12))
}

func isVenusMissionPeerPrepAuthority(req SelectedAccountRequest) bool {
	if req.Kind != SAClientAuthoritativeDataUpdate {
		return false
	}
	word, body, ok := selectedAccountSchemaBody(req)
	if !ok || word != 0 {
		return false
	}
	authority, ok := decodeWorldAuthority(body)
	if !ok || !authority.WorldPresent || authority.Requested == nil || authority.Current != nil ||
		len(authority.Identity) != 0 || len(authority.IdentityArrays) != 0 || len(authority.ExtraState) != 0 || len(authority.GoalState) != 0 ||
		authority.OtherFlags != nil || authority.Flags == nil || *authority.Flags != 2 || authority.State == nil || *authority.State != 2 {
		return false
	}
	requested := authority.Requested
	return requested.Peer == nil && requested.Extra == nil && requested.bubbleReference ==
		(bubbleReference{Ordinal: 224, Hash: venusIshtarActivityKey, Index: 224, Kind: 1, Mode: 0})
}

// Hardware frame14079 and RPCS3 resume163/169/173 contain the same player
// sequence2 report. The longer messages append squad31; their final word is
// that squad's sequence, not a different player epoch. See the independent
// schema streams and provenance in testdata/venus-prelude-senses.json.
func venusLatePreludeSense(update StorySenseUpdate) bool {
	if update.Prefix != 0 || len(update.Records) < 1 || len(update.Records) > 2 {
		return false
	}
	playerFound := false
	for _, record := range update.Records {
		if record.Sensor == (StorySensorKey{0xeaaf16e2, 12, 0}) {
			value, present := record.NativeFields[4]
			if playerFound || record.Sequence != 2 || !present || value != 0x7fffffff {
				return false
			}
			playerFound = true
			continue
		}
		lateSquad := towerSquadSense(31, 8, senseFields{3: {Value: 5}})
		lateSquad.Sensor.Key = 0xb9d50318
		laterSquad := towerSquadSense(31, 9, senseFields{7: {Value: 3}})
		laterSquad.Sensor.Key = lateSquad.Sensor.Key
		if !senseRecordsMatch([]StorySenseRecord{record}, []StorySenseRecord{lateSquad}) &&
			!senseRecordsMatch([]StorySenseRecord{record}, []StorySenseRecord{laterSquad}) {
			return false
		}
	}
	return playerFound
}
