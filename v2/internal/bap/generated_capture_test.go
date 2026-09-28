package bap

// Historical readers are compiled only into tests, never the game server.
import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
)

func LoadGeneratedResponseFixture(token uint16) (GeneratedResponseFixture, bool, error) {
	return LoadGeneratedResponseFixtureForOrdinal(token, 1)
}

func LoadGeneratedResponseFixtureForOrdinal(token uint16, ordinal int) (GeneratedResponseFixture, bool, error) {
	if ordinal < 1 {
		ordinal = 1
	}
	def, ok := generatedResponseFixtureDefs[generatedResponseFixtureKey{token: token, ordinal: ordinal}]
	if !ok {
		return GeneratedResponseFixture{}, false, nil
	}
	return loadGeneratedResponseFixtureDef(def)
}

func LoadCreateRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateRoster,
		source:     createCharacterFixtureSource,
		frameOrder: 389,
		token:      GeneratedTokenCharacterRoster,
		ordinal:    2,
	})
}

func LoadVenusMissionRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureVenusMissionRoster,
		source:     venusMissionInventoryFixtureSource,
		frameOrder: 566,
		token:      GeneratedTokenCharacterRoster,
		ordinal:    1,
	})
}

func LoadCreateEmptyRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateEmptyRoster,
		source:     createCharacterFixtureSource,
		frameOrder: 256,
		token:      GeneratedTokenCharacterRoster,
		ordinal:    1,
	})
}

func LoadCreateSummaryGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateSummary,
		source:     createCharacterFixtureSource,
		frameOrder: 413,
		token:      GeneratedTokenSummary,
		ordinal:    1,
	})
}

func LoadWarlockRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureWarlockRoster,
		source:     warlockPostCreateFixtureSource,
		frameOrder: 449,
		token:      GeneratedTokenCharacterRoster,
		ordinal:    1,
	})
}

func loadGeneratedResponseFixtureDef(def generatedResponseDef) (GeneratedResponseFixture, bool, error) {
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return GeneratedResponseFixture{}, false, nil
		}
		return GeneratedResponseFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return GeneratedResponseFixture{}, false, nil
		}
		return GeneratedResponseFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return GeneratedResponseFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgGeneratedResponse) || row.FrameOrder != def.frameOrder {
			continue
		}
		if len(row.Payload) < 4 || binary.BigEndian.Uint16(row.Payload[2:4]) != def.token {
			return GeneratedResponseFixture{}, false, fmt.Errorf("generated fixture %q token mismatch", def.name)
		}
		return GeneratedResponseFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Token:      def.token,
			Ordinal:    def.ordinal,
			Payload:    append([]byte(nil), row.Payload...),
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return GeneratedResponseFixture{}, false, err
	}
	return GeneratedResponseFixture{}, false, fmt.Errorf("generated fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

func LoadRetailPrefaceFixture(name string) (RetailPrefaceFixture, bool, error) {
	if name == "" {
		name = RetailPrefaceFixtureTowerSoloGold
	}
	def, ok := retailPrefaceFixtureDefs[name]
	if !ok {
		return RetailPrefaceFixture{}, false, fmt.Errorf("unknown retail preface fixture %q", name)
	}
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return RetailPrefaceFixture{}, false, nil
		}
		return RetailPrefaceFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return RetailPrefaceFixture{}, false, nil
		}
		return RetailPrefaceFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return RetailPrefaceFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgRetailPrefaceResp) || row.FrameOrder != def.frameOrder {
			continue
		}
		if len(row.Payload) != 130 || !bytes.Equal(row.Payload[:10], []byte{0x00, 0xc8, 'D', 'E', 'S', 'T', 'I', 'N', 'Y', 0x01}) {
			return RetailPrefaceFixture{}, false, fmt.Errorf("retail preface fixture %q failed marker validation", def.name)
		}
		return RetailPrefaceFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Context:    row.Context,
			Payload:    append([]byte(nil), row.Payload...),
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return RetailPrefaceFixture{}, false, err
	}
	return RetailPrefaceFixture{}, false, fmt.Errorf("retail preface fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

type generatedResponseFixtureKey struct {
	token   uint16
	ordinal int
}

var generatedResponseFixtureDefs = map[generatedResponseFixtureKey]generatedResponseDef{
	{token: GeneratedTokenProfileGate, ordinal: 1}:           {name: GeneratedFixtureTowerSoloProfileGate, source: towerSoloGoldFixtureSource, frameOrder: 108, token: GeneratedTokenProfileGate, ordinal: 1},
	{token: GeneratedTokenCharacterRoster, ordinal: 1}:       {name: GeneratedFixtureTowerSoloRoster, source: towerSoloGoldFixtureSource, frameOrder: 110, token: GeneratedTokenCharacterRoster, ordinal: 1},
	{token: GeneratedTokenSummary, ordinal: 1}:               {name: GeneratedFixtureTowerSoloSummary, source: towerSoloGoldFixtureSource, frameOrder: 181, token: GeneratedTokenSummary, ordinal: 1},
	{token: GeneratedTokenSummary, ordinal: 2}:               {name: GeneratedFixtureTowerSoloSummary2, source: towerSoloGoldFixtureSource, frameOrder: 504, token: GeneratedTokenSummary, ordinal: 2},
	{token: GeneratedTokenActivityParticipation, ordinal: 1}: {name: GeneratedFixtureTowerSolo02BEFirst, source: towerSoloGoldFixtureSource, frameOrder: 191, token: GeneratedTokenActivityParticipation, ordinal: 1},
	{token: GeneratedTokenActivityParticipation, ordinal: 2}: {name: GeneratedFixtureTowerSolo02BESecond, source: towerSoloGoldFixtureSource, frameOrder: 208, token: GeneratedTokenActivityParticipation, ordinal: 2},
	{token: GeneratedTokenActivityParticipation, ordinal: 3}: {name: GeneratedFixtureTowerSolo02BEThird, source: towerSoloGoldFixtureSource, frameOrder: 239, token: GeneratedTokenActivityParticipation, ordinal: 3},
	{token: 0x0068, ordinal: 1}:                              {name: GeneratedFixtureTowerSolo0068, source: towerSoloGoldFixtureSource, frameOrder: 214, token: 0x0068, ordinal: 1},
}

var retailPrefaceFixtureDefs = map[string]retailPrefaceDef{
	RetailPrefaceFixtureTowerSoloGold: {
		name:       RetailPrefaceFixtureTowerSoloGold,
		source:     towerSoloGoldFixtureSource,
		frameOrder: 99,
	},
}

type GeneratedResponseFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Token      uint16
	Ordinal    int
	Payload    []byte
}

type RetailPrefaceFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Context    uint32
	Payload    []byte
}

type generatedResponseDef struct {
	name       string
	source     string
	frameOrder int
	token      uint16
	ordinal    int
}

type retailPrefaceDef struct {
	name       string
	source     string
	frameOrder int
}

const (
	GeneratedFixtureTowerSoloProfileGate = "tower-solo-gold-generated-0x01f7-profile-gate"
	GeneratedFixtureTowerSoloRoster      = "tower-solo-gold-generated-0x00ce-roster"
	GeneratedFixtureVenusMissionRoster   = "venus-20260728-generated-0x00ce-roster"
	GeneratedFixtureTowerSoloSummary     = "tower-solo-gold-generated-0x00cd-summary"
	GeneratedFixtureTowerSoloSummary2    = "tower-solo-gold-generated-0x00cd-summary-2"
	GeneratedFixtureTowerSolo02BEFirst   = "tower-solo-gold-generated-0x02be-first"
	GeneratedFixtureTowerSolo02BESecond  = "tower-solo-gold-generated-0x02be-second"
	GeneratedFixtureTowerSolo02BEThird   = "tower-solo-gold-generated-0x02be-third"
	GeneratedFixtureTowerSolo0068        = "tower-solo-gold-generated-0x0068-director"
	GeneratedFixtureCreateEmptyRoster    = "create-warlock-generated-0x00ce-empty-roster"
	GeneratedFixtureCreateRoster         = "create-warlock-generated-0x00ce-roster"
	GeneratedFixtureCreateSummary        = "create-warlock-generated-0x00cd-summary"
	GeneratedFixtureWarlockRoster        = "warlock-generated-0x00ce-roster"
	RetailPrefaceFixtureTowerSoloGold    = "tower-solo-gold-retail-preface-0x1f"
)
