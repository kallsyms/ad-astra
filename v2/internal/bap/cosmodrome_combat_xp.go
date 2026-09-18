package bap

// June16 per-kill subclass updates reconcile Restoration22/850 and Warmind63/1685.
// These are mission-specific preservation policies: tag658 gives20 here but10
// in the introductory mission. See the retail-combat.json scalar evidence.
func cosmodromeStoryCombatXP(activity string, in StoryIncident) int32 {
	if activity != "restoration" && activity != "warmind" {
		return 0
	}
	kind, _, _ := classifyMissionCombat(in)
	if kind != "kill" {
		return 0
	}
	has := func(want uint16) bool {
		for _, tag := range in.Events {
			if tag == want {
				return true
			}
		}
		return false
	}
	var amount int32
	matches := 0
	for _, tag := range in.Events {
		var value int32
		switch tag {
		case 2547, 658:
			value = 20
		case 2633:
			value = 35
		case 1411:
			if activity == "restoration" && has(198) && has(2954) {
				value = 250
			}
		case 1899:
			// 2226 accompanies every captured Warmind1899 report; it is
			// not a second grant (nor the intro's separate50 policy).
			if activity == "warmind" && has(2226) {
				value = 55
			}
		case 3055:
			if activity == "warmind" {
				value = 35
			}
		case 605:
			if activity == "warmind" {
				value = 30
			}
		}
		if value != 0 {
			matches++
			amount = value
		}
	}
	if matches != 1 {
		return 0
	}
	return amount
}
