package bap

import (
	"context"
	"encoding/binary"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type missionParticipantRewardFixture struct {
	activity         *activityInstance
	main             *Session
	primary          *Session
	account          db.Account
	character        db.Character
	messages         []outboundMessage
	activityMessages []outboundMessage
}

func TestMissionParticipantCompletionRewardsAndResultsStayPrivate(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "shared-rewards.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	registry := NewRegistry()
	var players []*missionParticipantRewardFixture
	for _, name := range []string{"host", "guest"} {
		account, err := root.ResolveRPCNAccount(ctx, "mission-participant-test", name, name)
		if err != nil {
			t.Fatal(err)
		}
		store, err := root.WithAccount(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
		created, err := store.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"})
		if err != nil {
			t.Fatal(err)
		}
		character := created.Character
		server := &Server{Store: store, Registry: registry, RequireAuthentication: true}
		activity := &activityInstance{id: t.Name(), owner: account.ID + "/" + character.ID,
			kind: "dark-within", selection: darkWithinActivity, startedAt: time.Now().Add(-time.Minute)}
		main := &Session{id: name + "-main", role: "main", server: server, activity: activity,
			authenticatedAccountID: account.ID, outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{},
			cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
		publishInitialMissionLevelForTest(t, main, account, character)
		characterKey, err := parseHexUint64(character.RuntimeKeyHex)
		if err != nil {
			t.Fatal(err)
		}
		primary := &Session{id: name + "-primary", role: "activity", server: server, activity: activity,
			authenticatedAccountID: account.ID, restorationSocket: 1, selectedCoreOwned: true, outbound: make(chan outboundBatch, 8),
			selectedCore: &selectedAccountCore{Catalog: "dark-within", Role: SelectedAccountPrimaryStream,
				Story: &storyMissionState{Kind: "dark-within"}, Join: SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: characterKey}}}}
		activity.sockets[0] = primary
		prepareMissionResourcesForTest(t, main, primary, activity.kind)
		registry.register(main)
		registry.register(primary)
		players = append(players, &missionParticipantRewardFixture{activity: activity, main: main, primary: primary, account: account, character: character})
	}
	host, guest := players[0], players[1]
	// This fixture owns only recipient publication. Its explicit terminal does
	// not stand in for the separate native mission/admission acceptance tests.
	source := `(function(ctx) {
    ctx.on("personal-xp", function(event) {
        ctx.emit("activity.xp", {id:"combat", amount:event.amount, participant:event.participant});
    });
    ctx.on("complete", function(event) {
        ctx.state.completed = true; ctx.state.postgameControllerPhase = "complete";
        ctx.state.stats = {kills:10, primary:4, precision:3, deaths:2};
        ctx.state.participantStats = event.statistics;
        ctx.emit("activity.complete", {id:"dark_within"});
    }); })`
	definition, ok := game.BuiltinDefinition("dark-within")
	if !ok {
		t.Fatal("missing registered Dark Within runtime")
	}
	definition.Source, definition.ActivityHash = source, darkWithinActivity.ActivityHash
	runtime, err := game.OpenDefinition(ctx, t.Name(), host.activity.owner, definition, host.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	host.activity.game, guest.activity.game = runtime, runtime
	host.activity.initializeMissionGroup(host.main)
	group := host.activity.group
	guest.activity.group = group
	guest.activity.mu.bind(&group.events)
	group.participants = append(group.participants, guest.activity)
	group.mains[guest.activity], group.admitted[guest.activity] = guest.main, true
	if err := guest.main.server.Store.AdmitGameParticipant(ctx, t.Name(), guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(ctx, game.Event{ID: "guest-combat-xp", Type: "personal-xp", Data: map[string]any{"participant": guest.activity.owner, "amount": 20}}); err != nil {
		t.Fatal(err)
	}
	statistics := map[string]any{
		host.activity.owner:  missionStats{Kills: 2, Precision: 1, Primary: 2},
		guest.activity.owner: missionStats{Kills: 8, Precision: 2, Primary: 2, Deaths: 2},
	}
	if err := runtime.Dispatch(ctx, game.Event{ID: "owned-terminal", Type: "complete", Data: map[string]any{"statistics": statistics}}); err != nil {
		t.Fatal(err)
	}
	snapshot := runtime.Snapshot()
	if len(snapshot.Pending) != 2 || snapshot.Pending[0].Type != "activity.xp" || snapshot.Pending[1].Type != "activity.complete" {
		t.Fatal("fixture did not produce personal XP and durable completion commands", snapshot.Pending)
	}
	var mu sync.Mutex
	for _, player := range players {
		for _, session := range []*Session{player.main, player.primary} {
			go func(player *missionParticipantRewardFixture, session *Session) {
				for {
					select {
					case batch := <-session.outbound:
						var err error
						if session == player.main {
							mu.Lock()
							player.messages = append(player.messages, batch.messages...)
							mu.Unlock()
							// The exact selected-admission completion receipt is
							// committed by the ordinary successful whole write.
							err = session.writeMessages(batch.messages)
						} else {
							mu.Lock()
							player.activityMessages = append(player.activityMessages, batch.messages...)
							mu.Unlock()
						}
						if batch.done != nil {
							batch.done <- err
						}
					case <-ctx.Done():
						return
					}
				}
			}(player, session)
		}
	}
	for _, player := range players {
		if player == guest {
			// A room refresh can retain a host-first roster. Statistics must
			// match rewards by character identity before restoring local order.
			hostBoard := host.primary.selectedCore.MissionAuthority[host.primary.selectedCore.scoreboardSensorKey()].(ActivityScoreboard)
			guest.primary.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{guest.primary.selectedCore.scoreboardSensorKey(): hostBoard}
			if err := guest.activity.projectParticipantMissionStats(ctx, snapshot.State); err != nil {
				t.Fatal(err)
			}
			projected := guest.primary.selectedCore.MissionAuthority[guest.primary.selectedCore.scoreboardSensorKey()].(ActivityScoreboard)
			if (*projected.Players)[0].Rewards != nil || !(*projected.Players)[0].ClearRewards || (*projected.Players)[1].Rewards != nil {
				t.Fatal("host-first retained scoreboard leaked a peer's reward identities")
			}
		}
		for attempt := 0; attempt < 2; attempt++ {
			if err := player.activity.awardMissionXP(ctx, snapshot.Pending[0]); err != nil {
				t.Fatal(player.account.DisplayName, "personal XP attempt", attempt, err)
			}
			if err := player.activity.completeMissionForSnapshot(ctx, func(context.Context, game.Command) error { return nil }, snapshot.Pending[1], snapshot.State); err != nil {
				t.Fatal(player.account.DisplayName, "completion attempt", attempt, err)
			}
		}
	}
	for _, player := range players {
		receipt, found, err := player.main.server.Store.ActivityAwardReceipt(ctx, t.Name(), snapshot.Pending[0].ID, player.character.ID)
		if err != nil || found != (player == guest) {
			t.Fatal("combat XP was not scoped to its source", player.account.DisplayName, found, err)
		}
		if found && (len(receipt.Progressions) != 2 || receipt.Progressions[0].Amount != 20 || receipt.Progressions[1].Amount != 20) {
			t.Fatal("duplicate personal XP changed the source award", receipt)
		}
	}
	itemOwners := map[uint64]string{}
	for _, player := range players {
		receipt, found, err := player.main.server.Store.ActivityAwardReceipt(ctx, t.Name(), "mission-complete", player.character.ID)
		if err != nil || !found || len(receipt.Items) != 2 {
			t.Fatal("missing own completion items", player.account.DisplayName, receipt, found, err)
		}
		for _, item := range receipt.Items {
			key, err := parseHexUint64(item.RuntimeKeyHex)
			if err != nil || item.CharacterID != player.character.ID || item.OwnerAccountID != player.account.ID || itemOwners[key] != "" {
				t.Fatal("shared instance collided or leaked reward ownership", item, err)
			}
			itemOwners[key] = player.character.ID
		}
		board := player.primary.selectedCore.MissionAuthority[player.primary.selectedCore.scoreboardSensorKey()].(ActivityScoreboard)
		if board.Players == nil || len(*board.Players) != 2 {
			t.Fatal("Results omitted a participating character", player.account.DisplayName, board.Players)
		}
		for index, row := range *board.Players {
			if row.CharacterKey == nil || row.Statistics == nil {
				t.Fatal("Results lost keyed personal statistics", row)
			}
			expectedPlayer := player
			if index == 1 {
				expectedPlayer = host
				if player == host {
					expectedPlayer = guest
				}
				if row.Rewards != nil {
					t.Fatal("peer scoreboard exposed private reward item identities")
				}
			} else if row.Rewards == nil || len(*row.Rewards) != 2 {
				t.Fatal("own Results lost its committed reward items")
			}
			expectedKey, err := parseHexUint64(expectedPlayer.character.RuntimeKeyHex)
			if err != nil || *row.CharacterKey != expectedKey {
				t.Fatal("Results attached a participant's counters to the wrong character", row.CharacterKey, err)
			}
			want := statistics[expectedPlayer.activity.owner].(missionStats)
			values := *row.Statistics
			if *values[0] != float32(want.Kills) || *values[18] != float32(want.Precision) || *values[20] != float32(want.Deaths) {
				t.Fatal("Results copied aggregate counters to a participant", player.account.DisplayName, index, values)
			}
		}
	}
	mu.Lock()
	defer mu.Unlock()
	for _, player := range players {
		seen := map[uint64]bool{}
		for _, message := range player.messages {
			if message.msgID != MsgResourceList {
				continue
			}
			list, err := ParseResourceListPayload(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			for _, parent := range list.Parents {
				for _, child := range parent.Children {
					if owner := itemOwners[child.Key]; child.Token == runtimeItemChildToken && owner != "" {
						if owner != player.character.ID {
							t.Fatal("investment publication leaked another character's reward")
						}
						seen[child.Key] = true
					}
				}
			}
		}
		if len(seen) != 2 {
			t.Fatal("own committed rewards were not published", player.account.DisplayName, seen)
		}
		rewardBoards := 0
		for _, message := range player.activityMessages {
			response, err := ParseSelectedAccountResponse(message.payload)
			if err != nil || response.RowKind != SASensorAuthUpdate {
				continue
			}
			records, err := readInitialSensorRecords(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			record, found := records[player.primary.selectedCore.scoreboardSensorKey()]
			if !found {
				continue
			}
			board, _, err := parseActivityScoreboard(record)
			if err != nil {
				t.Fatal("invalid Results publication", err)
			}
			if board.Players == nil {
				continue // A sparse gameplay-clock sample carries no player vector.
			}
			for _, row := range *board.Players {
				if row.Rewards == nil || len(*row.Rewards) == 0 {
					continue
				}
				rewardBoards++
				if len(*board.Players) != 2 {
					t.Fatal("reward publication shrank the shared Results roster")
				}
				for _, reward := range *row.Rewards {
					if itemOwners[reward.State.Key] != player.character.ID {
						t.Fatal("Results publication exposed a peer's private reward key")
					}
				}
			}
		}
		if rewardBoards == 0 {
			t.Fatal("paired Results reward board was not published")
		}
	}
}

func TestMissionParticipantCombatSerialNamespacesKeepCharacterIdentity(t *testing.T) {
	t.Parallel()
	const serial = "00000001"
	var combatIDs, deathIDs []string
	for _, identity := range []SelectedAccountJoinIdentity{{AccountKey: 10, CharacterKey: 11}, {AccountKey: 20, CharacterKey: 21}} {
		activity := &activityInstance{}
		primary := &Session{activity: activity, restorationSocket: 1, resourceJoinGeneration: 1, serviceToken: [8]byte{1}}
		join := SelectedAccountJoin{CorrelationID: 7, ServiceToken: binary.BigEndian.Uint64(primary.serviceToken[:]), Identity: identity}
		primary.selectedCore = &selectedAccountCore{Published: true, Join: join, combatAdmissionIdentity: missionCombatAdmissionIdentity(join)}
		activity.sockets[0] = primary
		request := SelectedAccountRequest{ServiceToken: primary.serviceToken}
		combat, admitted := activity.missionCombatEventIdentity(primary, request, "death", serial)
		death, canonical := activity.missionDeathReceiptIdentity(serial)
		if !admitted || !canonical {
			t.Fatal("valid owned reporter lost its receipt namespace")
		}
		duplicate, _ := activity.missionDeathReceiptIdentity(serial)
		if duplicate != death {
			t.Fatal("repeated death changed its canonical personal receipt")
		}
		combatIDs, deathIDs = append(combatIDs, combat), append(deathIDs, death)
	}
	if combatIDs[0] == combatIDs[1] || deathIDs[0] == deathIDs[1] {
		t.Fatal("two admitted characters collided on the same native combat serial")
	}
}

func TestMissionParticipantProgressionRejectsChangedCharacterAndRetirement(t *testing.T) {
	t.Parallel()
	store, account, character := newQuestMutationTestStore(t, t.Context())
	activity := &activityInstance{owner: account.ID + "/" + character.ID}
	main := &Session{role: "main", server: &Server{Store: store}, activity: activity}
	if err := activity.validateMissionInvestment(t.Context(), main); err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(t.Context(), db.CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SelectCharacter(t.Context(), created.Character.ID); err != nil {
		t.Fatal(err)
	}
	if err := activity.validateMissionInvestment(t.Context(), main); err == nil {
		t.Fatal("an old mission adopted a newly selected character")
	}
	if err := store.SelectCharacter(t.Context(), character.ID); err != nil {
		t.Fatal(err)
	}
	activity.retired = true
	if err := activity.validateMissionInvestment(t.Context(), main); err == nil {
		t.Fatal("retired mission retained private progression authority")
	}
}
