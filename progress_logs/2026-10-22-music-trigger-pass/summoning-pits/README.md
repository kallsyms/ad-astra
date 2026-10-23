# Summoning Pits music reconstruction — 2026-10-22

Ordinary Director node 304 now runs its two authored music controllers from
earned encounter events. `cue1` (`62b032e4:F5:0`) starts with allowed bit 2 when
Ghost deployment begins gate defense and stops after the final required gate
quota. `cue2` (`62b032e4:F5:1`) starts with allowed bit 2 when qualified Phogoth
damage releases the boss and stops at the corroborated terminal. No wave or
health progression is assigned arbitrary higher bits. The ten accepted
narration emissions, gameplay gates, populations and rewards are unchanged.

This is a lower-confidence best-effort event reconstruction. Both recordings
show the interaction, defense, lower travel, boss combat and ending, while
their cue1/cue2 fingerprints remain weak. The primary gate candidate has four
landmarks versus a shuffled maximum of three; boss candidates have at most
three, equal to that controller's null maximum. Secondary candidates have at
most three versus two, with several concentrated in loading. No music identity
has been promoted to supported, and weak matching does not establish silence.

The stronger discriminator is installed spatial eligibility. [Source location
joins](music-locations.json) identify cue1's exact `F58:42` as
`tv_audio_uppercitadel`, a map 12 volume covering the Gatehouse fight. Cue2's
exact `F55:41` is `wormway`, whose FNV1 hash `f25cea8d` matches the independent
spatial contract for map 14 / Current 112, the boss region. The authored tables
provide allowed choices; the chosen starts are inferred from earned defense
and active boss combat. Earlier room entry is the strongest alternative.

| Observed progression | PS3-labelled bsiQOcja7-o | Older VQKkhagMGOw | Policy |
| --- | --- | --- | --- |
| Gate deployment and defense | Ghost visible 90s; Runes Decoded by 100s | Approach 330s; defense by 400s | Start cue1 on accepted deployment |
| Last gate combat and travel | Combat 220s; travel by 240s | Combat 620s; travel by 660s | Stop after earned final quota |
| Phogoth | Objective 320s; fight through 550s | Objective 960s; boss alive 1450s | Start cue2 on accepted damage/release |
| Terminal | Explosion 570s; Complete 580s | Boss alive 1450s; Mission End 1500s | Stop at corroborated terminal |

The [full timeline](timeline-and-policy.json) records sampled-frame hashes,
version limits, ranked alternatives and raw bank event paths. The primary's
exact patch remains unverified. The pre-TTK secondary includes a creator intro,
orbit and loading before playable Moon footage; its original media clock stays
at origin 0. No sampled interval or fingerprint offset becomes a server timer.

Raw banks [816572e7](816572e7-verified.json.gz) and
[816572e8](816572e8-verified.json.gz) verify primary Play plus active State, and
secondary Switch `a26a34dd→2f056c5d`, native Stop with `DelayTime=20000`, and
State reset. Marker 255 uses that authored lifecycle; there is no server delay
or ending-mask call. These banks are shared with other content. Pits' parameter
tables are independently joined through its own descriptors/events and cannot
be transferred to another strike merely because the bank matches. Required
global State and exact native eligibility/callback timing remain unresolved.

The real registered full runtime emits the same ten narration records plus four
music start/stop records and reaches Results. The selected-writer fixture
decodes actual refresh publications for cold/stale/withheld negatives, earned
deployment/release, all three waves, retained age through observation reset and
persisted VM reopening, accepted wipe/cancellation/respawn, fresh retry ages and
committed departure. The final focused run passes 19 top-level tests / 51 cases.
The [old-script control](old-script-control.log.gz) fails the new music check
while the unchanged gate/boss/Results gameplay test passes.

On the same 160 observations, five supported identities and trusted narration
coverage, [before](feedback-before.json.gz) and [after](feedback-after.json.gz)
sound feedback are unchanged: four possible narration bindings with unresolved
action roles, one ending identity outside coverage, 155 unscored observations.
Music branch/timing remains ungraded. This is an implemented event policy with
explicit evidence limits, not an audible coverage gain or native gameplay pass.
Intro/ascent/loading ownership, higher branch schedules and ending narration
scheduling remain unchanged.

[Validation](validation.json) pins commands, control, tested source and hashes.
The minimal Go source tree already includes all needed small fixtures; no extra
tracked capture files are required. No shared map entries, RPCS3, commit or push
were needed.
