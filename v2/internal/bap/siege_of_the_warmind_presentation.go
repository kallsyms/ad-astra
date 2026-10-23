package bap

// The five authored choices retain their native spatial predicates. Bits1/2
// share the vendor score, bit4 selects its hall arrangement, and bits8/16 join
// null branches in the Rasputin/core regions. The console change is a bounded
// reconstruction, not a recovered retail callback or a server music timer.
func siegeOfTheWarmindMusicCommands(snapshot map[string]any, stop bool) []storySensorCommand {
	if stop || snapshot["completed"] == true || snapshot["musicEarned"] != true ||
		snapshot["scene"] != "bunker" && snapshot["scene"] != "vault" {
		return []storySensorCommand{stopSequenceCommand(0xef78ad7a, "seq_music_rasputin")}
	}
	mask := uint32(7)
	if snapshot["consoleActivated"] == true {
		mask = 31
	}
	return []storySensorCommand{primarySequenceCommand(0xef78ad7a, "seq_music_rasputin", 0, mask)}
}
