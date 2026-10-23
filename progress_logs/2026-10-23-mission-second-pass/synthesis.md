# Second story reconstruction pass

All 39 missions and six film handoffs have completed review. The
[coverage table](coverage.md) and [coordination ledger](coordination.json)
identify every accepted review; [combined validation](integration-final/README.md)
passes the full default-database Go suite and server build, followed by focused
checks and pinned staticcheck after a three-file test-only lint correction.
The pass uses
installed resources, qualified recordings and existing native/capture fixtures.
No new RPCS3 trial is part of this pass.

Fifteen missions have implementation corrections. Other activities retain their
production behavior, sometimes with stronger regressions or corrected evidence
qualifications. All six film handoffs retain their internal soundtrack ownership;
none gains duplicate replicated dialogue or music.

## Accepted implementation improvements

| Activity | Correction | Discriminating check |
| --- | --- | --- |
| A Guardian Rises | Recover missed quota-driven music/voice and Dock squad activation. | Complete typed capture fields and omitted-producer controls. |
| Restoration | End music at the qualified Riksis terminal while support can remain. | Original output boundary and actual writer with support still pending. |
| The World's Grave | Restore original startup activations and remove competing travel activations. | Original inputs and separate omission/duplicate-producer controls. |
| The Dark Beyond | Restore Find Ghost before the Wizard foyer objective. | Correct volume versus farther volume, with legacy checkpoint preservation. |
| Ishtar Collective | Retain earned music through a cancellable wipe. | Cancellation, committed retry and legacy interruption have distinct checks. |
| A Stranger's Call | Require a fresh Conflux scan after committed first-defense retry. | Old wave demand retires; cancelled resets and later-wave policy remain separate. |
| The Sword of Crota | Retain the earned final 3/3 Prince count. | Duplicate deaths and retired objective updates cannot reactivate the objective. |
| Chamber of Night | Publish distinct Witch counts through the retained final count. | Each qualified death changes the count once; retirement remains intact. |
| Cayde's Stash / The Dreadnaught | Recover required Echo/Goliath lives from qualified passive unavailability. | Held retirement, new published lifetimes and omitted opt-in controls. |
| Enemy of My Enemy | Select final-complete response 16 after the third physical statue scan. | Two recordings, installed bank identity and actual F63 inputs; response 15 control fails. |
| Dread Patrol | Retain earned scouting progress across exits; start and stop the survey sound with occupancy. | Separate old-reset and omitted-audio controls, plus actual writer and persisted reopening. |
| The Last Array | Request the native music ending after defense completion, before returning to Ghost. | Original active63 then stop ordering, failed writer and retained-finish controls. |
| Eye of a Gate Lord | Publish progress dialogue after the first eligible gate terminal receipt. | Original native inputs distinguish approach, first progress and all-six completion. |
| Last Rites | Replay the short cloak line after an earned early checkpoint restart. | Actual staged stop/start writes; reconnect, cancelled wipe and later checkpoints remain negative. |

The exact retail callback remains reconstructed for some corrected triggers.
Native delays, eligibility, playlists and release tails remain client-owned;
these changes do not add guessed speech queues or fitted server delays.

## Better evidence and regression coverage

Dark Within's complete capture census expands its positive actor oracle from
nine to fifteen. Archive and Scourge retain original native inputs for specific
repair/completion boundaries. Coming War distinguishes valid boss feedback from
foreign or retired observations. Shrine distinguishes boss death from the later
machine destruction: a deliberately misplaced ending passes aggregate audio
coverage but fails the event-relative writer assertions.

Several apparent facts from the first pass needed correction. Scalar-only
exports missed typed quota arrays in Guardian and Last Array. Scourge's first
recording launches Hard despite initially hovering over Normal. Shrine's early
waveform reference-zero offsets are extrapolations, not observed music onsets.
These corrections are additive; historical reports and independent oracles are
preserved. See [review lessons](review-lessons.md).

Regicide's prior omission claim also needed narrowing: exact accepted native
screenshots and the corresponding trace already show Oryx dissolution/title
under the immediate film handoff. Local-scene versus movie asset ownership and
retail callback timing remain unresolved. This evidence rejects adding a delay
merely to compensate for the previously alleged missing presentation.

## Limits retained explicitly

Review acceptance is not complete retail parity. Examples of concrete remaining
gaps include Shadow Call's mixed final Wizard roster without safe allocation
attribution; Garden's Spire's omitted transport pilots without recovered
choreography; Last Array's later pressure vectors without a general refill
policy; and distinct local glyph/heart effects in Black Garden without their
upstream producer. Promethean's recording shows four simultaneous Thralls where
the current conservative requests total three; the allocation owner and per-group
budget remain unresolved. Fist of Crota's ending speech has an observed delay not fully
explained by its decoded cue. These are not silently counted as fixed.

Geometry helps reject unsafe trigger substitutions. Nearby or partially
overlapping volumes do not prove that a player traverses a reportable trigger.
Source placements do not establish ordinary demand, a visible survivor need not
block completion, and first visibility does not establish a spawn timestamp.
Per-activity reports record the missing discriminator instead of introducing
unqualified groups, gates or timers.

Aggregate audio scores measure compatible identities, not exact causal timing.
Some native input paths are absent from the older aggregate driver; the new Eye
partial-progress line is one example. Such improvements are checked through the
actual input adapter and writer without relabeling an unchanged aggregate score
as new acoustic acceptance.
