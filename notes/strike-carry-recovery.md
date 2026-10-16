# Required carry object recovery

The shared authored-strike recovery API replaces a genuinely destroyed,
currently required pickup without crediting delivery. It does not reset a live
dropped object, an initially missing object, or a temporarily unbound object.
Native automatic replacement after destruction has not been demonstrated.

Scripts first pass ordinary `strike.carry.changed` records to
`AuthoredStrikeCommon.observeCarry`. On `strike.carry.batch-complete`, the
mission chooses its exact currently required declared carry and calls
`AuthoredStrikeCommon.recoverRequiredCarry(ctx, event, requiredName)`. Echo's
handler is the reference. Blighted Chalice, Fallen S.A.B.E.R., Sword of Crota,
Last Rites and Lost to Light use the same event; the last two previously
listened for a never-emitted `strike.carry.required.dead`. Completed or interrupted missions must not select a
required carry.

The primary C06 handler dispatches this batch event after all accepted records
and before command drain. Thus an already issued, accepted deposit acknowledgment
in the same batch advances the mission before recovery selection, regardless of
record order. The batch identity includes scene, observation and resource-join
context as well as the packet digest.

Recovery requires prior live evidence and a fresh genuine `boundDead` getter
for the same authority generation. The adapter independently checks the exact
declared active pickup, committed initialized scene, full resource-join key,
epochs, enabled generation, unique requested bound-entity getter and latest
native sequence. It issues one explicit Object Restart while retaining pickup
arguments. Generation advancement withdraws holder/filter/interaction authority;
old-generation attachment and acknowledgment cannot authorize delivery.

Encoded destruction through the actual Echo adapter and native publication
checks generation7→8, argument retention, holder-filter withdrawal, interaction
disable, unchanged earned gate and rejection of repeated old-generation reports.
Encoded same-batch death/deposit tests check acknowledgment priority in both
orders. Full BAP and game packages pass against the exact verified source
manifest recorded in
`captures/rpcs3/analysis/20261009-strike-carry-review/validation.json`.
This is source and publication validation; native destruction/replacement
acceptance remains pending. The currently running Winter trial binary predates
this recovery API.
