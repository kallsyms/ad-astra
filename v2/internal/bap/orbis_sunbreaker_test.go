package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisSunbreakerUsesOwnedXPAndPublishesActiveAbilityModifiers(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	store, account, char := newQuestMutationTestStore(t, ctx)
	store, err := store.WithClientBuild(bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	// The separately granted subclass is prepared inventory. All node
	// operations below pass through the ordinary main-connection handler.
	item, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: char.ID,
		PublicHash: 21395672, RawBAPKind: 37109, Bucket: "subclass", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: char.ID, ItemKey: item.RuntimeKeyHex}); err != nil {
		t.Fatal(err)
	}
	itemKey, err := parseHexUint64(item.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "orbis-sunbreaker", role: "main", outbound: make(chan outboundBatch, 2),
		server: &Server{Store: store, clientBuild: bapwire.ClientBuildOrbis56578}}
	if _, err := store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: main.id, AccountID: account.ID, CharacterID: char.ID, Kind: main.role}); err != nil {
		t.Fatal(err)
	}
	request := func(contextID uint32, token uint16, node int, allowed bool) outboundBatch {
		t.Helper()
		payload := make([]byte, 12)
		binary.BigEndian.PutUint16(payload, token)
		binary.BigEndian.PutUint64(payload[2:], itemKey)
		payload[10] = byte(128 + node)
		batch := runGeneratedMutationRequest(t, ctx, main, contextID, payload, nil)
		if !allowed {
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse {
				t.Fatal("ineligible selection published an item change", contextID, node)
			}
			assertGeneratedFailure(t, batch.messages[0].payload, token)
			return batch
		}
		select {
		case completion := <-main.outbound:
			if len(completion.messages) != 1 || completion.messages[0].msgID != MsgGeneratedResponse ||
				completion.messages[0].context != contextID || len(completion.messages[0].payload) != 9 ||
				binary.BigEndian.Uint16(completion.messages[0].payload[2:4]) != token {
				t.Fatal("successful selection lost its generated completion", contextID, node)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		return batch
	}
	assertWorld := func(batch outboundBatch, hammer, lift uint64) {
		t.Helper()
		foundItem, foundWorld := false, false
		for _, message := range batch.messages {
			if message.msgID != MsgResourceList {
				continue
			}
			list, err := ParseResourceListPayload(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			for _, parent := range list.Parents {
				for _, child := range parent.Children {
					if parent.Type == ResourceParentInvestment && child.Token == orbisItemChecksum && child.Key == itemKey {
						fields := orbisInvestmentSpans(t, child.Body, 0x80801732)
						talents := fields[5].Children
						if !fields[5].Present || fields[3].Value != uint64(uint16(4324)^0x8000) ||
							talents[0].Children[3].Value != uint64(uint16(110)^0x8000) || talents[2].Value != uint64(uint16(889)^0x8000) {
							t.Fatal("Sunbreaker item resource omitted the qualified native item, grid or progression")
						}
						foundItem = true
					}
					if parent.Type != ResourceParentWorld || child.Token != orbisWorldCharacterChecksum {
						continue
					}
					build := orbisInvestmentSpans(t, child.Body, SchemaWorldCharacter)[3].Children
					for slot, ability := range build[4].Children {
						pattern := int8(uint8(ability.Children[0].Value) ^ 0x80)
						if want := [5]int8{27, 14, 7, 9, 13}; pattern != want[slot] {
							t.Fatalf("subclass pattern slot %d became %d, expected %d", slot, pattern, want[slot])
						}
						for index, hash := range ability.Children[1].Children {
							want := uint64(EmptyDefinitionHash)
							if index == 0 {
								switch {
								case slot == 1 && hammer != 0:
									want = hammer
								case slot == 3 && lift != 0:
									want = lift
								}
							}
							if hash.Value != want {
								t.Fatalf("subclass modifier at slot %d, index %d was %08x, expected %08x", slot, index, hash.Value, want)
							}
						}
					}
					foundWorld = true
				}
			}
		}
		if !foundItem || !foundWorld {
			t.Fatal("ordinary talent request omitted a native item or world resource", foundItem, foundWorld)
		}
	}
	const upgrade, switchNode = GeneratedTokenTalentNodeUpgrade, GeneratedTokenTalentNodeSwitch
	state, err := json.Marshal(map[string]string{"owner": account.ID + "/" + char.ID, "activity": "cosmodrome-patrol"})
	if err != nil {
		t.Fatal(err)
	}
	const instance = "sunbreaker-offline-award"
	if err := store.CommitGameState(ctx, instance, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := func(event string, xp int32) {
		t.Helper()
		receipt, applied, err := store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: instance,
			EventID: event, AccountID: account.ID, CharacterID: char.ID,
			Progressions: []db.ActivityProgressionAward{{Slot: investment.CharacterXPProgressions()[1].Slot, Amount: xp}}})
		if err != nil || !applied || receipt.SubclassXP == nil || receipt.SubclassXP.ItemKey != item.RuntimeKeyHex {
			t.Fatal("ordinary XP award failed to credit the equipped subclass", receipt, applied, err)
		}
	}
	request(1, upgrade, 11, false)
	award("before-lift-rank8", 23999)
	request(2, upgrade, 6, false)
	award("lift-rank8", 1)
	request(3, upgrade, 6, false) // Increased Height still requires base Lift.
	request(4, upgrade, 0, true)
	request(5, upgrade, 1, true)
	request(6, switchNode, 6, false) // The first variant is acquired by upgrade.
	request(7, upgrade, 6, true)     // No offer prerequisite on Increased Height.
	award("lift-rank19", 126000)
	request(8, switchNode, 5, false) // Increased Control requires the native offer.
	if _, _, err := store.RecordPlatformOffers(ctx, bapwire.ClientBuildOrbis56578, []uint32{0xe010000c}); err != nil {
		t.Fatal(err)
	}
	request(9, upgrade, 11, false) // The accepted offer does not grant talent XP.
	award("rank20", 24000)
	request(10, upgrade, 11, false) // XP and offer still require acquired Hammer.
	assertWorld(request(11, upgrade, 9, true), 0, 0x7f96b2d9)
	assertWorld(request(12, upgrade, 11, true), 0xa4bf3841, 0x7f96b2d9)
	request(13, upgrade, 5, false) // The other active Lift alternative needs a switch.
	assertWorld(request(14, switchNode, 5, true), 0xa4bf3841, 0xe28c7188)
	request(15, switchNode, 10, false) // Catapult has its own rank.
	request(16, switchNode, 12, false) // Scorched Earth has its own rank.
	award("rank24", 165000)
	request(17, upgrade, 12, false) // The other active Hammer alternative needs a switch.
	assertWorld(request(18, switchNode, 12, true), 0xd18a18c0, 0xe28c7188)
	assertWorld(request(19, switchNode, 10, true), 0xd18a18c0, 0x54993ffe)
	assertWorld(request(20, switchNode, 6, true), 0xd18a18c0, 0x7f96b2d9)
	assertWorld(request(12, upgrade, 11, true), 0xd18a18c0, 0x7f96b2d9) // Replay current state.
	current, err := store.ItemTalents(ctx, item.ID)
	if err != nil || current.Nodes[0] != 1 || current.Nodes[5] != 0 || current.Nodes[6] != 1 || current.Nodes[10] != 0 ||
		current.Nodes[9] != 1 || current.Nodes[11] != 0 || current.Nodes[12] != 1 || current.XP[0] != 339000 {
		t.Fatal("scoped ordinary selection lost progression or exclusivity", current, err)
	}
	award("level40", 7000)
	assertPreparedOrbisTitanLoadout(t, ctx, store, char.ID)
}

func assertPreparedOrbisTitanLoadout(t *testing.T, ctx context.Context, store *db.Store, character string) {
	t.Helper()
	var keys []string
	for _, name := range []string{"roi-hunter-gear-fixture-source.json", "roi-titan-gear-fixture-source.json"} {
		data, err := os.ReadFile("../../../progress_logs/ps4-port/" + name)
		if err != nil {
			t.Fatal(err)
		}
		var source struct {
			Items []struct {
				Bucket string `json:"bucket"`
				Hash   uint32 `json:"public_hash"`
				Class  int    `json:"class_type"`
				Recipe struct {
					Level   int32 `json:"level"`
					Minimum int   `json:"minQuality"`
					Maximum int   `json:"maxQuality"`
				} `json:"source_recipe"`
				Stat struct {
					Minimum int32 `json:"minimum"`
					Maximum int32 `json:"maximum"`
				} `json:"source_computed_primary_stat"`
			} `json:"items"`
		}
		if err := json.Unmarshal(data, &source); err != nil {
			t.Fatal(err)
		}
		for _, row := range source.Items {
			if row.Class != 0 && row.Class != 3 {
				continue
			}
			definition, ok := investment.APIItemByHash(row.Hash)
			if !ok || definition.ClassType != row.Class || investment.BucketName(definition.BucketHash) != row.Bucket {
				t.Fatal("fixture item does not match independent class and slot", row.Hash)
			}
			minimum, minKnown := investment.OrbisItemPrimaryStat(row.Hash, int(row.Recipe.Level), row.Recipe.Minimum)
			maximum, maxKnown := investment.OrbisItemPrimaryStat(row.Hash, int(row.Recipe.Level), row.Recipe.Maximum)
			power, known := investment.OrbisItemPrimaryStat(row.Hash, int(row.Recipe.Level), 100)
			if !minKnown || !maxKnown || minimum != row.Stat.Minimum || maximum != row.Stat.Maximum || !known || power != 400 {
				t.Fatal("native primary-stat computation disagrees with source", row.Hash, minimum, maximum, power)
			}
			item, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: character, PublicHash: int64(row.Hash),
				RawBAPKind: int(definition.RawKind), Bucket: row.Bucket, Container: "backpack", PowerLevel: int(power), StackCount: 1,
				NativeCreation: &investment.ItemCreationParameters{ItemLevel: row.Recipe.Level, RequiredLevel: 40, QualityLevel: 100}})
			if err != nil {
				t.Fatal(err)
			}
			keys = append(keys, item.RuntimeKeyHex)
		}
	}
	if len(keys) != 10 {
		t.Fatal("expected ten prepared Light-bearing equipment slots", len(keys))
	}
	if err := store.APIMutate(ctx, db.APIMutation{Action: "EquipItems", CharacterID: character, ItemKeys: keys}); err != nil {
		t.Fatal(err)
	}
	current, err := store.Character(ctx, character)
	if err != nil || current.Level != 40 || current.Light != 400 {
		t.Fatal("ordinary equip did not reach the expected level and Light", current.Level, current.Light, err)
	}
	world, err := worldCharacterForBuild(ctx, store, character, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	build := orbisInvestmentSpans(t, world.Body, SchemaWorldCharacter)[3].Children
	if build[3].Value != uint64(math.Float32bits(400)) || build[12].Children[0].Children[1].Value != uint64(uint32(400)^0x80000000) {
		t.Fatal("native world Light differs from the current ordinary equipment")
	}
	for _, row := range []struct {
		bucket      string
		index       int16
		arrangement int16
	}{
		{"helmet", 3952, 3001}, {"gauntlets", 3949, 2995}, {"chest", 3950, 2997},
		{"legs", 3953, 3003}, {"class_item", 3951, 2999},
	} {
		fields := build[6].Children[rosterEquipmentSlots[row.bucket]].Children
		if int16(uint16(fields[1].Value)^0x8000) != row.index || int16(uint16(fields[3].Value)^0x8000) != row.arrangement || !fields[3].Present {
			t.Fatal("equipped native Titan item lost its index or arrangement", row.bucket)
		}
	}
}
