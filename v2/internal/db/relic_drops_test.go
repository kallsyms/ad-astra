package db

import (
	"fmt"
	"testing"
)

func TestDvalinPersonalDropsRespectOriginalOwnershipAndReturnOrder(t *testing.T) {
	store, account, cid, _, source, _ := questLootFixture(t, false)
	request := source
	// Exercise the real personal-kill transaction until a production roll wins.
	// No injectable drop multiplier or alternate mutation path exists.
	var first string
	var winning QuestCombatFactRequest
	for serial := int32(1); serial <= 1000; serial++ {
		request.SourceSerial = serial
		request.EventID = fmt.Sprint("dvalin/", serial)
		result, _, err := store.RecordQuestPersonalKill(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.GrantedKeys) == 0 {
			continue
		}
		if len(result.GrantedKeys) != 1 {
			t.Fatal("one kill granted multiple relics", result)
		}
		first = result.GrantedKeys[0]
		winning = request
		break
	}
	if first == "" {
		t.Fatal("bounded source set had no relic drop")
	}
	item, err := store.ItemByRuntimeKey(t.Context(), first)
	if err != nil || item.RawBAPKind != 37353 {
		t.Fatal("first drop was not FR002", item, err)
	}
	// Another request alias for the native occurrence cannot reroll it.
	winning.EventID = "other-service-alias"
	result, _, err := store.RecordQuestPersonalKill(t.Context(), winning)
	if err != nil || len(result.GrantedKeys) != 0 {
		t.Fatal("native kill alias duplicated item", result, err)
	}
	for serial := int32(1001); serial <= 1200; serial++ {
		request.SourceSerial = serial
		request.EventID = fmt.Sprint("held/", serial)
		result, _, err := store.RecordQuestPersonalKill(t.Context(), request)
		if err != nil || len(result.GrantedKeys) != 0 {
			t.Fatal("second relic while first held", result, err)
		}
	}
	_, _, err = store.ApplyQuestVendorActionRequest(t.Context(), QuestVendorActionRequest{AccountID: account, CharacterID: cid, RequestID: "return-first", Vendor: 25, Event: 16, Sale: 240})
	if err != nil {
		t.Fatal(err)
	}
	winning.EventID = "old-kill-after-return"
	result, _, err = store.RecordQuestPersonalKill(t.Context(), winning)
	if err != nil || len(result.GrantedKeys) != 0 {
		t.Fatal("old kill awarded next relic", result, err)
	}
	for serial := int32(1201); serial <= 2200; serial++ {
		request.SourceSerial = serial
		request.EventID = fmt.Sprint("next/", serial)
		result, _, err := store.RecordQuestPersonalKill(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.GrantedKeys) == 0 {
			continue
		}
		item, err := store.ItemByRuntimeKey(t.Context(), result.GrantedKeys[0])
		if err != nil || item.RawBAPKind != 37355 {
			t.Fatal("second drop was not FR001", item, err)
		}
		return
	}
	t.Fatal("bounded source set had no second drop")
}
