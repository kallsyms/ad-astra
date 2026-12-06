//go:build !d1labtravel

package bap

type authoredTravelReadmission struct{}
type authoredTravelObservations struct{}

func (authoredTravelObservations) currentOccurrence(activityPhaseSceneState) uint64 { return 0 }

func (*selectedAccountCore) prepareAuthoredTravelReadmission(*Session, *missionPublicationReceipt, bubbleReference, WorldLoadReference) {
}

func (*selectedAccountCore) observeAuthoredTravelCurrent(*Session, bubbleReference, *worldReference) {
}

func (*Session) noteAuthoredTravelPurge() {}

func (*selectedAccountCore) authoredTravelSenseSequence(StorySenseRecord) (uint64, bool) {
	return 0, true
}

func (*selectedAccountCore) observeAuthoredTravelRequested(*Session, *worldReference) {}
