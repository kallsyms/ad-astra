package signon

import (
	"net"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestSuccessResponseShape(t *testing.T) {
	resp := SuccessResponse(Options{ServerTime: time.Unix(1780037979, 0),
		SiloID:         6,
		ContentVersion: "test-version",
		SessionBlob:    []byte("authority"),
		RefreshSeconds: 99,
		BAPIP:          net.IPv4(127, 0, 0, 1),
		BAPPort:        10000,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertFieldCount(t, root, 5)
	assertVarint(t, root[0], 1, 0)
	assertBytesField(t, root[1], 2)
	assertVarint(t, root[2], 5, 6)
	assertBytesEqual(t, root[3], 6, []byte("test-version"))
	assertVarint(t, root[4], 8, 0x10)

	success, err := wire.Parse(root[1].Bytes)
	if err != nil {
		t.Fatalf("parse success: %v", err)
	}
	assertFieldCount(t, success, 8)
	assertBytesField(t, success[0], 1)
	assertBytesField(t, success[1], 2)
	assertBytesField(t, success[2], 3)
	assertBytesEqual(t, success[3], 4, []byte("authority"))
	assertVarint(t, success[5], 6, 0x0100007f)
	assertVarint(t, success[6], 7, 10000)
	assertVarint(t, success[7], 11, 99)
}

func TestSuccessResponseCanIncludeRetailContentConfig(t *testing.T) {
	resp := SuccessResponse(Options{ServerTime: time.Unix(1780037979, 0),
		SiloID:         6,
		ContentVersion: "test-version",
		SessionBlob:    []byte("authority"),
		BAPIP:          net.IPv4(127, 0, 0, 1),
		BAPPort:        10000,
		RetailContent:  true,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertFieldCount(t, root, 10)
	assertBytesField(t, root[2], 4)
	if len(root[2].Bytes) != 544 {
		t.Fatalf("retail content length = %d, want 544", len(root[2].Bytes))
	}
	assertVarint(t, root[3], 5, 10441370370567307264)
	assertBytesEqual(t, root[4], 6, []byte("test-version"))

	success, err := wire.Parse(root[1].Bytes)
	if err != nil {
		t.Fatalf("parse success: %v", err)
	}
	assertFieldCount(t, success, 9)
	assertBytesEqual(t, success[1], 2, decodeRetailB64(retailBAPTokenKeyB64))
	assertBytesEqual(t, success[2], 3, decodeRetailB64(retailBAPTokenMACKeyB64))
	if len(success[3].Bytes) != 248 {
		t.Fatalf("retail session blob length = %d, want 248", len(success[3].Bytes))
	}
	assertVarint(t, success[4], 5, 1780037979+DefaultRefreshSeconds)
	assertVarint(t, success[5], 6, 0x0100007f)
	assertVarint(t, success[6], 7, 10000)
	assertBytesField(t, success[7], 9)
	assertVarint(t, success[8], 11, DefaultRefreshSeconds)
}

func TestSuccessResponseFeatureFlagsOverrideZero(t *testing.T) {
	resp := SuccessResponse(Options{ServerTime: time.Unix(1780037979, 0),
		FeatureFlags:    0,
		FeatureFlagsSet: true,
		SessionBlob:     []byte("authority"),
		DisableBAP:      true,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertVarint(t, root[4], 8, 0)
}

func assertFieldCount(t *testing.T, fields []wire.Field, want int) {
	t.Helper()
	if len(fields) != want {
		t.Fatalf("field count = %d, want %d; fields=%s", len(fields), want, wire.Summary(fields))
	}
}

func assertVarint(t *testing.T, field wire.Field, number int, value uint64) {
	t.Helper()
	if field.Number != number || field.Type != wire.TypeVarint || field.Value != value {
		t.Fatalf("field = %+v, want varint field %d = %d", field, number, value)
	}
}

func assertBytesField(t *testing.T, field wire.Field, number int) {
	t.Helper()
	if field.Number != number || field.Type != wire.TypeBytes || len(field.Bytes) == 0 {
		t.Fatalf("field = %+v, want non-empty bytes field %d", field, number)
	}
}

func assertBytesEqual(t *testing.T, field wire.Field, number int, value []byte) {
	t.Helper()
	if field.Number != number || field.Type != wire.TypeBytes || string(field.Bytes) != string(value) {
		t.Fatalf("field = %+v, want bytes field %d = %q", field, number, value)
	}
}
