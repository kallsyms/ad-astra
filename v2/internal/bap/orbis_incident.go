package bap

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

// Each line gives the Orbis index for the corresponding 1.24 incident index.
// The two content catalogues were joined by incident name hash. A dash denotes
// an incident removed from 1.33. See notes/ps4-port.md for provenance.
//
//go:embed orbis56578_incident_indices.txt
var orbisIncidentIndices string

type incidentIndexMap map[uint16]uint16

// Native-only events retain distinct identities in the unused canonical range
// after the 1.24 catalogue. These are internal projection indices, never claimed
// as 1.24 client events. Keeping them preserves the entire ordered compound
// event instead of discarding either its unknown companions or its known kill.
// Each row contains the installed index and name hash, ordered by native index.
//
//go:embed orbis56578_native_only_incidents.txt
var orbisNativeOnlyIncidents string

var toOrbisIncident, fromOrbisIncident = buildIncidentMaps(orbisIncidentIndices, orbisNativeOnlyIncidents)

func buildIncidentMaps(indices, additions string) (incidentIndexMap, incidentIndexMap) {
	to, from := make(incidentIndexMap), make(incidentIndexMap)
	legacyFields := strings.Fields(indices)
	for legacy, field := range legacyFields {
		if field == "-" {
			continue
		}
		index, err := strconv.ParseUint(field, 10, 12)
		if err != nil || legacy >= 1<<12 {
			panic("invalid embedded Orbis incident index")
		}
		native := uint16(index)
		if _, exists := from[native]; exists {
			panic("duplicate embedded Orbis incident index")
		}
		to[uint16(legacy)] = native
		from[native] = uint16(legacy)
	}
	previous := -1
	seenHashes := make(map[uint64]bool)
	for offset, line := range strings.Split(strings.TrimSpace(additions), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			panic("invalid native-only Orbis incident row")
		}
		native, err := strconv.ParseUint(fields[0], 10, 12)
		if err != nil || int(native) <= previous {
			panic("invalid native-only Orbis incident ordering")
		}
		nameHash, err := strconv.ParseUint(fields[1], 16, 32)
		if err != nil || seenHashes[nameHash] {
			panic("invalid native-only Orbis incident identity")
		}
		canonical := len(legacyFields) + offset
		if canonical >= 1<<12 {
			panic("combined Orbis incident namespace exceeds wire capacity")
		}
		if _, exists := from[uint16(native)]; exists {
			panic("native-only Orbis incident already has legacy identity")
		}
		to[uint16(canonical)] = uint16(native)
		from[uint16(native)] = uint16(canonical)
		previous, seenHashes[nameHash] = int(native), true
	}
	return to, from
}

func (indices incidentIndexMap) translate(body []byte) ([]byte, error) {
	in, err := DecodeStoryIncident(body)
	if err != nil {
		return nil, err
	}
	for i, event := range in.Events {
		target, ok := indices[event]
		if !ok {
			return nil, fmt.Errorf("incident %d has no equivalent in target build", event)
		}
		in.Events[i] = target
	}
	return in.Marshal()
}
