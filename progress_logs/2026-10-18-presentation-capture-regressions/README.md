# Capture-grounded mission presentation regressions

The user requested a test set that runs the real mission scripts against
ground-truth captures and checks music/voice triggers at their correct points.
Where qualified retail evidence conflicts with the October 17 narrative-based
reconstruction, the capture is the stronger oracle.

Starting implementation is the final source3 tree from the
[presentation pass](../2026-10-17-presentation-pass/README.md), whose combined
Go/staticcheck checks passed. Changes remain uncommitted. The bounded native checks have closed separately; this regression work is offline.

## Ownership

| Owner | Scope |
| --- | --- |
| presentation_assets | Retail capture inventory, independent input/output extraction, compact source-pinned fixtures |
| presentation_shared | Common real-runtime/registered-adapter test harness and timing/order assertions |
| presentation_earth_moon | Early Earth/Moon capture-policy discrepancies and justified production corrections |
| presentation_strikes | Devils' Lair capture-policy comparison and justified strike corrections |
| presentation_ttk | Independent Venus/Mars retail-segment comparison while the original owner finishes the native check |
| presentation_venus_mars | World's Grave, Last Array and Chamber of Night capture-policy comparison after owned native teardown |
| Coordinator | Coverage, shared interfaces, integration and final checks |

## Test contract

- Genuine retail capture output is the expected result. A new private-server
  trace cannot serve as the ground-truth oracle for the same implementation.
- Retain original input provenance and output controller identity, marker,
  arguments, source and meaningful start/stop changes. Compare event-relative
  timing and independently justified windows; incidental serials, runtime keys
  and clock origins need not be identical.
- Exercise the real scripts and their registered presentation adapters. Replaying
  expected output or checking a helper against its own constants is insufficient.
- Assert absence before a supported boundary, presence after it and behavior on
  repeated observations. A case must detect a removed or misplaced cue, not just
  demonstrate that some command can be serialized.
- Clearly distinguish whole captured missions from bounded segments and identify
  missing inputs or ambiguous causes. Capture silence outside a complete observed
  interval does not establish that a cue never occurs. A capture's travel time is
  not automatically a mission timer.
- Keep raw game media/transcripts and bulk traces ignored. Compact fixtures carry
  durable source paths, hashes and record references. No runtime capture replay,
  blanket starts or invented event predicates are introduced.

Inventory and executable coverage will be appended as the workers establish
them. The initial candidates include Guardian, Restoration, Dark Within,
Warmind, Dark Beyond, selected Venus/Mars stories and Devils' Lair; this list is
not yet a claim that each has a complete usable input/output timeline.

## First independent findings

The assets lane decoded all 35 available non-custom candidate pcaps with zero
strict S05/F5 decode failures (15,780 observations). A 36th candidate has no
available tracked pcap; 38 explicitly custom-server runs are excluded as retail
oracles. The [initial brackets](../../v2/internal/bap/testdata/retail-presentation/initial-brackets.json)
retain original input/output bytes, source hashes, clock and lifetime data.
Observation counts include refreshes and do not measure executable test coverage.

The following findings are being converted into corrections and executable
cases; this entry does not yet claim those cases pass:

- Dark Within's motion-warning controller is armed at original startup, with
  later snapshots retaining its age. The previous pass's narrative-based move
  to a later crossing was incorrect. Guardian's captured first-weapon path
  likewise arms both controllers that the narrative review had separated.
- Dark Within also has a previously dropped original F29 wizard-warning trigger
  followed by the matching F5 start. This provides a concrete producer, not just
  a plausible story beat.
- Eye's accepted scan starts controller 8 before a later controller 9; the
  reconstruction issued 9 immediately. Ordinary Garden's Spire wake starts 30,
  not the reconstructed 32, and changes music mask 1 to 3 without resetting age.
- Devils' Lair has omitted music masks 2 and 4. Original clock samples also
  establish separated VO/stop updates that the current script co-dispatches.
  Their exact producer/delay model remains under investigation; native clocks
  must be distinguished from packet receipt times.
- Dark Beyond has omitted original startup music. Warmind's earlier music
  mask-1 update is observed, but its causal input is unresolved. Neither is
  converted into a guessed timer merely to satisfy an output snapshot.

The broader inventory also contains World's Grave, Last Array, Chamber of
Night and A Stranger's Call in the July 26 recording. Those remain in scope
after the initial runnable cases. Coverage must distinguish controller/phase
parity, native age retention and fully established activation timing; one does
not automatically prove the others.

## Executable coverage and review boundaries

The canonical fixtures contain 25 bounded segments across 14 mission kinds.
Fixture availability is broader than executable parity. The activity reports
describe the actual input cutoffs, earlier state, negative controls and gaps:

| Activities | Exercised boundary | Report |
| --- | --- | --- |
| Guardian | Durable first-weapon grant and publication retry, including both original controllers and their native activation age | [Early Earth/Moon](../2026-10-18-retail-presentation-captures/earth-moon/README.md) |
| Restoration, Dark Within, Warmind, Dark Beyond | Qualified startup presentation; additional original interaction, volume and retained-music cases where available | [Early Earth/Moon](../2026-10-18-retail-presentation-captures/earth-moon/README.md) |
| World's Grave, Last Array, Chamber of Night | Original Ghost interactions; Array's music/deploy/stop bundle; retained playback age | [Later Earth/Moon](later-earth-moon-review.md) |
| Stranger's Call, Ishtar Collective, Eye of a Gate Lord, Exclusion Zone, Garden's Spire | Original scan, console and wake inputs, controller selection/order, duplicate suppression and qualified music retention | [Venus/Mars](venus-mars-review.md) |
| Devils' Lair | Ready-only versus Started opening, original trash-volume voice, duplicate suppression and same-world refresh | [Devils' Lair](devils-lair-review.md) |

Guardian's producer is Go-owned. Its case exercises the actual grant/retry
handler and writer, not a replay of the entire original pickup input or a
JavaScript mission run. The other mission cases use the registered runtime and
adapters. None is a claim of whole-mission replay or audible native playback.

The shared tests separately exercise deadline precision, independent gameplay
progress, durable reopen, missing Current, changed scene/reset, partial writes,
storage failures, fireteam coordinator ownership and reconnect. Independent
review caught deadline truncation, zero-delay storage retries, guest timer
ownership and retirement of an undelivered cue during legacy reconnect.

An apparent Dark Beyond production readiness discrepancy was instead caused by
the test harness consuming a scene-admission observation before the actual
adapter. The harness was corrected and the proposed production freshness
exception removed. This distinction matters: test setup must not be used to
justify relaxing the server's admission rules.

Run the bounded cases and their shared lifecycle controls with:

```sh
go test ./v2/internal/bap -run 'Retail|StartupPresentation|GuardianWeaponGrantKeepsIdentityAndRetriesPublication' -count=1
python3 -m unittest tools.tests.test_capture_presentation_timeline
```

Still unresolved are later Eye/Stranger follow-up producers, parts of Lair's
wave music and serial cleanup, Warmind's earlier array music activation,
Spire's earlier music producer/exact voice delay, and Ishtar's presentation
rearming after native reset. Capture observations for these are retained as
evidence, not converted into invented successful test events or guessed timers.

## Final combined validation

The exact combined source passed `go test ./...`: 31 packages, 9,401 passing
tests/subtests and two explicitly opt-in skips. Pinned staticcheck v0.8.1,
all 603 Python tool tests (14 skips), formatting and diff checks pass. The
focused race suite passes 44 tests/subtests without race warnings. See
[checks.json](checks.json) and the [coverage ledger](coverage-ledger.json).

The compressed [source manifest](checked-source.json.gz) pins 3,116 code/tool
files; [checked-fixtures.json](checked-fixtures.json) separately pins the 40
existing external fixtures required by the full suite. Both were verified
against the remote test tree. No code changed after the final snapshot.

An intermediate combined run exposed only the then-unfinished Dark Beyond
capability/startup cases and the failed-write legacy reconnect regression.
Those were corrected before the final passing run. The final test tree needs
neither an emulator nor local game packages to exercise these bounded cases.
No commit or push was requested.
