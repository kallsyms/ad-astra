package bap

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type nativeAmbientInput struct {
	Direction  string `json:"direction"`
	Connection int    `json:"conn_index"`
	Order      int    `json:"frame_order"`
	ID         uint16 `json:"id"`
	Context    uint32 `json:"context"`
	Payload    string `json:"payload_hex"`
}

func capturedAmbientInputs(t *testing.T) []nativeAmbientInput {
	t.Helper()
	const path = "../../../testdata/research/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/native2-connection-inputs.jsonl"
	data, err := os.ReadFile(path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "b63f50f26ad8ffa8166aed685af8a6de5717d61b80fad55f104b94d301c24052" {
		t.Fatal("actual native connection journal changed", err)
	}
	var inputs []nativeAmbientInput
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 65536), 16<<20)
	for scanner.Scan() {
		var input nativeAmbientInput
		if err := json.Unmarshal(scanner.Bytes(), &input); err != nil {
			t.Fatal(err)
		}
		inputs = append(inputs, input)
	}
	if err := scanner.Err(); err != nil || len(inputs) != 1215 {
		t.Fatal("incomplete native C03/C15/C06 through actual kill journal", err)
	}
	return inputs
}

func resourcePublicationMetadata(list ResourceList) []string {
	var result []string
	for _, parent := range list.Parents {
		result = append(result, fmt.Sprintf("parent type=%v key=%016x children=%d", parent.Type, parent.Key, len(parent.Children)))
		for index, child := range parent.Children {
			if index == 6 {
				result = append(result, "remaining children omitted")
				break
			}
			result = append(result, fmt.Sprintf("child token=%08x key=%016x bytes=%d", child.Token, child.Key, len(child.Body)))
		}
	}
	return result
}

func TestQuestActualAmbientConnectionDispatchAndPickup(t *testing.T) {
	inputs := capturedAmbientInputs(t)
	for _, name := range []string{"current", "current delayed publication", "foreign account", "stale generation", "uninitialized", "withdrawn", "other current", "primary disconnected", "acquired after kill"} {
		t.Run(name, func(t *testing.T) {
			current := name == "current" || name == "current delayed publication"
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			store := main.server.Store
			account, character, err := main.accountProjectionState(ctx)
			if err != nil {
				t.Fatal(err)
			}
			// Explicit starting fixture. Keep every captured packet and C03 identity
			// unchanged; only this disposable DB's identities/quest are normalized.
			account.ParentKeyHex, character.RuntimeKeyHex = "400000000abad13f", "2000000011f35ec8"
			if _, err := store.DB().ExecContext(ctx, `UPDATE accounts SET parent_key_hex=? WHERE id=?`, account.ParentKeyHex, account.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := store.DB().ExecContext(ctx, `UPDATE characters SET runtime_key_hex=?,level=40 WHERE id=?`, character.RuntimeKeyHex, character.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"guardian_intro": false}); err != nil {
				t.Fatal(err)
			}
			const quest = "60000019f99998ce"
			if name != "acquired after kill" {
				grantKnownBAPQuest(t, store, account, character, 39118, quest)
			}
			// This fixture measures physical Scattered Pack allocations. A held
			// Dvalin relic legitimately prevents a second relic drop, so the
			// production one-percent roll cannot add an unrelated inventory grant
			// to one of the two allocation-only reports under assertion.
			relic, known := investment.APIItemByRawKind(37353)
			if !known {
				t.Fatal("installed Dvalin relic fixture unavailable")
			}
			if _, err := store.GrantItem(ctx, db.GrantItemInput{
				OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: "60000019f99991e9",
				RawBAPKind: int(relic.RawKind), PublicHash: int64(relic.Hash), Name: relic.Name,
				Bucket: investment.BucketName(relic.BucketHash), Container: "backpack", StackCount: 1,
			}); err != nil {
				t.Fatal(err)
			}
			_, _ = main.resourceActivity.selectActivity(venusPatrolActivity)
			if err := main.selectMissionInstance(ctx, true, 1, venusPatrolActivity); err != nil {
				t.Fatal(err)
			}
			activity := main.activity
			if current {
				// This exact retained native receipt retired a resource absent from
				// the current login. A physical drop must not re-emit its tombstone.
				body, err := os.ReadFile("../../../testdata/research/rpcs3/analysis/20261014-scattered-pack-native-auxiliary-loot/native3-historical-claim.json")
				if err != nil {
					t.Fatal(err)
				}
				var claim db.QuestRewardClaim
				if err := json.Unmarshal(body, &claim); err != nil {
					t.Fatal(err)
				}
				if claim.StepHash != 80336626 || claim.RuntimeKeyHex != "60000019d757a51a" || !claim.NativeValuesUpdated {
					t.Fatal("actual historical retirement fixture changed", claim)
				}
				claim.CharacterID = character.ID
				body, _ = json.Marshal(claim)
				if _, err := store.DB().ExecContext(ctx, `INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES(?,?,?,?)`, character.ID, claim.StepHash, claim.RuntimeKeyHex, string(body)); err != nil {
					t.Fatal(err)
				}
			}
			var publishedMu sync.Mutex
			var published []outboundMessage
			var writers sync.WaitGroup
			type initialPublication struct {
				queued, written, release chan struct{}
			}
			startWriter := func(session *Session) initialPublication {
				t.Helper()
				if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: session.id, AccountID: account.ID, CharacterID: character.ID, Kind: session.role}); err != nil {
					t.Fatal(err)
				}
				session.outbound = make(chan outboundBatch, 64)
				session.conn, session.cryptoReady, session.crypto = &missionLevelWriteConn{}, true, newSessionCryptoFromPlaintext(sessionPlaintext())
				initial := initialPublication{make(chan struct{}), make(chan struct{}), make(chan struct{})}
				var queuedOnce, writtenOnce sync.Once
				writers.Add(1)
				go func() {
					defer writers.Done()
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-session.outbound:
							initialBatch := false
							for _, message := range batch.messages {
								if receipt := message.selectedPublication; receipt != nil && receipt.prepared != nil && receipt.prepared.initial {
									initialBatch = true
									break
								}
							}
							if initialBatch && name == "current delayed publication" {
								queuedOnce.Do(func() { close(initial.queued) })
								select {
								case <-ctx.Done():
									return
								case <-initial.release:
								}
							}
							if session == main {
								publishedMu.Lock()
								published = append(published, batch.messages...)
								publishedMu.Unlock()
							}
							err := session.writeMessages(batch.messages)
							if batch.done != nil {
								batch.done <- err
							}
							if err != nil {
								t.Error("native publication write failed", err)
								return
							}
							if initialBatch {
								writtenOnce.Do(func() { close(initial.written) })
							}
						}
					}
				}()
				return initial
			}
			startWriter(main)
			defer func() { cancel(); writers.Wait() }()
			sessions := map[int]*Session{}
			initialPublications := map[int]initialPublication{}
			var kills []Plaintext
			var earlierFacts int
			for _, input := range inputs {
				payload, err := hex.DecodeString(input.Payload)
				if err != nil {
					t.Fatal(err)
				}
				if input.Connection == 0 {
					request, err := ParseDirectorActivityRequest(payload)
					if err == nil && request.Subtype == DirectorActivitySubtypePeerSetup {
						main.noteDirectorPeerSetup(request)
					}
					continue
				}
				request, err := ParseSelectedAccountRequest(payload)
				if err != nil {
					t.Fatal(err)
				}
				session := sessions[input.Connection]
				if request.Kind == SAJoinRequest {
					main.activityServiceEntropy = bytes.NewReader(request.ServiceToken[:])
					session = &Session{id: fmt.Sprintf("native-connection-%d", input.Connection), role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID, lifetime: ctx}
					main.server.Registry.register(session)
					if err := session.issueActivityServiceLease(nil); err != nil {
						t.Fatal(err)
					}
					initialPublications[input.Connection] = startWriter(session)
					sessions[input.Connection] = session
				}
				if session == nil {
					t.Fatal("native request preceded C03", input.Order)
				}
				if input.Order == 2501 {
					// Earlier personal kills can also freeze unrelated relic-drop
					// decisions. Measure only these two source reports, not the
					// entire character's history of quest and relic transactions.
					if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM quest_fact_receipts WHERE character_id=? AND event_id LIKE 'native-combat/%'`, character.ID).Scan(&earlierFacts); err != nil {
						t.Fatal(err)
					}
					publishedMu.Lock()
					published = nil
					publishedMu.Unlock()
					if session.activity != nil || session.restorationSocket != 0 || activity.sockets[1] != nil {
						t.Fatal("ambient source was made an authored mission owner")
					}
					session.mu.Lock()
					switch name {
					case "foreign account":
						session.selectedCore.Join.Identity.AccountKey++
					case "stale generation":
						session.resourceJoinGeneration++
					case "uninitialized":
						session.selectedCore.ClientSceneInitialized = false
					case "withdrawn":
						session.selectedCore.PeerWithdrawn = true
					case "other current":
						session.towerBubble.current.Index = 161
					case "primary disconnected":
						sessions[1].closed.Store(true)
					}
					session.mu.Unlock()
				}
				plain := Plaintext{ID: MsgSelectedAccountReq, Context: input.Context, Payload: payload}
				if err := session.handleSelectedAccount(ctx, plain); err != nil && (input.Order < 2501 || current || name == "acquired after kill") {
					t.Fatalf("actual native frame%d: %v", input.Order, err)
				}
				if input.Order == 2501 || input.Order == 2504 {
					kills = append(kills, plain)
				}
				if request.Kind == SAJoinRequest {
					session.mu.Lock()
					auxiliary := session.selectedCore != nil && session.selectedCore.Role == SelectedAccountCurrentWorldStream
					session.mu.Unlock()
					if auxiliary {
						initial := initialPublications[input.Connection]
						if name == "current delayed publication" {
							select {
							case <-initial.queued:
							case <-ctx.Done():
								t.Fatal("initial auxiliary publication was not queued", ctx.Err())
							}
							select {
							case <-initial.written:
								t.Fatal("blocked initial publication reported a completed write")
							default:
							}
							close(initial.release)
						}
						// Native packets after C03 must follow the actual initializer
						// write, not an assumed timer deadline. Otherwise earlier kill
						// 2500 can be rejected, moving its legitimate quest acquisition
						// into the two later allocation-only reports under assertion.
						select {
						case <-initial.written:
						case <-ctx.Done():
							t.Fatal("initial auxiliary publication was not written", ctx.Err())
						}
					}
				}
			}
			var facts, allocations int
			if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM quest_fact_receipts WHERE character_id=? AND event_id LIKE 'native-combat/%'`, character.ID).Scan(&facts); err != nil {
				t.Fatal(err)
			}
			facts -= earlierFacts
			if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM quest_loot_allocations WHERE character_id=?`, character.ID).Scan(&allocations); err != nil {
				t.Fatal(err)
			}
			if !current {
				wantFacts := 0
				if name == "acquired after kill" {
					wantFacts = 2
					grantKnownBAPQuest(t, store, account, character, 39118, quest)
					for _, kill := range kills {
						if err := sessions[2].handleSelectedAccount(ctx, kill); err != nil {
							t.Fatal(err)
						}
					}
					if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM quest_loot_allocations WHERE character_id=?`, character.ID).Scan(&allocations); err != nil {
						t.Fatal(err)
					}
				}
				if facts != wantFacts || allocations != 0 {
					t.Fatal("rejected source or earlier EMPTY decision acquired later loot", facts, allocations)
				}
				return
			}
			if facts != 2 || allocations != 2 {
				t.Fatal("actual ambient dispatch did not freeze two physical drops", facts, allocations)
			}
			publishedMu.Lock()
			lootMessages := append([]outboundMessage(nil), published...)
			publishedMu.Unlock()
			if len(lootMessages) != 2 {
				t.Fatal("two native kills did not publish exactly two physical allocation updates", len(lootMessages))
			}
			for _, message := range lootMessages {
				list, err := ParseResourceListPayload(message.payload)
				if message.msgID != MsgResourceList || err != nil || len(list.Parents) != 1 ||
					list.Parents[0].Type != ResourceParentInvestment || list.Parents[0].Key != 0x400000000abad13f ||
					len(list.Parents[0].Children) != 1 {
					t.Fatalf("physical allocation replayed unrelated inventory/history resources: message=%04x bytes=%d parents=%d metadata=%v parse_error=%v", message.msgID, len(message.payload), len(list.Parents), resourcePublicationMetadata(list), err)
				}
				child := list.Parents[0].Children[0]
				if child.Token != selectedCharacterSummaryChildToken || child.Key != 0x2000000011f35ec8 {
					t.Fatalf("physical allocation published a historical tombstone or foreign character: token=%08x key=%016x bytes=%d", child.Token, child.Key, len(child.Body))
				}
				spans, err := selectedFieldSpans(child.Body)
				if err != nil {
					t.Fatal(err)
				}
				for field, span := range spans {
					if span.Present != (field == 10) {
						t.Fatal("physical allocation changed unrelated selected state", field)
					}
				}
			}
			progress, _ := store.ListQuestProgress(ctx, character.ID)
			for _, step := range progress {
				if step.RuntimeKeyHex == quest && step.Values != [8]int32{} {
					t.Fatal("kill directly credited pickup", step)
				}
			}
			lifetime, valid := activity.currentQuestLootLifetime(0x2000000011f35ec8)
			state, err := store.ListQuestLootState(ctx, account.ID, character.ID, activity.id, lifetime)
			if !valid || err != nil || len(state.Slots) != 2 {
				t.Fatal("primary lifetime projection unavailable", state, err)
			}
			allocation := state.Slots[0]
			var pickup SchemaBitWriter
			pickup.WriteUint(uint64(GeneratedTokenLootPickup), 16)
			pickup.WriteUint(6, 4)
			pickup.WriteUint(uint64(uint32(allocation.SourceSerial)^0x80000000), 32)
			pickup.WriteUint(allocation.SourceCharacter, 64)
			pickup.WriteUint(uint64(uint32(allocation.AllocationID)^0x80000000), 32)
			for _, contextID := range []uint32{901, 902} {
				publishedMu.Lock()
				published = nil
				publishedMu.Unlock()
				if err := main.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: contextID, Payload: pickup.Bytes()}); err != nil {
					t.Fatal(err)
				}
				publishedMu.Lock()
				pickupMessages := append([]outboundMessage(nil), published...)
				publishedMu.Unlock()
				questPublished, slotDisabled, resourceUpdates := false, false, 0
				for _, message := range pickupMessages {
					if message.msgID != MsgResourceList {
						continue
					}
					resourceUpdates++
					list, err := ParseResourceListPayload(message.payload)
					if err != nil {
						t.Fatal(err)
					}
					for _, parent := range list.Parents {
						for _, child := range parent.Children {
							if child.Key == 0x60000019d757a51a && len(child.Body) == 0 {
								t.Fatal("native0259 replayed an unrelated historical retirement")
							}
							if child.Token == runtimeItemChildToken && child.Key == 0x60000019f99998ce {
								fields, err := scanSelectedSchemaState(newBubbleReader(child.Body), 0x80801732, -1, 0, true)
								if err != nil || len(fields) <= 6 || !fields[6].Present || len(fields[6].Children) != 8 {
									t.Fatal("native0259 omitted current quest objective slots", err)
								}
								var values [8]int32
								for index, field := range fields[6].Children {
									values[index] = int32(uint32(field.Value) ^ 0x80000000)
								}
								questPublished = values == [8]int32{4}
							}
							if child.Token == selectedCharacterSummaryChildToken {
								delta, err := decodeLootAllocationDelta(child.Body)
								if err != nil {
									t.Fatal(err)
								}
								for _, slot := range delta.Slots {
									slotDisabled = slotDisabled || slot.Slot == allocation.Slot && slot.RawKind == -1
								}
							}
						}
					}
				}
				if resourceUpdates != 1 || !questPublished || !slotDisabled {
					t.Fatal("native0259 omitted current quest credit or physical slot retirement", resourceUpdates, questPublished, slotDisabled)
				}
			}
			progress, err = store.ListQuestProgress(ctx, character.ID)
			credited := false
			for _, step := range progress {
				credited = credited || step.RuntimeKeyHex == quest && step.Values[0] == 4
			}
			if err != nil || !credited {
				t.Fatal("normal native0259 did not credit four once", progress, err)
			}
		})
	}
}
