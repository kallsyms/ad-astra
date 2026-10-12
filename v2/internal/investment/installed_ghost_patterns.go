package investment

// InstalledGhostPatternCount is the PS3 1.24 table 80a5f22d count. The later
// public manifest's visual indices are a separate namespace.
const InstalledGhostPatternCount = 142

// InstalledGhostWeaponPattern resolves only independently joined installed
// item identities. It does not replace the public API's visual metadata.
// Evidence: captures/ps3/analysis/20261010-installed-ghost-pattern/contract.json.
// These three 80801706 equipping fields agree with the same field in three
// hardware controls. Its direct native accessor remains unjoined; native
// interaction-context creation is the additional gameplay validation boundary.
func InstalledGhostWeaponPattern(rawKind uint16, publicHash uint32) (int, bool) {
	var expectedHash uint32
	var pattern int
	switch rawKind {
	case 0x91c7: // Crimson Shell, installed definition 80a62817
		expectedHash, pattern = 523184150, 137
	case 0x91c8: // Sugary Shell, installed definition 80a62818
		expectedHash, pattern = 523184151, 138
	case 0x95b3: // Consumed Shell, installed definition 80a62c03
		expectedHash, pattern = 3606232300, 139
	default:
		return 0, false
	}
	if publicHash != expectedHash {
		return 0, false
	}
	return pattern, true
}
