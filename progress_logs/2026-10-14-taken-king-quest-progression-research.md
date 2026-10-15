# 2026-10-14 — Installed PS3 1.24 Taken King quest progression research

The requested scope is automatic story progression and campaign-related NPC/vendor unlock plumbing. This lane researched the Taken King campaign, its installed side branches, new subclass quests, Gunsmith and faction chains, and explicit dispositions for the other active quest identities. It made no Go edits, runtime DB changes, game inputs, emulator attachments, or commits.

The durable proposal and source registry are under `captures/ps3/analysis/20261014-taken-king-quest-progression-research/`. Read its README and `policy-proposal.json` for the current qualified rules; this log records the extraction and investigation history.

## Source and extraction qualification

The original catalog, `captures/ps3/analysis/20260912-quest-rules/catalog.json`, describes 96 chains and 510 steps using the active 1.24 kind table and final Destiny public manifest. Its original 41 package checks did not prove all acquisition rules.

The recovered official SQLite has SHA256 `3ce3f398ff6f5b209e7690565bdfd6859f7dbb1e1ea3754dcd70984a3a4ee262`; the active kind table has SHA256 `e1de9b27f654a87ba2b7b74384d375f1b73f2dcd5aefef61d0cc877c777ea415`. The native objective table `80a5f242` has SHA256 `6d1e842515f388075d977fa51d5523e9fb175c0154a4aa1b194098a89d061292`.

This lane exported 299 disjoint definitions for 52 parents and 247 steps, then 17 standalone Dreadnaught/Court definitions. The declared source was the installed PS3 1.24 package chain on a3950x, isolated to `ps3_investment_globals_0131` patches 1 through 4. The reader binary SHA256 was `7fc9d9a50d05b14e059c27b0416987647ceb8babd2ad8e740016134e0e52d6a5`; content manifest SHA256 was `71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`; the declared-view helper SHA256 was `e459c54c2f458c5f0a10aad7a774efb4588e75e937203a798259260b941f4660`. The durable package provenance records the four source package hashes and headers. A stale patch 5 in an unrelated working view was not used.

The two bounded exports each referenced two blocks and passed integrity checks with zero issues. The 316 decoded item identities, native step orders and reward values matched the public catalog. All 299 native objective references and targets matched the public definitions, also with zero mismatches. All had comparison mode 0. Item definitions totaled 86,284 local bytes; full game/package binaries and the public SQLite were not copied into this capture.

`story_review` independently exported and decoded all 57 vendor rows. Joining their native event conditions to exact owned-step scalar selectors found 124 uniquely bound manual NPC stages. Matching each side parent scalar to its initial `==0` predicate found 51 unique acquisition events. The Taken King main parent had no such NPC event. Full native postfix conditions and typed expressions, action alternatives, sale indices, source scopes and unresolved operands are preserved.

## Findings that changed the proposed graph

The nine main campaign NPC stages all have exact native event tuples, including six visits with sale -1. Regicide does not replace the final three NPC claims. The full tuples are in the capture README.

The source/public activity join resolves Petra's Taken War offer after Coming War: runtime 3822 maps selected-character history slot 910/public `0x6b9cb40c`, which the official activity definitions identify as Coming War completion. That native predicate does not require completion of the whole Taken King parent, despite some guide shorthand.

Earth and Venus are separately offered. Earth tests completed Vanguard's Hand, Shield Brothers completion history 3856 (`0x36bafdac`, character history slot 944), another native flag, and its own unstarted/unclaimed conditions. Venus tests completed Taken King plus another native flag. Mars tests both Earth and Venus completed. A strict Venus → Earth → Mars chain would therefore encode the wrong acquisition graph.

Wolves of Mars tests both Taken King and Petra parent completion. Lost and Found directly tests Vanguard's Hand and history 5086; retail descriptions of Petra completion and a daily reset do not identify the producer of 5086. Court acquisition tests histories 5081 and 5082. A modern official Court-victory help page explicitly applies only to PS4/Xbox One and cannot, by itself, assign those PS3 histories.

Blighted Worlds and Road to King's Fall use scalar 117/public `0xc7002cdd`, with `<3` versus `==3`, rather than directly requiring all three Taken War parent claims. Its producer remains unresolved. The one-step Blighted Worlds objective itself has native target 1. Guides describing mission-history bypasses are consistent with a separate counter but do not prove its setter.

Six identically named Back in the Saddle parents were resolved by native objective public hashes joined to official content identifiers. Hunter parents 38798/38803, Titan 38808/38813 and Warlock 38818/38823 distinguish rank-3 primary and rank-2 special paths. Each rank-3 native offer requires the corresponding rank-2 parent completed.

Four native material transactions were decoded without treating them as ordinary mission counters: 15,000 Glimmer for Generous Donation; 100 Glimmer for Elders' Sigil; 25 Hadium Flakes plus 10 Motes for refinement; and 25 Wormspore, 50 Hadium and 50 Weapon Parts for the Old Hunger frame. Variks' Sigil sale has two additional inline prerequisites under schema `808016e4`, distinct from the event expression VM, which this lane leaves unresolved.

The Sleeper formal step's existing native binding to SABER activity 286 takes precedence over its misleading final-manifest display name “The First Firewall.” The next formal step is a manual Banshee return. The separate DVALIN/transceiver/core inventory path and No Time to Explain secret-ghost/core/eye path are represented by 26 active item identities and explicit gaps, without claiming their item-action dispatch is recovered.

## Coverage and limits

All 96 parents / 510 steps have a disposition: 52 detailed TTK/new side chains, 24 legacy chains handled by `queens_floor`, eight independent Crucible chains, three promotion chains, seven seasonal chains and two external/account chains. The final twenty classifications do not authorize acquisition merely because their identities survive in the active kind table. Refer-a-Friend is explicitly later-platform only. Red Bull exclusivity expired before the installed 1.24 build; promotional origin is not proof that a code is still required. SRL's PlayStation quest could be completed after its event ended; modern RoI/Dawning labels are not imported into this build.

Thirty-nine web/local sources carry version and platform limits in `retail-sources.json`. Retail prerequisites supplement the installed conditions; they never erase an unmapped native operand. Material exchanges, item actions, reset waits, special boss kills, class-restricted choices and acquisition remain separate from ordinary mission completion.

The independent audit at `captures/ps3/analysis/20261014-quest-native-scalars/native-contract.json` corrected an earlier field label during this research. Parent component `+0x0a` is now named `adjacentRuntimeFlag` throughout the final proposal, because completion/abandonment/disabled semantics are not recovered. No implementation should automatically set it on parent completion. Terminal scalar -1 for all package-qualified parents is explicit reconstruction policy backed by hardware and repeated native consumers; a universal retail parent setter has not been recovered.

The remaining implementation gaps are concrete: meanings/producers of unresolved computed eligibility flags and special history flags; acquisition action semantics; remaining sale predicates; initial campaign acquisition; schedules and inventory recipes; and special objective event handlers. This research does not turn those gaps into unconditional offers or new side-quest encounters.

## 2026-10-14 priority acquisition and purchase addendum

The finite follow-up is frozen separately under the same capture directory in
`priority-receipt.json`; the original nine payloads and original receipt remain
unchanged. See `priority-addendum.md` for the readable contract and limits.

Native source11 now directly qualifies class flags2511Titan,2489Hunter and
2518Warlock. Selected-pair helper00c388d8 calls investment virtual1b4;
001cc16c scans96-byte class rows fetched by virtual44/001cf7cc from root74.
The valid cached runtime-root prefix names80a60da0. Fresh declared0130_4 table
SHAfcb914ed208fdc6a6506a7f5465b0e71674b449ccf8cef484ad1dfc9c368e41d
contains9 rows; all three second-key variants emit the same flags per class.
Official class definitions corroborate enum0Titan/1Hunter/2Warlock. The full
small table and all row/flag bytes are retained in
`builtin-flag-qualification.json`.

Native source12/helper00c5ab70 applies16-byte time records in order when their
timestamp is no later than the native clock. Fresh declared012f_4 table80a5e214
SHA9308e0df9cc4f45a3512244cd77726c9e16395fa050cb3fb8eecdcecc9353597
contains7666 records. Runtime435 has one rule at row3430/offsetd680,
status2 from1442307600=2015-09-15 09:00 UTC. Runtime5520 has one rule at
row6189/offset182f0, status2 from1460480400=2016-04-12 17:00 UTC. Both bounded
exports had1 tag/1 block/0 issues. Package pins and native byte/decompilation
spans are in `priority-package-provenance.json` and
`priority-native-functions.json`.

The old runtime-root cacheSHA905978538d091b37a68f081905e3d931cecb23448d50f5104c7d5f49f68bc8b9
has a696-byte header but only460 saved bytes. Its prefix74 class join is valid;
missingtail274 is not inferred for time. Fresh declared012c_4 base root
SHA340be30a996eb64cab73cbc9ff4f44fd4e14b4a54597d0ecc53011d25743195d
has a different layout. Time qualification explicitly retains this limitation
alongside the exact typed installed table/native record loop. No root-tail
extent or universal global flag is fabricated.

`priority-acquisition-contract.json` records main TTK accepted ComingWar-start
acquisition as explicit reconstruction before genuine objective3420587798
completion. Retail first-stage acquisition wording and conflicting2016 forum
completion wording are preserved. Exact four NPC offer tuples and all native
conditions are retained. Native007fadec callback forwards the selected action;
00473088 builds0388. Hardware Xander7/e1/a0/-1 created38700 at frame83595/context697.
Positive action0 for subclass/VanguardHand offers is explicitly calibrated
reconstruction; action1 meaning remains unknown.

Root then requested finite ReturnPrison39312 closure.
`return-prison-purchase-contract.json` qualifies0385 Variks38/sale23,
EldersSigil38324/hash3595264322 qty1 and100Glimmer cost. All inline operands
are now known: level40flag2568, accountoffer5003/slot248 and Apriltime5520.
Only a successful atomic purchase while39312 is originally owned credits
objective1178097752 and advances39313, parent1122/values118=400. The following
38/e17/a0/-1 dialog remains manual. Typed purchase policy, DB transaction and
BAP owners received the contract; this lane did not edit their shared code.

All headless Ghidra commands used the pristinec096 ELF and-readOnly; the lease
was released after the finite exports. No DB/runtime/game controls, source
patches or gameplay validation occurred in this follow-up.
