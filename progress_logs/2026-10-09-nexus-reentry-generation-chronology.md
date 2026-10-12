# October 9, 2026: independent Nexus generation chronology

The native owner retained a complete 7,445-frame trace prefix through the first
ordinary Nexus306 Servitor kill. Independent canonical ELF-descriptor decoding
consumed all 425 C06 batches, 694 records and final zero padding with no failure.
All 147 records for `0a302429:1:13..15` agree with the retained serving inspector's
sequence and scalar field codes. No emulator action or source mutation was
needed for this audit.

| Wire event | Frame | Sensor13 sequence | Generation presence |
| --- | --- | --- | --- |
| Original C06 seed | 5350 | 1 | Explicit 1 |
| Last report before Commons return | 5526 | 39 | Omitted |
| Re-entry S05 authority reset | 5810 | Separate stream 26687 | Explicit 1 in reset authority |
| Re-entry S05 authority | 5821 | Separate stream 26689 | Explicit 2 |
| Re-entry C06 seed | 5829 | 1 | Explicit 2 |
| First following sparse C06 | 5830 | 2 | Omitted |
| New sparse sequence exceeds old watermark | 5992 | 40 | Omitted |
| Final reference count 0 / consumed quota 1 | 6963 | 103 | Omitted |

Authority 2 precedes the generation 2 seed by 381.681 milliseconds. Sensors14
and15 receive the same explicit seed at records17/18 of frame5829, while
sensor13 is record16. Every later sensor13 record in this prefix omits its
generation field. Omission is distinct from zero and does not independently
authorize adopting current authority. The quota value is not, by itself, an
owned-kill counter; the native owner retains separate attack/statistics proof.

All selected records use primary connection 1. C03 appears only before the
initial N/GEN admission; no C0E appears in the retained prefix. Ordinary
C19/C20 map-control metadata is retained. These observations constrain the
wire chronology without asserting every in-memory core lifetime. The
independent source reviewer owns the retained-sequence/admission diagnosis and
fix; this lane changed no serving code.

The compact independent fixture is
`captures/rpcs3/analysis/20261009-nexus-sparse-generation/native-reentry-generation-chronology.json`.
It retains eight complete schema-only C06 bodies, 15 selected S05 authority
record bodies, 147 compact record locations, scene events and exact hashes.
Selected-account/authentication envelopes are excluded. S05 authority is
decoded from native `8080071e`; its remaining mirror/tail bits stay explicit
unknowns. Eight body hashes and 15 authority record bit extents/hashes passed
independent checks.

The canonical decoder ELF is SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with patch manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
This is decoder provenance, separately from the native trial's runtime and
reviewed server24cf provenance in
`captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-ngen-entry.json`.
No Go build or test was run for this evidence-only lane.
