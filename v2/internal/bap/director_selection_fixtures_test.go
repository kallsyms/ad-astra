package bap

// Canonical encodings for existing fixture-driven tests. Runtime routing uses
// decoded DirectorSelection values.
var (
	devilsLairSelection                   = devilsLairActivity.Marshal()
	towerDirectorSelectionRaw             = towerActivity.Marshal()
	moonDarkBeyondDirectorSelectionRaw    = moonDarkBeyondActivity.Marshal()
	marsExclusionZoneDirectorSelectionRaw = marsExclusionZoneActivity.Marshal()
	venusIshtarDirectorSelectionRaw       = venusIshtarActivity.Marshal()
	restorationDirectorSelectionRaw       = restorationActivity.Marshal()
)
