package bap

import (
	"encoding/binary"
	"encoding/hex"
	"testing"
)

func TestROIMissionGroupCapacityUsesQualifiedActivity(t *testing.T) {
	temple := activityDefinitions[roiIronTempleSelection]
	wrath := roiRaidCandidateDefinition()
	unqualified := temple
	unqualified.MissionGroupCapacity = 0
	withoutProtocol := temple
	withoutProtocol.StoryProtocol = false
	oversized := temple
	oversized.MissionGroupCapacity = maxWorldPlayers + 1
	sharedTower := activityDefinitions[towerActivity]
	sharedTower.StoryProtocol = true
	sharedTower.MissionGroupCapacity = 6

	// Installed DestinyActivityDefinition.maxParty is six for both Iron Temple
	// and Wrath. Their overall maxPlayers are different (sixteen and six).
	tests := []struct {
		name       string
		selection  DirectorSelection
		definition activityDefinition
		capacity   int
	}{
		{"Iron Temple", roiIronTempleSelection, temple, 6},
		{"unregistered Wrath candidate", roiRaidNormalSelection, wrath, 6},
		{"unqualified social selection", roiIronTempleSelection, unqualified, 1},
		{"no selected-account group protocol", roiIronTempleSelection, withoutProtocol, 1},
		{"beyond the world slot limit", roiIronTempleSelection, oversized, 1},
		{"shared Tower's dedicated room", towerActivity, sharedTower, 1},
		{"unchanged Reef path", reefActivity, activityDefinitions[reefActivity], 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			activity := activityInstance{selection: test.selection, policy: &test.definition}
			if capacity := activity.playerLimit(); capacity != test.capacity {
				t.Fatalf("group player limit %d, want %d", capacity, test.capacity)
			}
		})
	}
	if _, registered := activityDefinitions[roiRaidNormalSelection]; registered {
		t.Fatal("group capacity must not register an unfinished raid")
	}
}

func TestROIIronTempleDirectJoinSurvivesReservedSelectionCallback(t *testing.T) {
	for _, name := range []string{"initial join", "same selection callback", "different selection", "foreign reserved character", "expired manager token", "departed reservation"} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			leader, follower, join, reservation := newMissionGroupPairForSelection(t, roiIronTempleSelection)
			host := admitMissionGroupNativePrimary(t, leader, "temple-host", missionGroupJoinIdentity(t, leader, join, 1))
			guestJoin := missionGroupJoinIdentity(t, follower, join, 2)
			serviceToken := host.currentServiceToken()
			guestJoin.ServiceToken = binary.BigEndian.Uint64(serviceToken[:])
			if err := host.handleGeneratedStory(ctx, missionGroupReservation(t, host, reservation, 1, guestJoin.Identity)); err != nil {
				t.Fatal(err)
			}
			reserved := follower.missionInstance()
			group := reserved.missionGroup()
			selection := roiIronTempleSelection
			group.mu.Lock()
			room := group.rooms["primary"]
			slot := group.slots[reserved]
			switch name {
			case "different selection":
				selection = roiWretchedEyeSelection
			case "foreign reserved character":
				room.state.Slots[slot].Identity[31] ^= 1
			case "expired manager token":
				room.admissionToken = 0
			case "departed reservation":
				room.departedPrimaries[slot].core = &selectedAccountCore{}
			}
			group.mu.Unlock()
			if name != "initial join" {
				if err := follower.selectMissionInstance(ctx, true, 3, selection); err != nil {
					t.Fatal(err)
				}
			}
			keep := name == "initial join" || name == "same selection callback"
			if kept := follower.missionInstance() == reserved; kept != keep {
				t.Fatalf("retained pending view %t, want %t", kept, keep)
			}
			guest := &Session{id: "temple-direct-guest", role: "activity", server: follower.server,
				authenticatedAccountID: follower.authenticatedAccountID}
			err := guest.claimReservedMissionServiceLease(follower, guestJoin)
			if keep {
				if err != nil || !guest.resourceServiceOwned || guest.currentServiceToken() != serviceToken ||
					follower.activityServiceLeases[guest.id].MissionRoomKey != "primary" {
					t.Fatal("valid C03 lost the native host reservation", err)
				}
			} else if guest.resourceServiceOwned || follower.activityServiceLeases[guest.id].Session != nil || name != "different selection" && err == nil {
				t.Fatal("unqualified C03 gained a service lease", err)
			}
		})
	}
}

func TestROIIronTempleGuestLeavePersistsAndOldTransportCannotDepartRejoin(t *testing.T) {
	ctx := t.Context()
	leader, follower, join, reservation := newMissionGroupPairForSelection(t, roiIronTempleSelection)
	host := admitMissionGroupNativePrimary(t, leader, "temple-host", missionGroupJoinIdentity(t, leader, join, 1))
	guestJoin := missionGroupJoinIdentity(t, follower, join, 2)
	reserve := func() {
		t.Helper()
		if err := host.handleGeneratedStory(ctx, missionGroupReservation(t, host, reservation, 1, guestJoin.Identity)); err != nil {
			t.Fatal(err)
		}
	}
	reserve()
	guest := admitMissionGroupNativePrimary(t, follower, "temple-first-guest", guestJoin)
	view := follower.missionInstance()
	account, character, _ := view.ownerIdentity()
	readParticipant := func(wantActive int) {
		t.Helper()
		var active int
		err := follower.server.Store.DB().QueryRowContext(ctx, `SELECT active FROM game_participants
			WHERE instance_id=? AND account_id=? AND character_id=?`, view.instanceID(), account, character).Scan(&active)
		if err != nil || active != wantActive {
			t.Fatalf("guest durable participation %d, want %d: %v", active, wantActive, err)
		}
	}
	readParticipant(1)
	if err := guest.leaveSelectedAccount(ctx, guest.selectedCore); err != nil {
		t.Fatal(err)
	}
	readParticipant(0)
	if view != follower.missionInstance() || view.sockets[0] != nil || guest.selectedCore != nil || guest.activity != nil {
		t.Fatal("a drained C0e must detach its own primary without a Director selection")
	}
	reserve()
	if err := follower.selectMissionInstance(ctx, true, 3, roiIronTempleSelection); err != nil {
		t.Fatal(err)
	}
	rejoined := admitMissionGroupNativePrimary(t, follower, "temple-rejoined-guest", guestJoin)
	// Both role-reversed native trials captured this exact body after C0e.
	// It contains only an opaque profile discriminator and empty Current.
	tailBody, err := hex.DecodeString("e80180102393b8afffffffea2000")
	if err != nil {
		t.Fatal(err)
	}
	tail := NewSelectedAccountRequest(guest.currentServiceToken(), SAClientAuthoritativeDataUpdate, tailBody, 0)
	if handled, err := guest.handleDepartedSelectedAccountTail(tail); !handled || err != nil {
		t.Fatal("actual Orbis terminal body was not consumed on its retired admission", handled, err)
	}
	badToken := tail
	badToken.ServiceToken[0] ^= 1
	if handled, err := guest.handleDepartedSelectedAccountTail(badToken); !handled || err == nil {
		t.Fatal("terminal body bypassed the old admission's token guard", handled, err)
	}
	badProfile := tail
	badProfile.Body = append([]byte(nil), tail.Body...)
	badProfile.Body[0] ^= 2
	if handled, err := guest.handleDepartedSelectedAccountTail(badProfile); !handled || err == nil {
		t.Fatal("unobserved discriminator was allowed as inert terminal data", handled, err)
	}
	guest.mu.Lock()
	guest.resourceJoinGeneration++
	guest.mu.Unlock()
	if handled, err := guest.handleDepartedSelectedAccountTail(tail); !handled || err == nil {
		t.Fatal("old tail bypassed the activity generation guard", handled, err)
	}
	guest.departMissionTransport()
	readParticipant(1)
	if follower.missionInstance() != view || view.sockets[0] != rejoined || len(view.missionParticipants()) != 2 {
		t.Fatal("old completed-leave transport displaced the rejoined guest")
	}

	// An unexpected loss may instead leave a recoverable old core. Cleanup
	// that arrives only after its ordinary replacement cannot clear that slot.
	rejoined.closed.Store(true)
	replacement := admitMissionGroupNativePrimary(t, follower, "temple-replacement-guest", guestJoin)
	rejoined.departMissionTransport()
	readParticipant(1)
	if view.sockets[0] != replacement || len(view.missionParticipants()) != 2 {
		t.Fatal("late transport cleanup retired another admission in the same slot")
	}
}
