# Director account-state investigation, 2026-09-17

Read-only comparison of Restoration's owned live SQLite/trace, June08/June16
native snapshots, current projection code, and September10/12 Director logs.
No emulator controls, server changes, live DB writes or broad unlock mutations.

The live SQLite has level40/light8, an equipped ship, and the exact seeded
selected-character history. Its output frame95 has selected metadata level40;
world frame132 has integer level40 and fractional40.85511. Thus the previous
misidentified level overlay is not this run's immediate failure. Selected
slot5 total101696 implies package level14.85511 while the explicit diagnostic
character level is40; no causal Director claim is made from that discrepancy.

Native Amanda1280 has no selected activity-preparation field6. Its selected
history adds154; Zavala1614 adds691. The Amanda bundle also changes ACCOUNT
history378 and1981, a separate scope omitted by the selected-history probe.

Complete native account bootstrap118 (June08) contains2560 source values:
92true/raw3, raw2 at2301/2302, all othersraw1. June16 bootstrap566 differs only
at2298/raw2 until frame703 sets it3. Current live account projection had no
field10 whatsoever: `projectAccountPreferences` stripped every field>=7.

Added durable account-scoped history storage and trusted update API, exact
fresh-demo seeds for both tower and guardian profiles, authoritative bootstrap
and sparse projection, and database-copy support. No inferred repair of old
accounts. The projection leaves all other unowned ancillary fields omitted.

Tests cover full native bootstrap equality for both seeds; update persistence,
invalid values/ranges, account isolation, no reseeding, no guessed legacy
repair, database copy, sparse Amanda replay using stored history rather than
captured values, and idempotent repeated projection. The roster sanitizer
regression now checks account10 against stored seeded truth while continuing
to reject unrelated captured account metadata. Full db/bap/investment tests
passed. A focused rerun follows the final signature cleanup.

Additional precise candidate sent to root: account root14/schema80801807 has
a timestamp and256 two-bit entries; raw3 at14/15/16/221, raw2 elsewhere.
This matches the253-entry package account-offer source table. Root11 has256
signed32 zeros. Root18 is raw[2,0,19,1] with widths[32,32,32,3]. These findings
do not establish permission semantics; no generic all-flags override was made.
