package db

import "github.com/kallsyms/ad-astra/v2/internal/investment"

// The committed completion command determines the week. All admitted
// Nightfall aliases share one character claim; another strike, retry or
// caller-supplied timestamp cannot create another weekly entitlement.
func addNightfallStrikeCompletionAwards(award *ActivityAward, kind string, hash uint32, pending []completionAwardCommand) {
	expected, eligible := investment.NightfallStrikeActivity(hash)
	if !eligible || expected != kind || award.EventID != "mission-complete" || award.CompletionCommandID == "" {
		return
	}
	for _, command := range pending {
		if command.ID != award.CompletionCommandID || command.Type != "activity.complete" || command.IssuedAtUnixMilli <= 0 {
			continue
		}
		progression, found := investment.ProgressionByHash(investment.ProgressionVanguardReputation)
		if !found {
			panic("Nightfall Vanguard reputation progression missing from installed catalog")
		}
		award.CompletedAtUnixMilli = command.IssuedAtUnixMilli
		award.Weekly = append(append([]WeeklyAward(nil), award.Weekly...), WeeklyAward{
			PolicySlot: investment.NightfallVanguardReputationSlot,
			Progressions: []ActivityProgressionAward{{
				Slot: progression.Slot, Amount: investment.NightfallVanguardReputationAmount,
			}},
		})
		return
	}
}
