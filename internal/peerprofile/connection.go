package peerprofile

import "github.com/kallsyms/ad-astra/internal/worldwire"

// ConnectionAttempt is created once per outgoing peer connection. Retries keep
// its channel generation, initial sequence and current address across retries.
// The initial sequence belongs to the native clock-derived starting range, not bdDTLS.
type ConnectionAttempt struct {
	Generation      uint32
	InitialSequence uint32
	Address         worldwire.PeerAddress
}

func (a ConnectionAttempt) Request() worldwire.ConnectRequest {
	return worldwire.ConnectRequest{Generation: a.Generation, InitialSequence: a.InitialSequence, Address: a.Address}
}
