# 2026-10-09: Local convex odd-count storage

The bounded geometry workflow review found a small rejection in the existing
PS3 HK2012 local-convex reader. Six manifest-selected Dust resources use the
already recovered single-section `0x11` profile, with 17 odd-count primitives
among 68 hulls. The record starts advance by the vertex count rounded up to an
eight-byte storage unit. Each odd count ends in four zero padding bytes.

The decoder now consumes that rounded storage extent, retains the padding
separately and requires it to be zero. Primitive pairing, contiguous starts,
complete stream consumption, supported flags and all authored bound endpoints
remain mandatory. This changes only
`tools/package_havok_local_convex.py` and its new focused test file. The parent
approved this narrow scope before implementation; Cyclops released tool
ownership and retained an unchanged reader for its separate Earth query.

The independent package evidence is
`captures/ps3/analysis/20261009-local-convex-odd-count/retained-byte-fixture.json`.
It embeds the six small resource bodies, their hashes and verified selected
entry/block metadata. All resource bytes match the retained extraction, and
the reported compressed block SHA1 values match their manifest records. The
original reader, SHA256
`87232c49e979776c1d00a622d90bbcc893f130523042dfc0382ca214e7b64852`,
rejects every unchanged fixture at an odd-count record; the control is in the
sibling `negative-control.json`. The small code diff and final source hashes
are in `decoder.diff` and `source-manifest.json`.

The focused run passed 33 tests across the local convex, regular convex,
static render and terrain readers. New cases require each padding byte to be
zero, reject overlapping record starts and incorrect storage extents, preserve
unsupported profile/kind/section guards and require finite decoded vertices
to reproduce authored endpoints. The existing even-count Dust fixture still
decodes 22 hulls. The independent Will geometry validator also passes its
three primitives, 40 vertices and nine preserved spans; it continues to report
no accepted floor or combat pass.

The broader render hypothesis was deliberately stopped. Shadow's stride 4/20
resources have not been joined to a game vertex-format binding. Trying the
local emulator's packed signed 11/11/10 interpretation does not reproduce all
authored endpoints, so these render profiles remain unsupported. Mixed
compressed shapes, runtime convex margins, active collision layers, standing
clearance and native settling require separate evidence. No Ghidra batch,
emulator access, runtime mutation or new landing claim was made in this pass.

Cyclops independently accepted the exact frozen reader/test hashes, matched
all six resources and four-block provenance, reran the 33 tests and reproduced
all six expected old-reader rejections. Its separate receipt is
`captures/ps3/analysis/20261009-local-convex-odd-count/review.json` (SHA256
`a7ab0037ba0d14ac1e1bef5ce8efc250834c299e44df7560c31ad94b12a66d70`).
