package bap

import (
	"bytes"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestOrbisPublicPeerCacheMergesNativeCompactAndWorldRows(t *testing.T) {
	session := &Session{role: "main", server: &Server{SharedTower: true, clientBuild: bapwire.ClientBuildOrbis56578}}
	const accountKey, characterKey = 11, 12
	observe := func(flags byte, sequence uint32, compact, world ResourceChild) error {
		t.Helper()
		list := ResourceList{Parents: []ResourceParent{
			{Type: ResourceParentCompactActivity, Key: accountKey, Flags: flags, Sequence: sequence, Children: []ResourceChild{compact}},
			{Type: ResourceParentWorld, Key: accountKey, Flags: flags, Sequence: sequence, Children: []ResourceChild{world}},
		}}
		payload, err := list.MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		return session.observePublicResources(payload)
	}
	// 56578 inserts a short at native offset 0x0a ahead of the class. Use a
	// nonzero value to catch a merge that reads or rewrites the legacy layout.
	var full SchemaBitWriter
	full.WriteBit(true)
	full.WriteUint(characterKey, 64)
	full.WriteBit(true)
	full.WriteUint(0x8000, 16)
	full.WriteBit(true)
	full.WriteUint(0x8055, 16)
	full.WriteBit(true)
	full.WriteUint(0x82, 8)
	full.WriteBit(false)
	full.WriteBit(false)
	worldBody, err := (bapwire.SchemaRecord{Schema: bapwire.SchemaWorldCharacter, Fields: bapwire.SchemaFields{0: {Scalar: characterKey}}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	compact := ResourceChild{Token: 0x0444d2d9, Key: characterKey, Body: full.Bytes()}
	world := ResourceChild{Token: 0x67d97fc4, Key: characterKey, Body: worldBody}
	if err := observe(1, 0, compact, world); err != nil {
		t.Fatal(err)
	}
	compact, err = publicCompactChild(bapwire.ClientBuildOrbis56578, characterKey, resourcePointer(int16(164)), nil)
	if err != nil {
		t.Fatal(err)
	}
	world.Body = []byte{0} // All five native world fields are absent.
	if err := observe(0, 1, compact, world); err != nil {
		t.Fatal(err)
	}
	page := session.publicResources[publicResourceKey{ResourceParentCompactActivity, accountKey}]
	fields := orbisInvestmentSpans(t, page.Children[0].Body, schemaPublicCompactActivity)
	if page.Sequence != 1 || len(fields) != 6 || fields[0].Value != characterKey || fields[1].Value != 0x80a4 ||
		fields[2].Value != 0x8055 || fields[3].Value != 0x82 || fields[4].Present || fields[5].Present {
		t.Fatalf("native compact merge lost state: sequence=%d fields=%+v", page.Sequence, fields)
	}
	page = session.publicResources[publicResourceKey{ResourceParentWorld, accountKey}]
	if page.Sequence != 1 || !bytes.Equal(page.Children[0].Body, worldBody) {
		t.Fatalf("native world merge lost state: %+v", page)
	}
}

func TestPublicPeerCacheRejectsCompactTokenFromAnotherBuild(t *testing.T) {
	tests := []struct {
		name  string
		build bapwire.ClientBuild
		token uint32
	}{
		{"Orbis token on PS3", bapwire.ClientBuildPS3, orbisCompactChecksum},
		{"PS3 token on Orbis", bapwire.ClientBuildOrbis56578, BAP7BTokenCompactActivity},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			key := publicResourceKey{Type: ResourceParentCompactActivity, Account: 11}
			row := ResourceChild{Token: test.token, Key: 12, Body: []byte{0}}
			cached := ResourceParent{Type: key.Type, Key: key.Account, Sequence: 3, Children: []ResourceChild{row}}
			session := &Session{
				role: "main", server: &Server{SharedTower: true, clientBuild: test.build},
				publicResources: map[publicResourceKey]ResourceParent{key: cached},
			}
			delta := ResourceParent{Type: key.Type, Key: key.Account, Sequence: 4, Children: []ResourceChild{row}}
			payload, err := (ResourceList{Parents: []ResourceParent{delta}}).MarshalPayload()
			if err != nil {
				t.Fatal(err)
			}
			if err := session.observePublicResources(payload); err == nil || !strings.Contains(err.Error(), "unknown public resource token") {
				t.Fatalf("wrong build token returned %v", err)
			}
			if got := session.publicResources[key].Sequence; got != cached.Sequence {
				t.Fatalf("wrong-build update moved the cache to sequence %d", got)
			}
		})
	}
}

func TestOrbisPublicPeerPublishesNativeCompactDelta(t *testing.T) {
	const accountKey, characterKey = 11, 12
	build := bapwire.ClientBuildOrbis56578
	subscriber := &Session{
		id: "subscriber", server: &Server{clientBuild: build}, outbound: make(chan outboundBatch, 1),
		publicPeerSubscriptions: compactSubscriptions{{ResourceParentCompactActivity, accountKey}: {characterKey: characterKey, activityIndex: 164}},
		resourceSequences:       map[publicResourceKey]uint32{{ResourceParentCompactActivity, accountKey}: 3},
	}
	subject := &Session{server: &Server{clientBuild: build}}
	if err := subscriber.sendPublicCompactUpdateLocked(t.Context(), subject, accountKey, characterKey, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case batch := <-subscriber.outbound:
		message := batch.messages[0]
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		page := list.Parents[0]
		child := page.Children[0]
		if !message.publicPeerResource || page.Key != accountKey || page.Sequence != 3 || child.Key != characterKey || child.Token != 0x0444d2d9 {
			t.Fatalf("incorrect Orbis public compact publication: %+v", page)
		}
		fields := orbisInvestmentSpans(t, child.Body, schemaPublicCompactActivity)
		if !fields[1].Present || fields[1].Value != 0x7fff || fields[2].Present || fields[3].Present || fields[4].Present || fields[5].Present {
			t.Fatalf("incorrect Orbis return-to-orbit delta: %+v", fields)
		}
	default:
		t.Fatal("no Orbis public compact delta")
	}
}
