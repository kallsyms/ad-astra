//go:build !d1labtravel

package app

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
)

func startAuthoredTravel(path string, _ *bap.Registry) (func(), error) {
	if path != "" {
		return nil, fmt.Errorf("authored travel requires the d1labtravel build tag")
	}
	return func() {}, nil
}
