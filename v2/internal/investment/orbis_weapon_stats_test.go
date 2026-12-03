package investment

import "testing"

func TestOrbisWeaponStatsKeepInstalledRawPairsAndOwnedAttackSeparate(t *testing.T) {
	for _, row := range []struct {
		hash uint32
		kind uint16
	}{{1475134443, 0x93f1}, {1703777169, 0x9498}, {602786655, 0x949d}} {
		got, qualified := OrbisWeaponStats(row.hash, 300)
		if !qualified {
			t.Fatal("installed native weapon lost its source join", row.hash)
		}
		// The coherent retained legacy raw table is an independent fixture.
		// The installed native exporter compares all pairs and all36 stat IDs.
		want := BaseWeaponStats(row.kind, 300)
		if len(got) != len(want) || len(got) != 12 {
			t.Fatal("native vector extent differs", got, want)
		}
		for index, value := range want {
			if got[index] != value || value.Index == NativeStatLight {
				t.Fatal("native base pair or owned Attack differs", got, want)
			}
		}
		got[0].Value = 999
		fresh, _ := OrbisWeaponStats(row.hash, 400)
		for _, stat := range fresh {
			if stat.Value == 999 || stat.Index == NativeStatAttack && stat.Value != 400 {
				t.Fatal("a caller changed the source vector or Attack was retained")
			}
		}
	}
	for _, input := range []struct {
		hash   uint32
		attack int32
	}{{1475134443, -1}, {2455559914, 300}, {0x93f1, 300}} {
		if _, qualified := OrbisWeaponStats(input.hash, input.attack); qualified {
			t.Fatal("unqualified public identity or invalid Attack accepted", input)
		}
	}
}
