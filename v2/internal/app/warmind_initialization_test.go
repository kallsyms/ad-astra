package app

import (
	"context"
	"strings"
	"testing"
)

func TestWarmindLocalInitializationModeValidation(t *testing.T) {
	for _, mode := range []string{"", "constructor", "triggers", "bindings", "members", "objects"} {
		t.Run("accepted_"+mode, func(t *testing.T) {
			// The next configuration check stops Run before opening a database or listeners.
			err := Run(context.Background(), Config{WarmindLocalInitialization: mode})
			if err == nil || !strings.Contains(err.Error(), "RPCN authentication requires") {
				t.Fatalf("mode %q did not pass validation: %v", mode, err)
			}
		})
	}
	for _, mode := range []string{"all", "member", "bindings "} {
		err := Run(context.Background(), Config{WarmindLocalInitialization: mode})
		if err == nil || !strings.Contains(err.Error(), "invalid Warmind local initialization") {
			t.Fatalf("invalid mode %q accepted: %v", mode, err)
		}
	}
}
