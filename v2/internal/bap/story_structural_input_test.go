package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"testing"
)

func TestWarmindAcceptsValidSenseHeaders(t *testing.T) {
	for _, prefix := range []uint64{0, 2, 512} {
		def := game.WarmindDefinition()
		def.Source = `(function(ctx){ctx.on("setup",function(){ctx.state.phase="destroy_array";});ctx.on("warmind.array.destroyed",function(){ctx.state.received=true;});})`
		g, e := game.OpenDefinition(context.Background(), fmt.Sprint(prefix), "owner", def, nil)
		if e != nil {
			t.Fatal(e)
		}
		if e = g.Dispatch(context.Background(), game.Event{ID: "setup", Type: "setup"}); e != nil {
			t.Fatal(e)
		}
		a := &activityInstance{kind: "warmind", game: g}
		body, _ := hex.DecodeString("0030ac728a21600c300000002800000000000000100000000000000010")
		writeMSBUintBits(body, 0, 10, prefix)
		d, e := DecodeStorySense(body)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.warmindObjectiveInput(context.Background(), &Session{restorationSocket: 1}, SelectedAccountRequest{Kind: SAKind06, Body: body}); e != nil {
			t.Fatal(e)
		}
		if len(d.Records) != 1 || g.Snapshot().State["received"] != true {
			t.Fatalf("valid header %d dropped", prefix)
		}
	}
}
func TestGuardianObjectAcceptsMixedSenseBatches(t *testing.T) {
	b, _ := hex.DecodeString("003f81c8b460e016eb78108000000200")
	original, e := DecodeStorySense(b)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("original=%+v", original)
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	for n := 0; n < 2; n++ {
		other := append([]byte(nil), b...)
		if n == 1 {
			writeMSBUintBits(other, 50, 16, 0x8000+87)
		}
		for bit := 10; bit < 121; bit++ {
			w.WriteBit(bitAt(other, bit) != 0)
		}
	}
	w.WriteBit(false)
	d, e := DecodeStorySense(w.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	_, accepted := decodeGuardianObjectReport(w.Bytes())
	t.Logf("mixed complete stream records=%d reportKeys=%v,%v narrowAccepted=%v", len(d.Records), d.Records[0].Sensor, d.Records[1].Sensor, accepted)
	if !accepted || len(d.Records) != 2 {
		t.Fatal("unexpected probe result")
	}
	for _, prefix := range []uint64{0, 2, 512} {
		body := append([]byte(nil), b...)
		writeMSBUintBits(body, 0, 10, prefix)
		_, e := DecodeStorySense(body)
		_, ok := decodeGuardianObjectReport(body)
		if e != nil || !ok {
			t.Fatalf("valid prefix %d rejected: %v", prefix, e)
		}
	}
}
