package bapwire

import (
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// DirectorSelectionState is S2b field 4, native protobuf descriptor 013067dd.
// The two messages are a selected activity's search policy and shared candidate
// rules. Unknown names identify protobuf field numbers, not guessed offsets.
type DirectorSelectionState struct {
	Policy     DirectorSearchPolicy
	Candidates DirectorCandidateRules
}

type DirectorSearchPolicy struct {
	UnknownField1        uint32
	UnknownField2        uint32
	SearchTimeoutSeconds uint32
	UnknownField4        uint32
	UnknownField5        *uint32
	UnknownField6        *uint32
	UnknownField7        *uint32
	UnknownField8        uint32
	UnknownField9        uint32
	UnknownField11       float32
}

func (s DirectorSearchPolicy) Marshal() []byte {
	e := wire.NewEncoder()
	e.Varint(1, uint64(s.UnknownField1))
	e.Varint(2, uint64(s.UnknownField2))
	e.Varint(3, uint64(s.SearchTimeoutSeconds))
	e.Varint(4, uint64(s.UnknownField4))
	if s.UnknownField5 != nil {
		e.Varint(5, uint64(*s.UnknownField5))
	}
	if s.UnknownField6 != nil {
		e.Varint(6, uint64(*s.UnknownField6))
	}
	if s.UnknownField7 != nil {
		e.Varint(7, uint64(*s.UnknownField7))
	}
	e.Varint(8, uint64(s.UnknownField8))
	e.Varint(9, uint64(s.UnknownField9))
	e.Fixed32(11, math.Float32bits(s.UnknownField11))
	return e.BytesValue()
}

type DirectorCandidateRule struct {
	UnknownField1 *uint32
	UnknownField2 *uint32
	UnknownField3 uint32
	UnknownField4 uint32
	UnknownField5 uint32
	UnknownField6 float32
	UnknownField7 uint32
}

func (s DirectorCandidateRule) Marshal() []byte {
	e := wire.NewEncoder()
	if s.UnknownField1 != nil {
		e.Varint(1, uint64(*s.UnknownField1))
	}
	if s.UnknownField2 != nil {
		e.Varint(2, uint64(*s.UnknownField2))
	}
	e.Varint(3, uint64(s.UnknownField3))
	e.Varint(4, uint64(s.UnknownField4))
	e.Varint(5, uint64(s.UnknownField5))
	e.Fixed32(6, math.Float32bits(s.UnknownField6))
	e.Varint(7, uint64(s.UnknownField7))
	return e.BytesValue()
}

type DirectorCandidateRules struct {
	Default   DirectorCandidateRule
	Overrides []DirectorCandidateRule
}

func (s DirectorCandidateRules) Marshal() []byte {
	e := wire.NewEncoder()
	e.Bytes(1, s.Default.Marshal())
	for _, r := range s.Overrides {
		e.Bytes(2, r.Marshal())
	}
	return e.BytesValue()
}

func (s DirectorSelectionState) Marshal() []byte {
	e := wire.NewEncoder()
	e.Bytes(1, s.Policy.Marshal())
	e.Bytes(2, s.Candidates.Marshal())
	return e.BytesValue()
}

// DirectorPeer is one reservation candidate. The two floats appear to be
// matchmaking scores, but exact semantics have not been recovered. Local peers
// use one, matching the existing shared-Tower policy, rather than retaining
// a captured measurement of a different host.
type DirectorPeer struct {
	Record        worldwire.PeerRecord
	Descriptor    *worldwire.JoinDescriptor // Exact native client envelope; never fill its opaque tail on the server.
	Name          string
	UnknownField3 float32
	UnknownField5 float32
}

func (p DirectorPeer) Marshal() []byte {
	return p.marshalRecord(p.Record.Marshal())
}

func (p DirectorPeer) MarshalForBuild(build ClientBuild) ([]byte, error) {
	if build == ClientBuildPS3 {
		return p.Marshal(), nil
	}
	if build != ClientBuildOrbis56578 {
		return nil, fmt.Errorf("unsupported Director peer client build %q", build)
	}
	if p.Descriptor == nil || p.Descriptor.Peer != p.Record {
		return nil, fmt.Errorf("native Director peer lacks its matching client join descriptor")
	}
	return p.marshalRecord(p.Descriptor.Marshal()), nil
}

func (p DirectorPeer) marshalRecord(body []byte) []byte {
	record := wire.NewEncoder()
	record.Bytes(1, body)
	e := wire.NewEncoder()
	e.Bytes(1, record.BytesValue())
	e.Bytes(2, []byte(p.Name))
	e.Fixed32(3, math.Float32bits(p.UnknownField3))
	e.Fixed32(5, math.Float32bits(p.UnknownField5))
	return e.BytesValue()
}

type DirectorReservation struct {
	Peers         []DirectorPeer
	UnknownField2 uint32
}

func (s DirectorReservation) Marshal() []byte {
	e := wire.NewEncoder()
	for _, p := range s.Peers {
		e.Bytes(1, p.Marshal())
	}
	e.Varint(2, uint64(s.UnknownField2))
	return e.BytesValue()
}

func (s DirectorReservation) MarshalForBuild(build ClientBuild) ([]byte, error) {
	if build == ClientBuildPS3 {
		return s.Marshal(), nil
	}
	if build != ClientBuildOrbis56578 {
		return nil, fmt.Errorf("unsupported Director reservation client build %q", build)
	}
	e := wire.NewEncoder()
	for _, peer := range s.Peers {
		body, err := peer.MarshalForBuild(build)
		if err != nil {
			return nil, err
		}
		e.Bytes(1, body)
	}
	e.Varint(2, uint64(s.UnknownField2))
	return e.BytesValue(), nil
}
