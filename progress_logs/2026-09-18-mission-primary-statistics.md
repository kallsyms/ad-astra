# 2026-09-18: primary-weapon statistics after Restoration Q

Q completed Restoration with 13 controller-driven primary kills, five precision
kills and no deaths, but its detailed results screen displayed one primary kill.
The durable baseline is `restoration-20260917-evidence/live-q-summary.png` and
`restoration-20260917-evidence/live-q-completion.json` beside this log.

The private scene at Q frame1413 resets `4786c0e0:15:0` (1662 record bits),
including player0 stat3=2, stat5=2/3, stat10=1 and stat11=1/3. The old projection
cleared all23 fields only once, before that scene. Subsequent five-field deltas
left these reference-playthrough values behind. At results Q had kills13 and
precision5 but still stat10=1. This is a server projection bug, not client-side
miscounting.

Native comparison uses
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, folding
player0 statistics through each mission's primary connection. The following
counts match valid, nonduplicate kill incidents containing tag2396:

| Mission | Primary connection | Total kills | Stat10 / tag2396 | Stat11 |
| --- | ---: | ---: | ---: | ---: |
| Restoration | 2 | 22 | 20 | 20/22 |
| The Dark Within | 9 | 39 | 28 | 28/39 |
| The Warmind | 13 | 63 | 27 | 27/63 |

All13 visually primary Q kills carry2396: frames1920,2003,2063,2210,2259,2529,
2669,2939,3062,4109,4318,4454,4731. The initial native Restoration public kills
explain the stale scene values: frame3163 has2396; frames3190 and3208 instead
carry1073. Companion tag1990 occurs in Q but is not required for primary kills.
This does not assign semantics to1073 or decode every other weapon category.

Implementation:

- Require the existing valid owned kill incident classifier before interpreting
  tag2396. Pass a boolean into the shared event runtime.
- Persist primary kills in Guardian, Restoration, Dark Within and Warmind state;
  repeated event IDs retain existing idempotence. Do not reconstruct this field
  from historical total kills on older persisted instances.
- Project stat10 and stat11. Every projection includes all23 values so a later
  reference scene cannot leave other players' statistics in the results.
  Unsupported categories remain explicitly zero.

Validation: native capture tests reproduce the20/28/27 counts; all four scripts
retain primary counts across SQLite reopen and duplicate events, and do not
count other kills or deaths as primary kills. Two consecutive live projection
batches both contain the full owned vector. Full BAP and game tests and focused
staticcheck pass. Dynamic verification of the new primary count is pending the
next fresh mission binary; Q is the pre-fix evidence.
