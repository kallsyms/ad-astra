package bap

// ObjectivePlayerMask selects reserved membership GROUPs for objective presentation.
// Its wire and legacy JSON representations are signed 32-bit values; keep those
// representations even when the highest player bit is set. Native 003a6a48
// maps GROUP indices into local player slots before testing the current player.
type ObjectivePlayerMask int32

// Native 001dac78 scans reserved GROUP indices 0..18 when assigning a player's
// network identity index, despite the membership schema's twenty-slot capacity.
const objectivePlayerGroupLimit = 19

// localObjectivePlayerMask follows the native HardwareID-to-reserved-GROUP join,
// rather than the independent family12 sensor ordinal. Admission and connected
// membership additionally prevent a departed or replaced owner from selecting a
// timer. Native chooses the first matching hardware identity; ambiguous retained
// identities here fail closed instead of selecting an arbitrary reserved GROUP.
func (core *selectedAccountCore) localObjectivePlayerMask() ObjectivePlayerMask {
	if core == nil {
		return 0
	}
	group, admitted := core.localMembershipGroup()
	connected, reserved := core.Membership.Counters[0], core.Membership.Counters[1]
	if !admitted || group >= objectivePlayerGroupLimit || connected == nil || reserved == nil {
		return 0
	}
	bit := uint32(1) << group
	if *connected&bit == 0 || *reserved&bit == 0 {
		return 0
	}
	for slot := range objectivePlayerGroupLimit {
		if slot == group || *reserved&(1<<slot) == 0 {
			continue
		}
		identity, err := ParseSelectedAccountJoinIdentity(core.Membership.Slots[slot].Identity)
		if err == nil && identity.HardwareID == core.Join.Identity.HardwareID {
			return 0
		}
	}
	return ObjectivePlayerMask(bit)
}
