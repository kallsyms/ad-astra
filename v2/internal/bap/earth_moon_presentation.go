package bap

import "github.com/kallsyms/ad-astra/v2/internal/game"

// These are event-to-sequence policies, not individual spoken-line timers.
// Installed entity/event/audio/string-bank joins, including the authored delays,
// are recorded in testdata/earth-moon-presentation-source.json. The mission's
// admitted event producer owns each prerequisite; the asset owns its timeline.
type earthMoonPresentation struct {
	Registry uint32
	Outro    string
	Cues     map[string]string
}

var earthMoonPresentations = map[string]earthMoonPresentation{
	"last-array": {Registry: 0xf9e600a7, Outro: "seq_m_outro", Cues: map[string]string{
		"landing":       "seq_d_o1_s01",
		"lunar":         "seq_d_o1_s02",
		"ghost-search":  "seq_d_o1_s04",
		"pickup-1":      "seq_d_o1_s045",
		"pickup-2":      "seq_d_o1_s047",
		"pickup-3":      "seq_d_o1_s05",
		"station":       "seq_d_o2_s014",
		"terminal":      "seq_d_o2_s016",
		"deploy":        "seq_d_o2_s02",
		"defense-clear": "seq_d_o3_s04",
		"finished":      "seq_d_o3_s08",
	}},
	"dark-beyond": {Registry: 0xd66ce681, Outro: "seq_music_ascent", Cues: map[string]string{
		"accelerator-scan": "seq_d_o1_s09",
		"anchor-scan":      "seq_d_o2_s05",
		"ghost-detected":   "seq_d_o2_s09",
		"finished":         "seq_d_o2_s11",
	}},
	"worlds-grave": {Registry: 0xe2388efa, Outro: "seq_music_ascent", Cues: map[string]string{
		"key":      "seq_d_o1_s07",
		"grave":    "seq_d_o2_s02",
		"deploy":   "seq_d_o2_s03",
		"finished": "seq_d_o2_s05",
	}},
	"sword-crota": {Registry: 0x861cc3e2, Outro: "seq_m_ascend_s01", Cues: map[string]string{
		"banuk":    "seq_d_hellmouth_henge_s02",
		"claim":    "seq_d_upperc_sword_approach_s01",
		"equip":    "seq_d_upperc_sword_equip_s01",
		"finished": "seq_d_upperc_prince_killed_s01",
	}},
	"chamber-night": {Registry: 0xf385d0ca, Outro: "seq_music_ascent", Cues: map[string]string{
		"first-scan":     "seq_d_o1_s075",
		"scans-complete": "seq_d_o1_s08",
		"shard":          "seq_d_o2_s06",
		"finished":       "seq_d_o2_s07",
	}},
	"shrine-oryx": {Registry: 0x917e8c7e, Outro: "seq_music_outro", Cues: map[string]string{
		"baron":    "seq_dialog_uppercitadel_kill_complete",
		"shrine":   "seq_dialog_reactor_entry",
		"ghost":    "seq_dialog_reactor_button",
		"deploy":   "seq_dialog_reactor_button_complete",
		"core":     "seq_dialog_reactor_destroy",
		"finished": "seq_dialog_reactor_outro",
	}},
	"fist-of-crota": {Registry: 0xda7309d3, Outro: "seq_music_outro", Cues: map[string]string{
		"landing":  "seq_bonzo_dialog_init",
		"refinery": "seq_bonzo_dialog_trans_blast_refinery",
		"grotto":   "seq_bonzo_dialog_trans_refinery_grotto",
		"finished": "seq_bonzo_dialog_kill_knight",
	}},
	"siege-warmind": {Registry: 0xef78ad7a, Outro: "seq_music_outro", Cues: map[string]string{
		"bunker-open": "seq_dialog_vendor_door_opened",
		"controls":    "seq_dialog_rasputin_find_controls",
		"activate":    "seq_dialog_rasputin_activate_controls",
		"omnigul":     "seq_dialog_rasputin_hive",
		"finished":    "seq_dialog_rasputin_outro",
	}},
	"the-wakening": {Registry: 0x995fbd7f, Outro: "seq_music_outro", Cues: map[string]string{
		"wakers":   "seq_dialog_selection_boss",
		"crystal":  "seq_dialog_selection_crystal",
		"finished": "seq_dialog_selection_outro",
	}},
}

func earthMoonPresentationCommands(kind string, command game.Command) ([]storySensorCommand, bool) {
	if command.Type != "encounter.activate" {
		return nil, false
	}
	presentation, exists := earthMoonPresentations[kind]
	if !exists {
		return nil, false
	}
	for cue, sequence := range presentation.Cues {
		if command.Objective == "presentation/"+cue {
			commands := []storySensorCommand{primarySequenceCommand(presentation.Registry, sequence, 0)}
			if cue == "finished" {
				// Unlike the arena scores, these exact outro controllers have
				// empty choice tables. Their shared audio/native default path
				// is independently joined to the captured Earth outro.
				commands = append(commands, primarySequenceCommand(presentation.Registry, presentation.Outro, 0))
			}
			return commands, true
		}
	}
	return nil, false
}
