package peerprofile

import "github.com/kallsyms/ad-astra/internal/worldwire"

// These values describe the May 30 local peer, not general session policy.
// Both peer transport records use the same native address object.
func VenusConnectRequest() worldwire.ConnectRequest {
	return worldwire.ConnectRequest{Unknown04: 0xc45, Address: worldwire.PeerAddress{
		Private:         worldwire.SockAddr{IP: [4]byte{192, 168, 1, 196}, PortLE: 3076},
		PrivateMetadata: [12]byte{0, 255, 0, 255, 0, 0, 0, 255, 0, 255, 0, 0},
		Public:          worldwire.SockAddr{IP: [4]byte{107, 130, 99, 10}, PortLE: 14288},
		PublicMetadata:  [12]byte{6: 3},
	}}
}
func VenusJoinRequest() worldwire.JoinRequest {
	peerState := VenusProbe().Data.State
	peerState.Unknown14 = false
	peerState.Unknown1A4 = 3
	peerState.Unknown1A8 = 3
	peerState.Players.Entries[0].Unknown14 = -1
	unknown54 := uint8(0)
	unknown1C0 := uint16(0x26)
	score := uint32(0xfffff)
	player := worldwire.JoiningPlayer{ID: 0xb7006b6f24356bb3, Unknown470: [4]bool{true, true, true, true}}
	copy(player.Name[:], "RPCS3_7KCJ0UIUcU")
	return worldwire.JoinRequest{
		Unknown00: 0xbe72, Unknown04: 0xc953, Unknown08: 0xc953, Unknown0C: 5,
		SecurityID: 0xcb270b4d732282da, Unknown18: 0x4134b404be8e49ba,
		JoiningPeers: []worldwire.JoiningPeer{{Address: VenusConnectRequest().Address, Unknown50: 0xc953, Unknown54: &unknown54}},
		Players:      []worldwire.JoiningPlayer{player},
		Unknown938:   3, Unknown940: 0x90e7330801f4d000, Unknown948: 14,
		State: worldwire.ExtendedPeerState{Unknown1C0: &unknown1C0, ScoreCode: &score, State: peerState},
	}
}
