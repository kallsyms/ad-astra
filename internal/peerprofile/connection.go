package peerprofile

import "github.com/kallsyms/ad-astra/internal/worldwire"

// ConnectionAttempt is created once per outgoing peer connection. Retries keep
// both values and the current address; another attempt gets another ID.
type ConnectionAttempt struct {
	Unknown00 uint32
	ID        uint32
	Address   worldwire.PeerAddress
}

func (a ConnectionAttempt) Request() worldwire.ConnectRequest {
	return worldwire.ConnectRequest{Unknown00: a.Unknown00, Unknown04: a.ID, Address: a.Address}
}

// JoinAttempt owns a destination session and one join transaction. The
// destination ID is distinct from the initiating host's own advertised ID.
// A headless server has a joining peer but no locally controlled player rows.
type JoinAttempt struct {
	SessionID     uint64
	ID            uint64
	Sender        worldwire.PeerAddress
	Advertisement Advertisement
}

func (a JoinAttempt) Request() worldwire.JoinRequest {
	compatibility := a.Advertisement.Compatibility
	return worldwire.JoinRequest{
		Unknown00:    compatibility.Checksum,
		Unknown04:    compatibility.Build04,
		Unknown08:    compatibility.Build08,
		Unknown0C:    compatibility.Protocol,
		SessionID:    a.SessionID,
		JoinID:       a.ID,
		JoiningPeers: []worldwire.JoiningPeer{{Address: a.Sender, Unknown50: uint16(compatibility.Build04)}},
		Unknown938:   3,
		Unknown940:   compatibility.UnknownActivity00,
		State:        worldwire.ExtendedPeerState{State: a.Advertisement.State},
	}
}
