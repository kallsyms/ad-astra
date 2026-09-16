package bap

// World population is distinct from fireteam size and the 20-slot membership
// wire layout. Sources and the currently supported admission paths are recorded
// in notes/world-capacity.md. Unknown public worlds use the conservative ceiling.
const maxWorldPlayers = 16

func worldPlayerLimit(destination string) int {
	switch destination {
	case "reef", "cosmodrome", "moon", "venus", "mars", "dreadnaught":
		return 9
	default: // includes the Tower
		return maxWorldPlayers
	}
}
