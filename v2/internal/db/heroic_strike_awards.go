package db

import "github.com/kallsyms/ad-astra/v2/internal/investment"

type completionAwardCommand struct {
	ID                string `json:"command_id"`
	Type              string `json:"type"`
	Objective         string `json:"objective"`
	Participant       string `json:"participant,omitempty"`
	Amount            int32  `json:"amount,omitempty"`
	IssuedAtUnixMilli int64  `json:"issued_at_unix_milli"`
}

// The persisted launch and committed outbox command own weekly eligibility.
// A level or shared mission script does not admit Heroic rewards. Historical
// commands without an earned timestamp still complete normally, without a new
// weekly allowance; retries return the existing receipt before reaching here.
func addHeroicStrikeCompletionAwards(award *ActivityAward, kind string, hash uint32, pending []completionAwardCommand) {
	expected, eligible := investment.HeroicStrikeActivity(hash)
	if !eligible || expected != kind || award.EventID != "mission-complete" || award.CompletionCommandID == "" {
		return
	}
	for _, command := range pending {
		if command.ID != award.CompletionCommandID || command.Type != "activity.complete" || command.IssuedAtUnixMilli <= 0 {
			continue
		}
		award.CompletedAtUnixMilli = command.IssuedAtUnixMilli
		award.QueueStacksOnOverflow = true
		award.Weekly = append(append([]WeeklyAward(nil), award.Weekly...), WeeklyAward{
			PolicySlot: investment.HeroicStrikeEngramSlot,
			Stacks:     []StackAward{{ItemHash: investment.HeroicStrikeEngramHash, Quantity: 1}},
		})
		award.AccountWeekly = append(append([]AccountWeeklyAward(nil), award.AccountWeekly...), AccountWeeklyAward{
			PolicySlot: investment.HeroicStrikeMarksSlot, Limit: investment.HeroicStrikeMarksLimit,
			Currency: investment.LegendaryMarksHash, Quantity: investment.HeroicStrikeMarks, Cap: investment.LegendaryMarksCap,
		})
		return
	}
}
