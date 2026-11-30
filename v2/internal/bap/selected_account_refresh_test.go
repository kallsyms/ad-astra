package bap

import (
	"encoding/hex"
	"testing"
)

func TestActivityClientRefresh(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		body     string
		revision uint32
		index    int32
	}{
		// Independent earlier/current stream inputs, July28 frames14269/14276.
		{"000000058000001c", 5, 28},
		{"0000000b8000001c", 11, 28},
		{"ffffffff7fffffff", ^uint32(0), -1},
		{"000000008000003f", 0, 63},
	} {
		body, err := hex.DecodeString(test.body)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ParseActivityClientRefresh(body)
		if err != nil || got.MembershipRevision != test.revision || got.MapBubbleIndex != test.index {
			t.Fatalf("refresh %s: %+v, %v", test.body, got, err)
		}
	}
	for _, body := range [][]byte{
		nil, make([]byte, 7), make([]byte, 9),
		{0, 0, 0, 0, 0x7f, 0xff, 0xff, 0xfe},
		{0, 0, 0, 0, 0x80, 0, 0, 64},
	} {
		if _, err := ParseActivityClientRefresh(body); err == nil {
			t.Fatalf("accepted malformed refresh %x", body)
		}
	}
}
