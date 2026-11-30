package bap

import (
	"testing"
)

func TestVenusMarsPresentationConstructorDoesNotAdoptMovieOrMissingSources(t *testing.T) {
	t.Parallel()
	initialize := venusMarsPresentationInitializer(0x529d4bdc, func(packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error) {
		return nil, nil, nil
	})
	if _, commands, err := initialize(packageSceneDefinition{StateIndex: 1}); err != nil || len(commands) != 0 {
		t.Fatal("playable narrative constructors entered a movie subscene", commands, err)
	}
	if _, _, err := initialize(packageSceneDefinition{StateIndex: 0}); err == nil {
		t.Fatal("missing declared controller was silently accepted")
	}
}
