package bap

import (
	"context"
	"encoding/hex"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func reversedDirectorSelection(activity DirectorSelection) []byte {
	w := wire.NewEncoder()
	w.Varint(2, uint64(activity.ActivityType))
	w.Varint(1, uint64(activity.ActivityHash))
	return w.BytesValue()
}

func TestDirectorSelectionDecodesIndependentWireOrder(t *testing.T) {
	t.Parallel()
	// Original retail Lair selector, independent of the new serializer.
	raw, _ := hex.DecodeString("08d0e0f7df0f1087ba8ba80f")
	got, err := ParseDirectorSelection(raw)
	if err != nil || got != devilsLairActivity {
		t.Fatalf("selection=%+v err=%v", got, err)
	}
	for _, selection := range []DirectorSelection{devilsLairActivity, towerActivity, guardianActivity, warmindActivity, restorationActivity} {
		if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
			t.Fatalf("reordered activity %d rejected", selection.ActivityHash)
		}
	}
}

func TestDirectorSelectionRejectsAmbiguousOrIncompleteIdentity(t *testing.T) {
	t.Parallel()
	valid := devilsLairActivity.Marshal()
	for _, raw := range [][]byte{
		nil, {8, 1}, {8, 1, 16, 0}, {8, 0x80},
		append(append([]byte{}, valid...), 8, 1),
		append(append([]byte{}, valid...), 24, 1),
		{10, 1, 1, 16, 2},
		{8, 0xff, 0xff, 0xff, 0xff, 0x1f, 16, 1},
	} {
		if _, err := ParseDirectorSelection(raw); err == nil {
			t.Fatalf("accepted %x", raw)
		}
	}
}

func TestBuriedCityInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	// Independent normal195 and heroic196 bytes from the installed338-node
	// inventory. The heroic identity is not reconstructed from the serializer.
	raw, err := hex.DecodeString("088689b69d0510f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != marsBuriedCityActivity {
		t.Fatal("installed ordinary195 selector", selection, err)
	}
	definition, ok := activityDefinitions[selection]
	if !ok || definition.Kind != "buried-city" || definition.Global.ActivityIndex != 195 ||
		definition.MissionLevel != 17 || definition.Global.ActivityIdentifier != "act_mars_m03_penthouse" {
		t.Fatal("ordinary selector has no registered Buried City policy", definition)
	}
	aliasRaw, err := hex.DecodeString("08d4d4f7910210f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias == selection || alias.ActivityHash != 0x223dea54 {
		t.Fatal("installed heroic196 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == "buried-city" || other.Catalog == "buried-city") {
		t.Fatal("ordinary registration enabled unsupported heroic196", other)
	}
}

func TestEyeGateLordInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	// Installed190/191 identities are independent of the selector serializer.
	raw, err := hex.DecodeString("08cefc95d50c10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != eyeGateLordSelection {
		t.Fatal("installed ordinary190 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "eye-of-a-gate-lord" ||
		definition.Global.ActivityIndex != 190 || definition.Global.ActivityIdentifier != "act_venus_m07_northern_tides" || definition.MissionLevel != 12 {
		t.Fatal("ordinary selector has no registered Gate Lord policy", definition)
	}
	aliasRaw, err := hex.DecodeString("08ecde9deb0310f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias == selection || alias.ActivityHash != 0x3d676f6c {
		t.Fatal("installed heroic191 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary registration enabled unsupported heroic191", other)
	}
}

func TestGardensSpireInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	// Exact normal197/heroic198 bytes from the retained installed338-node inventory.
	raw, err := hex.DecodeString("088089b69d0510f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != marsGardensSpireActivity {
		t.Fatal("installed ordinary197 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "gardens-spire" ||
		definition.Global.ActivityIndex != 197 || definition.Global.ActivityIdentifier != "act_mars_m05_warbase" || definition.MissionLevel != 16 {
		t.Fatal("ordinary selector has no registered Garden's Spire policy", definition)
	}
	aliasRaw, err := hex.DecodeString("08eac4bfeb0910f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias == selection || alias.ActivityHash != 0x9d6fe26a {
		t.Fatal("installed heroic198 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary registration enabled unsupported heroic198", other)
	}
}

func TestRisingTideAndAKellRisingInstalledOrdinarySelectorsExcludeAliases(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name, ordinary, alias, identifier string
		selection                         DirectorSelection
		node                              int16
		level                             uint8
		aliasHash                         uint32
	}{
		{"rising-tide", "088389b69d0510f4b3a6a406", "08a382bfb10b10f4b3a6a406", "act_mars_m06_subway", marsRisingTideActivity, 199, 17, 0xb62fc123},
		{"a-kell-rising", "088ef087f60a10f4b3a6a406", "08aca1ee2b10f4b3a6a406", "mission_pursuit", aKellRisingSelection, 211, 16, 0x057b90ac},
	} {
		t.Run(trial.name, func(t *testing.T) {
			raw, err := hex.DecodeString(trial.ordinary)
			if err != nil {
				t.Fatal(err)
			}
			selection, err := ParseDirectorSelection(raw)
			if err != nil || selection != trial.selection {
				t.Fatal("installed ordinary selection", selection, err)
			}
			definition, found := activityDefinitions[selection]
			if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != trial.name ||
				definition.Global.ActivityIndex != trial.node || definition.Global.ActivityIdentifier != trial.identifier || definition.MissionLevel != trial.level {
				t.Fatal("ordinary selector has no exact mission registration", definition)
			}
			raw, err = hex.DecodeString(trial.alias)
			if err != nil {
				t.Fatal(err)
			}
			alias, err := ParseDirectorSelection(raw)
			if err != nil || alias == selection || alias.ActivityHash != trial.aliasHash {
				t.Fatal("installed excluded alias", alias, err)
			}
			if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
				t.Fatal("ordinary registration enabled a difficulty alias", other)
			}
			if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
				t.Fatal("wire order changed ordinary routing")
			}
		})
	}
}

func TestRegicideInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	raw, err := hex.DecodeString("0897f382940c10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != regicideSelection {
		t.Fatal("installed ordinary270 selection", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "regicide" ||
		definition.Global.ActivityIndex != 270 || definition.Global.ActivityIdentifier != "mission_topknot" || definition.MissionLevel != 34 {
		t.Fatal("ordinary270 has no exact normal registration", definition)
	}
	raw, err = hex.DecodeString("088798a9d80d10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(raw)
	if err != nil || alias == selection || alias.ActivityHash != 0xdb0a4c07 {
		t.Fatal("installed excluded271 alias", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("normal270 registration admitted excluded271", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary routing")
	}
}

func TestLastRitesInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	// Exact installed ordinary265/heroic266 bytes, independent of serialization.
	raw, err := hex.DecodeString("08fbabf4a90910f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != lastRitesSelection {
		t.Fatal("installed ordinary265 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "last-rites" ||
		definition.Destination != "moon" || definition.Global.ActivityIndex != 265 ||
		definition.Global.ActivityIdentifier != "mission_souvenir" || definition.MissionLevel != 33 {
		t.Fatal("ordinary selector did not route to Last Rites", definition)
	}
	aliasRaw, err := hex.DecodeString("08cbaca4e50310f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias == selection || alias.ActivityHash != 0x3ca9164b {
		t.Fatal("installed heroic266 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary registration enabled unsupported heroic266", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary routing")
	}
}

func TestShrineOryxInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	// Installed ordinary179/heroic180 bytes are independent of the serializer.
	raw, err := hex.DecodeString("08a3e2dee90d10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != shrineOryxSelection {
		t.Fatal("installed ordinary179 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "shrine-oryx" ||
		definition.Global.ActivityIndex != 179 || definition.Global.ActivityIdentifier != "act_moon_m6_reactor" || definition.MissionLevel != 9 {
		t.Fatal("ordinary selector did not route to qualified Shrine completion", definition)
	}
	aliasRaw, err := hex.DecodeString("08c38efaf30c10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias == selection || alias.ActivityHash != 0xce7e8743 {
		t.Fatal("installed heroic180 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary registration enabled unsupported heroic180", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary routing")
	}
}

func TestDirectorStructuralSelectionRoutesAndMatches(t *testing.T) {
	t.Parallel()
	registry := NewRegistry()
	session := &Session{role: "main", server: &Server{SharedTower: true, Registry: registry}}
	session.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypeDirectorSelection, SelectionRaw: reversedDirectorSelection(towerActivity)})
	if !session.sharedTowerSelected {
		t.Fatal("reordered Tower selection missed routing")
	}
	now := time.Now()
	host := &Session{authenticatedAccountID: "host"}
	guest := &Session{authenticatedAccountID: "guest"}
	registry.matchmaker.enter(host, devilsLairActivity.Marshal(), now)
	registry.matchmaker.publish(host, make([]byte, 60), "host")
	registry.matchmaker.enter(guest, reversedDirectorSelection(devilsLairActivity), now)
	registry.matchmaker.publish(guest, make([]byte, 60), "guest")
	if _, name := registry.matchmaker.candidate(guest); name != "guest" {
		t.Fatalf("reordered selection formed separate queue: %s", name)
	}
}

func TestDirectorRejectsMalformedSelectionBeforeChangingSession(t *testing.T) {
	t.Parallel()
	registry := NewRegistry()
	session := &Session{role: "main", server: &Server{SharedTower: true, Registry: registry}, sharedTowerSelected: true}
	// Director field11 carries the selection; field2 is subtype4.
	w := wire.NewEncoder()
	w.Varint(1, 2)
	w.Varint(2, 4)
	w.Bytes(11, []byte{8, 1})
	err := session.handleDirector(context.Background(), Plaintext{Payload: w.BytesValue()})
	if err == nil {
		t.Fatal("malformed selection accepted")
	}
	if !session.sharedTowerSelected {
		t.Fatal("malformed selection changed session")
	}
}

func TestEnemyOfMyEnemyDirectorSelectionUsesInstalledNormal(t *testing.T) {
	t.Parallel()
	// Independent installed normal251 selector; difficulty252 is a separate node.
	raw, err := hex.DecodeString("08ad9da0e70e10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != enemyOfMyEnemySelection {
		t.Fatalf("installed ordinary selection: %+v, %v", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.Completes || !definition.StoryProtocol ||
		definition.Kind != "enemy-of-my-enemy" || definition.Destination != "dreadnaught" ||
		definition.Global.ActivityIndex != 251 || definition.Global.ActivityIdentifier != "mission_omen" {
		t.Fatal("ordinary selector did not route to the registered mission", definition)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire field order changed ordinary mission routing")
	}
}

func TestPrometheanCodeInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	// Installed274 and275 selectors are independent of the serializer.
	raw, err := hex.DecodeString("08bbed92e60f10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != prometheanCodeSelection {
		t.Fatal("installed ordinary274 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "promethean-code" ||
		definition.Destination != "cosmodrome" || definition.Global.ActivityIndex != 274 ||
		definition.Global.ActivityIdentifier != "mission_turing" || definition.MissionLevel != 32 {
		t.Fatal("ordinary selector did not route to Promethean Code", definition)
	}
	aliasRaw, err := hex.DecodeString("088bd7f3b70610f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias == selection || alias.ActivityHash != 0x66fceb8b {
		t.Fatal("installed heroic275 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary registration enabled unsupported heroic275", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary routing")
	}
}

func TestLostToLightInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	raw, err := hex.DecodeString("08eecbb2f90410f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != lostToLightSelection {
		t.Fatal("installed ordinary235 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "lost-to-light" ||
		definition.Destination != "moon" || definition.Global.ActivityIndex != 235 ||
		definition.Global.ActivityIdentifier != "mission_deja" || definition.MissionLevel != 31 {
		t.Fatal("ordinary selector did not route to Lost to Light", definition)
	}
	aliasRaw, err := hex.DecodeString("088c8c94da0910f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias == selection || alias.ActivityHash != 0x9b45060c {
		t.Fatal("installed heroic236 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary registration enabled unsupported heroic236", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary routing")
	}
}

func TestSilentFangInstalledOrdinarySelectorExcludesDifficultyAlias(t *testing.T) {
	t.Parallel()
	raw, err := hex.DecodeString("0891a8c5940210f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != silentFangSelection {
		t.Fatal("installed ordinary217 selection", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "the-silent-fang" ||
		definition.Catalog != "the-silent-fang" || definition.Global.ActivityIndex != 217 ||
		definition.Global.ActivityIdentifier != "quest_infidel" || definition.MissionLevel != 18 ||
		definition.Global.PrimaryChecksum != 0x7e013513 || definition.Global.WorldChecksum != 0xe354f1ea {
		t.Fatal("ordinary217 lacks exact source registration", definition)
	}
	gameDefinition, ok := definition.gameDefinition()
	if !ok || gameDefinition.Activity != "the-silent-fang" {
		t.Fatal("canonical game kind differs from registered resource")
	}
	aliasRaw, err := hex.DecodeString("089dc7a69b0910f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(aliasRaw)
	if err != nil || alias.ActivityHash != 0x9369a39d || alias == selection {
		t.Fatal("installed excluded218 selector", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary217 admitted excluded218", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary217 routing")
	}
}

func TestGardenAndRulingHouseInstalledOrdinarySelectorsExcludeAliases(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		kind, ordinary, alias, identifier string
		selection                         DirectorSelection
		node                              int16
		level                             uint8
		aliasHash, primary, world         uint32
	}{
		{"black-garden", "088289b69d0510f4b3a6a406", "08c0e9e2d00a10f4b3a6a406", "act_mars_m07_lowergarden", marsBlackGardenActivity, 201, 18, 0xaa18b4c0, 0x1208cc7b, 0x325c4bed},
		{"ruling-house", "08f887b7b20a10f4b3a6a406", "08928ebcd20610f4b3a6a406", "mission_pact", rulingHouseSelection, 213, 20, 0x6a4f0712, 0xf4217952, 0xe354f1ea},
	} {
		t.Run(trial.kind, func(t *testing.T) {
			raw, err := hex.DecodeString(trial.ordinary)
			if err != nil {
				t.Fatal(err)
			}
			selection, err := ParseDirectorSelection(raw)
			if err != nil || selection != trial.selection {
				t.Fatal("installed ordinary selector", selection, err)
			}
			definition, found := activityDefinitions[selection]
			if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != trial.kind || definition.Catalog != trial.kind ||
				definition.Global.ActivityIndex != trial.node || definition.Global.ActivityIdentifier != trial.identifier || definition.MissionLevel != trial.level ||
				definition.Global.PrimaryChecksum != trial.primary || definition.Global.WorldChecksum != trial.world {
				t.Fatal("ordinary mission lacks exact source registration", definition)
			}
			mission, found := definition.gameDefinition()
			if !found || mission.Activity != trial.kind {
				t.Fatal("canonical runtime kind differs from registered resource")
			}
			raw, err = hex.DecodeString(trial.alias)
			if err != nil {
				t.Fatal(err)
			}
			alias, err := ParseDirectorSelection(raw)
			if err != nil || alias == selection || alias.ActivityHash != trial.aliasHash {
				t.Fatal("installed excluded difficulty alias", alias, err)
			}
			if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
				t.Fatal("ordinary registration enabled excluded difficulty alias", other)
			}
			if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
				t.Fatal("wire order changed ordinary routing")
			}
		})
	}
}

func TestQueensRansomInstalledOrdinarySelectorExcludesAlias(t *testing.T) {
	t.Parallel()
	raw, err := hex.DecodeString("08dfb7e4810610f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != queensRansomSelection {
		t.Fatal("installed ordinary215 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "queens-ransom" ||
		definition.Catalog != "queens-ransom" || definition.Global.ActivityIndex != 215 ||
		definition.Global.ActivityIdentifier != "mission_traitor" || definition.MissionLevel != 24 ||
		definition.Global.PrimaryChecksum != 0xf51a71bc || definition.Global.WorldChecksum != 0xe24950ec ||
		definition.Global.InitialInsertion != 224 || len(definition.RewardItems) != 0 {
		t.Fatal("ordinary215 lacks exact source registration", definition)
	}
	mission, found := definition.gameDefinition()
	if !found || mission.Activity != "queens-ransom" {
		t.Fatal("canonical215 runtime kind differs from registered resource")
	}
	raw, err = hex.DecodeString("08dfd2d7990d10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(raw)
	if err != nil || alias == selection || alias.ActivityHash != 0xd335e95f {
		t.Fatal("installed excluded216 difficulty alias", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary215 registration enabled excluded216 alias", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary215 routing")
	}
}

func TestWolvesGambitInstalledOrdinarySelectorExcludesAlias(t *testing.T) {
	t.Parallel()
	raw, err := hex.DecodeString("0894808ca90d10f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(raw)
	if err != nil || selection != wolvesGambitSelection {
		t.Fatal("installed ordinary220 selector", selection, err)
	}
	definition, found := activityDefinitions[selection]
	if !found || !definition.StoryProtocol || !definition.Completes || definition.Kind != "wolves-gambit" ||
		definition.Catalog != "wolves-gambit" || definition.Global.ActivityIndex != 220 ||
		definition.Global.ActivityIdentifier != "quest_safari" || definition.MissionLevel != 22 ||
		definition.Global.PrimaryChecksum != 0xc13ae922 || definition.Global.WorldChecksum != 0xe24950ec ||
		definition.Global.InitialInsertion != 24 || definition.Global.InitialSpawnHash != 0x2ea8fb98 || len(definition.RewardItems) != 0 {
		t.Fatal("ordinary220 lacks exact source registration", definition)
	}
	mission, found := definition.gameDefinition()
	if !found || mission.Activity != "wolves-gambit" {
		t.Fatal("canonical220 runtime kind differs from registered resource")
	}
	raw, err = hex.DecodeString("089eb4b6f00410f4b3a6a406")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := ParseDirectorSelection(raw)
	if err != nil || alias == selection || alias.ActivityHash != 0x4e0d9a1e {
		t.Fatal("installed excluded221 difficulty alias", alias, err)
	}
	if other, exists := activityDefinitions[alias]; exists && (other.Kind == definition.Kind || other.Catalog == definition.Catalog) {
		t.Fatal("ordinary220 registration enabled excluded221 alias", other)
	}
	if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
		t.Fatal("wire order changed ordinary220 routing")
	}
}
