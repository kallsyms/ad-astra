package signon

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestSuccessResponseShape(t *testing.T) {
	resp := SuccessResponse(Options{
		ObservedClientIP: net.IPv4(107, 130, 99, 10),
		ServerTime:       time.Unix(1779866995, 0),
		SiloID:           6,
		ContentVersion:   "test-version",
		SessionBlob:      []byte("authority"),
		RefreshSeconds:   99,
		BAPIP:            net.IPv4(127, 0, 0, 1),
		BAPPort:          10000,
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
	assertBytesEqual(t, success[0], 1, nil)
	assertBytesField(t, success[1], 2)
	assertBytesField(t, success[2], 3)
	assertBytesEqual(t, success[3], 4, []byte("authority"))
	assertVarint(t, success[5], 6, 0x0100007f)
	assertVarint(t, success[6], 7, 10000)
	assertVarint(t, success[7], 11, 99)
}

func TestSuccessResponseCanIncludeRetailContentConfig(t *testing.T) {
	resp := SuccessResponse(Options{
		ObservedClientIP: net.IPv4(107, 130, 99, 10),
		ServerTime:       time.Unix(1779866995, 0),
		SiloID:           6,
		ContentVersion:   "test-version",
		SessionBlob:      []byte("authority"),
		BAPIP:            net.IPv4(127, 0, 0, 1),
		BAPPort:          10000,
		RetailContent:    true,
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
	assertFieldCount(t, success, 8)
	assertBytesEqual(t, success[1], 2, decodeRetailB64(retailBAPTokenKeyB64))
	assertBytesEqual(t, success[2], 3, decodeRetailB64(retailBAPTokenMACKeyB64))
	assertBytesEqual(t, success[3], 4, []byte("authority"))
	assertVarint(t, success[4], 5, 1779866995+DefaultRefreshSeconds)
	assertVarint(t, success[5], 6, 0x0100007f)
	assertVarint(t, success[6], 7, 10000)
	assertVarint(t, success[7], 11, DefaultRefreshSeconds)
}

func TestSuccessResponseCanOverrideRetailContentBaseURL(t *testing.T) {
	baseURL := "http://127.0.0.1:8080/" + strings.Repeat("x", 130)
	const path = "/m"
	resp := SuccessResponse(Options{
		ObservedClientIP:     net.IPv4(107, 130, 99, 10),
		ServerTime:           time.Unix(1779866995, 0),
		BAPIP:                net.IPv4(127, 0, 0, 1),
		BAPPort:              10000,
		RetailContent:        true,
		RetailContentBaseURL: baseURL,
		RetailContentPath:    path,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	config, err := wire.Parse(root[2].Bytes)
	if err != nil {
		t.Fatalf("parse retail content config: %v", err)
	}
	reader := bytes.NewReader(config[2].Bytes)
	var magic uint32
	if err := binary.Read(reader, binary.LittleEndian, &magic); err != nil || magic != 0x123456 {
		t.Fatal("invalid configuration header", err)
	}
	values := map[uint32]string{}
	readString := func() string {
		n, err := binary.ReadUvarint(reader)
		if err != nil || n > uint64(reader.Len()) {
			t.Fatal("invalid native string length", n, err)
		}
		body := make([]byte, int(n))
		if _, err := io.ReadFull(reader, body); err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	for {
		var tag uint32
		if err := binary.Read(reader, binary.LittleEndian, &tag); err != nil {
			t.Fatal(err)
		}
		if tag == 0 {
			break
		}
		switch tag {
		case 0x33b, 0x65, 0x64, 0x66:
			values[tag] = readString()
		case 0xe8331:
			for range 8 {
				readString()
			}
		case 0x92, 0x90, 0x91, 0x8f, 0x428, 0x429, 0x427, 0x449, 0x44a:
			if _, err := io.CopyN(io.Discard, reader, 4); err != nil {
				t.Fatal(err)
			}
		case 0x1a0:
			if _, err := io.CopyN(io.Discard, reader, 8); err != nil {
				t.Fatal(err)
			}
		case 0x93, 0x4e997c, 0x86, 0xf1048, 0x452, 0x453, 0x451, 0x443, 0x447, 0x43e, 0x44b, 0x450, 0x44d, 0x454, 0x448, 0x44c, 0x4e6, 0x4e5, 0x442:
			if _, err := reader.ReadByte(); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("unknown configuration tag %x", tag)
		}
	}
	if reader.Len() != 0 || values[0x66] != baseURL || values[0x64] != path {
		t.Fatal("native URL configuration did not round trip", values)
	}
}

func TestSuccessResponseCanUseRetailKeysWithLocalSessionBlob(t *testing.T) {
	resp := SuccessResponse(Options{
		ObservedClientIP: net.IPv4(107, 130, 99, 10),
		ServerTime:       time.Unix(1779866995, 0),
		SessionBlob:      []byte("local-authority"),
		BAPIP:            net.IPv4(127, 0, 0, 1),
		BAPPort:          10000,
		RetailContent:    true,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	success, err := wire.Parse(root[1].Bytes)
	if err != nil {
		t.Fatalf("parse success: %v", err)
	}
	assertBytesEqual(t, success[1], 2, decodeRetailB64(retailBAPTokenKeyB64))
	assertBytesEqual(t, success[2], 3, decodeRetailB64(retailBAPTokenMACKeyB64))
	assertBytesEqual(t, success[3], 4, []byte("local-authority"))
}

func TestSuccessResponseCanUseRetailKeysWithoutRetailContentConfig(t *testing.T) {
	resp := SuccessResponse(Options{
		ObservedClientIP: net.IPv4(107, 130, 99, 10),
		ServerTime:       time.Unix(1779866995, 0),
		ContentVersion:   "test-version",
		SessionBlob:      []byte("local-authority"),
		BAPIP:            net.IPv4(127, 0, 0, 1),
		BAPPort:          10000,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertFieldCount(t, root, 5)
	assertVarint(t, root[0], 1, 0)
	assertBytesField(t, root[1], 2)
	assertVarint(t, root[2], 5, 1)
	assertBytesEqual(t, root[3], 6, []byte("test-version"))

	success, err := wire.Parse(root[1].Bytes)
	if err != nil {
		t.Fatalf("parse success: %v", err)
	}
	assertBytesEqual(t, success[1], 2, decodeRetailB64(retailBAPTokenKeyB64))
	assertBytesEqual(t, success[2], 3, decodeRetailB64(retailBAPTokenMACKeyB64))
	assertBytesEqual(t, success[3], 4, []byte("local-authority"))
}

func TestSuccessResponseCanUseRetailRootMetadataWithoutRetailContentConfig(t *testing.T) {
	resp := SuccessResponse(Options{
		ObservedClientIP: net.IPv4(107, 130, 99, 10),
		ServerTime:       time.Unix(1779866995, 0),
		ContentVersion:   "test-version",
		SessionBlob:      []byte("local-authority"),
		BAPIP:            net.IPv4(127, 0, 0, 1),
		BAPPort:          10000,
		RetailRoot:       true,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertFieldCount(t, root, 9)
	assertVarint(t, root[0], 1, 0)
	assertBytesField(t, root[1], 2)
	assertVarint(t, root[2], 5, 10441370370567307264)
	assertBytesEqual(t, root[3], 6, []byte("test-version"))
	assertVarint(t, root[4], 8, 8)
	assertBytesField(t, root[5], 10)
	assertVarint(t, root[6], 12, 1779866995)
	assertBytesEqual(t, root[7], 13, []byte("ProdRetail:500"))
	assertVarint(t, root[8], 14, 1803707146)
}

func TestResponseForRequestSuppressesRetailRootFlagsOnOptOut(t *testing.T) {
	req := wire.NewEncoder()
	req.Varint(1, 2)
	req.Bytes(11, nil)

	resp := ResponseForRequest(Options{
		ObservedClientIP: net.IPv4(107, 130, 99, 10),
		ServerTime:       time.Unix(1779866995, 0),
		ContentVersion:   "test-version",
		SessionBlob:      []byte("local-authority"),
		BAPIP:            net.IPv4(127, 0, 0, 1),
		BAPPort:          10000,
		RetailRoot:       true,
	}, req.BytesValue())

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertFieldCount(t, root, 8)
	assertVarint(t, root[0], 1, 0)
	assertBytesField(t, root[1], 2)
	assertVarint(t, root[2], 5, 10441370370567307264)
	assertBytesEqual(t, root[3], 6, []byte("test-version"))
	assertBytesField(t, root[4], 10)
	assertVarint(t, root[5], 12, 1779866995)
	assertBytesEqual(t, root[6], 13, []byte("ProdRetail:500"))
	assertVarint(t, root[7], 14, 1803707146)
}

func TestSignOnOptOutRequestRequiresEmptyBytesField11(t *testing.T) {
	optOut := wire.NewEncoder()
	optOut.Varint(1, 2)
	optOut.Bytes(11, nil)
	if !SignOnOptOutRequest(optOut.BytesValue()) {
		t.Fatalf("empty field 11 request did not trigger opt-out handling")
	}

	notOptOut := wire.NewEncoder()
	notOptOut.Varint(1, 2)
	notOptOut.Bytes(11, []byte{1})
	if SignOnOptOutRequest(notOptOut.BytesValue()) {
		t.Fatalf("non-empty field 11 request triggered opt-out handling")
	}
}

func TestSuccessResponseFeatureFlagsOverrideZero(t *testing.T) {
	resp := SuccessResponse(Options{
		ObservedClientIP: net.IPv4(107, 130, 99, 10),
		ServerTime:       time.Unix(1779866995, 0),
		FeatureFlags:     0,
		FeatureFlagsSet:  true,
		SessionBlob:      []byte("authority"),
		DisableBAP:       true,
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

const retailBAPTokenKeyB64 = "sjF12vQLD4ATuK+GebWxKw=="
const retailBAPTokenMACKeyB64 = "VvISeueRYLH3sKk5sN2wQw=="

func decodeRetailB64(encoded string) []byte {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		panic(err)
	}
	return data
}
