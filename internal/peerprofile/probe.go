// Package peerprofile holds the historical peer profiles used by replay paths.
// Their wire codecs live separately in worldwire.
package peerprofile

import "github.com/kallsyms/ad-astra/internal/worldwire"

func VenusProbe() worldwire.ProbeReplySuffix {
	return worldwire.ProbeReplySuffix{Unknown30: 1, Data: worldwire.ActivityProbeData{
		Unknown00: 0x90e7330801f4d000, Unknown08: 0xbe72, Unknown0C: 5,
		Unknown10: 0xc953, Unknown14: 0xc953,
		State: worldwire.PeerState{
			Unknown00: 0x90e7330801f4d000, Unknown08: 0xdf283afb,
			Unknown14: true, Unknown1A4: 1, Unknown1A8: 1, Unknown1BD: 1,
			Players:    worldwire.PlayerSet{DifficultyDeltaCode: 0x5b6db, Entries: []worldwire.PlayerSetEntry{{}}},
			Unknown174: [20]uint8{1},
			Unknown188: [20]uint8{15, 7, 5, 3, 3, 2, 2, 1, 1, 1, 1, 1, 1, 1, 1},
			Unknown19C: 1, Unknown1A0: 15,
			Unknown1AC: [12]byte{0xc4, 0xd3, 0xde, 0x97, 0xc5, 0x27, 0xa0, 0xba, 0x45, 0x18, 0x3e, 0xe3},
		},
	}}
}
func TowerProbe() worldwire.ProbeReplySuffix {
	profile := VenusProbe()
	state := &profile.Data.State
	state.Players.Entries = []worldwire.PlayerSetEntry{{}, {Unknown1C: 1}}
	state.Unknown174 = [20]uint8{0, 1}
	state.Unknown188 = [20]uint8{14, 7, 4, 3, 2, 2, 2, 1, 1, 1, 1, 1, 1, 1}
	state.Unknown19C = 2
	state.Unknown1A0 = 14
	state.Unknown1AC = [12]byte{0x44, 0x2c, 0x97, 0xca, 0xc5, 0x3d, 0x32, 0x98, 0x45, 0x1d, 0x9d, 0x70}
	return profile
}
func RemoteHostProbe() worldwire.ProbeReplySuffix {
	profile := VenusProbe()
	state := &profile.Data.State
	hash := uint32(0x48)
	state.Unknown08 = 0x800e0048
	state.Unknown0C = &hash
	state.Players.DifficultyDeltaCode = 0x533fe
	state.Players.Entries = []worldwire.PlayerSetEntry{{Unknown14: -1}}
	state.Unknown188 = [20]uint8{2, 2, 1, 1, 1}
	state.Unknown19C = 3
	state.Unknown1A0 = 6
	return profile
}
