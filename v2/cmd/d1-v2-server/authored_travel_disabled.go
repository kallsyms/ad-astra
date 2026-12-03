//go:build !d1labtravel

package main

import (
	"flag"

	"github.com/kallsyms/ad-astra/v2/internal/app"
)

func registerAuthoredTravelFlag(*flag.FlagSet, *app.Config) {}
