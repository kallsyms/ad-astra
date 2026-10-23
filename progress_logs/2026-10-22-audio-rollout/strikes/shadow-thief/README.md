# Shadow Thief audio-informed repair — October 22

Ordinary Director node305 now emits the missing lift-field and challenge
sequences from distinct owned travel reports. Existing arrival, boarding,
completion, earned retreat/Walker gates, rewards and results remain intact.
The registered full-path driver improves from **4/6 to6/6** checks; **51 focused
test cases pass**, including both changed producers through the actual projector
and selected writer. This is offline reconstruction, with unresolved native
trigger equivalence and playback timing. No RPCS3, commit or push was used.

## Evidence and producer decisions

The sole available recording is [4ts2kKx5A60](https://www.youtube.com/watch?v=4ts2kKx5A60),
a PS3-labelled July2016 upload. Its exact recording build/mode is unverified;
positive identities are qualified by installed media hashes. A secondary source
is unavailable, so this report does not claim two-recording confirmation.
[Source provenance](source-provenance.json), the
[full-flow contact sheet](source-context.jpg) and the
[boarding review](boarding-context.jpg) retain context. Frames are samples,
without measured player positions or a native scene clock.

The [2015 guide](https://www.tentonhammer.com/guides/shadow-thief-strike-guide-and-tips-destiny)
corroborates the route, successive Taniks retreats, Walker and final fight.
The [2017 transcript](https://www.ishtar-collective.net/transcripts/the-shadow-thief)
corroborates dialogue order but postdates the PS3 freeze. Neither establishes
installed controller identities, branch selection or timing.

| Installed F5 | Reference | Landmark support on source clock | Result |
| --- | --- | --- | --- |
| `c33d6bb8:5:4` | `649006381.wav` | 4.551–16.138s;25 landmarks, null2 | Existing arrival retained |
| `c33d6bb8:5:7` | `521670120.wav` | 68.592–73.863s;10, null1 | Add lift-field at owned launch exit |
| `c33d6bb8:5:8` | `809509362.wav` | 199.808–210.860s;28, null1 | Add challenge at earned upper-lift approach |
| `c33d6bb8:5:14` | `419206469.wav` | 615.004–631.908s;41, null2 | Existing outro retained |

Support intervals contain matched landmarks; they are not audible onsets or
server activation times. All160 raw peak/unmatched observations, shuffled-time
controls, weak warning5 and music candidates remain in the
[ledger](audio-ledger.json.gz) and [review decisions](reviews.json).

At69s the player descends a dark stair route; the Temple of Crota title and
next objective appear at75s. At165s Taniks is already fighting. The challenge
match occurs much later, on upper stairs around200s, before the Traitor's Ketch
title at215s. That order argues against attaching challenge8 to the first
Taniks introduction. The new policy uses the existing earned retreat gate and
an upper travel report instead.

Fresh extraction and compressed-block verification recover these installed
F29→F58 source arrays at config offset408:

| Proposed narrative boundary | F29 | Config | F58 | Authored bounds |
| --- | --- | --- | --- | --- |
| Launch exit, lift-field7 | `d733da5c:29:26` | `80d4db4e` | `d733da5c:58:87` | X229.33–242.60,Y−174.44–−162.94,Z−48.03–−40.03 |
| Upper lift, challenge8 | `b4046ff3:29:34` | `80d54745` | `b4046ff3:58:76` | X164.39–208.08,Y−137.94–−95.19,Z74.46–94.46 |

The decoded geometry also distinguishes the launch waypoint, low Warrens
transition, upper Ketch objective and local Ketch volume. Source hashes match
the independent October17 binding inventory. See
[raw-source metadata and volume geometry](trigger-source.json) and the
[independent test fixture](../../../../v2/internal/bap/testdata/strike-audio/shadow-thief.json).
These joins prove the source identities and geometry, not a retail narrative
edge. The associations above are bounded route hypotheses. The global narrative
volumes lack direct player-trigger wrappers; exact native links remain unknown.
Geometry is not a safe player landing or proof of occupancy.

## Implementation and executed feedback

The script requires an admitted nonempty scene and matching scene/observation
epochs. Lift-field requires launch-tubes/approach plus the owned exit report.
Challenge requires warrens/board, existing `boardingEarned` and the distinct
upper-lift report. Scene allocation and retreat alone do not emit either line.
The source sequence owns the challenge's internal chatter/Variks actions,
including its authored delay; no server speech timer or extra chatter producer
was introduced. Existing boarding9 still belongs to earned Ketch entry.

Complete [shared source rows](shared-presentation-patch.json) were integrated
serially by the coordinator. The two local triggers were already within the
strike's enabled registry policy; the new bindings preserve that policy.

The [intake control](runtime-before.json) substitutes only the original JS in
the isolated remote checkout and runs the same real registered mission and
production effects. It reaches postgame with existing4/9/14 but lacks7/8,
causing the expected failing test. The final source is restored in a `finally`
block. The [final runtime](runtime-final.json) emits all five controllers once
and reaches results after required cohorts, distinct Taniks incarnations and
the Walker. Its step clock is synthetic, not the source recording clock.

Both changed producers separately exercise the actual adapter, selected outbox
writer, qualified player admission and sensor clock. Forced objective refreshes
keep each sequence stopped before its volume report, including after earned
retreat for challenge8. Valid input starts the installed sequence. Duplicate
reports and observer replacement preserve its retained start age. Registered
script checks also cover pre-admission, stale/foreign scope, wrong phase,
unearned boarding, durable reopen, checkpoint retry and return travel.

The sound evaluator was actually run with trusted coverage for4/7/8/9/14.
[Before feedback](feedback-before.json.gz) finds two runtime-present possible
bindings and two unresolved action-role cases with no corresponding output;
[final feedback](feedback-final.json.gz) finds four runtime-present possible
bindings. **Runtime presence is not audible/action compatibility.** Frozen
descriptor membership does not prove primary/secondary event reachability, so
the evaluator grants no stronger playback credit. There is no video/runtime
clock registration, timing score or native predicate proof.

Final [validation](validation-final.json), [test events](final-events.jsonl.gz),
[expected negative events](before-events.jsonl.gz), [hypotheses](hypotheses.json)
and [tested source hashes](tested-source-final-sha256.json) pin the execution.
All nine owned source/test/fixture files match the tested remote checkout.
The tested shared source cohort has67 bindings; the three shared files changed
locally during parallel strike integration. Their exact tested hashes are
retained; final combined-tree validation belongs to the coordinator.

## Preserved behavior and remaining gaps

No prior cue was deleted for absent acoustic evidence. The warning5 match is
weak and its variant selection unresolved. Native actor taunts10–13, movie/
loading audio3, music0/1/2 masks, State, eligibility and transitions remain
qualified gaps. No music mask, elapsed delay, native-owned response or concurrent
ending producer was invented. Native speech research establishes priority-based
deferral/drop, not guaranteed serial playback; see the
[queue findings](../cerberus-vae-iii/native-queue-findings.json).

Exact trigger equivalence, acoustic playback, source-position registration,
queue interactions between separately encountered cues and alternate modes
need further evidence. The original ordinary acceptance in
`notes/shadow-thief.md` remains historical gameplay evidence. This pass has no
new native gameplay/audio acceptance or full original retail input replay.
Bulk package extracts, source media and builds remain remote under
`/tmp/d1-strike-audio-repair-20261022-shadow-thief`.

## Final historical-boundary addendum

Final source also closes lift-field narration after `boardingEarned` and closes
the new challenge after Ketch admission. The challenge's fresh-activity boundary
persists across restart/checkpoint; an older saved board phase with unknown
presentation history conservatively leaves it omitted. Reopening a legacy
snapshot in the Ketch recovers that historical boundary before return travel.
This changes no earned combat or traversal state and removes no existing cue.

The real-earned legacy regression omits both new lines on the first traversal,
reopens earlier snapshot shapes and crosses their volumes on return. Neither
line is invented retrospectively. The strengthened tree passes **52 focused
cases**, including both actual selected-writer checks and all6 full-driver
checks. Final evidence is [validation](validation-final-history.json),
[events](final-history-events.jsonl.gz), [runtime](runtime-final-history.json),
[sound feedback](feedback-final-history.json.gz) and
[owned/shared source hashes](tested-source-final-history-sha256.json).
All nine owned files match the tested checkout. The earlier files above retain
the preceding experiment; the shared cohort remains67 at this focused run.
