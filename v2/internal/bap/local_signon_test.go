package bap

import (
	"bytes"
	"testing"
)

func TestRetailPrefaceUsesFreshTypedPadding(t *testing.T) {
	request := NewRetailPrefaceRequest(nil).Marshal()
	first, err := generateRetailPrefaceResponse(request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := generateRetailPrefaceResponse(request)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) {
		t.Fatal("preface padding reused")
	}
	parsed, err := ParseRetailPrefaceResponse(first)
	if err != nil || parsed.RandomPadding == [60]uint16{} {
		t.Fatal("invalid padding", err)
	}
	if _, err := generateRetailPrefaceResponse(make([]byte, 128)); err == nil {
		t.Fatal("accepted invalid marker")
	}
}
