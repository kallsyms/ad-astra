package investment

import "testing"

func TestROIStrikeItemsUsePublicIdentityAcrossBuilds(t *testing.T) {
	for _, source := range []struct {
		hash  uint32
		index int16
		name  string
	}{{614056762, 6465, "Skeleton Key"}, {1387145760, 6360, "Devil's Dawn"}, {149060560, 5947, "Anathema Cannon Mark"}} {
		definition, known := APIItemByHash(source.hash)
		index, installed := OrbisItemIndex(source.hash)
		if !known || !installed || definition.Name != source.name || index != source.index {
			t.Fatal("installed strike reward identity differs", source, definition, index)
		}
		if _, legacy := PS3ItemRawKind(source.hash); legacy {
			t.Fatal("native-only item borrowed a legacy compact index", source)
		}
		if reverse, known := APIItemByRawKind(definition.RawKind); !known || reverse.Hash != source.hash {
			t.Fatal("stable server item identity did not round trip")
		}
	}
	for _, class := range []string{"titan", "hunter", "warlock"} {
		for index := range 20 {
			reward, err := WretchedEyeHoardReward(string(rune('a'+index)), "guardian", class)
			if err != nil || reward.Hash != 1387145760 && reward.Hash != 149060560 && reward.Hash != 3872841536 {
				t.Fatal("Hoard admitted gear outside its documented exclusive pool", reward, err)
			}
			if reward.ClassType != 3 && reward.ClassType != map[string]int{"titan": 0, "hunter": 1, "warlock": 2}[class] {
				t.Fatal("preservation class filter selected incompatible armor", reward, class)
			}
		}
	}
}
