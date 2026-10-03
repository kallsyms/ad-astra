# Auxiliary resident and committed sensor placement

Continuation of `2026-09-29-auxiliary-player-initialization.md`. No gameplay
runtime, commit/push, or gameplay ELF modification. Two independent retail runs
supply the evidence; multiple snapshots in one run are not additional runs.

Exact authored key-set comparisons identified the common structural boundary:

| Run / stream | Frame | Scene | Exact set |
| --- | ---: | ---: | --- |
| July28 Ishtar source3 |13966|80|all280, after Current80|
| July28 Ishtar target4 |14213|224|global17, Requested224|
| July28 Ishtar target4 |14277|224|all89, after Current224|
| July28 Ishtar source3 |14303|80|global98, Current now foreign224|
| July30 Patrol source11 |13663|56|all285, after Current56|
| July30 Patrol target12 |14355|48|global148, Requested48|

Global means authored placement.map_bubble=-1, independent of family/count.
ResourceGroups remains a separate service-role boundary. Native001df644 applies
S05 only to a sensor with matching active map bubble at+3c (or global/out-of-range
placement). Completion barrier001df358 uses the same gate. Getter0014dcf4→00158dbc
extracts the map bubble from the current activity slice. Compact original-ELF
provenance and native findings are in
`captures/ps3/analysis/peer-parity-20260929/sensor-placement-native.txt`.

`registeredScenePlacement` now shares authored scope between C03 publication,
C15 preload/commit and C11 refresh. Only owned Current enables local placements.
A copied validated auxiliary scene reference survives foreign Current/Requested,
retaining the admitted scene's resident globals without claiming a foreign scene.
Loss of owned Current clears committed-client state; own re-entry initializes
its manager again. Deferred local keys are not marked visited. Primary activity
scope and separate shared Tower behavior remain unchanged.

Retained world authority is constructed once, including global controllers;
publication filters determine emitted keys. A first experiment deferred that
entire construction and incorrectly removed global sequence-controller defaults
(only15 Patrol records then matched). It was removed: constructing retained local
commands emits no effects and does not mark their sensors initialized. The final
scope keeps existing retained authority intact.

Inbound C06 authorization deliberately remains based on the validated bound
scene/owner. Application eligibility does not prove queued observations invalid
after departure, so no symmetric publication-gate rejection was added.

The existing overlap regression now covers preload, commit, both references
foreign, resident-global refresh, and own re-entry. A replacement-history test
checks retained local authority before commit without requiring it to publish
prematurely; the committed snapshot preserves its prior disabled generation.
Old role-isolation fixtures now explicitly supply committed Current before
expecting local placements. These caused the first full-suite failure and were
corrected; no production bypass was added to satisfy the fixtures.

Generated target key sets now match17/17 Ishtar and148/148 Patrol, without extra
keys. Bytes remain16/17 and136/148 records; complete selected-account target
equality is still0/2. Context/tick/output-window differences were not normalized.
See `auxiliary-registration-comparison.json` beside the native proof.

Sensor sensed-metadata follow-up: constructor001de2f8 sets+16 false when a sensed
schema exists and true otherwise;001df644 overwrites it from S05 UnknownFlag and
stores the sequence at+10. C06 writer001decb0 proposes previous sequence+1 for
changed extracted state. Candidate readers0027c4d0 and0091cdd4/0091ce50 were
unrelated. No general server-side UnknownFlag transition policy is claimed.
The next bounded oracle will use a later target whose legitimate earlier cutoff
contains the occupied player's full sensed metadata, instead of inventing the
unobserved foreign history before Patrol's first target.

Exact source/checks, remote base
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926`, checkout
`check-peer-parity`:

- Checked1207-file manifest:
  `08b68b12e1ebf102e9fe7fd31600e958687771976a801a1d9ec8636795328802`.
- `go test -timeout 120s ./v2/internal/bap`:17.430s, pass,
  `auxiliary-registration-final-full.log`.
- `go test -race -tags offlineaudit -timeout 120s ./v2/internal/bap
  -run 'TestPublicWorld|TestStoryWorldReplacement|TestScopedDestinationAuthority|TestSharedTower|TestGeneratedStrike|TestOfflineMembership|TestOfflineAuxiliaryHandoff' -count=1`:
  38.323s, pass, `auxiliary-registration-final-race.log`.
- Five previous exact membership bodies and five declared-event target row sets
  remain passing; auxiliary full-target mismatches remain explicitly logged.
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./v2/internal/bap`: pass,
  `auxiliary-registration-final-staticcheck.log`.
- All680 present Go files formatted; `git diff --check` passes.
- Delivery `source-auxiliary-registration-delivery.tar.gz`,1207 files, manifest
  `6bc441a87d43310e5bd68017883bf31c378169a20e0a924b8a3d7dd59b863dfe`.
  Only tools/README differs from checked source. Notes, progress logs and capture
  comparison/native-proof documents are outside that source manifest.

No full-repository/Postgres/UI/emulator reruns for this BAP-only scope change.
