package bap

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestSelectedJoinResultKeepsSparseAndAuxiliaryIdentities(t *testing.T) {
	t.Parallel()
	for _, connection := range []uint64{0, 0x123456789abcdef0} {
		join := SelectedAccountJoin{CorrelationID: 7, ServiceToken: 99, Identity: SelectedAccountJoinIdentity{AccountKey: 12, CharacterKey: 34, ConnectionIdentity: connection}, Profile: SelectedAccountJoinProfile{ConnectionIdentity: &connection}, UnknownFC: 65535}
		for _, tag := range []*[128]byte{nil, {0: 'a', 127: 'z'}} {
			join.Profile.ClientTag = tag
			result := SelectedAccountJoinResult{Join: join, Result: 6, ReplicationEpoch: 255, Unknown1A4: 0xabcd}
			encoded, err := result.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := ParseSelectedAccountJoinResult(encoded)
			if err != nil || !reflect.DeepEqual(parsed, result) {
				t.Fatalf("sparse native fields were lost: %v", err)
			}
			for _, bad := range [][]byte{encoded[:len(encoded)-1], append(append([]byte(nil), encoded...), 0)} {
				if _, err := ParseSelectedAccountJoinResult(bad); err == nil {
					t.Fatal("accepted invalid native extent")
				}
			}
		}
	}
}

func TestSelectedAccountRequestAndResponseHaveDistinctHeaders(t *testing.T) {
	t.Parallel()
	body := []byte{1, 2, 3, 4, 5}
	request := NewSelectedAccountRequest([8]byte{9}, SAIncident, body, 0xabcdef12)
	encoded := request.Marshal()
	if len(encoded) != 21+len(body) || binary.BigEndian.Uint32(encoded[17:21]) != request.UnknownHeader || !bytes.Equal(encoded[21:], body) {
		t.Fatal("C08 schema overlaps its header")
	}
	decoded, err := ParseSelectedAccountRequest(encoded)
	if err != nil || !reflect.DeepEqual(decoded, request) {
		t.Fatalf("C08 fields changed: %v", err)
	}
	response := NewSelectedAccountResponse(request.ServiceToken, SASensorAuthUpdate, body)
	encoded = response.Marshal()
	if len(encoded) != 17+len(body) || !bytes.Equal(encoded[17:], body) {
		t.Fatal("C09 acquired a C08 header")
	}
}
