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

## 2026-09-18 scoped correction

Private transition fixture projection now separately rewrites typed membership
entries after the existing authority-flags rewrite. It requires a retained
requested reference matching the active mission spec, live generation, an
uncrossed transition, a valid single-group table, and its group0 private
destination entry. It updates only GroupStates[0] for that destination and the
public source matching the transition's retained Current index/kind. Missing
Current does not authorize guessing a public source. Other group bytes,
members, readiness, counters, identity, peer tails and load fields are retained.

The same correction applies to qualified tables at any private admission stage;
Restoration's primary preload also contains a table. Sparse source-ready rows
are unchanged. This is not a global membership rewrite, and does not synthesize
abdication or change the handoff state machine.

Tests decode the native primary-ready tables for Restoration, Dark Within and
Warmind, verify exactly one source/destination pair, and exercise live generations
0,3,5,37,255 with state-only authority (no Flags). Whole-body comparison verifies
that only the intended member bytes change. Other cases cover unrelated groups
and members, missing/mismatched context, crossed transitions, malformed bodies,
absent tables/destinations, sparse source-ready fixtures, input immutability and
idempotence. The previously integrated bounded preload bit-read fix is a local
prerequisite; only the new member correction is needed for integration.

Validation passed: focused private-generation tests and full
`go test ./v2/internal/bap -count=1` (16.4 seconds). No live trial was performed
by this agent; the Warmind owner controls the next matched boundary attempt.

## 2026-09-18 remaining session-context review

No further stale session value was established in live5481. The private72
member has no peer blob and a zero tail. The public88 member's tail exactly
matches the live role4 C03 service token. Its78-byte peer blob matches the live
Current88 reference in C15 frame1672 in77 bytes; only byte38 differs, response3
versus client1. Native58321 also has3 there. This falls within the existing
response-owned32:44 span, deliberately preserved by the peer projector; the
other transport and security bytes match the live reference.

The96-bit Load field is `0030000000040000811c9dc5` in native and live. Its first
43-bit tuple decodes flags0/state0/value0; the following typed53-bit load event
has state0/flags0/ordinal-1/hash811c9dc5. The optional owner token is absent.
There is no nonzero captured load destination/token to rebase in this row.
Ready=true, Count1, Owner1 and Group0 match native in both populated members.
Revision30 was acknowledged. No additional rewrite was recommended. This review
used saved packet data and existing codec definitions, with no live controls.
