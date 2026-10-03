package worldwire

import (
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

const (
	// Native reliable stream initializer 008d15f4.
	ReliableFragmentBitLimit = 256
	// Native connected receive footer 00943070.
	ChannelApplicationBitLimit = 0x26c0
)

// ChannelAckEncoding preserves parsed form; the state owner chooses generated
// forms using native writer/reader 0089eb94/0089f930.
type ChannelAckEncoding uint8

const (
	ChannelAckAggregate   ChannelAckEncoding = 0
	ChannelAckSingle      ChannelAckEncoding = 1
	ChannelAckEight       ChannelAckEncoding = 2
	ChannelAckVariable    ChannelAckEncoding = 6
	ChannelAckUnavailable ChannelAckEncoding = 7
)

// ChannelAckState is installed by native receive commit 0089ff94.
type ChannelAckState uint8

const (
	ChannelNotReceived ChannelAckState = iota
	ChannelReceivedAtHead
	ChannelReceivedOutOfOrder
)

type ChannelAck struct {
	SequenceLow uint8
	Encoding    ChannelAckEncoding
	Flag        bool
	Index       uint8
	States      []ChannelAckState
	DelayCode   uint16 // 1023 unavailable; otherwise two clock units per step.
}

type ChannelHeader struct {
	GenerationLow uint8
	Sequenced     bool
	SequenceLow   uint16
	SendSpan      uint8
	Ack           ChannelAck
}

// ChannelBits is an MSB-first payload with an explicit bit extent. Padding is
// never part of the message, including the native 86-bit establishment record.
type ChannelBits struct {
	Data []byte
	Bits int
}

// ReliableFragment is an entry in one of the two native reliable streams.
// 008d15f4 initializes a 256-bit fragment limit and an eight-bit size field.
// A final entry carries size-1; other entries carry exactly 256 bits.
type ReliableFragment struct {
	SequenceLow      uint16
	Final            bool
	UnknownFinalFlag bool
	Payload          ChannelBits
}

type ChannelPacket struct {
	Header              ChannelHeader
	Streams             [2][]ReliableFragment
	ModuleState         bool // Fourth module at client+0x1790; writer00940f70/reader00940fe0.
	Application         ChannelBits
	DecodedBits         int  // Structural extent before byte padding; never a generation input.
	DiscardedModuleTail bool // Native status 2: world module state differs; later fields are skipped.
}

// ParseChannelPacket parses the entire unfragmented connected envelope before
// its owner changes any sequence/window state. Fragmented outer envelopes need
// reassembly before this parser; they are never treated as control messages.
func ParseChannelPacket(body []byte) (ChannelPacket, error) {
	return parseChannelPacket(body, false)
}

// ParseInitialChannelPacket implements 00943070's unattached-world profile.
// A true fourth-module bit stops parsing later modules/footer, but the already
// decoded reliable messages remain deliverable. The owner must not ACK that
// carrier. This is distinct from malformed/truncated preceding module data.
func ParseInitialChannelPacket(body []byte) (ChannelPacket, error) {
	return parseChannelPacket(body, true)
}

func parseChannelPacket(body []byte, initialProfile bool) (ChannelPacket, error) {
	var packet ChannelPacket
	r := &peerControlReader{SchemaBitReader: bitstream.NewSchemaBitReader(body)}
	discriminator := r.uint(1)
	fragmented := r.uint(1)
	if discriminator != 0 || fragmented != 0 {
		return packet, fmt.Errorf("not an unfragmented connected channel packet")
	}
	h := &packet.Header
	h.GenerationLow = uint8(r.uint(2))
	h.Sequenced = r.uint(1) != 0
	h.SequenceLow = uint16(r.uint(10))
	h.SendSpan = uint8(r.uint(7))
	h.Ack.SequenceLow = uint8(r.uint(7))
	h.Ack.Encoding = ChannelAckEncoding(r.uint(2))
	switch h.Ack.Encoding {
	case ChannelAckAggregate:
		h.Ack.Flag = r.uint(1) != 0
	case ChannelAckSingle:
		h.Ack.Flag = r.uint(1) != 0
		h.Ack.Index = uint8(r.uint(3))
	case ChannelAckEight:
		h.Ack.States = r.channelAckStates(8)
	case 3:
		if r.uint(1) != 0 {
			h.Ack.Encoding = ChannelAckUnavailable
		} else {
			h.Ack.Encoding = ChannelAckVariable
			h.Ack.States = r.channelAckStates(int(r.uint(7)))
		}
	}
	if h.Ack.Encoding != ChannelAckUnavailable {
		h.Ack.DelayCode = uint16(r.uint(10))
	}
	if h.Sequenced {
		for stream := range packet.Streams {
			if r.uint(1) == 0 {
				continue
			}
			previous := -1
			for r.err == nil {
				code := r.uint(2)
				if code == 0 {
					break
				}
				sequence := 0
				switch code {
				case 1:
					sequence = int(r.uint(11))
				case 2, 3:
					if previous < 0 {
						return packet, fmt.Errorf("reliable delta has no preceding entry")
					}
					sequence = previous + 1
					if code == 2 {
						sequence += int(r.uint(4))
					}
				}
				entry := ReliableFragment{SequenceLow: uint16(sequence & 2047), Final: r.uint(1) != 0}
				bits := ReliableFragmentBitLimit
				if entry.Final {
					entry.UnknownFinalFlag = r.uint(1) != 0
					bits = int(r.uint(8)) + 1
				}
				entry.Payload = r.channelBits(bits)
				packet.Streams[stream] = append(packet.Streams[stream], entry)
				previous = sequence
			}
		}
	}
	packet.ModuleState = r.uint(1) != 0
	if initialProfile && packet.ModuleState {
		packet.DecodedBits = r.Position
		packet.DiscardedModuleTail = true
		return packet, r.err
	}
	if r.uint(1) != 0 {
		bits := int(r.uint(14))
		if bits < 1 || bits > ChannelApplicationBitLimit {
			return packet, fmt.Errorf("invalid channel application bit count %d", bits)
		}
		packet.Application = r.channelBits(bits)
	}
	if r.err != nil {
		return packet, r.err
	}
	packet.DecodedBits = r.Position
	if len(body)*8-r.Position >= 8 {
		return packet, fmt.Errorf("trailing channel bytes")
	}
	for r.Position < len(body)*8 {
		if r.uint(1) != 0 {
			return packet, fmt.Errorf("nonzero channel padding")
		}
	}
	return packet, r.err
}

func (r *peerControlReader) channelAckStates(count int) []ChannelAckState {
	states := make([]ChannelAckState, count)
	for i := range states {
		if r.uint(1) == 0 {
			states[i] = ChannelReceivedAtHead
		} else if r.uint(1) != 0 {
			states[i] = ChannelReceivedOutOfOrder
		}
	}
	return states
}

func (r *peerControlReader) channelBits(count int) ChannelBits {
	data := make([]byte, (count+7)/8)
	for i := 0; i < count && r.err == nil; i++ {
		data[i/8] |= byte(r.uint(1)) << (7 - i%8)
	}
	return ChannelBits{Data: data, Bits: count}
}

func (p ChannelPacket) Marshal() ([]byte, error) {
	if p.DiscardedModuleTail {
		return nil, fmt.Errorf("cannot serialize discarded attached module data")
	}
	h := p.Header
	if h.GenerationLow > 3 || h.SequenceLow > 1023 || h.SendSpan > 127 || h.Ack.SequenceLow > 127 || h.Ack.DelayCode > 1023 {
		return nil, fmt.Errorf("channel header field out of range")
	}
	var w bitstream.SchemaBitWriter
	w.WriteUint(0, 2)
	w.WriteUint(uint64(h.GenerationLow), 2)
	w.WriteBit(h.Sequenced)
	w.WriteUint(uint64(h.SequenceLow), 10)
	w.WriteUint(uint64(h.SendSpan), 7)
	w.WriteUint(uint64(h.Ack.SequenceLow), 7)
	switch h.Ack.Encoding {
	case ChannelAckAggregate:
		w.WriteUint(0, 2)
		w.WriteBit(h.Ack.Flag)
	case ChannelAckSingle:
		if h.Ack.Index > 7 {
			return nil, fmt.Errorf("channel ACK index out of range")
		}
		w.WriteUint(1, 2)
		w.WriteBit(h.Ack.Flag)
		w.WriteUint(uint64(h.Ack.Index), 3)
	case ChannelAckEight, ChannelAckVariable:
		if h.Ack.Encoding == ChannelAckEight {
			if len(h.Ack.States) != 8 {
				return nil, fmt.Errorf("fixed ACK history needs eight states")
			}
			w.WriteUint(2, 2)
		} else {
			if len(h.Ack.States) > 127 {
				return nil, fmt.Errorf("ACK history exceeds native capacity")
			}
			w.WriteUint(6, 3)
			w.WriteUint(uint64(len(h.Ack.States)), 7)
		}
		for _, state := range h.Ack.States {
			if state > ChannelReceivedOutOfOrder {
				return nil, fmt.Errorf("invalid native ACK state %d", state)
			}
			w.WriteBit(state != ChannelReceivedAtHead)
			if state != ChannelReceivedAtHead {
				w.WriteBit(state == ChannelReceivedOutOfOrder)
			}
		}
	case ChannelAckUnavailable:
		w.WriteUint(7, 3)
	default:
		return nil, fmt.Errorf("invalid ACK encoding %d", h.Ack.Encoding)
	}
	if h.Ack.Encoding != ChannelAckUnavailable {
		w.WriteUint(uint64(h.Ack.DelayCode), 10)
	}
	if !h.Sequenced && (len(p.Streams[0]) != 0 || len(p.Streams[1]) != 0) {
		return nil, fmt.Errorf("unsequenced packet cannot carry reliable entries")
	}
	if h.Sequenced {
		for _, stream := range p.Streams {
			w.WriteBit(len(stream) != 0)
			previous := -1
			for _, entry := range stream {
				if entry.SequenceLow > 2047 || entry.Payload.Bits < 1 || entry.Payload.Bits > ReliableFragmentBitLimit {
					return nil, fmt.Errorf("reliable fragment field out of range")
				}
				delta := (int(entry.SequenceLow) - previous) & 2047
				if previous < 0 || delta < 1 || delta > 16 {
					w.WriteUint(1, 2)
					w.WriteUint(uint64(entry.SequenceLow), 11)
				} else if delta == 1 {
					w.WriteUint(3, 2)
				} else {
					w.WriteUint(2, 2)
					w.WriteUint(uint64(delta-1), 4)
				}
				w.WriteBit(entry.Final)
				if entry.Final {
					w.WriteBit(entry.UnknownFinalFlag)
					w.WriteUint(uint64(entry.Payload.Bits-1), 8)
				} else if entry.Payload.Bits != ReliableFragmentBitLimit || entry.UnknownFinalFlag {
					return nil, fmt.Errorf("nonfinal reliable fragment must contain 256 bits")
				}
				if err := writeChannelBits(&w, entry.Payload); err != nil {
					return nil, err
				}
				previous = int(entry.SequenceLow)
			}
			if len(stream) != 0 {
				w.WriteUint(0, 2)
			}
		}
	}
	w.WriteBit(p.ModuleState)
	w.WriteBit(p.Application.Bits != 0)
	if p.Application.Bits != 0 {
		if p.Application.Bits < 1 || p.Application.Bits > ChannelApplicationBitLimit {
			return nil, fmt.Errorf("channel application payload too large")
		}
		w.WriteUint(uint64(p.Application.Bits), 14)
		if err := writeChannelBits(&w, p.Application); err != nil {
			return nil, err
		}
	}
	return w.Bytes(), nil
}

func writeChannelBits(w *bitstream.SchemaBitWriter, payload ChannelBits) error {
	if payload.Bits < 0 || len(payload.Data) != (payload.Bits+7)/8 {
		return fmt.Errorf("channel payload bit extent differs from storage")
	}
	if remainder := payload.Bits % 8; remainder != 0 && payload.Data[len(payload.Data)-1]&byte((1<<(8-remainder))-1) != 0 {
		return fmt.Errorf("nonzero channel payload padding")
	}
	for i := 0; i < payload.Bits; i++ {
		w.WriteBit(payload.Data[i/8]&(1<<(7-i%8)) != 0)
	}
	return nil
}
