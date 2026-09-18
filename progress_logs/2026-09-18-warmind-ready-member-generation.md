# Warmind L private-ready membership audit: 2026-09-18

L reaches the physical Loading boundary with Current88 and Requested72, then
reports State4 without abdication. The compact normalized native/live receipt is
[warmind-l-ready-member-generation.json](mission-initialization-20260917-evidence/warmind-l-ready-member-generation.json).
It contains no service tokens, peer identities or full transport payloads.

The missing-response hypothesis is ruled out at State4: primary C15 frame6555
and source frame6557 at1789717081.518 receive sparse S0b frames6558/6559 within
2ms. Their only authority field is State4; revisions31/12 are acknowledged by
C24 frames6563/6564. Earlier State3 revisions30/11 are also acknowledged. Native
58321/58327 likewise have only State3 in their authority delta, with no flags
field omitted by the live rewriter.

The **appended primary-ready member table** is different. Existing
`decodeTowerMembership` successfully decodes native58321 and live5481 as
1758-byte bodies with forty slots. The two populated slots are:

| Slot | Index / kind | Ready | GroupStates[0], native | GroupStates[0], live | Live requested flags |
|---|---|---|---|---|---|
| 0 | 72 / 0 | true | 10 | 10 | 5 |
| 1 | 88 / 1 | true | 10 | 10 | 5 |

Both have Flags1, Owner1, Group0, Count1, Status0, Counter0, and nineteen other
GroupStates bytes equal to zero. The remaining38 member indices are -1.
The public member's peer-token tail is correctly rebased; the private member's
tail is zero. Load bytes match exactly. These are not empty/unready table entries.

`rewritePrivateTransitionFlags` only updates an authority delta containing the
matching requested reference. It therefore skips this state-only ready delta
and never changes the appended member values. The live preload correctly
acknowledged flags5, while these two member values remain captured10. This is a
concrete generation-consistency omission. The existing codec uses GroupStates[0]
as `memberVersion` when observing/generating membership; this audit does not
independently recover the client's full consumer semantics or prove causality.
Use the typed table for a bounded correction, not the diagnostic bit offsets.

For reproduction, member0 begins at Body bit138 and its first GroupStates byte
at236; member1 begins468 with that byte at566. Both were independently checked
against the full typed decoder. Native primary-ready precedes primary C20
abdication by8.016170 seconds. L instead reaches State4 after708.665044 seconds,
without C20/C19 or Current72 in the inspected boundary interval. Timing alone
is not evidence to synthesize abdication or force a destination.

Validation used a temporary read-only package test invoking the existing full
membership decoder and native fixture loader; it passed and was removed.
Normalized C15/S0b prefixes were also decoded with the existing Python bit
reader. JSON syntax validation passed. No runtime changes or live controls.
