package worldwire

import (
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestJoiningPlayerLegacyJSONIdentity(t *testing.T) {
	// All bytes are nonzero so an ignored legacy key cannot pass as zero data.
	const legacy = `{"ID":7,"Name":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36]}`
	var player JoiningPlayer
	if err := json.Unmarshal([]byte(legacy), &player); err != nil {
		t.Fatal(err)
	}
	for i, value := range player.NPID {
		if value != byte(i+1) {
			t.Fatalf("legacy identity byte %d = %d, want %d", i, value, i+1)
		}
	}
	encoded, err := json.Marshal(player)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if _, exists := fields["NPID"]; exists || fields["Name"] == nil {
		t.Fatalf("identity JSON keys changed: %s", encoded)
	}
	var emitted [36]byte
	if err := json.Unmarshal(fields["Name"], &emitted); err != nil {
		t.Fatal(err)
	}
	if player.ID != 7 || emitted != player.NPID {
		t.Fatal("legacy identity or player ID changed during JSON encoding")
	}
}

func TestJoiningPlayerNativeIdentityFixture(t *testing.T) {
	// Independent native layout: kind9/native0xb28, no joining peers, one
	// player. Its ID64 is followed by the dedicated 00118ec4 codec's 288 bits,
	// four flags, and an empty kind1 peer-state body. Bytes 0..35 are synthetic
	// identity data; the cached native hash at +28 is not serialized.
	const fixture = "c90b2812341111111122222222a0000000000000016000000000000002c00808101820283038400008101820283038404850586068707880889098a0a8b0b8c0c8d0d8e0e8f0f90109111d0800000000000000000000000000000000000000000000000000000000000000000001f43e87d000000000000000000000000000000000000000"
	body, err := hex.DecodeString(fixture)
	if err != nil {
		t.Fatal(err)
	}
	messages, err := ParsePeerControlPacket(body)
	if err != nil || len(messages) != 1 {
		t.Fatalf("native join identity fixture: messages=%v, error=%v", messages, err)
	}
	request, ok := messages[0].(JoinRequest)
	if !ok || len(request.Players) != 1 {
		t.Fatalf("native join players = %#v", messages[0])
	}
	var identity [36]byte
	for i := range identity {
		identity[i] = byte(i)
	}
	if request.Players[0].NPID != identity || request.Players[0].ID != 0x0102030405060708 ||
		request.Players[0].Unknown470 != [4]bool{true, false, true, false} {
		t.Fatalf("native player identity = %#v", request.Players[0])
	}
	if encoded := hex.EncodeToString(MarshalPeerControlPacket(request)); encoded != fixture {
		t.Fatalf("native identity encoding changed: %s", encoded)
	}
}
