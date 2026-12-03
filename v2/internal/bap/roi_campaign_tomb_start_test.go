package bap

import "testing"

func TestROITombAuxiliaryPreloadsLordsWatch(t *testing.T) {
	const lordsWatchSlice = 8
	chapter := roiTombChapter()
	scene, err := destinationPackageScene(chapter.Catalog, lordsWatchSlice)
	if err != nil || scene.Public == nil || !*scene.Public || scene.StateHash != "b121fab4" {
		t.Fatalf("Tomb's installed opening is not public Lords' Watch: %v", err)
	}
	main, primary, _ := roiFilmTrial(t, chapter.Selection)
	world, join := admitGeneratedMissionForTest(t, main, "tomb-auxiliary", chapter.Selection)
	world.lifetime, world.outbound = primary.lifetime, make(chan outboundBatch, 8)
	core := world.selectedCore
	if core.Role != SelectedAccountCurrentWorldStream || core.Catalog != chapter.Catalog {
		t.Fatal("Lords' Watch leased world admission has no installed scene catalog")
	}
	// The normal Director launch sends an auxiliary C15 with Requested only.
	// Current follows native initial scene loading, so requiring it here stalls
	// the first spawn. The request hash is the empty insertion group.
	var body SchemaBitWriter
	body.WriteBit(true)
	writeWorldDelta(&body, worldAuthority{
		Requested: &worldReference{
			bubbleReference: bubbleReference{Ordinal: lordsWatchSlice, Index: lordsWatchSlice, Hash: EmptyDefinitionHash, Kind: 1},
			Peer:            &worldPeer{Role: 1},
		},
	})
	request := NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
	if _, err := runCinematicStoryRequest(t, world, request, false); err != nil {
		t.Fatal(err)
	}
	if core.AuxiliaryScene == nil || core.AuxiliaryScene.Index != lordsWatchSlice || core.ClientSceneInitialized {
		t.Fatal("auxiliary Requested did not preload the authored public scene before Current")
	}
	if main.missionInstance().sockets[0] != primary || world.activity != nil {
		t.Fatal("ambient opening took over primary story authority")
	}
}
