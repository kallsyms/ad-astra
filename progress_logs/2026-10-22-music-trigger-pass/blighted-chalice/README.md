# Blighted Chalice music reconstruction — October 22

Ordinary Director **335** now drives the installed Family11 music controller
`0234f6c3:11:10 music`. The earlier audio pass covered its ten F5 speech slots
but did not implement this separate playback path. The five existing speech
controllers, enemy progression, deposits, boss attacks and rewards are unchanged.
Quest/Heroic aliases87/327/336 gain neither music capabilities nor an explicit
music constructor.

## Source and inferred policy

[Source branches](source-branch-summary.json) retain the exact verified
config`80d5807c`, descriptor`80d5808e`, event`7c58563f` and bank`80d58090`.
[Shared native proof](../shared-f11-native/native-contract.json) establishes
complete allowed-choice words, highest admitted bit selection, same-descriptor
handle continuity, and explicit `[0]` release. The six choices have null native
predicates. All use Switch`4a467c68`, the same descriptor and active-State row
flags`3f`. Active State is `d72f1b3f→6277173e`; native close returns it to
`2ca33bdb`. No F5 marker, StartTick, secondary-event fade or speech queue rule
was transferred to F11. The bank's other State group`556e3739` remains a
source-qualified global playback condition, not a server value added here.

Primary [wxIokoKtOTI](https://www.youtube.com/watch?v=wxIokoKtOTI) shows the full
TTK/April Update activity but does not film the selector or establish exact
platform/build. Secondary [gRMuv8Ikcfw](https://www.youtube.com/watch?v=gRMuv8Ikcfw)
is explicitly an At the Gates quest recording. It corroborates music and visible
route; it does not supply ordinary335 quest or reward policy. Existing guides,
route/package evidence and source qualifications remain in the
[prior report](../../2026-10-22-audio-rollout/strikes/blighted-chalice/README.md).

The new [frame manifest](frame-manifest.json) preserves **92 sampled frames**
across both complete recordings plus three native-resolution health contexts.
This is sampled visual review, not continuous playback. Both original media
clocks have offset0/rate1. Neither is registered to the synthetic runtime clock.
[Reviews](reviews.json) and raw matcher reports preserve positives, alternatives,
reference/query support intervals and shuffled-time nulls. An offset extrapolates
sample zero; it is not an audible onset.

| Context / source evidence | Chosen ordinary335 event and native allowed bit | Confidence / alternative |
| --- | --- | --- |
| A Taken combat75/80; locked exit85/90; Clear Room95. `305021489` supports85.73–214.90 (25 landmarks/null2), then259.83–264.57 (5/null2). Offsets77.578→216.410 differ138.832s, close to the authored138.824s loop. B has weaker overlapping opening support. | Owned Pits opening encounter permits **2**, retained through Hive/Husk waves. | Medium. The shared `96168811` arrangement also matches the opening; bit8 is the strongest alternative. Repeat cadence favors2 without proving the original callback. |
| A final gate280→travel290; B lock245→travel255. | Third qualified Husk deposit closes `[0]`; admitted departure also closes it. | Earned encounter boundary. No timer or unsupported travel row4 is introduced. |
| A earned boss595/610; later `96168811` support668.43–693.60 (8/null3), ref79.48–104.65. B boss425/440. | Qualified entrance-blight death plus worshiper clear allocates Malok and permits **8**. | Medium. Ref79–102 is authored under8. Exact musical onset could follow a different nearby combat boundary. |
| Low boss health A650 and B530/565. B `96168811` ref104.19–174.31 supports539.24–609.36 (17/null3); material beyond157.94 is outside row8's clips and belongs to16. | Existing final-quarter vitality gate (`<=3`) permits **16**. | Medium to lower for the exact trigger. Earlier health/loop transitions are alternatives; Wwise scheduling may retain an earlier passage across a switch. No fitted delay is added. |
| A terminal by728; B terminal by635. Row32 contains the short213–221s tail of `96168811` plus `79919379`, rather than a long combat loop. No independently accepted ending waveform match. | Qualified terminal plus bound-dead Malok permits **32**; results closes `[0]`. | Lower: authored-content/event inference accepted for this best-effort pass. Negative matching does not prove the ending absent. |

Rows1 and4 remain explicit unused music gaps; names or ordinal position did not
justify activating every row. Original mission callbacks were not recovered.
All four permitted nonzero values select rows of the **same audio descriptor**.
The native consumer updates its Switch on the retained handle; the server does
not generate a replacement age or a new start clock.

## Implementation and executed checks

The Director-only initializer publishes a complete cold `[0]`. The script emits
music commands directly as retained state, outside the once-only speech journal.
Current observer/VM restoration derives the earned mask from phase and Malok's
existing attack-stage high-water mark. It does not close music during a transient
observation reset. An admitted scene departure, accepted interruption or results
closes it. Matching checkpoint cancellation and ordinary same-epoch respawn
restore the earned choice; stale/foreign paths do not. Shrine retry/reentry
requires fresh blight/worshiper progression before boss music returns.

[Actual registered runtime](full-mission-runtime_test.go.txt) executes14 checks
and projects17 F5/F11 effects, including the unchanged five F5 speech outputs.
It is an archived offline driver; no permanent export flag or file-writing test
was added. [Before](runtime-before.json.gz) and [after](runtime-after.json.gz)
retain the real outputs and synthetic input steps.

The permanent `blighted_chalice_music_test.go` exercises the actual registered
script, persistent VM, native-shaped Started admission, production projector and
selected writer. Its main traversal decodes60 F11 publications. It forces real
refreshes after withheld/stale prerequisites, wrong deposit revision, unchanged
waves, premature boss reports, stale final health, healing, VM reopen, qualified
wipe/cancellation/respawn, retry and scene departure. It checks qualified ending
and results, and independently admits a replacement primary connection whose
constructor retains the earned opening vector. Alias and constructor scope are
checked separately. Shared codec tests pin the independent native schema and
complete-vector publication/retry semantics.

The old-script control fails on actual published `[0]` where earned `[2]` is
required, while the existing deposits/bound-boss-death gameplay test passes.
This demonstrates music sensitivity without making gameplay success depend on
music. Final check counts, hashes and exact remote tree are in
[validation.json](validation.json). The minimal remote copy needs **no additional
tracked captures or progress-log fixture** for these permanent tests; embedded
catalogues and existing fixtures are already under `v2/`, `internal/`, `testdata/`.

## Feedback and limits

[One frozen ledger](audio-ledger.json.gz) contains280 raw observations, preserving
all190 prior VO observations and adding90 F11 candidates. Sixteen are reviewed
positives:12 prior speech and four music passages. Trusted controller coverage is
identical before/after. Both feedback runs report12 compatible speech outputs,
four `unknown_runtime_controller_semantics` F11 observations and264 unresolved
identities. F11 potential emissions and complete vectors are retained separately;
no F5 compatibility, argument-media score, audible playback or timing grade is
borrowed. The actual writer checks establish publication and lifecycle, not
acoustic acceptance by a running client.

No RPCS3, native audio execution, push or commit was performed. Bulk recordings,
WAVs, decoded banks and frames remain remote/ignored. The report does not claim
that a lack of audio alignment removes a cue or that source quest choreography
is identical to ordinary335.

## Final review addendum — earned finite ending

Review identified a reachable migration edge: a legacy save already in
`mission_complete` could receive row32 on observer restart solely because
`completed` was true. That finite ending was not earned by the current music
producer. The qualified Malok terminal now records presentation-only
`musicEndingEarned`; completed restoration permits32 only when that flag is
true, otherwise it publishes explicit `[0]`. Postgame remains stopped.

A new actual-writer test persists a legacy completed save without the flag,
reopens the real VM, restarts observations twice and verifies `[0]`. The existing
full traversal still earns32 through current terminal/death witnesses, retains
it through VM reopen, and closes it at results. The pre-guard script is
reconstructed byte-for-byte from the initial validation hash as a negative
control; the legacy writer assertion detects its unwanted `[32]` output.

[earned-ending-validation.json](earned-ending-validation.json) supersedes the
initial source hashes and adds the follow-up checks/control receipts. Earlier
runtime, waveform and feedback artifacts remain preserved; the same reviewed
coverage and before/after feedback results still apply.
