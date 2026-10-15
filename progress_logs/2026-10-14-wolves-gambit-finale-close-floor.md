# Wolves220 finale: cached close-floor query, 2026-10-14

Root requested a finite static floor query near the remaining finale enemies
at approximately [105, 52, -148.6]. The sole controller reported that ordinary
movement from the previously qualified western stance stopped at a visible
wall near Y45.83; a higher northern stance also left the aim blocked. No
runtime controls, reads, writes, settings, DB or implementation changes were
performed by this source-review lane. No new assets were fetched.

The existing Current 128/map 16 cache already contained the following accepted
candidate across that wall:

`[105.49059610001314, 51.75219695467242, -148.42428505981604]`

Its exact source binding is descriptor 8100ad55 → compound 8100ad82 →
instance 793/import i88 → asset 8100f93c → convex primitive 63. The floor plane
at this XY is Z=-148.52428505981604, and the requested root is 0.1 above it.
Its normal is effectively [0, 0, 1]; independently recomputed polygon edge
clearance is 0.965735813 m, exceeding the original 0.65 m support margin.

All 160 declared asset headers and all 3649 imported full poses were screened
against the standing volumes. Both the original box (XY±0.35, requested
Z+0.15 through Z+2.1) and a taller box through Z+2.5 have exactly one header
overlap: instance 1533/asset 8100b5bd. Decoding that asset's actual convex
primitives excludes all collisions with both boxes. There are no missing
detailed assets for these volumes.

A nearby western alternative is
`[103.52750271135257, 51.932499171914344, -148.41999740839006]`, supported
by instance 1032/import i18/asset 8100b809/primitive 0. Its floor is
Z=-148.51999740839007 and its recomputed edge clearance is 0.892499920 m.
The same bounded headroom checks pass.

The owner was given both exact points as soon as replay completed. These are
source-supported candidates, not native landing or line-of-sight acceptance.
All 81 unjoined inline box instances, runtime active layers, physical convex
margins and dynamic actors remain explicit limits. The owner retains original
identity/physics/landing guards and native settling checks.

Evidence is frozen in
`captures/ps3/analysis/20261014-wolves-gambit-finale-close-floor/receipt.json`
(SHA256 `b6c0f6a79a20020d6c7201fe84b160a2a8325f186a8bb9b3cccffbb669e6cd44`).
The packet retains the raw compound/descriptor, the two support assets and the
sole headroom-overlap asset, all 160 header summaries and pinned readers.
Its standalone `replay.py` reconstructs every pose from durable source bytes;
the resulting two records exactly match the earlier 40-asset cached replay.
