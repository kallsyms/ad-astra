package bap

import "testing"

func TestPublicPeerCacheKeepsSnapshotAndSparseUpdates(t *testing.T) {
	s := &Session{role: "main", server: &Server{SharedTower: true}}
	put := func(parents ...ResourceParent) {
		t.Helper()
		payload, err := (ResourceList{Parents: parents}).MarshalPayload()
		if err != nil {
			t.Fatal(err)
		}
		s.observePublicResources(payload)
	}
	put(ResourceParent{Type: 0, Key: 11, Sequence: 5, Flags: 1, Children: []ResourceChild{{Token: 1, Key: 12, Body: []byte{1, 2}}}},
		ResourceParent{Type: 4, Key: 11, Flags: 1, Children: []ResourceChild{{Token: BAP7BTokenRuntimeItem, Key: 13, Body: []byte{9}}}})
	put(ResourceParent{Type: 0, Key: 11, Sequence: 6, Children: []ResourceChild{{Token: 1, Key: 12, Body: []byte{3}}}})
	p := s.publicResources[0]
	if len(s.publicResources) != 1 || p.Sequence != 6 || p.Flags != 1 || len(p.Children) != 2 || p.Children[0].Body[0] != 1 || p.Children[1].Body[0] != 3 {
		t.Fatal("lost base/delta order or leaked private page", s.publicResources)
	}
	put(ResourceParent{Type: 0, Key: 11, Sequence: 7, Flags: 1, Children: []ResourceChild{{Token: 1, Key: 14, Body: []byte{4}}}})
	p = s.publicResources[0]
	if len(p.Children) != 1 || p.Children[0].Key != 14 {
		t.Fatal("new full snapshot retained obsolete character")
	}
}
