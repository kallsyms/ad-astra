package bap

// Kind-only tools and pre-admission builders use these explicit ordinary
// variants. Launches must instead retain their exact Director selection. The
// package activity matrix documents the node identities; a lower numeric node
// or mission level is not a reliable indication of an ordinary variant.
var defaultStrikeNodes = map[int16]bool{
	285: true, // Fallen S.A.B.E.R.
	288: true, // The Sunless Cell
	291: true, // Shield Brothers
	294: true, // Echo Chamber
	295: true, // Dust Palace, revised scenario
	296: true, // Cerberus Vae III, revised scenario
	298: true, // The Undying Mind, revised scenario without the quest boss
	299: true, // The Devils' Lair
	300: true, // The Will of Crota
	301: true, // Dust Palace
	302: true, // Cerberus Vae III
	303: true, // The Undying Mind
	304: true, // The Summoning Pits
	305: true, // The Shadow Thief
	306: true, // The Nexus
	307: true, // Winter's Run
	335: true, // Blighted Chalice
	337: true, // Winter's Run, Taken scenario
}

func activityCatalogEntryByKind(kind string) (DirectorSelection, activityDefinition, bool) {
	var selection DirectorSelection
	var definition activityDefinition
	found := false
	for candidate, entry := range activityDefinitions {
		if entry.Kind != kind {
			continue
		}
		if installed, ok := installedStrikeActivities[entry.Global.ActivityIndex]; ok && installed.Selection == candidate {
			if !defaultStrikeNodes[entry.Global.ActivityIndex] {
				continue
			}
		}
		if found {
			// An unlisted activity with several variants needs an explicit
			// default or a bound selection, never iteration-order policy.
			return DirectorSelection{}, activityDefinition{}, false
		}
		selection, definition, found = candidate, entry, true
	}
	return selection, definition, found
}
