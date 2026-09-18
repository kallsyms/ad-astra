# Devils' Lair completion policy (2026-09-18)

The generic owned mission-complete transaction now supports the normal strike.
This is a preservation policy, **not a captured strike ending**. The available
July hardware recordings stop after Walker gameplay/checkpoint activity.

[Compact evidence](mission-player-state-20260917-evidence/devils-lair-completion-policy.json)
records the native launch identity, static history mapping and controller layout.
July27 main frame1064 selected-character root6 is161bits, values
`299,-1,-1,8,<session token>,false`. Thus completed status uses activity299 and
value8 with the owned live token and final boolean true. Index299 is decoded,
not inferred by extending the story mission index sequence. The true boolean
and common completion flow are reconstructed from the story implementation.

Activity4227723344 maps to completion flag2337840961 (`8b589f41`), source slot71,
runtimeID00ba. The existing package mapping/normalized source table supplies this
slot at runtime. Only this history entry becomes true; no Director all-flags or
quest baseline is invented.

The [original D1 walkthrough](https://www.gamerguides.com/destiny/guide/walkthrough/earth/the-devils-lair)
lists2200XP and an unspecified armor upgrade. The server explicitly uses
`historical-guide-fallback`2200 completion XP, separately from combat XP, once
per owned activity instance. No concrete armor identity is established, so the
item list is empty. No item placeholder or armor RNG claim is made. Strike
quest advancement is unsupported: the existing quest helper returns
`not-applicable`; it does not manufacture a quest/successor or bonus500XP.

## XP-only completion and retry

Zero-item policies bypass pending reward-slot reservation and never publish an
empty selected-membership delta (which would reset the next ordering index).
They set `DeferItemsUntilReturn=false`, leaving nothing for Continue/reconnect
delivery. The durable award still owns XP, completion timestamp and history.
A failed transport publication retries from that same receipt, emits the current
progression/history and schedules the existing countdown. Existing item-bearing
mission delivery semantics are unchanged. The results reward array is explicitly
empty, preserving the live statistics.

The new retry test fails the first main publication after the transaction,
then completes two retries. It verifies exactly2200XP in slots3/5, onlyhistory71
changed, no items or reference mutations, no pending delivery, repeated status
publication, and a scheduled results countdown.

## Reconstructed results controller

`buildDevilsLairPostgameBody(stage, field3)` is a pure S05-body builder. Its caller
must supply a persisted field3>=5 (`4` is the last native Walker value), then
apply live identity/clock transport. Stages are `prepare` (decodedstate6) and
`present` (decodedstate7). The package scene binds `4786c0e0:16:3`, named
`lifetime`, to schema808008a3 with no sensed schema.

All16 controller fields are mandatory; a sparse state-only delta is invalid.
The helper requires the unique controller in the `strike-player-ready` fixture,
exactly341meaningful bits, empty six-bit-count variable map at106, and empty
three-bit-count optional-index vector at338. Missing/changed layouts fail before
publication. It changes only the106-bit prefix: reset=false, authority=true,
state6/7, root1decoded0, root2false, caller field3, empty-definition root4,
root5=-1. It preserves every bit106..340 from the strike's own admission.
No DarkWithin variable map, player stats, reward rows, clock or identity is
transplanted. The preserved opaque root7 and other tail semantics remain
unresolved; this is bounded reconstruction rather than retained live authority.

Native DarkWithin51422/53386, Restoration5352/5478 and Warmind60774/60901 show
countdown/results states. Clearing the final objective increments root3
(DarkWithin2→3, Warmind4→5); countdown→results retains it. An objective/checkpoint
serial is plausible but unproved, so the API retains the numeric field name.
Tests compare the generated106-bit prefix exactly against Warmind's native5
prefix and every remaining bit against strike admission. Unsupported341-bit
variants, foreign maps, truncation, padding and field3rewinds are rejected.

The parent must wire `results.prepare/devils_lair` and
`results.present/devils_lair` to this helper; completeMission's preparation
eligibility check currently uses the story row map and needs the strike branch.
This helper adds no admission, end trigger, actor-kill inference or UI live proof.

Schema RE used `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
[CA patch manifest](patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
Descriptor808008a3 root`0x011ce8e8`; selected-character schema80801714 supplies
the launch field boundary. No live emulator reads or controls were used.

Validation: `go test ./v2/internal/bap ./v2/internal/db
./v2/internal/investment -count=1` passed; staticcheck on those packages passed.
The reward-catalog cardinality test was updated15→16 for the added explicit
policy. No binary or unminimized capture is committed.
