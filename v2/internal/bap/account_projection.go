package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
)

// Project legacy self-resource carriers after equipment/progression synthesis.
// Shared membership and sensor messages must never pass through this function:
// their keys identify multiple live players rather than the fixture's self.
func (s *Session) projectLocalAccountResourceKeys(ctx context.Context, payload []byte) ([]byte, error) {
	if s.server == nil || s.server.Store == nil {
		return payload, nil
	}
	a, c, err := s.accountProjectionState(ctx)
	if err != nil {
		return nil, err
	}
	ak, err := strconv.ParseUint(a.ParentKeyHex, 16, 64)
	if err != nil {
		return nil, err
	}
	pairs := [][2]uint64{{defaultAccountParentKey, ak}}
	if c.ID != "" {
		ck, err := strconv.ParseUint(c.RuntimeKeyHex, 16, 64)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, [2]uint64{selectedCharacterResourceKey, ck})
	}
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}

	var profile struct {
		Aliases map[string]string `json:"fixture_runtime_key_aliases"`
	}
	if c.ProgressionJSON != "" {
		if err := json.Unmarshal([]byte(c.ProgressionJSON), &profile); err != nil {
			return nil, err
		}
	}
	var sources []string
	for source := range profile.Aliases {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	for _, source := range sources {
		old, e1 := strconv.ParseUint(source, 16, 64)
		key, e2 := strconv.ParseUint(profile.Aliases[source], 16, 64)
		if e1 != nil || e2 != nil || old>>60 != 6 || key>>60 != 6 {
			return nil, fmt.Errorf("invalid fixture item alias")
		}
		pairs = append(pairs, [2]uint64{old, key})
	}
	for i := range list.Parents {
		p := &list.Parents[i]
		for _, pair := range pairs {
			if pair[0] == pair[1] {
				continue
			}
			var before, after [8]byte
			binary.BigEndian.PutUint64(before[:], pair[0])
			binary.BigEndian.PutUint64(after[:], pair[1])
			if p.Key == pair[0] {
				p.Key = pair[1]
			}
			for j := range p.Children {
				child := &p.Children[j]
				if child.Key == pair[0] {
					child.Key = pair[1]
				}
				replaceAllEqualLengthBits(child.Body, before[:], after[:])
			}
		}
	}
	return list.MarshalPayload()
}

// Assigned before registration; no DB queries or mutable selection lookup is
// needed while inspecting other sessions under the registry lock.
func (s *Session) registryAccountID() string {
	if s.authenticatedAccountID != "" {
		return s.authenticatedAccountID
	}
	return s.metricsAccountID
}
