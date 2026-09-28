package bap

import (
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func characterIdentity(c db.Character) [3]uint64 {
	race, _ := investment.ParseRace(c.Race)
	gender, _ := investment.ParseGender(c.Gender)
	class, _ := investment.ParseClass(c.Class)
	return [3]uint64{uint64(race), uint64(gender), uint64(class)}
}
