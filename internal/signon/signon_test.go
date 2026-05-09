package signon

import (
	"net"
	"testing"

	"github.com/kallsyms/d1-server/internal/wire"
)

func TestSuccessResponseShape(t *testing.T) {
	resp := SuccessResponse(Options{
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
	assertFieldCount(t, root, 4)
	assertVarint(t, root[0], 1, 0)
	assertBytesField(t, root[1], 2)
	assertVarint(t, root[2], 5, 6)
	assertBytesEqual(t, root[3], 6, []byte("test-version"))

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
