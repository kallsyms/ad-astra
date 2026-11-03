package db

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func importDyes(src []identity.Dye) ([]ItemDye, error) {
	if len(src) > 6 {
		return nil, fmt.Errorf("too many equipment dye channels")
	}
	out := make([]ItemDye, 0, len(src))
	seen := map[int]bool{}
	for _, d := range src {
		channel, ok := investment.DyeChannelIndex(d.ChannelHash)
		color, found := investment.CustomizationIndex(d.DyeHash, false)
		if !ok || !found || seen[channel] {
			return nil, fmt.Errorf("unknown or duplicate PS3 dye channel/color %d/%d", d.ChannelHash, d.DyeHash)
		}
		seen[channel] = true
		out = append(out, ItemDye{PaletteLookupIndex: channel, Color: color})
	}
	return out, nil
}
