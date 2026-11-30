package bap

import "testing"

func TestTheDreadnaughtUniqueActorObserverRecovery(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorObserverRecovery(t, "the-dreadnaught")
}

func TestTheDreadnaughtUniqueActorResetBoundaries(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorResetBoundaries(t, "the-dreadnaught")
}

func TestTheDreadnaughtUniqueActorFrozenRecovery(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorFrozenRecovery(t, "the-dreadnaught")
}

func TestTheDreadnaughtUniqueActorProjectionIsolation(t *testing.T) {
	t.Parallel()
	runRequiredUniqueActorProjectionIsolation(t, "the-dreadnaught")
}
