package bap

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

const devilsLairProjectionSource = "captures/ps3/analysis/20260918-devils-lair/encounter-effects.jsonl"

// These are discrete authoritative commands, not timestamp replay. Each key's
// size is the ORIGINAL body size, retained as provenance after minimization.
// Native overlap/routing is not recovered by the conservative game-stage gates.
// The barrier rows grant the console immediately on ready Refinery arrival;
// later authored interior-route prerequisites may be needed after live testing.
var devilsLairProjectionRows = map[string][]storyProjectionRow{
	"objective.activate/devils_lair_walker":             {{1, 8735, 343}, {1, 8735, 89}, {1, 8744, 343}},
	"encounter.activate/devils_lair_walker":             {{1, 8813, 190}, {1, 8813, 343}},
	"encounter.activate/devils_lair_walker_route_0":     {{1, 8818, 51}},
	"encounter.activate/devils_lair_walker_route_1":     {{1, 8845, 51}},
	"encounter.activate/devils_lair_walker_release":     {{1, 8870, 74}},
	"encounter.activate/devils_lair_walker_depart":      {{1, 8895, 88}},
	"encounter.activate/devils_lair_walker_depart_0":    {{1, 8906, 51}},
	"encounter.activate/devils_lair_walker_depart_1":    {{1, 8929, 51}},
	"encounter.activate/devils_lair_walker_support":     {{1, 9054, 146}},
	"objective.activate/devils_lair_reach_refinery":     {{1, 1361, 723}, {1, 1361, 63}, {1, 1389, 358}},
	"objective.activate/devils_lair_barrier":            {{1, 4099, 434}, {1, 4099, 157}, {1, 4103, 343}, {1, 4103, 766}},
	"objective.activate/devils_lair_defend_barrier":     {{1, 4142, 1372}, {1, 4144, 100}, {1, 4147, 147}, {1, 4154, 63}},
	"encounter.activate/devils_lair_refinery_trash":     {{1, 3262, 137}},
	"encounter.activate/devils_lair_refinery_playfight": {{1, 3570, 117}},
	"encounter.activate/devils_lair_refinery_1a":        {{1, 4168, 70}},
	"encounter.activate/devils_lair_refinery_1b":        {{1, 4474, 48}},
	"encounter.activate/devils_lair_refinery_1c":        {{1, 4674, 71}, {1, 4681, 71}, {1, 4685, 55}, {1, 4699, 55}},
	"objective.complete/devils_lair_refinery_wave_1":    {{1, 5174, 63}, {1, 5176, 135}},
	"encounter.activate/devils_lair_refinery_2a":        {{1, 5196, 74}},
	"encounter.activate/devils_lair_refinery_2b":        {{1, 5496, 70}},
	"objective.complete/devils_lair_refinery_wave_2":    {{1, 6178, 63}, {1, 6180, 180}},
	"encounter.activate/devils_lair_refinery_3a":        {{1, 6192, 68}, {1, 6206, 70}},
	"encounter.activate/devils_lair_refinery_3b":        {{1, 6483, 68}},
	"encounter.activate/devils_lair_refinery_3c":        {{1, 7019, 71}, {1, 7025, 55}, {1, 7029, 55}, {1, 7040, 55}},
	"encounter.activate/devils_lair_refinery_3d":        {{1, 7205, 68}},
	"encounter.activate/devils_lair_refinery_3e":        {{1, 7445, 124}, {1, 7485, 194}},
	"objective.complete/devils_lair_refinery_wave_3":    {{1, 8391, 63}, {1, 8393, 226}, {1, 8397, 147}, {1, 8400, 751}},
	"objective.activate/devils_lair_reach_blast":        {{1, 8412, 388}, {1, 8412, 163}, {1, 8420, 358}},
}

type devilsLairProjectionRecord struct {
	Key          string  `json:"key"`
	Variant      int     `json:"variant"`
	Index        int     `json:"index"`
	Name         string  `json:"name"`
	AuthSchema   *string `json:"auth_schema"`
	SenseSchema  *string `json:"sense_schema"`
	SourceBits   int     `json:"source_bits"`
	AuthorityEnd int     `json:"authority_end_bit"`
	SourceSense  bool    `json:"source_sense_present"`
	SourceSHA256 string  `json:"source_sha256"`
}
type devilsLairProjectionAudit struct {
	Direction  string                       `json:"direction"`
	SourceSize int                          `json:"source_body_bytes"`
	Command    string                       `json:"command"`
	Scene      string                       `json:"scene"`
	Records    []devilsLairProjectionRecord `json:"records"`
}
type devilsLairProjectionData struct {
	rows  map[storyProjectionRow]SelectedAccountResponse
	audit map[storyProjectionRow]devilsLairProjectionAudit
}

var devilsLairProjectionCache = sync.OnceValues(func() (devilsLairProjectionData, error) {
	path, err := resolveRepoRelativePath(devilsLairProjectionSource)
	if err != nil {
		return devilsLairProjectionData{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return devilsLairProjectionData{}, err
	}
	defer f.Close()
	return readDevilsLairProjection(f)
})

func readDevilsLairProjection(in io.Reader) (devilsLairProjectionData, error) {
	out := devilsLairProjectionData{rows: map[storyProjectionRow]SelectedAccountResponse{}, audit: map[storyProjectionRow]devilsLairProjectionAudit{}}
	wanted := map[storyProjectionRow]string{}
	for command, rows := range devilsLairProjectionRows {
		for _, row := range rows {
			if _, ok := wanted[row]; ok {
				return out, fmt.Errorf("duplicate strike effect definition %+v", row)
			}
			wanted[row] = command
		}
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	for scanner.Scan() {
		frame, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return out, err
		}
		if frame.Kind == "projection_manifest" {
			continue
		}
		if frame.ID != int(MsgSelectedAccountResp) || !frame.HasConnIndex || frame.ConnIndex != 1 {
			return out, fmt.Errorf("unsupported strike effect frame")
		}
		var audit devilsLairProjectionAudit
		if err := json.Unmarshal(scanner.Bytes(), &audit); err != nil {
			return out, err
		}
		if audit.Direction != "server_to_client" {
			return out, fmt.Errorf("strike effect is not server authority")
		}
		key := storyProjectionRow{1, frame.FrameOrder, audit.SourceSize}
		if command, ok := wanted[key]; !ok || command != audit.Command {
			return out, fmt.Errorf("unregistered strike effect %+v", key)
		}
		if _, ok := out.rows[key]; ok {
			return out, fmt.Errorf("duplicate strike effect %+v", key)
		}
		response, err := ParseSelectedAccountResponse(frame.Payload)
		if err != nil {
			return out, err
		}
		if response.RowKind != SASensorAuthUpdate {
			return out, fmt.Errorf("strike effect is not S05")
		}
		if err := validateDevilsLairProjection(response.Body, audit); err != nil {
			return out, fmt.Errorf("strike effect frame%d: %w", key.frame, err)
		}
		out.rows[key] = response
		out.audit[key] = audit
	}
	if err := scanner.Err(); err != nil {
		return out, err
	}
	for key := range wanted {
		if _, ok := out.rows[key]; !ok {
			return out, fmt.Errorf("missing strike effect %+v", key)
		}
	}
	return out, nil
}

func validateDevilsLairProjection(body []byte, audit devilsLairProjectionAudit) error {
	scene, err := packageScene("devils-lair", audit.Scene)
	if err != nil {
		return err
	}
	parsed, err := parseSensorInitializationRecords(body)
	if err != nil {
		return err
	}
	if parsed.HeaderBits != 42 || len(parsed.Records) == 0 || len(parsed.Records) != len(audit.Records) {
		return fmt.Errorf("invalid strike effect record/header count")
	}
	for i, record := range parsed.Records {
		expected := audit.Records[i]
		if record.Key.Key == 0x634863c2 && record.Key.Variant == 2 {
			if _, err := readDevilsLairActorAuthority(record.initialSensorRecord); err != nil {
				return err
			}
		}
		def, err := scene.sensorNamed(expected.Key, expected.Name, expected.Variant)
		if err != nil {
			return err
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if key != record.Key || key.Index != expected.Index {
			return fmt.Errorf("strike effect named binding mismatch")
		}
		same := func(a, b *string) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
		if !same(def.AuthSchema, expected.AuthSchema) || !same(def.SenseSchema, expected.SenseSchema) || def.AuthSchema == nil {
			return fmt.Errorf("strike effect schema mismatch")
		}
		if !keepLiveMissionEffect(key) || key.Variant == 12 && (key.Key != 0x4786c0e0 || key.Index != 5) {
			return fmt.Errorf("strike effect contains nonowned player state")
		}
		// Extents were measured by the native descriptor walker during extraction,
		// not inferred from the last zero bit. A sensed body is never accepted.
		if expected.SourceSense || record.Bits != expected.SourceBits || fmt.Sprintf("%x", sha256.Sum256(record.Data)) != expected.SourceSHA256 {
			return fmt.Errorf("strike effect differs from audited native authority")
		}
		bits := expected.AuthorityEnd
		if bits < 2 || bits > expected.SourceBits || readMSBUintBits(record.Data, 1, 1) != 1 {
			return fmt.Errorf("strike effect lacks captured authority")
		}
		if def.SenseSchema != nil {
			bits++
			if record.Bits != bits || readMSBUintBits(record.Data, bits-1, 1) != 0 {
				return fmt.Errorf("strike effect contains sensed payload")
			}
		}
		if record.Bits != bits {
			return fmt.Errorf("strike effect has unexplained payload tail")
		}
	}
	return nil
}

func (a *activityInstance) projectDevilsLair(ctx context.Context, c game.Command) error {
	var state map[string]any
	if c.Type == "results.prepare" || c.Type == "results.present" {
		state = a.game.Snapshot().State
	}
	return a.projectDevilsLairState(ctx, c, state)
}

// Drain supplies its immutable snapshot: calling game.Snapshot here would
// deadlock on the mutex held by game.Drain during outbox delivery.
func (a *activityInstance) projectDevilsLairState(ctx context.Context, c game.Command, state map[string]any) error {
	if (c.Type == "results.prepare" || c.Type == "results.present") && (c.Objective == "devils_lair" || c.Objective == "devils-lair") {
		phase, ok := state["postgameControllerPhase"].(string)
		if !ok || phase != "complete" {
			return fmt.Errorf("strike postgame controller policy missing")
		}
		stage := "prepare"
		if c.Type == "results.present" {
			stage = "present"
		}
		body, err := buildDevilsLairPostgameBody(stage)
		if err != nil {
			return err
		}
		key := storyProjectionRow{role: 1}
		return a.projectPreparedStoryRows(ctx, c, []storyProjectionRow{key}, nil, map[storyProjectionRow]SelectedAccountResponse{key: {RowKind: SASensorAuthUpdate, Body: body}}, nil)
	}
	if body, ok, err := devilsLairLateObjective(c.Type + "/" + c.Objective); ok {
		if err != nil {
			return err
		}
		key := storyProjectionRow{role: 1}
		defs := []storyProjectionRow{key}
		rows := map[storyProjectionRow]SelectedAccountResponse{key: {RowKind: SASensorAuthUpdate, Body: body}}
		if phaseBody, applies, err := devilsLairLatePhaseController(c.Type + "/" + c.Objective); err != nil {
			return err
		} else if applies {
			phaseKey := storyProjectionRow{role: 1, size: len(phaseBody)}
			defs = append(defs, phaseKey)
			rows[phaseKey] = SelectedAccountResponse{RowKind: SASensorAuthUpdate, Body: phaseBody}
		}
		if doorBody, applies, err := devilsLairWalkerDoor(c.Type + "/" + c.Objective); err != nil {
			return err
		} else if applies {
			// Empirical Blast exit-opening candidate after the owned Walker clear.
			// Keep it in the same persisted command projection and clock pipeline.
			doorKey := storyProjectionRow{role: 1, frame: -22}
			defs = append(defs, doorKey)
			rows[doorKey] = SelectedAccountResponse{RowKind: SASensorAuthUpdate, Body: doorBody}
		}
		return a.projectPreparedStoryRows(ctx, c, defs, nil, rows, nil)
	}
	if c.Type == "encounter.activate" && (c.Objective == "devils_lair_sepiks_reinforcements_1" || c.Objective == "devils_lair_sepiks_reinforcements_2") {
		round := uint32(1)
		if c.Objective == "devils_lair_sepiks_reinforcements_2" {
			round = 2
		}
		body, err := devilsLairSepiksReinforcementEffect(round)
		if err != nil {
			return err
		}
		key := storyProjectionRow{role: 1}
		return a.projectPreparedStoryRows(ctx, c, []storyProjectionRow{key}, nil, map[storyProjectionRow]SelectedAccountResponse{key: {RowKind: SASensorAuthUpdate, Body: body}}, nil)
	}
	if c.Type == "encounter.activate" && (c.Objective == "devils_lair_sepiks_guards" || c.Objective == "devils_lair_sepiks") {
		stage := "boss"
		if c.Objective == "devils_lair_sepiks_guards" {
			stage = "guards"
		}
		body, err := devilsLairSepiksEncounterEffect(stage)
		if err != nil {
			return err
		}
		key := storyProjectionRow{role: 1}
		return a.projectPreparedStoryRows(ctx, c, []storyProjectionRow{key}, nil,
			map[storyProjectionRow]SelectedAccountResponse{key: {RowKind: SASensorAuthUpdate, Body: body}}, nil)
	}
	defs, ok := devilsLairProjectionRows[c.Type+"/"+c.Objective]
	if !ok {
		return fmt.Errorf("unsupported devils' lair projection %s/%s", c.Type, c.Objective)
	}
	data, err := devilsLairProjectionCache()
	if err != nil {
		return err
	}
	// Shared preparation strips live stats again, validates every row before
	// sending, rewrites live identities and rebases sequence starts only after
	// the final outgoing S05 clock. No admission snapshot enters this path.
	rows := data.rows
	if c.Type == "objective.activate" && c.Objective == "devils_lair_barrier" {
		// Our ready-entry adapter skips the retail's intermediate approach
		// objectives. Retire all three explicitly so the old entry diamond
		// cannot keep directing the player back toward the Rocketyard.
		body, _, err := devilsLairLateObjective("objective.retire/devils_lair_approach")
		if err != nil {
			return err
		}
		rows = make(map[storyProjectionRow]SelectedAccountResponse, len(data.rows)+1)
		for k, v := range data.rows {
			rows[k] = v
		}
		key := storyProjectionRow{role: 1, frame: -1}
		rows[key] = SelectedAccountResponse{RowKind: SASensorAuthUpdate, Body: body}
		defs = append([]storyProjectionRow{key}, defs...)
	}
	return a.projectPreparedStoryRows(ctx, c, defs, func(_ storyProjectionRow, body []byte) ([]byte, error) {
		return a.devilsCheckpoint.projectRetryPlayer(body)
	}, rows, nil)
}
