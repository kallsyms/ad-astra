# Investment semantics RE — October 3, 2026

Scope: bounded follow-up to the September 28 cleanup, covering mission/quest
bindings, bounty claim history, Warmind flags 617/708, selected-reference header
112/320, and historical runtime-key starts. No emulator run, server deployment,
commit, or push in this lane. Existing SignOn work was preserved.

Native analysis used the existing analyzed `destiny/EBOOT.1.24.elf` project on
a7950x in read-only/no-analysis headless Ghidra, image
`netbugz/ghidra-mcp:7.0.0`, owned container
`d1-investment-semantics-20261003`, bounded to 6 GiB/4 CPUs and removed after jobs.
ELF SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No analyzed project edits were saved. The existing helper suppresses wrongly
classified register-save calls only in discarded analysis memory. Original PPC
instructions, rather than decompiler return-type guesses, establish the key
new result below.

## Selected-reference ordering is now established

The important new call chain is item-add `00c3e9b0` → `0109ccac`, with selected
character +0x30 passed as the first argument (r3). The helper saves this pointer in r25.
For slot i, r28 is header+i*0x20; an entry begins eight bytes later. Therefore
`stw ...,0x1c(r28)` writes entry+0x14, not entry+0x1c.

At0109cd68–0109cd98, a matching stack entry receives header[0], then header[0]
is incremented. New entries follow the same assignment/increment pattern.
At0109cee0–0109cf20, the overflow path permitted by bucket metadata searches
that bucket's [start,end) entries for the smallest signed order. The counter
belongs to the whole inventory header; eviction search bounds belong to the
bucket. The helper has no wrap/renormalization branch. Per-entry ordering may
also be swapped by00c3fff4–00c40000, so an immutable creation timestamp would
be an incorrect name.

The decompiler displays `piVar4 = FUN_010a2158()` near entry. That is an ABI
register-save trampoline, not an allocator returning the inventory pointer:
it saves r14–r31 and leaves argument r3 intact, which0109ccc8 copies to r25.
Compact original instructions and base derivations are retained in
`captures/ps3/analysis/20261003-investment-semantics/selected-order-instructions.txt`.

Renamed Go `SelectedCount`/`SelectedReferenceCount` to `NextItemOrder`, `Meta1`
to `ItemOrder`, and the header constants accordingly. SQL/JSON names
`selected_count`, `selected_reference_count`, and `meta1` remain unchanged,
including stored receipts and debug API requests. Other metadata stays as-is.

This semantic pass preserves runtime behavior. The server still uses historical
112 initialization and 320 snapshot/rebuild defaults and duplicates header state
on reference rows. A snapshot can consequently advertise a lower next-order
value than its current entries. The proper durable shared counter lifecycle is
a follow-up behavior change; native proof now removes the previous uncertainty
about what that work needs to represent.

## Warmind617 links to the shared activity globals

Active root80a58001+224 refers to80a60da7, a12-record80801843 table whose
80801739 entries are `u32 script hash, u16 runtime flag, u16 reserved`.
It reproduces the full twelve anonymous shared activity-global hashes in the
same order as the hardware captures. The last four map runtime09cb–09ce to
selected history617–620. Thus Warmind617/public3241576f links to global42cf25b4.

The first eight runtime flags have source-kind0/indexffff in active80a5f24a;
they are not entries in the selected-character source table. The last four
have source-kind3 with indices617–620. No official hash preimage, complete
export conversion/lifecycle, or retail write predicate was recovered. These
cannot all be named character-history fields or inferred from destination.
The server continues reading explicit `activity_global_*` inputs. Runtime
708/0b3e remains unnamed: other halfword occurrences examined were hash
fragments, relative offsets or a different value-table namespace.

The exact derived12-record table and source hashes are in
`captures/ps3/analysis/20261003-investment-semantics/summary.json`.

## Mission and bounty bindings

Active item808018b5 objective references independently join to80a5f242,
schema808019fa / entry80801e83: Restoration02ea→objective726714903/selector0367;
Dark Within02ec→2024917207/0369; Warmind02ed→2024917204/036a. All targets are1.
Invincible0142→1730759188/0184, target30. Item public hashes were checked
against the active compact-kind table, and source row hashes are retained.
The additional8080479f requirement records in the mission objective definitions
do not establish the general event/predicate engine; no policy expansion.

Native00c3e9b0 can set item root+4a via00c5bec0 after an item-add operation.
Both supported bounty rows have ffff at that field, so it is not their claim
history. Native00c5bec0 resolves source descriptors rather than equating a
runtime ID with a source index. Native00c4b4e8 also uses this generic setter
for effect lists. These paths were inspected but did not recover a general
bounty redemption-history binding. Existing fail-closed reward/claim coverage
remains unchanged.

An older80a5fa9a extract encountered during searching has different runtime
IDs; it was rejected as the source of active semantics. Current80a5f249 hashes
match the embedded catalog and current80a5f24a descriptors agree by identity.
Newer generated type dumps contain no exact names for the four searched
Warmind/bounty flag hashes; no cross-title names were promoted.

## Runtime identities

Native00c40260 compares the complete64-bit item key when finding a selected
reference. A bounded scan of apparent high-nibble consumers exposed unrelated
packed caches, which were rejected rather than claimed as identity decoders.
The complete historical start literals do not occur in the inspected ELF;
that does not prove an arbitrary starting suffix or stride is compatible.
No retail key-allocation algorithm or lower-bit field meaning was recovered.
The code now explicitly documents these as retained local allocation policy;
existing identities, imports and durable high-water behavior are unchanged.

## Validation

Focused `go test` passed for investment, DB, BAP and debugapi. A temporary
old-HEAD/current serializer audit passed 30 cases (header 0/112/320/1200/int32max,
order -1/0/900, with/without header), plus legacy selected-reference JSON
encode/decode equality. Temporary audit code was removed. No permanent tests
were added to mirror identifier changes. Formatting and `git diff --check`
passed. The orchestrator owns final whole-tree/PG validation on the final tree.
All owned Ghidra containers exited; unrelated remote services were untouched.

## October 3 — combined validation

Root reviewed the native pointer derivation and semantic renames. The final
combined SignOn/investment tree passed `go test ./...` with both SQLite and
isolated PostgreSQL 17, plus workflow-pinned staticcheck v0.8.1. Hashes of all
757 tracked Go source files under internal/v2/tools and both module files
matched the local tree on the remote test host. Formatting and diff checks
passed. Logs and the validation receipt are in
`captures/ps3/analysis/20261003-investment-semantics/validation.json`.
The disposable PostgreSQL container was stopped and removed after validation.
SignOn's changed default separately passed native login-to-Orbit acceptance;
investment changes preserve existing runtime behavior and wire output.

## October 3 — history-derived activity globals follow-up

The user requested completing the behavior gaps after the semantic pass.
The orchestrator owns durable item ordering; this lane replaces the four
separate character-history activity-global inputs.

Additional read-only Ghidra work recovered the native true predicate:
00c5be38 and00c5be74 require merged runtime byte exactly2, corresponding to
biased wire history value3. Native001d1f38 resolves root+224→80a60da7; its
OPD0184f058 occurs at vtable013e659c. A bounded virtual-consumer search did
not recover the retail server exporter loop: the only nearby +124 indirect
call examined was unrelated UI code. Sampling cadence was therefore checked
against hardware captures instead of inferred from an unrelated call.
Instruction evidence is retained in
`captures/ps3/analysis/20261003-investment-semantics/global-history-instructions.txt`.
The ELF and patch provenance are the same manifest recorded above.

An initial live-history oracle failed, revealing two material lifecycle facts:

- June16 Tower globals1111 disagree with local history0000/1000 in86 rows.
  Their S06 owner differs from the C00 local hardware identity. These are
  another host's world globals, not evidence against the source mapping.
- Warmind history617 becomes true at55865, but27 later S01 rows on that
  admission retain0000. The next cinematic61499 uses1000. July30 Mars
  history618 becomes true at40168, while59 later S01 rows retain1011 until
  the next Tower admission45212 uses1111.

Accordingly, the implementation samples history at actual activity admission,
retains it across repeated joins and same-world transport recovery, and samples
again for a new activity lifetime. The trial heartbeat-refresh implementation
was removed before final validation. No guessed room-member OR/AND operation
was introduced; shared guests retain their existing host snapshot.

The final one-off audit joined all capture events chronologically, keyed
investment history by character, identified the C00 character and S06 owner,
and sampled history at admission. It used the production DB-backed globals
projector, replaced only the four captured values, and asserted byte equality
of the entire reserialized S01 body. Results: June8 11, June16 168, July28 126,
July30 451—**756 identical bodies**, zero mismatches or missing history. The86
foreign-owner June16 rows were excluded; the86 post-history-change snapshots
above were retained and passed. All four0000/1000/1011/1111 states were covered.
The full-payload one-off assertion was removed. Compact evidence:
`captures/ps3/analysis/20261003-investment-semantics/global-history-capture-parity.txt`.

Investment resources and globals now share `loadCharacterHistory`: persisted
native values, legacy unlock edits, retained bounty claims. The four historical
`activity_global_*` overrides are ignored; first-eight source-kind0 inputs
remain separate because their real source is unrecovered. Admission resolves
its actual character key within the scoped store rather than borrowing whatever
character the account selected later. Existing shared-host and recovery paths
already retain the appropriate core/global state.

Permanent behavior tests cover exact true-enum handling (all four raw values),
legacy overlay precedence, obsolete overrides, missing/foreign character
rejection, selection changes, repeated joins, actual mission socket recovery,
new activity admission, and auxiliary-role exclusion. No permanent tests mirror
the package literal table or captured full payloads.

Follow-up focused tests and full `go test ./v2/internal/bap -count=1` passed
locally; full BAP run took14.289s. Formatting and diff checks passed. The
orchestrator owns combined SQLite/PostgreSQL/staticcheck and native acceptance
for the behavior changes; this lane did not start an emulator. All owned
headless Ghidra containers finished.
