2026-10-31: Concrete Performance State hash consumer

This closes the selected child implementation left unresolved in source 054.
The retained Skolas F40:91 command binds F2:21 through template `80fe78dc`;
the AI's performance category 3 is `afb11a12`. Its parent provider `816e246c`
has five declared child interfaces. The exact category 3 row requests
`808023e6`, GUID `88a3e818`. The template's typed export resolves that request
to component `816e2479`, runtime `80802b1f`, definition `808027e5` and metadata
`809de51f`.
Only those two new declared packages were extracted, with manifest block
verification and no integrity issues.

When the parent's cached status rows do not match, `003b8fec` calls the selected
child through `0095d108`. The wrapper adds metadata+10's 16 and reads its
+78/+7c member pair. In the exact nine-row metadata this is row 5, native
ordinal 8. The actual class GUID `c4266227` registry/cache and method table
`0136bf10` resolve that ordinal to OPD `01886290` and code `00cac0d0`.
These joins use the exact authored
supplier and native registration, rather than an assumed generic interface.

`00cac0d0` maps task -1 to entry 0; otherwise it selects the requested task entry
with a 40-byte stride. It first requires that entry's active bit 0 at +5c.
It then compares the requested State hash against the count at +48 and hash
list at +4c. A match returns true; an inactive entry, empty list or mismatch
returns false. The same class's ordinal 10, `00cac158`, copies a supplied count
and four hash slots into that list. This does not identify the list's producer
or validate every possible count.

Together with source 054's resolved-task predicate before generation
acknowledgement, this supports `PerformanceSensorState.State` as a requested
authored status hash for the selected performance task. It is a predicate
operand; the wire field does not directly set this child's status list.
No additional readable meaning for `9a5f60c9` is needed to support that field role.
No universal State setter, native mission completion callback or rendered
animation acceptance follows. Generation, Task and Arguments retain their
separate scopes; this receipt does not extend their naming contracts.

The naming scope now has a concrete consumer. A stronger visible claim would
still require the exact owned command to reach its resolved task and matching
predicate while the corresponding behavior is observed. That live comparison
was not run. Recovering every status string, task dispatch or downstream list
producer is unnecessary for this finite field-name contract and was stopped
at this boundary.

`source-review056.py` verifies all four package hashes, typed category/export
joins, metadata row, actual native class registration and six original/boot
identical instruction spans totalling 880 bytes. `native-source056.json` retains
those exact bytes. The new package originals remain ignored and in the verified
NFS archive recorded by `sealed-source056.json`. No production code, runtime,
field request, audit inventory or root ledger changed for this source work.
