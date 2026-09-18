# Generated mission initialization review, 2026-09-17

Read current root code without editing mission/runtime files or controlling
emulators. Parsed June16 native sensor frames with analyze_story_sensors and
compared exact key/family/index sets against both embedded scenario catalogs.
Restoration3640 matches96 package keys plus four globals; Warmind58400 matches
120 package keys plus the same four. Decoded the north2 initial squad and its
entry activation with schema8080071e; the short delta does not contain the
initial AI-objective reference. Warmind terminal initial state separately has
enabled=true and two dynamic args, all removed by constructor-only reset.

Sent both mission owners concrete A/B interpretation and missing-annotation
findings. Current source-of-truth guidance is notes/mission-initialization-review.md;
compact non-secret evidence is mission-initialization-20260917-evidence/
roster-and-state.json. No claim of generated playable mission or lifecycle
retention follows from roster completeness. No implementation edits made.

Follow-up requested by both mission owners: decoded all17 Dock and27 Warmind
local squad authoritative initial states, factoring common values into a
compact annotation-candidates.json artifact. References and signed vectors
use schema fields, not guessed encounter meanings. Found pre-active Dock
north2/south1 and Warmind pipe-room11/12, a nonzero Dock ambient AI-objective
vector, and the Warmind terminal's named global object-filter argument.
Sent exact candidate values directly to both owners. Constructor differences
and minimal gameplay requirements remain subject to scoped A/B, especially
opaque squad field6; no captured value was installed in runtime code.

## Inline ownership preservation helper

Added a separate ordered sensor-initialization parser and replacement helper.
It retains the raw header bit extent, including an optional inline ownership
map, and validates record extents, duplicate/invalid keys, framing-derived
count bounds and final padding. The optional ownership count is preserved as
a schema scalar; it never controls iteration/allocation (the map has65 slots).
The older readInitialSensorRecords API still rejects inline ownership.

generateLocalSceneInitial now uses this parsed header and ordered records.
Native Restoration3640 replaces exactly33 locals while preserving67 other
records and the full ownership header. Warmind58400 replaces53 locals and
preserves71 others. Tests check every header bit, record order, nonlocal bits,
constructor replacement and repeated replacement; Shore56603 partial local
ownership remains rejected. Malformed/truncated/duplicate/extent/padding cases
and replacement of an unknown resource are rejected.

Validation: focused parser/replacement tests and full
`go test ./v2/internal/bap` passed. Only the generic helper and Warmind wrapper
changed; typed encoders and Restoration mission files remain owned by root.
Private baseline4ce18f2 imports already-integrated prerequisites and is not a
new integration commit.
