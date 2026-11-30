package bap

import (
	"encoding/hex"
	"testing"
)

func TestDirectorSocialPolicyUsesCategoryInsteadOfTowerIdentity(t *testing.T) {
	t.Parallel()
	// Independent Reef request: July 31 retail run, frame 235. July 30 frame
	// 37132 selects the same social category with a different request token.
	raw, _ := hex.DecodeString("080210041892e3d2dce497a8dbdf015a0c08d9d6f0960510c8cb80f605")
	req, err := ParseDirectorActivityRequest(raw)
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(req.SelectionRaw)
	if err != nil {
		t.Fatal(err)
	}
	for _, activity := range []DirectorSelection{selection, towerActivity} {
		policy := directorSelectionState(activity).Policy
		// Both independent social responses advertise a 15 second search and
		// field 5, while story/patrol policies advertise 30 seconds and 6/7.
		if policy.SearchTimeoutSeconds != 15 || policy.UnknownField5 == nil || policy.UnknownField6 != nil || policy.UnknownField7 != nil {
			t.Fatalf("social search inherited mission policy: %+v", policy)
		}
	}
	selection.ActivityType = guardianActivity.ActivityType
	if directorSelectionState(selection).Policy.SearchTimeoutSeconds != 30 {
		t.Fatal("social destination identity overrode a non-social category")
	}
	if directorSelectionState(devilsLairActivity).Policy.SearchTimeoutSeconds != uint32(strikeMatchmakingWait.Seconds()) {
		t.Fatal("social policy changed strike matchmaking deadline")
	}
}
