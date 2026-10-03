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
selected-character offset +0x38, stride 0x20. The separate header at +0x30 is a
biased signed 32-bit scalar, schema 80804a18/root 0115a5b4. **Its consumer and relationship
to per-item metadata are not established.** Earlier comments calling it a next
ordering index were an inference, not native proof. Current 112 default and 320
full-snapshot/rebuild values are explicitly named compatibility policies,
independent of the array capacity. Imported/per-item metadata behavior is
unchanged. No persistent counter, inferred high-water allocation or all-items-
deleted reset policy was added. Native fixed-array traversal and per-entry
metadata swaps do not prove such a header policy.

Supported mission quest bindings remain Restoration → complete_cosmo0
(objective 726714903, step 98b5), Dark Within → complete_cosmo1 (2024917207, 98b7),
and Warmind → complete_cosmo2 (2024917204, 98b7). Package membership and target
counts validate these limited bindings; they do not recover the retail server's
general event/predicate engine. Existing owned completion receipts, complete
objective baselines and quest reward idempotence remain required.

Only Invincible! 96fe and Eliksni Hunting 96f3 have supported bounty claim-history
bindings. Their history hashes d50251e1/fab528d3 resolve through the current flag
catalog. All 261 bounty reward declarations are available, but those declarations
do not establish redemption history for the other kinds. Unsupported kinds stay
fail-closed rather than partially rewarding a known subset.

Warmind's Sparrow link is a narrow witnessed-event compatibility policy, not a
universal vehicle reward rule. S-10 item hash 1614459137 and its vehicle discovery
flag are catalog-resolved. June 16 frame 55863 changes history 530 **before**
frame 55865 grants the item and changes 613/617/708. 613 is vehicle discovery;
530 participates in the Warmind Director requirement. 617/708 retain unknown
meaning and all non-discovery retail write predicates remain unrecovered.
The adapter retains its existing atomic once-per-character link receipt/history
policy; it does not claim the four flags are causally derived from possession.
July 26's vehicle-link text is Venus and is not independent Warmind confirmation.
See `progress_logs/warmind-20260917-evidence/sparrow-award.json`.

Bounded native review and exact validation provenance:
`progress_logs/2026-09-28-investment-cleanup.md`. No new native-client gameplay
claim accompanies these implementation cleanups.
