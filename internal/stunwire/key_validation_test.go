package stunwire

import (
	"crypto/elliptic"
	"testing"
)

func TestP224CoordinateTrailingZero(t *testing.T) {
	// Scalar 38 is an independent deterministic valid point whose y ends in zero.
	//lint:ignore SA1019 Native Demonware uses P-224.
	x, y := elliptic.P224().ScalarBaseMult([]byte{38})
	if y.Bytes()[len(y.Bytes())-1] != 0 {
		t.Fatal("fixture lost trailing zero")
	}
	wire := EncodeBDDTLSP224PublicKey(x, y)
	for _, data := range [][]byte{wire, wire[:int(wire[1])+2]} {
		dx, dy, err := DecodeBDDTLSP224PublicKey(data)
		if err != nil {
			t.Fatal(err)
		}
		if dx.Cmp(x) != 0 || dy.Cmp(y) != 0 {
			t.Fatal("coordinate changed")
		}
	}
	if _, _, err := DecodeBDDTLSP224PublicKey(wire[:int(wire[1])+1]); err == nil {
		t.Fatal("truncated DER accepted")
	}
}
