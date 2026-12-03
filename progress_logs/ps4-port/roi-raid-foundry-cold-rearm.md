# 2026-12-02 — Foundry pad 17 cold rearm

The same-site v4 server `817fc76aaea38e972057b45a31d8bd987026394ae60a64b1baccaeb42832592b`
rearmed pad17 while the sole Titan was still near the original pad. The
native controller had reported three prior live generations and genuine
retirements. The immediate replacement was acknowledged with no live
entity and no dynamic values. The scoped 56578 decoder found seven
pad17 records and zero decode failures on activity connection1.

| Frame | UTC instant | Native object observation |
| ---: | --- | --- |
| 1882 | 17:43:53.844 | Pad17 g3 seq5, live, bound and unparented |
| 3520 | 17:52:38.973 | Pad17 g3 seq6, nonlive and unbound |
| 3539 | 17:52:48.294 | Pad5 g4 seq7, live, bound and unparented |
| 3549 | 17:52:53.980 | Outgoing pad17 g4 enabled authority, load epoch0, 479-bit object record |
| 3551 | 17:52:54.657 | Pad17 g4 seq7, nonlive, no dynamic values, placement0 and used mask `[1,0]` |
| 3555 | 17:52:56.446 | Pad5 g4 seq8, ordinary retirement |
| 3580 | 17:53:12.088 | Pad5 g5 seq9, live, bound and unparented |

At the wait, the Titan stood at `(490.0779,-218.7362,4.0622)`, 0.87m
in XY from pad17. The slow turn continued past the publication.
The first departure input started 457ms after frame3549. Frame3551
followed about 220ms into that input. Pad17 had no later report while
the same receiver continued publishing qualified pad5 generations
through g16. The used-placement mask accumulates across generations.
These measurements establish a failed live witness and loss of supply
at pad17. They leave both rapid collection before the first getter
sample and failed allocation possible. [F4 lifecycle and placement history](../../notes/collectible-initialization.md#verified-spinmetal-activation-and-lifecycle)

Private source digests follow. The frame digests hash their individual
JSONL lines without the terminating newline.

| Source | SHA-256 |
| --- | --- |
| Ordinary-controller journal 065 | `9bda793dd0b11a902229e193c10a744d3c029e6819d5fda10a2887bab0de37c9` |
| Original g3 positive, frame1882 | `d383b7d11cb32ff536239ad960b35791cccd7e607ff11ac962c155893fed1dba` |
| Original g3 retirement, frame3520 | `0bace7eb7d79cdf7f2052cbab8b92cc97b98846130084e69129c2d9e594fdbd3` |
| Enabled g4 authority, frame3549 | `0f0aaed141b26123331757557fb5efe8105c39f43aa26ac51bb8b28644d7a37d` |
| Cold receiver report, frame3551 | `6ba22da0efdc734ba5e2608094cdb9dc50c0f2cc13a0c589793c75c1cff5500a` |

## Bounded supply recovery

An offer due to genuine native retirement retains the original
generation, retirement sequence and publisher tuple. Its first cold
observation can arm one recovery only on the exact next generation,
same connection, same authenticated admission and join, and same
load epoch. The explicit absence must persist for a further 15 seconds
in the current Voltage phase. A live or bound observation cancels
eligibility. The original 40 object command names and ordinary
retirement cooldown stay in use.

The projector rechecks the exact current primary, living Ready/Started
F12, settled Map21, enabled published demand and exact retained cold
C06 before planning one new generation on that same F4 controller.
The writer reuses an immutable plan on the same receiver. An immediate
acknowledgement for its already prepared generation can arrive before
the successful writer receipt. A changed source, load, scene or
observed older life retires the optional plan through the existing
publication rollback path. The retry budget is spent at issuance,
including a later cancellation, so a second cold allocation stays
unavailable until a genuinely bound life or a normal attempt reset.
Recovery only restores global supply and grants zero contact,
personal Voltage, station quarter, item or reward credit.

The original v4 snapshot predates the required publisher evidence.
The source correction has no retroactive effect on its already-cold
offer. The active trial continued on v4 without a rebuild.
The exact changed source on an isolated v4 source copy passed the
Foundry game and BAP test cohorts in 3.031s and 1.138s, and the
cold/recharge lock-order cohort in 0.465s. Controls cover the full
delay, late live feedback, wrong generation or load, replacement
connection, wipe, writer failure, rapid acknowledgement, duplicate
delivery and another cold lifetime. The cold/recharge race run also
passed for game in 3.615s and BAP in 3.939s. Native validation of the new
recovery remains open. For that check, use a freshly earned cold offer
on the new server, leave to the measured standoff, and correlate the
next F4 publication with a bound-positive and the original station
and Voltage counters. [Example standoff route](roi-raid-foundry-pad39-route.json)
