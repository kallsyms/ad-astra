package bap

import (
	"encoding/hex"
	"reflect"
	"testing"
)

// These complete native C06 bodies come from the frozen Citadel rev54 window.
// The initial g1 report (424), positive g1 report (434), fresh g2 seed (512),
// positive g2 report (534), and sparse terminal (1786) preserve their original
// framing and schema omissions. Only the outer authenticated service is new.
var publicPopulationLifetimeReports = map[int]string{
	// Frame 424; complete body SHA256 096ab138d6e230eba8570975396beb24c38147f885fc2bd43c71e556c1256789.
	424: "803cf1018480a00620258c0000000000000007cf1018480e006602100000001f3c4061202802287f92c60000000000000003e788" +
		"0c2407004701080000000f9e20309014012c04b18000000000000000f9e2030901c0134042000000035e4d227e050037012c6000" +
		"00000000000035e4d227e07003901080000000d793489f81400ec04b18000000000000000d793489f81c00f4042000000035e4d2" +
		"27e05003f0ff258c0000000000000006bc9a44fc0e008202100000001af26913f02804687f92c600000000000000035e4d227e07" +
		"008f01080000000d793489f814024404b18000000000000000d793489f81c024c042000000035e4d227e050095012c6000000000" +
		"00000035e4d227e07009701080000000d793489f814038c04b18000000000000000d793489f81c0394042000000035e4d227e050" +
		"0e70ff258c0000000000000006bc9a44fc0e01d202100000001af26913f028075809630000000000000001af26913f0380768084" +
		"00000006bc9a44fc0a02521fe4b18000000000000000d793489f81c04ac042000000035e4d227e050155012c6000000000000000" +
		"35e4d227e07015701080000000f9e2030902c003e0000000700000008000000200000000000000000f9e2030902c005600000007" +
		"0000000c000000800000000000000000f9e2030902c006e0000000700000012000004000000000000000000f9e20309014008e00" +
		"00000483fe4b380000000800000008000000000000000f9e203090240097020000000000000000020000000400000003e7880c24" +
		"050027800000011fe4b2800000008000000000000000f9e2030902400a7020000000000000000020000000400000003e7880c240" +
		"5002b800000011fe4b2800000008000000000000000f9e2030902400b7020000000000000000020000000400000003e7880c2405" +
		"002f0ff259c00000004000000040000000000000007cf1018480a006f000000023fc965000000010000000000000001f3c406120" +
		"4801ce040000000000000000040000000800000007cf1018480a0077000000023fc96700000001000000010000000000000001f3" +
		"c4061204801ee040000000000000000040000000800000007cf1018480a007f000000023fc965000000010000000000000001f3c" +
		"40612048020e040000000000000000040000000800000007cf1018480a00860258c0000000000000007cf1018480a009e0258c00" +
		"00000000000006bc9a44fc0a00661fe4b18000000000000000d793489f814010c04b18000000000000000d793489f814011404b1" +
		"8000000000000000d793489f814011c3fc965000000010000000000000001af26913f028024809630000000000000001af26913f" +
		"02802580965000000010000000000000001af26913f02802687f92ca0000000200000000000000035e4d227e05004f012ce00000" +
		"0020000000200000000000000035e4d227e050051012ce000000020000000200000000000000035e4d227e0500530ff258c00000" +
		"00000000006bc9a44fc0a00aa0258c0000000000000006bc9a44fc0a01120258c0000000000000006bc9a44fc0a01321fe4b1800" +
		"0000000000000d793489f814026c04b18000000000000000d793489f814027404b2800000008000000000000000d793489f81402" +
		"7c3fc9630000000000000001af26913f02805080965000000010000000000000001af26913f02805180965000000010000000000" +
		"000001af26913f02805287f92ce000000020000000200000000000000035e4d227e0500a7012ce00000002000000020000000000" +
		"0000035e4d227e0500a9012c600000000000000035e4d227e0500ab0ff258c0000000000000006bc9a44fc0a01be0258c0000000" +
		"000000006bc9a44fc0a01de0258c0000000000000006bc9a44fc0a01e21fe4b18000000000000000d793489f81403cc04b280000" +
		"0008000000000000000d793489f81403d404b18000000000000000d793489f81403dc3fc965000000010000000000000001af269" +
		"13f02807c80965000000010000000000000001af26913f02807d8096700000001000000010000000000000001af26913f02807e8" +
		"7f92ce000000020000000200000000000000035e4d227e0500ff012c600000000000000035e4d227e050101012c6000000000000" +
		"0003665c24280b000180000001c00000028000001000000000000000003665c24280b000780000001c0000001800000040000000" +
		"00000000030d5a95900b000380000001c000000200000008000000000000000030d5a95900b000980000001c0000004000000800" +
		"00000000000000039d12f3f2050001012c600000000000000039d12f3f20500030ff258c00000000000000073a25e7e40a000a02" +
		"58c00000000000000073a25e7e40a00260258c00000000000000073a25e7e40a002a1fe4b18000000000000000e744bcfc814005" +
		"c04b18000000000000000e744bcfc814009404b18000000000000000e744bcfc814009c3fc9630000000000000001ce8979f9028" +
		"014809630000000000000001ce8979f902801b809630000000000000001ce8979f902801c87f92c600000000000000039d12f3f2" +
		"05003b012c600000000000000039d12f3f2050049012c60000000000000003972b0f9c0500070ff258c00000000000000072e561" +
		"f380a00120258c00000000000000072e561f380a00160258c00000000000000072e561f380a001a1fe4b18000000000000000e5c" +
		"ac3e7014003c04b18000000000000000e5cac3e7014004404b18000000000000000e5cac3e7014004c3fc9630000000000000001" +
		"cb9587ce02800a809630000000000000001cb9587ce02800b809630000000000000001cb9587ce02800c87f92c60000000000000" +
		"003972b0f9c05001b012c60000000000000003972b0f9c05001d012c60000000000000003972b0f9c05001f0ff250000000040",
	// Frame 434; complete body SHA256 921b720751a6c0b75679ba91b67abad53789b684c8b766a1f8057e1108c4ca80.
	434: "003cf1018480a004e2109400000004f3c4061202801b80954100000000000006",
	// Frame 512; complete body SHA256 67c21900c0b5ff904eaccef7b7bbc5360ea27a77c8c098050d7a5ce5706318f9.
	512: "003d55e2dc43600030000000902393b8b921088000001000000008f9af6400860bc007fffffff00000003f3c4061202801184212" +
		"800000011e7880c2405002780000002204312bfe00000000000017cf1018480a00761144a00000003f9e2030901400fc22494000" +
		"000080",
	// Frame 534; complete body SHA256 d658a16ccdfa67b68a46e408f3a2bd559b4161ca6367fafbc1198f154521f384.
	534: "003cf1018480a004e208940000000600",
	// Frame 1786; complete body SHA256 7e4ff48a02026d878a0cdf2da18c656eb7e568cf5708b0740d3857b872ebe20a.
	1786: "003d55e2dc43600030000000902393b8b9296607c465144f40005972c789148f4001088000001000000008f9af6400860bc007ff" +
		"fffff00000004f3c40612028013881fe57280000000800000010000000af9e2030902400a6e08000000000000000000000000000" +
		"0006",
}

func publicPopulationLifetimeRequest(t *testing.T, session *Session, frame int) SelectedAccountRequest {
	t.Helper()
	body, err := hex.DecodeString(publicPopulationLifetimeReports[frame])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeStorySense(body); err != nil {
		t.Fatal("complete captured C06 no longer decodes", frame, err)
	}
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
}

func TestPublicPopulationMissionGenerationSurvivesNativeTerminal(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "same reporter"
		if replace {
			name = "replacement reporter"
		}
		t.Run(name, func(t *testing.T) {
			gateLordTestDefinition(t)
			main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
			main.outbound = make(chan outboundBatch, 8)
			startTriggerAdmissionWriter(t, main)
			if _, err := main.resourceActivity.selectActivity(eyeGateLordSelection); err != nil {
				t.Fatal(err)
			}
			if err := main.selectMissionInstance(t.Context(), true, 1, eyeGateLordSelection); err != nil {
				t.Fatal(err)
			}
			activity := main.missionInstance()
			t.Cleanup(activity.cancelMissionDeadline)
			primary, join := admitTriggerReporter(t, main, "population-primary", 190)
			runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 24, 0x2ea8fb98))
			runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 1, true, false))
			runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 3, 2, true, true))
			world, worldJoin := admitTriggerReporter(t, main, "population-world", 191)
			runTriggerAdmissionRequest(t, world, NewSelectedAccountRequest(world.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
			runTriggerAdmissionRequest(t, world, movieCurrentRequest(worldJoin, 32, EmptyDefinitionHash))
			key := StorySensorKey{gateLordCitadel, 1, 19}
			scene := world.selectedCore.PublicWorld.Scenes[32]
			ambient := scene.Squads[key]
			before := scene.Authority[key].(SquadSensorState)
			if ambient == nil || ambient.AmbientGeneration != 1 || *before.Generation != 1 {
				t.Fatal("normal public constructor did not establish the original ambient generation")
			}
			runTriggerAdmissionRequest(t, world, publicPopulationLifetimeRequest(t, world, 424))
			runTriggerAdmissionRequest(t, world, publicPopulationLifetimeRequest(t, world, 434))
			if !ambient.ObservedPopulation || ambient.Cleared {
				t.Fatal("actual g1 positive observation did not establish the ambient baseline")
			}
			runTriggerAdmissionRequest(t, primary, movieCurrentRequest(join, 32, EmptyDefinitionHash))
			runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 3, true, false))
			runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, primary.selectedCore.primaryPlayerSensorKey(), 4, 4, true, true))
			// Captured authority504 requested only the genuinely remaining category.
			// Publish that demand through normal projection; no mission quota,
			// consumed count, kill or cleared-state event is dispatched by setup.
			remaining := storySensorCommand{Role: 2, Registry: key.Key, Name: "simple_south_minotaurs._squad[0]", Family: 1,
				State: SquadSensorState{DesiredMemberCounts: resourcePointer([]int16{0, 1})}}
			if err := projectPublicMissionAuthority(t, activity, "captured-remaining-demand", remaining); err != nil {
				t.Fatal(err)
			}
			demand := world.selectedCore.MissionAuthority[key].(SquadSensorState)
			if *demand.Generation != 2 || !reflect.DeepEqual(*demand.DesiredMemberCounts, []int16{0, 1}) {
				t.Fatal("normal mission projection lost the captured g2 remaining demand", demand)
			}
			// A new scene constructor must stamp its own original generation
			// before merging retained mission g2 authority.
			authored, err := destinationPackageScene("venus_world", 32)
			if err != nil {
				t.Fatal(err)
			}
			rebuilt, err := world.selectedCore.newPublicScene(authored, world.selectedCore.PublicWorld.Seed, world.selectedCore.PublicWorld.PopulationBudget)
			if err != nil {
				t.Fatal(err)
			}
			if rebuilt.Squads[key].AmbientGeneration != 1 || *rebuilt.Authority[key].(SquadSensorState).Generation != 2 {
				t.Fatal("retained mission authority was relabeled as ambient on scene construction")
			}
			if replace {
				world.closed.Store(true)
				replacement, replacementJoin := admitTriggerReporter(t, main, "population-replacement", 192)
				runTriggerAdmissionRequest(t, replacement, NewSelectedAccountRequest(replacement.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
				runTriggerAdmissionRequest(t, replacement, movieCurrentRequest(replacementJoin, 32, EmptyDefinitionHash))
				world = replacement
				if world.selectedCore.PublicWorld.Scenes[32] != scene || scene.Squads[key] != ambient || ambient.AmbientGeneration != 1 {
					t.Fatal("actual public replacement relabeled the mission generation")
				}
			}
			for _, frame := range []int{512, 534} {
				runTriggerAdmissionRequest(t, world, publicPopulationLifetimeRequest(t, world, frame))
				got := world.selectedCore.MissionAuthority[key].(SquadSensorState)
				if *got.Generation != 2 || !reflect.DeepEqual(*got.DesiredMemberCounts, []int16{0, 1}) || ambient.Cleared {
					t.Fatal("ambient disappearance retired the mission generation", frame, got)
				}
			}
			runTriggerAdmissionRequest(t, world, publicPopulationLifetimeRequest(t, world, 1786))
			state := activity.game.Snapshot().State
			cleared := state["clearedGroups"].(map[string]any)
			if state["phase"] != "scan-node" || cleared["conflux-guards"] != true || state["scanned"] != false {
				t.Fatal("actual sparse g2 terminal did not reach mission quota policy", state)
			}
			if ambient.Cleared {
				t.Fatal("mission terminal was classified as ambient disappearance")
			}
			object := world.selectedCore.MissionAuthority[StorySensorKey{gateLordCitadel, 4, 41}].(ObjectInitialState)
			tokens := primary.selectedCore.MissionAuthority[primary.selectedCore.primaryPlayerSensorKey()].(missionPlayerState).ObjectTokens
			if !object.Enabled || !reflect.DeepEqual(tokens, []uint32{gateLordScanToken}) {
				t.Fatal("earned quota did not publish the public scan and primary player token")
			}
		})
	}
}
