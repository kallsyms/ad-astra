# Cerberus music policy and feedback

The prior audio pass identified cue1 boss material but withheld a producer while
native callbacks and global State remained unresolved. This music-only pass
uses a bounded event reconstruction: start the existing controller when the
existing earned resident-clear event admits Valus. It does not change the
mission's garage, guards, Goliath, arena prerequisites, reinforcement policy,
VO or ending queue.

## Complete controller and command review

| Source controller | Installed behavior | Decision |
| --- | --- | --- |
| `83f52850:5:0`, `cue_intro`, sequence `80d08298` | Two-second authored action; descriptor `80d082b4`, bank `81656dff`, primary Play `3753b27d`, secondary Stop `0f7325ff`, target `363a1021` | No strong landing/startup music identity; retain as an unresolved startup candidate |
| `83f52850:5:1`, `cue1`, sequence `80d08299` | Mode 2, duration 0; descriptor `80d082b5`, bank `81657363`; argument 0 selects allowed choices | Implement earned Valus start and state restoration/release |
| `83f52850:5:2`, `seq_music_ascent`, sequence `80d08bfc` | Descriptor `80ac2a1f`, bank `80ac2625`; verified 70-byte bank contains two empty events and no actions/media | No ordinary Cerberus ascent producer added; empty local bank is not a global audio-absence claim |
| Shared `seq_ambient_music`, sequence `80aabc31` | Descriptor `80aabc33`, bank `80aabc34`; no media, opposing primary/secondary SetState targets in group `1050885237` | Identified as a shared state policy; report to coordinator rather than invent ownership among map aliases |
| Public patrol / warsat controllers | Separate Play/Stop banks `80ac2630` / `80ac23ac`, scoped to other authored activities | Do not start those unrelated activities from ordinary strike progression |

The ambient sequence's primary `dbe6c79f` targets `930712164`, while secondary
`ea097465` targets `1651971902`. This is a real state-only command path despite
its absent stream list. A plausible shared policy toggles ambient state around
private encounter music and restores it on departure; its exact alias ownership
and target meaning remain a coordinator research item. The same resource appears
under several world/map registries. This finding was shared before closure.

The independently verified cue1 bank and parameter table are retained in the
prior [music verification](../../2026-10-22-audio-rollout/strikes/cerberus-vae-iii/music-verified.json.gz).
The current [mapping](native-argument-semantics.json) joins:

| Allowed bit | Switch value | Container | Media IDs |
| --- | --- | --- | --- |
| 1 | `4c66e1f7` | Null audio node | No source media |
| 2 | `419c2c76` | `02f2bf3d` | `0f3f6cf3`, `1a250498`, `30e9fa24`, `3a05a29e` |
| 4 | `bed9fdf0` | `2a9f42ff` | `1418a32b`, `158f040a`, `1e33b085` |
| 8 | `bed9fdf1` | `273a7ee8` | `02791efe`, `15c7f8ba` |

Bits 4 and 8 have the identical authored predicate `83f52850:58:37`, including
the same packed reference and auxiliary value. Both explicit Wwise branches
require State `556e3739=2ca33bdb`. Their inner eligibility and that State's
producer remain unknown. Mask 12 is a bounded allowed set over these two
corroborated boss playlists, not a numeric playlist ordinal or an all-bits mask.
The native selector retains highest-eligible priority. Bits 1 and 2 are excluded.

Primary `61f16fcd` starts music switch container `17259177` and sets State group
`3610188607` to `1651971902`. Secondary `ca97bf8f` switches group `a26a34dd` to
`2f056c5d`, requests Stop_E_O of that container with authored DelayTime 40000,
and sets group `3610188607` to `930712164`. This is distinct from the required
`556e3739` State. Marker 255 requests this native release policy; it does not
truncate native tails or schedule a new server timer.

## Dense event review and ranked policies

The two PS3 sources are `DsjkZGQxn0g` (explicit PS3, visible TTK-era Fabian
Strategy) and `JqSMhtyrIws` (PS3 description, exact revision unverified). The
second clip begins at the outdoor tank stage and cannot corroborate the earlier
garage/lieutenant traversal. `ZU4oSGR6hBE` is a complete 2014 PS4 source, used
only where the installed music material positively matches. Source frame paths,
hashes, precise sample times and camera gaps remain under [frames](frames/).
No continuous playback or precise audible onset is claimed.

| Recording | Reviewed gameplay event/context | Music evidence |
| --- | --- | --- |
| PS3 primary | Guards counter and lieutenant combat at 650–800 s; Goliath objective/combat at 825–975; travel by 1025 | Early playlist candidates weak; no new earlier producer selected |
| PS3 secondary | Goliath combat at 45–180 s; land-tank travel objective at 195 | Independent faster tank traversal; no strong new outdoor music identity |
| PS3 primary | Arena residents at 1100–1200; Valus positively visible by 1220; combat through 1500 | Shared soundtrack motifs at 1249–1252, 1366–1368 and 1422–1429 |
| PS3 secondary | Valus visible by 370; combat at 448–470; completion by 475 | `41492222.wav` support at 448.12–469.37, eight landmarks versus null two |
| Older PS4 | Sustained Valus room combat across 2250–3150, with repeated passages/deaths | `506704005.wav` support 2433.57–2489.30 (33/null 2); `41492222.wav` support 3044.14–3160.77 (81/null 2) |

Visibility brackets do not prove spawn instants. The music support intervals
contain matched landmarks, not file onset or the original activation. Some
source WAVs contain overlapping musical sections: primary `361694218` and
`365426874` align the same query landmarks with different reference offsets;
`41492222` and `506704005` likewise overlap. Those primary exact-cut identities
remain unresolved. The stronger secondary and older-source passages are
explicitly reviewed, with source version limits retained.

The preferred policy is **earned Valus admission plus allowed set 12**, with
moderate event-policy confidence. It is the smallest existing reliable earned
event explaining the positively identified boss passages. Different travel and
fight speeds argue against a mission-time trigger. Strongest alternatives are
a single bit 8 or single bit 4 throughout the fight; both lose an evidenced
playlist family and offer no better predicate. A 4→8 health/reinforcement switch
is lower ranked because repeated/shared motifs and camera/health gaps do not
establish such a transition. Starting bit 2 at infiltration, lieutenant or tank
admission remains a weak hypothesis, not a selected producer.

A second matcher search at density 20 (original density 30), twelve peaks and
one-second separation preserves the same principal boss alignments, with fewer
landmarks. It supplies a parameter-sensitivity control rather than score
calibration. Earlier cue_intro/bit-2 candidates remain scattered and weak in
both searches. Raw candidates, nulls, overlaps and weak references remain in the
music-only ledger. No timing residual became a server delay.

## Implementation and real runtime checks

The mission derives a durable `musicMode` from completed/interrupted state,
owned scene and phase. A positive arena clear transitions to `valus` and emits
`music/valus`; BAP projects cue1 marker 0, argument `[12]`. Native priority owns
the choice. Completion, accepted wipe and committed departure derive `stop`.
Observation restoration reasserts this state through ordinary typed commands;
it never uses the once-only speech map. Cold constructors stop only the exact
named cue1. Refresh, reentry and same-marker updates retain existing authority
age. A retry restarts the arena prerequisite and music stays stopped until it is
re-earned. The separate Taken script and constructor are unchanged.

Four new tests execute registered logic and the selected writer/refresh path.
They withhold or delay arena quota, submit stale scene/observation/generation
evidence, verify stopped cold publication, retain arguments/age across duplicate
input and real store reopen, exercise wipe/retry and committed departure, and
execute actual primary replacement admission. The terminal test dispatches the
real registered terminal and publishes its actual music command through the
production effects/writer. It intentionally ends before unrelated account
reward services; existing gameplay/native regressions cover their declared
completion paths.

The existing startup dependency test now requires exact stopped cue1 authority
alongside the two already adopted VO controllers; all other dependencies remain
unarmed. Its independent source fixture was not changed. An initial test failed
because it still expected cue1 to be unadopted; the corrected expectation checks
the intended new constructor instead of weakening a stop guard.

The final isolated check ran in
`a3950x:/tmp/d1-music-trigger-20261022-cerberus-vae-iii/source`:

```sh
go test ./v2/internal/game ./v2/internal/bap \
  -run 'Test(Cerberus|OrdinaryStrikePresentationSourceAndColdRegistration)' \
  -count=1 -v
```

All 21 top-level tests and their subtests pass. This includes four new music
tests, the archived report driver, ordinary/Taken progression, native Goliath
terminal controls, dependencies/checkpoints and ordinary cold registration.
The report-only driver is archived as `.go.txt`, not added as a permanent Go
test. Its 31 admitted contract steps and seven gameplay checks reach Results;
synthetic step time is not compared with source video time.

The [old-script and removal controls](controls/controls.json) still pass those
gameplay checks but omit active music. Removing the Valus music request makes
the actual selected-refresh positive test fail. Both controls ran only in owned
scratch, final source was restored byte-for-byte, and the complete focused check
ran afterward.

## Audio feedback and remaining limits

Each evaluation uses the same immutable [music-only ledger](audio-ledger-music-only.json.gz)
and [declared coverage](trusted-controller-coverage.json):

```sh
python3 tools/encounter_audio_evidence.py evaluate \
  --ledger progress_logs/2026-10-22-music-trigger-pass/cerberus-vae-iii/audio-ledger-music-only.json.gz \
  --candidate progress_logs/2026-10-22-music-trigger-pass/cerberus-vae-iii/runtime-final.json.gz \
  --coverage progress_logs/2026-10-22-music-trigger-pass/cerberus-vae-iii/trusted-controller-coverage.json \
  --out progress_logs/2026-10-22-music-trigger-pass/cerberus-vae-iii/feedback-final-music-only.json.gz
```

| Candidate | Compatible controller output | Missing output | Unscored |
| --- | ---: | ---: | ---: |
| Prior script | 0 | 3 | 162 |
| Final repair | 3 | 0 | 162 |
| Valus music removed | 0 | 3 | 162 |

All three media-choice evaluations remain **unknown**: there is no independent
registration of native selection occurrence, eligibility and required State.
The mask includes their source choice bits but does not prove actual selection,
playback onset or playback by the new implementation. The initial broader
ledger remains as history; the music-only view avoids grading unsearched VO.

Remaining gaps are earlier music/startup, shared ambient ownership, inner
eligibility/State and exact release audibility. These do not block the stated
best-effort boss trigger reconstruction. No live server, RPCS3, new audible
gameplay acceptance, commit or push was performed.
