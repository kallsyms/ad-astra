//go:build d1labtravel

package main

import (
	"flag"

	"github.com/kallsyms/ad-astra/v2/internal/app"
)

func registerAuthoredTravelFlag(fs *flag.FlagSet, cfg *app.Config) {
	fs.StringVar(&cfg.LabAuthoredTravelSocket, "lab-authored-travel-socket", "", "Unix socket in a private directory for authored spawn travel in a disposable Orbis lab")
}
