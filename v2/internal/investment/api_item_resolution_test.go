package investment

import "testing"

func TestAPIItemResolutionPrefersStoredPublicIdentity(t *testing.T) {
	var first, second APIItemDefinition
	for _, d := range loadAPIItems().byHash {
		if d.RawKind == 0 {
			continue
		}
		if first.Hash == 0 {
			first = d
		} else if d.Hash != first.Hash {
			second = d
			break
		}
	}
	if second.Hash == 0 {
		t.Fatal("need independent item definitions")
	}
	hash, definition, ok := ResolveAPIItem(first.Hash, second.RawKind)
	if !ok || hash != first.Hash || definition.Hash != first.Hash {
		t.Fatal("raw kind replaced stored identity")
	}
	fallback, known := APIItemByRawKind(second.RawKind)
	hash, definition, ok = ResolveAPIItem(0, second.RawKind)
	if !known || !ok || hash != fallback.Hash || definition.Hash != fallback.Hash {
		t.Fatal("missing identity did not resolve from raw kind")
	}
	unknown := uint32(0xffffffff)
	if _, exists := APIItemByHash(unknown); exists {
		t.Fatal("test requires unknown hash")
	}
	hash, _, ok = ResolveAPIItem(unknown, second.RawKind)
	if ok || hash != unknown {
		t.Fatal("unknown stored identity silently changed")
	}
}

func TestImportCatalogCoversInstalledOrbisItemsAndPreservesDurableIdentities(t *testing.T) {
	if count := len(orbisItemHashes()); count != 8609 {
		t.Fatalf("installed registry has %d entries", count)
	}
	for hash, index := range orbisItemIndices() {
		d, ok := APIItemByHash(hash)
		if !ok || d.Hash != hash {
			t.Fatalf("missing API definition for installed item %d", hash)
		}
		stored, ok := APIItemByRawKind(d.RawKind)
		if !ok || stored.Hash != hash {
			t.Fatalf("canonical kind %04x aliases %d as %d", d.RawKind, hash, stored.Hash)
		}
		native, ok := OrbisItemDefinition(0x8000 | uint16(index))
		if !ok || native.RawKind != d.RawKind || native.Hash != hash {
			t.Fatalf("native index %d and stored item %d disagree", index, hash)
		}
	}
	// Two public Gjallarhorn editions have the same name, but different
	// indices and talent grids. Previously authored cache keys keep their ID.
	for _, row := range []struct {
		hash, grid uint32
		name       string
		native     int16
		kind       uint16
	}{
		{1274330687, 2786088834, "Gjallarhorn", 2085, 34853},
		{3564229425, 1170904292, "Gjallarhorn", 6323, 0xc000 | 6323},
		{3742521821, 3742521821, "Outbreak Prime", 6304, 0xc000 | 6304},
		{3815757277, 0, "SIVA Cache Key", 6183, 0xa10f},
	} {
		d, ok := OrbisItemDefinition(0x8000 | uint16(row.native))
		if !ok || d.Hash != row.hash || d.Name != row.name || d.TalentGridHash != row.grid || d.RawKind != row.kind {
			t.Fatalf("wrong identity at native index %d: %+v", row.native, d)
		}
	}
}
