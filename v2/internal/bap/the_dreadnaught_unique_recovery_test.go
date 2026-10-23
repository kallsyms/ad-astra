package bap

import "testing"

func TestTheDreadnaughtUniqueActorObserverRecovery(t *testing.T) {
	runRequiredUniqueActorObserverRecovery(t, "the-dreadnaught")
}

func TestTheDreadnaughtUniqueActorResetBoundaries(t *testing.T) {
	runRequiredUniqueActorResetBoundaries(t, "the-dreadnaught")
}

func TestTheDreadnaughtUniqueActorFrozenRecovery(t *testing.T) {
	runRequiredUniqueActorFrozenRecovery(t, "the-dreadnaught")
}

func TestTheDreadnaughtUniqueActorProjectionIsolation(t *testing.T) {
	runRequiredUniqueActorProjectionIsolation(t, "the-dreadnaught")
}
