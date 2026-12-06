package bap

import (
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisVaultMembershipAndEquipOnFreshAccount(t *testing.T) {
	ctx := t.Context()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "orbis.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "vault-test", "player", "Player")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := owner.CreateCharacter(ctx, db.CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	if values, err := investment.OrbisCharacterNativeValues(created.Character.ProgressionJSON); err != nil || values == nil {
		t.Fatal("new account character lacks native defaults", err)
	}
	const key = 0x6000001ad457b334
	item, err := owner.GrantItem(ctx, db.GrantItemInput{CharacterID: created.Character.ID,
		RuntimeKeyHex: "6000001ad457b334", PublicHash: 3275294462, RawBAPKind: 0x936d,
		Bucket: "primary", Container: "backpack", StackCount: 1, PowerLevel: 400, Locked: true,
		NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}})
	if err != nil {
		t.Fatal(err)
	}
	main := &Session{role: "main", server: &Server{Store: owner, clientBuild: bapwire.ClientBuildOrbis56578}, outbound: make(chan outboundBatch, 2)}
	send := func(encoded string) outboundBatch {
		t.Helper()
		request, err := hex.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		return runGeneratedMutationRequest(t, ctx, main, 23, request, nil)
	}
	deposit := "01959a826000001ad457b33493648000000100"
	take := "01959a986000001ad457b33493648000000100"
	check := func(payload []byte, vaulted bool) {
		t.Helper()
		list, err := ParseResourceListPayload(payload)
		if err != nil {
			t.Fatal(err)
		}
		accountRows, itemRows := 0, 0
		for _, child := range list.Parents[0].Children {
			switch child.Token {
			case orbisAccountChecksum:
				accountRows++
				fields := orbisInvestmentSpans(t, child.Body, SchemaAccountInvestment)
				if !fields[6].Present {
					t.Fatal("missing native account inventory")
				}
				entry := fields[6].Children[1].Children[200].Children
				if vaulted {
					if entry[1].Value != key || entry[0].Value != 0x9364 || entry[2].Value != 0x80000001 || entry[4].Value != 0x80000001 {
						t.Fatal("wrong native weapon vault slot, definition, count or lock", entry)
					}
				} else if entry[1].Value != 0 || entry[0].Value != 0x7fff {
					t.Fatal("withdrawal left a stale shared vault reference", entry)
				}
			case orbisItemChecksum:
				if child.Key == key {
					itemRows++
					if fields := orbisInvestmentSpans(t, child.Body, 0x80801732); fields[3].Value != 0x9364 {
						t.Fatal("shared item and membership used different definitions")
					}
				}
			}
		}
		if accountRows != 1 || itemRows != 1 {
			t.Fatalf("got %d account and %d matching item rows", accountRows, itemRows)
		}
	}
	projected := func(batch outboundBatch) []byte {
		t.Helper()
		if batch.done == nil {
			t.Fatal("inventory mutation did not publish")
		}
		if completion := <-main.outbound; completion.messages[0].msgID != MsgGeneratedResponse {
			t.Fatal("missing generated completion")
		}
		return batch.messages[len(batch.messages)-1].payload
	}
	check(projected(send(deposit)), true)
	retry := send(deposit)
	assertGeneratedFailure(t, retry.messages[0].payload, GeneratedTokenVaultTransfer)
	bootstrap, err := accountInvestmentForBuild(ctx, root, account, 0, 3, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	check(bootstrap, true)
	check(projected(send(take)), false)
	check(projected(send("01936000001ad457b33400")), false)
	equipped, err := owner.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
	if err != nil || equipped.Container != "equipped" || equipped.PowerLevel != 400 {
		t.Fatal("equip lost the owned 400-power item", equipped, err)
	}
}
