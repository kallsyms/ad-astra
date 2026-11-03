# Subclass slot verification

2026-10-27 Pacific: the initial level40/XP346000 and level20/XP148000
disposable runs both exposed a red Defender “Requires Level 15” tooltip and
no native Equip action. Neither run sent an equip or talent-purchase request.
Their original artifacts remain preserved.

The installed Defender definition requires the expressions named “Titan Class”
and “Level 15”. The latter maps to account-history source1212, whose actual
retained value was false1. It is separate from character-level XP. Native
source11 derives Titan Class from the class/race definition row; no service
flag override was needed. The exact package, manifest and native reader joins
are in [the source receipt](subclass-slot-eligibility-source003.json).

A fresh stopped copy changed only account-history1212 from1 to3 through
`Store.UpdateAccountHistory`. The other58 tables were identical. This was
disclosed fixture preparation, with no earned milestone or reward claim.
Native Equip then became available. Ordinary requests104 and146 selected
Defender and restored Striker. Original selected/World publications and
readable equipped tooltips establish the slot0 association; the other19
equipment slots stayed fixed. Character-menu reopening settled transient
blank icons and a stale hover after each equip. No gameplay or0322 effect
was tested.

Both owned containers stopped, and the original launcher, DB and profile
binding were restored exactly. The42-file immutable evidence manifest and
complete original trace are linked from
[the result](subclass-slot-result003.json). Root independent review is pending.

2026-10-27 Pacific, later addendum: root182 independently verified the42-file
manifest, original UI and native request/publication joins, and accepted only
`equipment::eqenum_f2cd9898570c7ae18679` for slot0 selection. The
[root review](subclass-slot-root-independent-review003.json) retains gameplay,
ability, perk and talent-switch limits. Account Level15 source1212 remains a
prepared prerequisite separate from character level. Its earned milestone
policy is unresolved; no production defect is established by this fixture.
