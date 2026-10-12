# Investment catalog bindings and compatibility policies

Progression identity is a public hash; the embedded progression catalog supplies
its native slot. Mission XP credits display XP `3298204156` and character-level
XP `1716568313`. Bounty reward hashes belong to a different namespace:
Experience reward `3006793116` maps to display XP; Vanguard reward `3110575382`
maps to reputation progression `3233510749`. Unknown reward mappings reject
whole claims. Package reward amounts and progression thresholds remain catalog
owned, and callers receive independent mutable slices. Catalog row count is
not the wire/storage slot bound: the catalog is sparse.

Starter item selection uses class and named bucket, independent of template
position. The existing authored class-specific item identities and no-weapon
before-intro policy are unchanged. Equipment, bucket, ownership and migration
rules remain separate from this selection.

Native character history has 2048 entries with two value bits each; presence is
separate. The legacy `unlock_flags` profile stores the historical three-bit
probe values, whose low bit belongs to the following entry's presence. Projection
uses `value >> 1`; storage preserves all eight legacy values, including paired
values with the same native result. Native true is 3; the historical true probe
is 7. Neither encoding may be used as the other without conversion.

Selected references use a native fixed 320-element array, schema 8080547d,
selected-character offset +0x38, stride 0x20. The biased signed32 at +0x30 is
now established as the **inventory-wide next item-order counter**, not capacity
or live membership count. Native item-add path 00c3e9b0 passes this header to
0109ccac. That helper assigns its value to entry +0x14 and increments it on
insertion and matching stack touches. For buckets configured to replace an
entry when full, it chooses the smallest order within that bucket's bounds.
The inspected path has no counter wrap/renormalization; such a policy remains
unrecovered. Per-entry order can also be swapped (00c3fff4–00c40000), so it is
not an immutable acquisition timestamp.

Go fields are `NextItemOrder` and `ItemOrder`; external/persisted JSON keys
remain `selected_count` and `meta1` for compatibility. The shared counter is
persisted in `character_inventory_state`, including after the last item is
removed. New membership and stack growth allocate order in the same transaction
as the inventory mutation; rebuilds, equipment changes and absolute-state retries
preserve existing orders. Explicit imports can advance but never lower the
counter. Snapshots and committed reward receipts use that shared value.

Migration 9 recovers the maximum legacy header and entry order plus one,
including orders retained by activity/bounty receipts. Missing legacy orders
receive a one-time assignment in slot order. History deleted before this
migration cannot be reconstructed. Legacy SQL `selected_count` remains solely
as a migration source; normal reads join the shared state. Exhaustion at signed
32-bit maximum rejects new allocation atomically rather than inventing a native
wrap policy. Static 112/320 initialization and projection defaults are removed;
320 is only the reference array capacity.

Supported mission quest bindings remain Restoration → complete_cosmo0
(objective 726714903, step 98b5), Dark Within → complete_cosmo1 (2024917207, 98b7),
and Warmind → complete_cosmo2 (2024917204, 98b7). Package membership and target
counts validate these limited bindings; they do not recover the retail server's
general event/predicate engine. Existing owned completion receipts, complete
objective baselines and quest reward idempotence remain required.

At the Gates step39320 binds to objective `b3d4c628`, target1: defeat Malok in
Blighted Chalice. The generic `chalice.complete` policy covers the four installed
aliases87/327/335/336 and requires persisted mission completion. Its command is
emitted only by the existing earned shrine gate and current bound Malok death
transition. The ordinary quest receipt path validates the owned character, exact
activity, persisted outbox and owned step; duplicate or empty decisions cannot
credit a later acquisition. This changes only the objective counter. Dreadfang,
Return to Variks and questline stage500 are not inferred. Independent package,
official manifest and guide evidence, behavior tests and source validation are in
`captures/ps3/analysis/20261009-chalice-quest-credit/`. Native quest completion
has not yet been observed.

Only Invincible! 96fe and Eliksni Hunting 96f3 have supported bounty claim-history
bindings. Their history hashes d50251e1/fab528d3 resolve through the current flag
catalog. All 261 bounty reward declarations are available, but those declarations
do not establish redemption history for the other kinds. Unsupported kinds stay
fail-closed rather than partially rewarding a known subset.

Warmind's Sparrow link is a narrow witnessed-event compatibility policy, not a
universal vehicle reward rule. S-10 item hash 1614459137 and its vehicle discovery
flag are catalog-resolved. June 16 frame 55863 changes history 530 **before**
frame 55865 grants the item and changes 613/617/708. 613 is vehicle discovery;
530 participates in the Warmind Director requirement. Active package table
80a60da7 (schema 80801843, 12 entries of 80801739) links runtime flag 09cb /
source slot 617 / public flag 3241576f to script-global hash 42cf25b4. The next
three records link slots 618–620 to globals 039c3505/8d2661a5/3f6557c9. These
are the shared progression-like booleans documented in `global-activity-state.md`.
Native flag predicates at 00c5be38/00c5be74 test exactly native enum2, encoded
as biased wire-history value3. Generation now projects these four flags through
the same history loader as investment resources, including legacy unlock edits
and retained claim history. The separate four `activity_global_*` inputs are
ignored. The first eight common globals have source-kind0/indexffff and retain
their explicit input policy; they are not character-history entries.

These globals are sampled for a new primary activity lifetime. June16 Warmind
and July30 Mars snapshots retain their admitted values after history changes;
the next activity sees the new values. Repeated joins and transport recovery
retain the original globals. Shared Tower guests receive the host's map rather
than replacing it with their own character's history. A one-off comparison
reconstructed 756 locally owned full S01 bodies byte-identically across four
captures, including 86 snapshots after a history change; another 86 June16 rows
had a different world owner and were excluded from local-history comparison.
Human names and retail write predicates remain unknown, including slot708's
meaning. See `captures/ps3/analysis/20261003-investment-semantics/`.
The adapter retains its existing atomic once-per-character link receipt/history
policy; it does not claim the four flags are causally derived from possession.
July 26's vehicle-link text is Venus and is not independent Warmind confirmation.
See `progress_logs/warmind-20260917-evidence/sparrow-award.json`.

Earlier cleanup provenance is in
`progress_logs/2026-09-28-investment-cleanup.md`. The October 3 shared-counter
and history-global follow-up passed native login, character preview and Tower
admission with header5001 and globals1010. This does not establish unrecovered
retail predicates or wrap behavior; see
`progress_logs/2026-10-03-investment-state-followups.md`.

## October 3 RE coverage and remaining boundaries

Active quest components independently join item objective indices 02ea/02ec/02ed
to hashes 726714903/2024917207/2024917204, target 1, and native selectors
0367/0369/036a in 80a5f242 (808019fa, entries 80801e83). October8 native RE
names the nested8080479f records: runtime unlock flags enabled while an owned
objective is incomplete. Native00c5a448 publishes them after00c40420 tests the
objective value against its threshold. They are not mission-completion event
bindings. See `notes/director-unlock-tables.md` and
`captures/ps3/analysis/20261008-strike-inventory/director-quest-unlocks.json`.
Invincible's 0142 similarly resolves to hash1730759188,
target30, selector0184. These joins validate the current narrow policies.

Native 00c3e9b0's item-add path can write an item root +0x4a flag through
00c5bec0; both supported bounty rows have ffff at that field. This is not their
claim-history binding, and no general bounty redemption mapping was recovered.
The generic setter's source descriptors distinguish account/character arrays;
source indices, runtime IDs and objective selectors must remain separate.

Runtime identity suffixes and the character allocator's 0x100 stride remain
server policy. Full64 item-key comparisons are visible at 00c40260, but no
retail key allocator or suffix bit-field contract was recovered. Imports and
durable allocation watermarks remain unchanged. Absence of full seed constants
in the inspected ELF does not prove arbitrary replacements are safe.

Evidence and native instruction excerpts:
`captures/ps3/analysis/20261003-investment-semantics/summary.json` and
`progress_logs/2026-10-03-investment-semantics.md`.

The Archive's normal activity hash `caa57e4c` now uses canonical reward Kind
`the-archive`, matching its registered definition and persisted mission. XP3000
and the existing completion history slot remain unchanged. The
[normal completion regression](../captures/rpcs3/analysis/20261011-archive-reward-kind-completion-composition/independent-build-review.json)
drains the actual pending command shape through the DB award path, preserves
its issue time and tests failed statistics publication, retry, once-only XP,
history and Continue. Completion statistics come from the saved pre-drain
snapshot after exact resource admission; they do not require a synthetic
combat event. Eleven completing registered Story policies are canonical.
Exclusion Zone's existing `exclusion-zone` policy is dormant under a
non-completing `mars` destination catalog and cannot currently emit an award.
