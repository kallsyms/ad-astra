package bap

import (
	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func buildPeerDirectorStatusForBuild(req DirectorActivityRequest, record []byte, descriptor *worldwire.JoinDescriptor, name string, field2 uint64, build bapwire.ClientBuild) []byte {
	if build == bapwire.ClientBuildPS3 {
		return buildPeerDirectorStatus(req, record, name, field2)
	}
	if build != bapwire.ClientBuildOrbis56578 || descriptor == nil || name == "" {
		return nil
	}
	peer, err := worldwire.ParsePeerRecord(record)
	if err != nil || peer != descriptor.Peer {
		return nil
	}
	reservation := bapwire.DirectorReservation{
		Peers:         []bapwire.DirectorPeer{{Record: peer, Descriptor: descriptor, Name: name, UnknownField3: 1, UnknownField5: 1}},
		UnknownField2: uint32(field2),
	}
	body, err := reservation.MarshalForBuild(build)
	if err != nil {
		return nil
	}
	outer := wire.NewEncoder()
	outer.Bytes(3, body)
	return BuildDirectorActivityStatus(req, outer.BytesValue())
}
