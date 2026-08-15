# Server-Driven `patrol_plains_com01` / `oasis` Load Attempt

Date: 2026-08-11

## Goal And Constraints

Blind-fire the release activity `patrol_plains_com01` with the intended slice
set `oasis`, accepting any error-free UI or world rendering as success. The
destination selection had to be server-driven. The EBOOT used for the final
control contains only local SignOn compatibility and the raw content-manifest
signature bypass; it contains no activity-key, slice-set, or resource-selection
patch. Its provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest-20260811.patches.json`.

## Static Destination Evidence

- `FNV1("patrol_plains_com01") = 0x07c2bdb2`.
- `FNV1("oasis") = 0x299009a8`.
- Extracted root resource `0x80d00008` begins with activity key
  `0x07c2bdb2` and points to scenario resource `0x80d00042`.
- The scenario contains the `oasis` record near offset `0x700`; its
  activity-local slice index is `46` (`0x2e`) at offset `0x73c`.
- The raw manifest was augmented only to register the installed `0280_4` and
  `0280_5` package revisions. This made the package rows discoverable; it did
  not select the activity or slice.

The local extracted resources and manifest are under
`.d1/runlogs/patrol-plains-oasis-20260811/`. They remain ignored working
evidence rather than durable capture artifacts.

## Server Implementation

v2 now accepts `-activity-key <uint32>`. During the experimental Venus
peer-reservation sequence, it scans outbound selected-account membership
bitstreams and replaces every occurrence of the captured Ishtar activity key
`0x0385bdb2` with the requested key. The rewrite is bit-aligned rather than a
five-byte byte-window substitution because the same 32-bit key appears both at
bit offset 1 and on byte boundaries in the replay families. Unit tests cover
both alignments, nonmatching data, and non-membership rows.

This is a final outbound projection and therefore applies to both ordinary and
direct selected-account sends after the live peer/token rewrites. A value
larger than 32 bits is rejected at startup. With no `-activity-key`, existing
behavior is unchanged.

## Runs

### `server-driven-03`

This was the first live attempt with `-activity-key 0x07c2bdb2`. The client
advanced through launch, and the user observed an unidentified render for a
short period before the session failed. Trace review later confirmed that the
target key had reached late selected-account membership rows. The run was
useful as the first positive but did not preserve a reliable view of the short
world interval.

### `server-driven-04`

This run polled PINE screenshots repeatedly during launch and appeared frozen
in the flight tunnel. RPCS3 remained alive at high CPU, but the protocol flow
reordered and stopped at world kind-`0x06` ordinal 16, before the later
peer-prep/membership phase where the activity key is emitted. The target key
therefore never appeared. This is a timing-disturbed automation result, not a
negative verdict on the server projection. The runtime sample and screenshots
remain under the run directory.

### `server-driven-05`

The clean control avoided PINE screenshot polling during the launch and used
an external macOS screen recording. The server emitted the requested activity
key five times in selected-account membership rows:

- connection 1, context 48;
- connection 1, context 51;
- connection 2, context 25; and
- connection 2, context 28 twice.

The packed bit-offset-1 window is `83e15ed940`, which decodes to
`0x07c2bdb2` beginning at bit 1. Relevant trace lines are connection 1 lines
170 and 178 and connection 2 lines 162, 167, and 172 under
`.d1/runlogs/patrol-plains-oasis-20260811/server-driven-05/traces/`.

The client then rendered a first-person gameplay world for roughly 15-18
seconds. Radar, reticle, ammo (`30/196`), ability, and super HUD elements were
visible. World shaders were severely overexposed and horizontally smeared, so
the geography could not be identified visually. The screen then went black and
the client returned `baboon`, matching the still-incomplete encrypted
`bdConnection` replication stream already known from the Ishtar load.

The durable positive screenshot is
`captures/rpcs3/venus/20260811-patrol-plains-com01-server-driven-world-hud.png`
(SHA-256
`9019465bc16366c5dcb36651cfdf42326695a997973f5817d9aaec9e7b640ba0`).
The ignored source recording is
`.d1/runlogs/patrol-plains-oasis-20260811/server-driven-05/launch-screen.mov`
(SHA-256
`a488fabe35643952e0fac85f067fff27ad5823e74d0e13b0798b49adaa80a73f`).

RPCS3 also opened the target Venus activity packages
`ps3_venus_activities_activity_03f5_{0,1,2,3}.pkg` and related
`ps3_arch_fallen_com01_0753`, `ps3_arch_vex_com01_0767`, and
`ps3_race_set_all_com01_0771/0773` packages while constructing the world.

## Result And Remaining Boundary

This is a positive server-driven arbitrary-activity result: the requested
`patrol_plains_com01` key was on the wire and the client rendered a gameplay
world without an activity-selection client patch. It is not yet independent
proof that the selected slice was `oasis`. Static package data connects the
activity root to scenario `0x80d00042` and identifies `oasis` as local slice
index 46, but no live server-side slice-selector field has been isolated or
projected. Exact arbitrary `activity + slice_set` control therefore remains
one step short: activity is directly controllable; slice choice is still
inferred from the target activity's package graph/default behavior.

The session lifetime remains bounded by the same missing peer sequence-3
56-byte plaintext and later encrypted replication stream documented for the
Ishtar load. Repeated PINE screenshots should also be avoided during this
timing-sensitive launch until their perturbation is understood; record
externally and extract frames afterward.

Verification after implementation: `go test ./...` passed.
