package peerprofile

import (
	"fmt"
	"maps"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// ChannelWindow owns the compact sequence/receive-history module, independently
// of reliable messages and world modules. Native initialization is 008a0548;
// receive/commit/write are 0089f930, 0089ff94 and 0089eb94. The owner supplies
// its clock in native clock units. Initial sequence allocation is separate.
// This currently supports the bounded startup record with a fixed send base.
// General reliable traffic needs per-carrier base history; only complete startup
// carrier retirement is supported here.
type ChannelWindow struct {
	generation         uint32
	sendHead           uint32
	sendBase           uint32
	receiveHead        uint32
	receiveBase        uint32
	received           map[uint32]worldwire.ChannelAckState
	lastAcknowledged   uint32
	lastReceiveTime    int64
	remoteSpanZero     bool
	remoteSendBase     uint32
	emptySendAgreement bool
}

func (w *ChannelWindow) SendSequence() uint32 { return w.sendHead }

// Acknowledges resolves the seven-bit ACK against this generation's bounded
// send window (0089f6b8). Explicit holes override cumulative receipt. An ACK
// outside the current sent range cannot retire a reliable carrier.
// The fixed startup send base makes the native cumulative fallback valid here;
// general traffic must also retain the base recorded on each sent carrier.
func (w *ChannelWindow) Acknowledges(ack worldwire.ChannelAck, sequence uint32) bool {
	switch ack.Encoding {
	case worldwire.ChannelAckAggregate:
	case worldwire.ChannelAckSingle:
		if ack.Index > 7 {
			return false
		}
	case worldwire.ChannelAckEight:
		if len(ack.States) != 8 {
			return false
		}
	case worldwire.ChannelAckVariable:
		if len(ack.States) > 127 {
			return false
		}
	default:
		return false
	}
	for _, state := range ack.States {
		if state > worldwire.ChannelReceivedOutOfOrder {
			return false
		}
	}
	if ack.Encoding == worldwire.ChannelAckUnavailable || ack.SequenceLow > 127 || int32(sequence-w.sendBase) <= 0 || int32(w.sendHead-sequence) < 0 {
		return false
	}
	ackHead := w.sendHead - uint32((int(w.sendHead&127)-int(ack.SequenceLow))&127)
	if int32(ackHead-w.sendBase) <= 0 || int32(ackHead-sequence) < 0 {
		return false
	}
	if ackHead == sequence {
		return true
	}
	distance := int(ackHead-sequence) - 1
	switch ack.Encoding {
	case worldwire.ChannelAckAggregate:
		return true
	case worldwire.ChannelAckSingle:
		return distance != int(ack.Index) || ack.Flag
	case worldwire.ChannelAckEight, worldwire.ChannelAckVariable:
		return distance >= len(ack.States) || ack.States[distance] == worldwire.ChannelReceivedAtHead || ack.States[distance] == worldwire.ChannelReceivedOutOfOrder
	default:
		return false
	}
}

func NewChannelWindow(generation, localInitial, remoteInitial uint32) *ChannelWindow {
	return &ChannelWindow{
		generation:         generation,
		sendHead:           localInitial,
		sendBase:           localInitial,
		receiveHead:        remoteInitial - 1,
		receiveBase:        remoteInitial - 1,
		received:           make(map[uint32]worldwire.ChannelAckState),
		emptySendAgreement: true,
	}
}

// ExpandChannelSequence applies the asymmetric native ten-bit receive window.
// Only initial allocation is masked to 30 bits; running sequences cross 2^30.
func ExpandChannelSequence(head uint32, low uint16) uint32 {
	delta := int32(low) - int32(head&1023)
	if delta > 128 {
		delta -= 1024
	} else if delta < -895 {
		delta += 1024
	}
	return head + uint32(delta)
}

// Receive commits an already fully decoded packet. The channel owner must
// validate its generation and all other module readers before calling this.
// It does not consume the remote ACK of our outgoing reliable messages.
func (w *ChannelWindow) Receive(header worldwire.ChannelHeader, now int64) error {
	return w.receive(header, now, true)
}

// PrepareReceive also supports native module-reader status 2: header state is
// retained while the carrier is not entered in received history. The owner
// commits this copy together with validated reliable-stream state.
func (w *ChannelWindow) PrepareReceive(header worldwire.ChannelHeader, now int64, commitCarrier bool) (*ChannelWindow, error) {
	next := *w
	next.received = maps.Clone(w.received)
	if err := next.receive(header, now, commitCarrier); err != nil {
		return nil, err
	}
	return &next, nil
}

func (w *ChannelWindow) receive(header worldwire.ChannelHeader, now int64, commitCarrier bool) error {
	if header.SequenceLow > 1023 || header.SendSpan > 127 {
		return fmt.Errorf("channel sequence field out of range")
	}
	sequence := ExpandChannelSequence(w.receiveHead, header.SequenceLow)
	base := sequence - uint32(header.SendSpan)
	if int32(sequence-w.receiveBase) <= 0 && (sequence != w.receiveBase || header.Sequenced) {
		return fmt.Errorf("channel sequence precedes receive window")
	}
	if int32(base-w.receiveHead) >= 0 {
		w.receiveHead = base
		w.receiveBase = base
		clear(w.received)
		w.lastReceiveTime = now
	} else if int32(base-w.receiveBase) > 0 {
		for key := range w.received {
			if int32(key-base) <= 0 {
				delete(w.received, key)
			}
		}
		w.receiveBase = base
	}
	if int32(base-w.remoteSendBase) > 0 {
		w.remoteSendBase = base
	}
	w.remoteSpanZero = header.SendSpan == 0
	if header.Ack.Encoding != worldwire.ChannelAckUnavailable {
		w.emptySendAgreement = w.sendHead == w.sendBase && header.Ack.Encoding == worldwire.ChannelAckAggregate && header.Ack.Flag && header.Ack.SequenceLow == uint8(w.sendHead&127)
	}
	if !header.Sequenced || !commitCarrier {
		return nil
	}
	for int32(sequence-w.receiveHead) > 0 {
		w.receiveHead++
		w.received[w.receiveHead] = worldwire.ChannelNotReceived
	}
	if sequence == w.receiveHead {
		w.lastReceiveTime = now
	}
	if w.received[sequence] == worldwire.ChannelNotReceived {
		state := worldwire.ChannelReceivedOutOfOrder
		if sequence == w.receiveHead {
			state = worldwire.ChannelReceivedAtHead
		}
		w.received[sequence] = state
	}
	return nil
}

// PrepareHeader allocates a packet sequence only when carrying sequenced modules.
// ACK-only sends retain the last sequence. Outstanding send retirement belongs
// to the ACK consumer; until retired, the native 127-packet span is enforced.
// The returned window is committed by the owner after the complete packet has
// been serialized and accepted into its outbound queue. Errors leave w intact.
func (w *ChannelWindow) PrepareHeader(sequenced bool, now int64) (worldwire.ChannelHeader, *ChannelWindow, error) {
	next := *w
	next.received = maps.Clone(w.received)
	header, err := next.prepareHeader(sequenced, now)
	if err != nil {
		return worldwire.ChannelHeader{}, nil, err
	}
	return header, &next, nil
}

func (w *ChannelWindow) prepareHeader(sequenced bool, now int64) (worldwire.ChannelHeader, error) {
	if sequenced {
		if w.sendHead-w.sendBase >= 127 || w.sendHead+1 == ^uint32(0) {
			return worldwire.ChannelHeader{}, fmt.Errorf("channel send window exhausted")
		}
		w.sendHead++
	}
	for w.receiveBase != w.receiveHead && w.received[w.receiveBase+1] == worldwire.ChannelReceivedAtHead {
		w.receiveBase++
		delete(w.received, w.receiveBase)
	}
	ack := worldwire.ChannelAck{
		SequenceLow: uint8(w.receiveHead & 127),
		Encoding:    worldwire.ChannelAckAggregate,
		Flag:        w.remoteSpanZero,
		DelayCode:   1023,
	}
	if w.lastAcknowledged != w.receiveHead {
		delay := now - w.lastReceiveTime
		if delay < 0 {
			delay = 0
		} else if delay > 2044 {
			delay = 2044
		}
		ack.DelayCode = uint16(delay / 2)
	}
	w.lastAcknowledged = w.receiveHead
	if w.sendHead == w.sendBase {
		w.emptySendAgreement = true
	}
	count := int(w.receiveHead - w.receiveBase)
	if count > 1 {
		states := make([]worldwire.ChannelAckState, count-1)
		for i := range states {
			states[i] = w.received[w.receiveHead-1-uint32(i)]
		}
		if count >= 10 {
			ack.Encoding = worldwire.ChannelAckVariable
			ack.States = states
		} else {
			index, differences := 0, 0
			for i, state := range states {
				if state != worldwire.ChannelReceivedAtHead {
					index = i
					differences++
				}
			}
			if differences == 1 {
				ack.Encoding = worldwire.ChannelAckSingle
				ack.Index = uint8(index)
				ack.Flag = states[index] == worldwire.ChannelReceivedOutOfOrder
			} else {
				ack.Encoding = worldwire.ChannelAckEight
				ack.States = make([]worldwire.ChannelAckState, 8)
				for i := range ack.States {
					ack.States[i] = worldwire.ChannelReceivedAtHead
				}
				copy(ack.States, states)
			}
		}
	}
	return worldwire.ChannelHeader{
		GenerationLow: uint8(w.generation & 3),
		Sequenced:     sequenced,
		SequenceLow:   uint16(w.sendHead & 1023),
		SendSpan:      uint8(w.sendHead - w.sendBase),
		Ack:           ack,
	}, nil
}

// WantsSend follows header module 0089e9e4. An ACK is repeated until the
// opposite sender advances its base; a settled ACK-only exchange has no demand.
func (w *ChannelWindow) WantsSend() bool {
	return (int32(w.receiveHead-w.lastAcknowledged) > 0 || int32(w.receiveHead-w.remoteSendBase) > 0) || !w.emptySendAgreement
}

// RetireStartupCarrier closes the bounded first-record send window only after
// its real carrier ACK. General streams must retire each carrier in order.
func (w *ChannelWindow) RetireStartupCarrier() { w.sendBase = w.sendHead }
