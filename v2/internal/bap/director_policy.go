package bap

import (
	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/wire"
)

// These are version-1.24 search-policy values shared across independent
// accounts and destinations, not session identities. See the Director packet
// note for native descriptors and remaining unknown field intent.
func directorSelectionState(selection DirectorSelection) bapwire.DirectorSelectionState {
	return directorSelectionStateForBuild(selection, bapwire.ClientBuildPS3)
}

func directorSelectionStateForBuild(selection DirectorSelection, build bapwire.ClientBuild) bapwire.DirectorSelectionState {
	uint32Ptr := func(v uint32) *uint32 { return &v }
	policy := bapwire.DirectorSearchPolicy{
		UnknownField1:        2632241433,
		UnknownField2:        6,
		SearchTimeoutSeconds: 30,
		UnknownField4:        5,
		UnknownField6:        uint32Ptr(20),
		UnknownField7:        uint32Ptr(5),
		UnknownField8:        32,
		UnknownField9:        1,
		UnknownField11:       0.7,
	}

	// Tower and Reef selections in independent retail runs share the social
	// category policy. The destination hash still controls world admission.
	if selection.ActivityType == directorActivityTypeSocial || selection == (DirectorSelection{}) {
		policy.UnknownField1 = 4206492948
		policy.UnknownField2 = 1
		policy.SearchTimeoutSeconds = 15
		policy.UnknownField5 = uint32Ptr(1)
		policy.UnknownField6 = nil
		policy.UnknownField7 = nil
	} else if strikeMatchmakingAllowedForBuild(selection, build) {
		policy.UnknownField1 = 4055346497
		policy.UnknownField2 = 1
		policy.SearchTimeoutSeconds = uint32(strikeMatchmakingWait.Seconds())
	}
	candidates := bapwire.DirectorCandidateRules{
		Default: bapwire.DirectorCandidateRule{
			UnknownField3: 9, UnknownField4: 3, UnknownField5: 6,
			UnknownField6: 0.1, UnknownField7: 4206492948,
		},
		Overrides: []bapwire.DirectorCandidateRule{
			{UnknownField1: uint32Ptr(3871070152), UnknownField2: uint32Ptr(1176757135),
				UnknownField3: 9, UnknownField4: 3, UnknownField5: 9, UnknownField6: 0.1, UnknownField7: 4206492948},
			{UnknownField1: uint32Ptr(2988709806), UnknownField2: uint32Ptr(1432145396),
				UnknownField3: 6, UnknownField4: 2, UnknownField5: 6, UnknownField6: 0.1, UnknownField7: 4206492948},
			{UnknownField1: uint32Ptr(2988709806), UnknownField2: uint32Ptr(992774748),
				UnknownField3: 6, UnknownField4: 2, UnknownField5: 6, UnknownField6: 0.1, UnknownField7: 4206492948},
			{UnknownField1: uint32Ptr(2809578934), UnknownField2: uint32Ptr(2926330639),
				UnknownField3: 6, UnknownField4: 2, UnknownField5: 6, UnknownField6: 0.1, UnknownField7: 4206492948},
		},
	}
	return bapwire.DirectorSelectionState{Policy: policy, Candidates: candidates}
}

func BuildDirectorSelectionStatus(req DirectorActivityRequest, selection DirectorSelection) []byte {
	return BuildDirectorSelectionStatusForBuild(req, selection, bapwire.ClientBuildPS3)
}

func BuildDirectorSelectionStatusForBuild(req DirectorActivityRequest, selection DirectorSelection, build bapwire.ClientBuild) []byte {
	body := wire.NewEncoder()
	body.Bytes(4, directorSelectionStateForBuild(selection, build).Marshal())
	return BuildDirectorActivityStatus(req, body.BytesValue())
}

func buildDirectorReservationStatus(req DirectorActivityRequest, reservation bapwire.DirectorReservation) []byte {
	body := wire.NewEncoder()
	body.Bytes(3, reservation.Marshal())
	return BuildDirectorActivityStatus(req, body.BytesValue())
}
