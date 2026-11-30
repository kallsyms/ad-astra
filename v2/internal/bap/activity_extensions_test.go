package bap

import "testing"

func TestActivityExtensionsStoreTypeIsolationAndLifecycle(t *testing.T) {
	t.Parallel()
	type alphaState struct{ count int }
	type betaState struct{ label string }

	var nilExt *activityExtensions
	if getActivityExtension[alphaState](nilExt) != nil {
		t.Fatal("nil extension container returned non-nil")
	}
	setActivityExtension(nilExt, &alphaState{count: 1})
	clearActivityExtension[alphaState](nilExt)

	var ext activityExtensions
	if getActivityExtension[alphaState](&ext) != nil {
		t.Fatal("zero extension container returned non-nil")
	}

	alpha := &alphaState{count: 7}
	beta := &betaState{label: "ok"}
	setActivityExtension(&ext, alpha)
	setActivityExtension(&ext, beta)

	if got := getActivityExtension[alphaState](&ext); got != alpha || got.count != 7 {
		t.Fatalf("alpha extension = %+v, want %+v", got, alpha)
	}
	if got := getActivityExtension[betaState](&ext); got != beta || got.label != "ok" {
		t.Fatalf("beta extension = %+v, want %+v", got, beta)
	}

	clearActivityExtension[alphaState](&ext)
	if getActivityExtension[alphaState](&ext) != nil {
		t.Fatal("cleared alpha extension still present")
	}
	if got := getActivityExtension[betaState](&ext); got != beta {
		t.Fatalf("clearing alpha affected beta: %+v", got)
	}

	setActivityExtension[betaState](&ext, nil)
	if getActivityExtension[betaState](&ext) != nil {
		t.Fatal("setting nil value did not remove beta extension")
	}

	// Fresh selectedAccountCore starts with zero extensions (never inherited).
	fresh := &selectedAccountCore{}
	if getActivityExtension[shrineOryxCoreObservationCache](&fresh.extensions) != nil ||
		getActivityExtension[shrineOryxCoreTerminalProof](&fresh.extensions) != nil ||
		getActivityExtension[aKellRisingWalkerTerminalProof](&fresh.extensions) != nil {
		t.Fatal("fresh selectedAccountCore started with non-empty extensions")
	}
}
