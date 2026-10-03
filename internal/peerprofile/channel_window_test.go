package peerprofile

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestChannelWindowTracksHolesAndOutOfOrderReceipt(t *testing.T) {
	w := NewChannelWindow(4, 500, 100)
	// The sender's base is 100. Receiving 103 leaves two explicit holes.
	if err := w.Receive(worldwire.ChannelHeader{Sequenced: true, SequenceLow: 103, SendSpan: 3}, 20); err != nil {
		t.Fatal(err)
	}
	h, next, err := w.PrepareHeader(false, 54)
	if err != nil {
		t.Fatal(err)
	}
	if h.Ack.Encoding != worldwire.ChannelAckEight || h.Ack.DelayCode != 17 || h.Ack.States[0] != worldwire.ChannelNotReceived || h.Ack.States[1] != worldwire.ChannelNotReceived {
		t.Fatalf("missing packets were acknowledged: %+v", h.Ack)
	}
	w = next
	if err := w.Receive(worldwire.ChannelHeader{Sequenced: true, SequenceLow: 101, SendSpan: 1}, 60); err != nil {
		t.Fatal(err)
	}
	h, _, err = w.PrepareHeader(false, 70)
	if err != nil {
		t.Fatal(err)
	}
	if h.Ack.States[0] != worldwire.ChannelNotReceived || h.Ack.States[1] != worldwire.ChannelReceivedOutOfOrder || h.Ack.DelayCode != 1023 {
		t.Fatalf("out-of-order receipt lost its distinction: %+v", h.Ack)
	}
}

func TestChannelWindowPreparationAndInvalidInputDoNotMutate(t *testing.T) {
	w := NewChannelWindow(0, 700, 1)
	before := *w
	before.received = make(map[uint32]worldwire.ChannelAckState)
	h, _, err := w.PrepareHeader(true, 10_000)
	if err != nil {
		t.Fatal(err)
	}
	// Constructor zero and remote initial 1 leave receive head and previous ACK
	// equal. The first delay is unavailable, not spuriously saturated.
	if h.Ack.DelayCode != 1023 || !reflect.DeepEqual(*w, before) {
		t.Fatalf("prepare changed live state or constructor semantics: %+v", h)
	}
	for _, bad := range []worldwire.ChannelHeader{
		{SequenceLow: 1024},
		{SendSpan: 128},
		{Sequenced: true, SequenceLow: 0},
	} {
		if err := w.Receive(bad, 12_000); err == nil {
			t.Fatalf("accepted invalid sequence header %+v", bad)
		}
		if !reflect.DeepEqual(*w, before) {
			t.Fatal("invalid input mutated the window")
		}
	}
}

func TestChannelSequenceExpansionAndInitialMaskBoundary(t *testing.T) {
	for _, delta := range []int32{-895, -1, 0, 1, 128} {
		head := uint32(10_000)
		want := head + uint32(delta)
		if got := ExpandChannelSequence(head, uint16(want&1023)); got != want {
			t.Fatalf("delta %d: got %d, want %d", delta, got, want)
		}
	}
	w := NewChannelWindow(0, (1<<30)-1, 100)
	h, next, err := w.PrepareHeader(true, 10_000)
	if err != nil || next.sendHead != 1<<30 || h.SequenceLow != 0 || h.SendSpan != 1 {
		t.Fatalf("running sequence reused the initial 30-bit mask: %+v %v", h, err)
	}
	w = NewChannelWindow(0, ^uint32(0)-1, 100)
	if _, _, err := w.PrepareHeader(true, 10_000); err == nil {
		t.Fatal("allocated the reserved unsequenced sentinel")
	}
}

func TestChannelAcknowledgementCannotRetireHolesOrUnsentPackets(t *testing.T) {
	w := NewChannelWindow(4, 100, 200)
	for range 3 {
		_, next, err := w.PrepareHeader(true, 10_000)
		if err != nil {
			t.Fatal(err)
		}
		w = next
	}
	ack := worldwire.ChannelAck{SequenceLow: 103, Encoding: worldwire.ChannelAckSingle, Index: 1}
	if !w.Acknowledges(ack, 103) || !w.Acknowledges(ack, 102) || w.Acknowledges(ack, 101) {
		t.Fatal("explicit hole was retired or received carrier lost")
	}
	for _, sequence := range []uint32{99, 100, 104, 231} {
		if w.Acknowledges(ack, sequence) {
			t.Fatalf("retired unsent/out-of-window carrier %d", sequence)
		}
	}
	ack.SequenceLow = 104 // An apparent future head reconstructs to an old window.
	if w.Acknowledges(ack, 103) {
		t.Fatal("future/out-of-window ACK retired current carrier")
	}
	ack.SequenceLow = 103
	ack.Encoding = 5
	if w.Acknowledges(ack, 103) {
		t.Fatal("invalid ACK encoding retired current carrier")
	}
}

func TestChannelWindowAcceptsZeroInitialSequence(t *testing.T) {
	w := NewChannelWindow(0, 0, 0)
	h, next, err := w.PrepareHeader(true, 10)
	if err != nil || h.SequenceLow != 1 || h.Ack.SequenceLow != 127 || h.SendSpan != 1 {
		t.Fatalf("zero initial allocation: %+v %v", h, err)
	}
	w = next
	if err := w.Receive(worldwire.ChannelHeader{Sequenced: true, SequenceLow: 1, SendSpan: 1}, 20); err != nil {
		t.Fatal(err)
	}
	h, _, err = w.PrepareHeader(false, 30)
	if err != nil || h.Ack.SequenceLow != 1 || h.Ack.DelayCode != 5 {
		t.Fatalf("wrapped initial receive head: %+v %v", h, err)
	}
}
