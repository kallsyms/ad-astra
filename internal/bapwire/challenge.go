package bapwire

import "github.com/kallsyms/ad-astra/internal/wire"

// ApplicationMemoryChallenge is the decrypted protobuf carried by BAP 0x1c.
// Unknown values retain their field numbers until native semantics are known.
type ApplicationMemoryChallenge struct {
	Kind        uint64
	Nonce       uint64
	Parameters  ChallengeParameters
	MemoryRange ChallengeMemoryRange
}
type ChallengeParameters struct {
	Unknown1 uint64
	Length   uint64
	Unknown3 uint64
	Unknown4 uint64
}
type ChallengeMemoryRange struct{ Address, Length uint64 }

func (c ApplicationMemoryChallenge) Marshal() []byte {
	parameters := wire.NewEncoder()
	parameters.Varint(1, c.Parameters.Unknown1)
	parameters.Varint(2, c.Parameters.Length)
	parameters.Varint(3, c.Parameters.Unknown3)
	parameters.Varint(4, c.Parameters.Unknown4)
	memory := wire.NewEncoder()
	memory.Varint(1, c.MemoryRange.Address)
	memory.Varint(2, c.MemoryRange.Length)
	w := wire.NewEncoder()
	w.Varint(1, c.Kind)
	w.Varint(2, c.Nonce)
	w.Bytes(3, parameters.BytesValue())
	w.Bytes(5, memory.BytesValue())
	return w.BytesValue()
}
