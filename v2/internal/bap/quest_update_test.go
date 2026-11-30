package bap

import (
	"testing"
)

func TestKnownQuestKindByPublicHash(t *testing.T) {
	t.Parallel()
	def, ok := KnownQuestKindByPublicHash(0x311c2f0e)
	if !ok {
		t.Fatal("public hash 0x311c2f0e did not resolve")
	}
	if def.RawBAPKind != 0x98ba || def.TailSelector != 0x1b6b || def.SelectedSlot != 278 {
		t.Fatalf("definition = %+v", def)
	}
}

func TestKnownShowcaseQuestKinds(t *testing.T) {
	t.Parallel()
	for publicHash, want := range map[uint32]QuestKindDefinition{
		0x46a22710: {RawBAPKind: 0x98e6, TailSelector: 0x1d8b, SelectedSlot: 280},
		0xaaf54adb: {RawBAPKind: 0x98e5, TailSelector: 0x1d8b, SelectedSlot: 280},
		0x3b110443: {RawBAPKind: 0x980e, TailSelector: 0x0000, SelectedSlot: 284},
	} {
		got, ok := KnownQuestKindByPublicHash(publicHash)
		if !ok {
			t.Fatalf("showcase public hash %#x did not resolve", publicHash)
		}
		if got.RawBAPKind != want.RawBAPKind || got.TailSelector != want.TailSelector || got.SelectedSlot != want.SelectedSlot {
			t.Fatalf("showcase public hash %#x definition = %+v, want %+v", publicHash, got, want)
		}
	}
}
