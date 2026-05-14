# Bootflow Stage Hints

Static string tables in the original `EBOOT.elf` give useful labels for the
numeric manager stages we were patching. String offsets below are file offsets;
runtime VAs are `offset + 0x10000` in the decrypted EBOOT layout.

## Internal Stage Names

A pointer table at file offset `0x11d4d28` maps stage indices to internal names:

| Stage | String |
| --- | --- |
| 17 | `bootflow:package_registration` |
| 18 | `bootflow:bap_signin` |
| 19 | `bootflow:investment_signin` |
| 20 | `bootflow:profile_setup` |
| 21 | `bootflow:prepare_for_orbit` |
| 22 | `character:signin` |
| 23 | `character:prologue` |
| 24 | `cleanup` |
| 25 | `setup:orbit_loading` |
| 26 | `setup:orbit` |
| 27 | `setup:activity_session_creation` |
| 28 | `setup:matchmaking` |
| 29 | `setup:activity_host_setup` |
| 30 | `setup:prologue_intro_loading` |
| 31 | `setup:orbit_outro` |
| 32 | `setup:activity_world_transition` |
| 33 | `activity:initial_slice_set_loading` |
| 34 | `activity:physics_join` |
| 35 | `activity:in_world` |

Earlier stage-skip experiments therefore pushed the client well past the
login/character bootflow into orbit/activity setup territory. Treat those
patches as diagnostic only; they are not evidence that the server has correctly
implemented account/profile/character login.

## User-Facing Progress Names

A second pointer table at file offset `0x11d9830` contains progress/UI labels:

| Index | String |
| --- | --- |
| 11 | `bootflow package registration` |
| 12 | `bootflow bap signin` |
| 13 | `bootflow investment signin` |
| 14 | `bootflow profile setup brightness` |
| 15 | `bootflow profile setup screen bounds` |
| 16 | `bootflow profile setup subtitles` |
| 17 | `bootflow fireteam create` |
| 18 | `bootflow prepare for orbit` |
| 19 | `character start` |
| 20 | `character selection` |
| 21 | `character creation` |

This suggests that a real private-server path to character select/creation
should naturally pass through profile setup and fireteam creation before the
`character start/selection/creation` UI labels are reached. If a patch jumps
straight from BAP/investment to orbit/activity stages, it is probably skipping
required server-populated state rather than advancing correctly.

## Server-Side Implications

- Stage 18 (`bap_signin`) and stage 19 (`investment_signin`) are the first
  server-critical blockers after SignOn, bdAuth, lobby auth, and `/m`.
- Stage 20/21 are likely profile setup / prepare-for-orbit gates, not arbitrary
  waits. They should be satisfied by account/profile/character data and local
  settings flow, not by stage skips.
- Stage 22/23 are explicitly `character:signin` and `character:prologue`. These
  are better milestones for the current server goal than the later stage-35
  render/list probes.
- Stage 24 is `cleanup`; repeated handoffs back to stage 24 with params/errors
  are failure recovery paths, not useful forward progress by themselves.
- Stage 25+ are orbit/activity setup. Reaching them via patches before the
  character selection/creation labels are naturally reached is likely a false
  route.

