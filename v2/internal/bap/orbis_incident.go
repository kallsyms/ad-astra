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

var toOrbisIncident, fromOrbisIncident = buildIncidentMaps(orbisIncidentIndices)

func buildIncidentMaps(indices string) (incidentIndexMap, incidentIndexMap) {
	to, from := make(incidentIndexMap), make(incidentIndexMap)
	for legacy, field := range strings.Fields(indices) {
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
