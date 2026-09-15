package signon

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/wire"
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

func TestSuccessResponseCanOverrideRetailContentBaseURL(t *testing.T) {
	const baseURL = "http://127.0.0.1:8080"
	const path = "/m"
	resp := SuccessResponse(Options{ServerTime: time.Unix(1780037979, 0),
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
	payload := config[2].Bytes
	idx := bytes.Index(payload, []byte(baseURL))
	if idx < 4 {
		t.Fatalf("override base URL not found in retail content config")
	}
	if bytes.Contains(payload, []byte(retailContentBaseURL)) {
		t.Fatalf("default retail content base URL still present")
	}
	if bytes.Contains(payload, []byte(retailContentPath)) {
		t.Fatalf("default retail content path still present")
	}
	if got := binary.BigEndian.Uint32(payload[idx-4 : idx]); got != uint32(len(baseURL)) {
		t.Fatalf("override base URL length prefix = %d, want %d", got, len(baseURL))
	}
	pathIdx := bytes.Index(payload, []byte(path))
	if pathIdx < 4 {
		t.Fatalf("override path not found in retail content config")
	}
	if got := binary.BigEndian.Uint32(payload[pathIdx-4 : pathIdx]); got != uint32(len(path)) {
		t.Fatalf("override path length prefix = %d, want %d", got, len(path))
	}
}

func TestSuccessResponseCanUseRetailKeysWithLocalSessionBlob(t *testing.T) {
	resp := SuccessResponse(Options{ServerTime: time.Unix(1780037979, 0),
		SessionBlob:        []byte("local-authority"),
		BAPIP:              net.IPv4(127, 0, 0, 1),
		BAPPort:            10000,
		RetailContent:      true,
		RetailLocalSession: true,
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
	resp := SuccessResponse(Options{ServerTime: time.Unix(1780037979, 0),
		ContentVersion: "test-version",
		SessionBlob:    []byte("local-authority"),
		BAPIP:          net.IPv4(127, 0, 0, 1),
		BAPPort:        10000,
		RetailKeys:     true,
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
	resp := SuccessResponse(Options{ServerTime: time.Unix(1780037979, 0),
		ContentVersion: "test-version",
		SessionBlob:    []byte("local-authority"),
		BAPIP:          net.IPv4(127, 0, 0, 1),
		BAPPort:        10000,
		RetailKeys:     true,
		RetailRoot:     true,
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
	assertVarint(t, root[6], 12, 1780037979)
	assertBytesEqual(t, root[7], 13, []byte("ProdRetail:500"))
	assertVarint(t, root[8], 14, 1803707146)
}

func TestResponseForRequestSuppressesRetailRootFlagsOnOptOut(t *testing.T) {
	req := wire.NewEncoder()
	req.Varint(1, 2)
	req.Bytes(11, nil)

	resp := ResponseForRequest(Options{ServerTime: time.Unix(1780037979, 0),
		ContentVersion: "test-version",
		SessionBlob:    []byte("local-authority"),
		BAPIP:          net.IPv4(127, 0, 0, 1),
		BAPPort:        10000,
		RetailKeys:     true,
		RetailRoot:     true,
	}, 1, req.BytesValue())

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
	assertVarint(t, root[5], 12, 1780037979)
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

func TestAccountDetailResponseShape(t *testing.T) {
	resp := AccountDetailResponse(Options{ServerTime: time.Unix(1780037979, 0),
		SiloID:         6,
		ContentVersion: "test-version",
		RefreshSeconds: 99,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertFieldCount(t, root, 5)
	assertVarint(t, root[0], 1, 1)
	assertBytesField(t, root[1], 3)
	assertVarint(t, root[2], 5, 6)
	assertBytesEqual(t, root[3], 6, []byte("test-version"))
	assertVarint(t, root[4], 8, 0x10)

	detail, err := wire.Parse(root[1].Bytes)
	if err != nil {
		t.Fatalf("parse detail: %v", err)
	}
	assertFieldCount(t, detail, 5)
	assertVarint(t, detail[0], 1, 0)
	assertVarint(t, detail[1], 2, 0)
	assertVarint(t, detail[2], 3, 99)
	assertVarint(t, detail[3], 5, 1)
	assertBytesField(t, detail[4], 4)
}

func TestAccountDetailMatrixResponseShape(t *testing.T) {
	resp := AccountDetailMatrixResponse(Options{ServerTime: time.Unix(1780037979, 0),
		SiloID:         6,
		ContentVersion: "test-version",
		RefreshSeconds: 99,
	})

	root, err := wire.Parse(resp)
	if err != nil {
		t.Fatalf("parse root: %v", err)
	}
	assertFieldCount(t, root, 5)
	assertVarint(t, root[0], 1, 1)
	assertBytesField(t, root[1], 3)

	detail, err := wire.Parse(root[1].Bytes)
	if err != nil {
		t.Fatalf("parse detail: %v", err)
	}
	assertFieldCount(t, detail, 13)
	assertVarint(t, detail[0], 1, 0)
	assertVarint(t, detail[1], 2, 0)
	assertVarint(t, detail[2], 3, 99)
	assertVarint(t, detail[3], 5, 1)
	assertFixed32(t, detail[4], 5, []byte{1, 0, 0, 0})
	assertFixed64(t, detail[5], 5, []byte{1, 0, 0, 0, 0, 0, 0, 0})
	assertBytesEqual(t, detail[6], 5, []byte{1})
	assertBytesField(t, detail[7], 4)
	assertVarint(t, detail[8], 6, 1)
	assertFixed32(t, detail[9], 6, []byte{1, 0, 0, 0})
	assertFixed64(t, detail[10], 6, []byte{1, 0, 0, 0, 0, 0, 0, 0})
	assertBytesEqual(t, detail[11], 6, []byte{1, 0, 0, 0})
	assertBytesField(t, detail[12], 7)
}

func TestResponseAccountDetailOnce(t *testing.T) {
	opts := Options{ServerTime: time.Unix(1780037979, 0), Mode: ModeAccountDetailOnce}

	first, err := wire.Parse(Response(opts, 1))
	if err != nil {
		t.Fatalf("parse first response: %v", err)
	}
	assertVarint(t, first[0], 1, 1)

	second, err := wire.Parse(Response(opts, 2))
	if err != nil {
		t.Fatalf("parse second response: %v", err)
	}
	assertVarint(t, second[0], 1, 0)
}

func TestResponseAccountDetailMatrixOnce(t *testing.T) {
	opts := Options{ServerTime: time.Unix(1780037979, 0), Mode: ModeAccountDetailMatrixOnce}

	first, err := wire.Parse(Response(opts, 1))
	if err != nil {
		t.Fatalf("parse first response: %v", err)
	}
	assertVarint(t, first[0], 1, 1)
	detail, err := wire.Parse(first[1].Bytes)
	if err != nil {
		t.Fatalf("parse first detail: %v", err)
	}
	assertFieldCount(t, detail, 13)

	second, err := wire.Parse(Response(opts, 2))
	if err != nil {
		t.Fatalf("parse second response: %v", err)
	}
	assertVarint(t, second[0], 1, 0)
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

func assertFixed64(t *testing.T, field wire.Field, number int, value []byte) {
	t.Helper()
	if field.Number != number || field.Type != wire.TypeFixed64 || string(field.Bytes) != string(value) {
		t.Fatalf("field = %+v, want fixed64 field %d = %x", field, number, value)
	}
}

func assertFixed32(t *testing.T, field wire.Field, number int, value []byte) {
	t.Helper()
	if field.Number != number || field.Type != wire.TypeFixed32 || string(field.Bytes) != string(value) {
		t.Fatalf("field = %+v, want fixed32 field %d = %x", field, number, value)
	}
}
