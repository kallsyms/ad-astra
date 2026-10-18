# Shared dialogue and Darkness Zone audit — October 17

This is a static analysis report. No production source, emulator state, or
running server was changed. The companion [findings.json](findings.json)
contains the protocol findings, exact explicit command sites, source hashes,
and bounded follow-up questions. Per-activity guide/transcript comparisons and
the independent package inventory belong to the other audit lanes.

## What the current implementation actually emits

Five of the 53 ordinary/special gameplay kinds have direct family-5 sequence
commands in their mission-serving paths. The other 48 have no direct F5 start
sites in their activity projectors. This is a source-emission finding, **not a
claim that those activities are silent**, that every missing transcript line
requires a packet, or that the sequence inventory is a spoken-line denominator.

| Activity | Active command sites | Stop sites | Unique active controllers |
| --- | ---: | ---: | ---: |
| A Guardian Rises | 33 | 3 | 29 |
| Restoration | 13 | 4 | 11 |
| The Dark Within | 16 | 8 | 14 |
| The Warmind | 23 | 3 | 23 |
| The Devils' Lair | 9 | 2 | 8 |
| Total | 94 | 20 | 85 |

These are declaration sites across four files: `guardian_effect_commands.go`,
`guardian_scene_commands.go`, `story_effect_commands.go` (three activities),
and `devils_lair_effect_commands.go`. An active command can update arguments
on an already running marker; it is not necessarily a fresh playback. Lexical
categories for the 94 active sites are 51 dialogue-name candidates (`seq_d_*`),
22 music-name candidates, and 21 other/opaque sequences. Those categories do
not establish the contents of a sequence asset.

Guardian's commands are live serving code. All 24 active effect cases have
callers in the owned trigger/interaction paths, combat trigger map, Ghost/light
cue tables, or `guardian.effect` commands. Its path is
`sendGuardianEffect[Locked]` → `guardianEffectCommands` → typed publication;
it is not an abandoned replay table. Restoration/Dark/Warmind reach
`storyEffectCommands` through `activity.projectCommand` and the fallback
projector. Devils' Lair reaches its builder through
`projectDevilsLairState`, with explicitly handled late effects taking a
separate branch. See the exact sites in the JSON.

There are additional shared paths: the bounded Ishtar map-28 ambient-music
policy, generic public-event incoming/completion sequences, family-6 movies,
and native actor/AI/event sequences. They are outside the direct activity F5
site count. Movie audio/subtitles must not be counted as absent merely because
there is no separate dialogue command.

## Sequence publication and native playback

Family 5 uses component `808026b9`, authority `808029a1`, with mandatory
`StartTick`, marker byte, up to three uint32 arguments, and a sensor reference.
There is no sensed schema on these controller descriptors. The concrete native
callback and layout were recovered in the retained
[sequence-consumer audit](../../2026-09-17-sequence-clock-consumer.md), with
independent capture examples and the analysis ELF/patch-manifest provenance.

- `00c8e164` considers starting when the received marker differs from the
  stored marker and is not 255. Marker 255 stops. Changing the clock alone is
  not a demonstrated restart mechanism.
- `00c8dff0` requires the configuration's sequence reference at component
  `+0x44`. Duration at `+0x48` and mode at `+0x54` affect expiry. Mode 2
  bypasses the duration-expiry test; it still seeks by elapsed playback age.
- `00c8d988` computes elapsed playback from the owning activity clock minus
  the authoritative start sample, divided by that activity's clock frequency.
  A stale activation can seek forward or fail expiry. A universal 10 Hz or
  30 Hz conversion is unsupported.

Current `bindSequencePublications` samples new activations at the final S05
publication minus one; a same-marker update retains the old sample unless the
server command explicitly requests restart. A stop retains arguments when
omitted. Full authority reset on the wire is separate from proof of a native
playback restart. Whole-write retry and replacement baselines preserve the
typed state; they do not implement an audio-priority queue.

The durable mission outbox, script event deduplication, Guardian delivery
latches, and serial socket writer provide ordered command delivery/retry.
They do not establish subtitle completion, cross-speaker priorities,
interruption/preemption, drop-versus-resume after death, alternate line choice,
or per-player heard-history. No general dialogue/subtitle scheduler or spoken
line acknowledgement API was identified in the current Go/JS source.

`authoredStrikeBaseline` explicitly stops F5 controllers **only in its selected
registries**. Other declared F5 controllers can instead receive generic
reset/authority-absent initialization (`sensor_initialization.go:126`), or be
excluded by owned placement rules. These are different wire states. The first
five Venus stories and Exclusion Zone have separately scoped dialogue/music
registries outside their baseline registry sets; Coming War explicitly
includes its dialogue registry. Do not report all later dialogue as explicitly
force-stopped. The shared native stopped constructor is not proof that an
independent event/AI path cannot execute an asset.

## Darkness, death delay, and checkpoint recovery are separate

| Mechanism | Established behavior | Boundary |
| --- | --- | --- |
| F34 `hard_wipe_globals`, authority `808004a4` | Two booleans, a small enum, and an embedded activity timer; native status/countdown consumers | Exact Darkness Zone HUD/restriction semantics of each field remain unresolved; no proven living-player kill command |
| Activity variable `11fec628` | `minimum_seconds_to_respawn_darkness`, real32 30 in the two installed strike initializer lists | A minimum death/respawn delay is not a zone-entry toggle or a server wipe countdown |
| F16 lifetime, authority `808008a3` | Phase/map/lifecycle, spawn override, and other retained fields | Phase changes and named spawn points do not independently prove a Darkness Zone transition |
| Mission checkpoint policy | Scene/phase eligibility, verified solo-death countdown, owned unload/reconstruction, retry and player readmission | Checkpoint capability is not retail zone-boundary parity or a full-party wipe policy |
| C15 Extra/Goal and membership Load | Independent client reset and slice-load machines, explicit native player-spawn completion | Restoring an idle load tuple can skip native spawn work after restricted-respawn recovery |

The retained Crota consumer evidence identifies F34 component `80800680` with
authority at `+0x108`: getters `00c07ce0`, `00c07ce8`, `00c07c54`, timer query
`00c07c60`, slice predicates `00391574`/`00391980`, presentation builder
`00392820`, and activity-status copy `00392930`. See
[the source/native record](../../../captures/ps3/analysis/20261007-encounter-workflow/council-song-bindings.json)
and [current native notes](../../../notes/crotas-end.md#oversoul-native-bindings-and-generated-lifecycle).
These observations justify countdown/status descriptions, not semantic field
renames or a lethal-expiry implementation.

The current shared checkpoint countdown publishes F34 true/true with a running
timer after an eligible verified solo death. Respawn can cancel a pending
countdown and clear it before reset begins. Reconstruction applies an Initial
lifetime, then resumes Playing with fresh readiness; completed writes and exact
admission receipts control those changes. This is a real existing recovery
path, independent of whether the preceding live Darkness warning was correct.
Restoration and other legacy projectors also emit explicit F34 transitions
during gameplay. Their values must be recorded rather than described as no
Darkness implementation, while their full retail presentation meaning remains
unqualified.

For TTK-era variants, use the contemporary primary source: Bungie's
[August 27, 2015 update](https://www.bungie.net/7/en/News/article/13430/7_Bungie-Weekly-Update---08272015)
states that Nightfall wipes would stop sending fireteams to Orbit and that the
death timeout becomes 30 seconds, matching normal raids. Generic wiki tables
describing the Year-1 Nightfall penalty cannot bind installed PS3 1.24.

## What remains to establish

First join each intended guide/transcript beat to its exact sequence asset,
controller/registration, and an actual serving command or a recovered native
automatic producer. A suggestive name or a transcript's order cannot recover
the trigger volume, queue policy, marker, delay, or difficulty overlay. A known
command absent at a captured boundary can be a supported omission; an unnamed
line without this join remains unresolved.

For Darkness Zones, establish the native UI/respawn predicates and their
current-slice inputs, then compare entry, exit, post-boss clearing, wipe,
reentry, reconnect, and difficulty/party behavior. Do not use checkpoint tables
as that denominator. Crota's Weight of Darkness, Deathsong and Oversoul effects
are mechanic-specific native entities; they are not evidence for the common
respawn-restriction toggle.

No Ghidra instance was discoverable during this audit. Existing verified
decompilation/capture records supplied the bounded consumer findings above;
no new disassembly, package mutation, native run, or gameplay/audio observation
is claimed. The JSON records focused next questions without implementing them.
