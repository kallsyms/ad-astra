package bap

import (
	"fmt"
	"slices"
	"strings"
)

// Each entry is an installed F5 controller joined through its sequence entity,
// event action and English subtitle hash. See the source contract in
// progress_logs/2026-10-17-presentation-pass/strikes/. Scripts choose earned
// event anchors and retain once-only intent; the assets own their internal
// alternatives and timing. Loading narration needs a separately qualified producer.
type strikePresentationCue struct {
	Registry uint32
	Sequence string
}

var ordinaryStrikePresentation = map[string]map[string]strikePresentationCue{
	"blighted-chalice": {
		"hunt":           {0x0234f6c3, "mix_kng_030_010_30"},
		"blight-warning": {0x0234f6c3, "mns_kng_030_070_seq"},
		"runes":          {0x0234f6c3, "mns_kng_020_010_seq"},
		"shrine":         {0x0234f6c3, "mix_kng_030_040_60"},
		"complete":       {0x0234f6c3, "mix_kng_030_080_100"},
	},
	"cerberus-vae-iii": {
		"arrival":  {0x83f52850, "mss02_010_030_trigger._dialog_sequence"},
		"complete": {0x83f52850, "mss02_030_020_trigger._dialog_sequence"},
	},
	"devils-lair": {
		"lair":     {0xc65adeef, "s01_x120"},
		"complete": {0xc65adeef, "s01_x130"},
	},
	"dust-palace": {
		"arrival":  {0xedfb1e57, "mss01_010_020_trigger._dialog_sequence"},
		"complete": {0xedfb1e57, "mss01_040_040_trigger._dialog_sequence"},
	},
	"echo-chamber": {
		"arrival":       {0xde6a20d5, "vns_trk_010_020_seq"},
		"arc-source":    {0xde6a20d5, "vns_trk_020_010_seq"},
		"organic-vex":   {0xde6a20d5, "vns_trk_030_010_seq"},
		"ascent":        {0xde6a20d5, "vns_trk_050_010_seq"},
		"bridge":        {0xde6a20d5, "vns_trk_060_010_seq"},
		"capacitor":     {0xde6a20d5, "vns_trk_060_015_seq"},
		"first-deposit": {0xde6a20d5, "vns_trk_060_020_seq"},
		"complete":      {0xde6a20d5, "vns_trk_win_seq"},
	},
	"fallen-saber": {
		"arrival":       {0x43d0e587, "cds_rel_010_20"},
		"warsat-access": {0x43d0e587, "cds_rel_020_50"},
		"boss-intro":    {0x43d0e587, "cds_rel_030_30"},
		"complete":      {0x43d0e587, "cds_rel_030_40"},
	},
	"nexus": {
		"arrival":    {0xa8608b10, "md_s1_m1_d020"},
		"servitors":  {0xa8608b10, "md_s1_m1_d030"},
		"upper-open": {0xa8608b10, "md_s1_m1_d040"},
		"dig-site":   {0xa8608b10, "md_s1_m2_d010"},
		"overlook":   {0xa8608b10, "md_s1_m3_d010_trigger._dialog_sequence"},
		"boss-open":  {0xa8608b10, "md_s1_m3_d020"},
		"complete":   {0xa8608b10, "md_s1_m4_d020"},
	},
	"shadow-thief": {
		"arrival":    {0xc33d6bb8, "mns02_100_20"},
		"lift-field": {0xc33d6bb8, "mns02_100_50"},
		"challenge":  {0xc33d6bb8, "mns02_100_60"},
		"boarding":   {0xc33d6bb8, "mns02_100_70"},
		"complete":   {0xc33d6bb8, "mns02_100_120"},
	},
	"shield-brothers": {
		"arrival":       {0xd1edbe7a, "seq_hss_ovr_010_20"},
		"tracking":      {0xd1edbe7a, "seq_hss_ovr_020_40"},
		"tank":          {0xd1edbe7a, "seq_hss_ovr_020_50"},
		"tank-clear":    {0xd1edbe7a, "seq_hss_ovr_020_60"},
		"bridge":        {0xd1edbe7a, "seq_hss_ovr_020_65"},
		"core-approach": {0xd1edbe7a, "seq_hss_ovr_030_10"},
		"munitions":     {0xd1edbe7a, "seq_hss_ovr_040_10"},
		"scan":          {0xd1edbe7a, "seq_hss_ovr_040_20"},
		"complete":      {0xd1edbe7a, "seq_hss_ovr_040_30"},
	},
	"summoning-pits": {
		"landing":   {0x62b032e4, "mns01_010_020_trigger._dialog_sequence"},
		"arrival":   {0x62b032e4, "mns01_010_030_trigger._dialog_sequence"},
		"gate":      {0x62b032e4, "mns01_020_010_trigger._dialog_sequence"},
		"deploy":    {0x62b032e4, "mns01_020_020_trigger._dialog_sequence"},
		"wave-2":    {0x62b032e4, "mns01_020_040_trigger._dialog_sequence"},
		"wave-3":    {0x62b032e4, "mns01_020_050_trigger._dialog_sequence"},
		"gate-open": {0x62b032e4, "mns01_020_060_trigger._dialog_sequence"},
		"closer":    {0x62b032e4, "mns01_030_010_trigger._dialog_sequence"},
		"chained":   {0x62b032e4, "mns01_040_010_trigger._dialog_sequence"},
		"complete":  {0x62b032e4, "mns01_040_030_trigger._dialog_sequence"},
	},
	"sunless-cell": {
		"arrival":       {0x822c64ec, "seq_hss_pan_010_20"},
		"runes":         {0x822c64ec, "seq_hss_pan_020_10"},
		"first-battery": {0x822c64ec, "seq_hss_pan_020_40"},
		"crypts-entry":  {0x822c64ec, "seq_hss_pan_030_10"},
		"crypts-banter": {0x822c64ec, "seq_hss_pan_030_20"},
		"cell":          {0x822c64ec, "seq_hss_pan_040_20"},
		"complete":      {0x822c64ec, "seq_hss_pan_040_30"},
	},
	"undying-mind": {
		"arrival":  {0x26b38439, "mss03_010_020_trigger._dialog_sequence"},
		"complete": {0x26b38439, "mss03_030_070_trigger._dialog_sequence"},
	},
	"will-of-crota": {
		"arrival":        {0x63a7c9c8, "md_010_20"},
		"fallen-warning": {0x63a7c9c8, "md_010_60"},
		"boss":           {0x63a7c9c8, "md_020_70"},
		"complete":       {0x63a7c9c8, "md_020_100"},
	},
	"winters-run": {
		"arrival":  {0x989f44bc, "md_vns02_010_20"},
		"breach":   {0x989f44bc, "md_vns02_020_20"},
		"locked":   {0x989f44bc, "md_vns02_020_30"},
		"open":     {0x989f44bc, "md_vns02_020_40"},
		"comms":    {0x989f44bc, "md_vns02_030_10"},
		"cell":     {0x989f44bc, "md_vns02_040_20"},
		"summon":   {0x989f44bc, "md_vns02_040_30"},
		"complete": {0x989f44bc, "md_vns02_040_40"},
	},
}

func ordinaryStrikePresentationCommands(catalog, effect string) ([]storySensorCommand, bool, error) {
	const prefix = "encounter.activate/presentation/"
	if !strings.HasPrefix(effect, prefix) {
		return nil, false, nil
	}
	id := strings.TrimPrefix(effect, prefix)
	cue, ok := ordinaryStrikePresentation[catalog][id]
	if !ok {
		return nil, true, fmt.Errorf("unsupported %s presentation cue %q", catalog, id)
	}
	return []storySensorCommand{primarySequenceCommand(cue.Registry, cue.Sequence, 0)}, true, nil
}

// Only reviewed controllers receive a stopped constructor. Other resources in
// the same registry keep their native or separately reconstructed producers.
func ordinaryStrikePresentationInitial(catalog string, scene packageSceneDefinition, commands []storySensorCommand) ([]storySensorCommand, error) {
	cues := ordinaryStrikePresentation[catalog]
	names := make([]string, 0, len(cues))
	var registry uint32
	for _, cue := range cues {
		registry = cue.Registry
		names = append(names, cue.Sequence)
	}
	if len(names) == 0 {
		return commands, nil
	}
	slices.Sort(names)
	initial, err := stoppedSequenceInitialCommands(scene, registry, names...)
	if err != nil {
		return nil, err
	}
	for _, candidate := range initial {
		present := slices.ContainsFunc(commands, func(command storySensorCommand) bool {
			return command.Registry == candidate.Registry && command.Name == candidate.Name && command.Family == 5
		})
		if !present {
			commands = append(commands, candidate)
		}
	}
	return commands, nil
}
