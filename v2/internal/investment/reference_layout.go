package investment

// SelectedReferenceCapacity is the native 8080547d fixed array capacity,
// selected-character storage +0x38 with 0x20-byte entries. It does not describe
// the independent biased signed32 header at selected-character +0x30.
const SelectedReferenceCapacity = 320

// These retain existing server compatibility policy for the separate +0x30
// header. Its native consumer/relationship to per-item metadata remains unknown;
// do not treat either value as a proven count, capacity or allocation watermark.
const (
	LegacyReferenceDefaultHeader  = 112
	LegacyReferenceSnapshotHeader = 320
)
