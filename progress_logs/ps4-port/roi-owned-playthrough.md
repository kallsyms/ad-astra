# 2026-12-01 private ownership and native King comparison

The user requested new native play after setting local test ownership. The
controller worker owns only the shadPS4/game-server trial on the agreed epyc2
host. The access worker owns supported operator provisioning and lifecycle of a
disposable local provider/catalog copy. No client entitlement patch, generated
license material or external account change is part of this experiment.

## Fixed comparison inputs

The [fixture receipt](roi-owned-playthrough-fixture.json) records a consistent
SQLite backup of the exact retained returning level-40 Hunter used for the
earlier King tooltip, before later weapon/ship grants. The source DB remains
preserved. Rank, Light, equipment and active talent state remain fixed across the
ownership comparison. This is prepared sandbox progression, not earned campaign
play. Equipment needed for actual play can be considered only after a normal
launch is accepted.

The game image remains build `56578.17.04.12.1251.evil`, SHA-256
`8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660`.
The fixed server binary is the tested `native-abilities` build, SHA-256
`9b94b1484ca62002b2ce09ff7944581c919436f5cb813d6c9f1b409fc555eb7b`.
Owned client/server wrapper copies replace only their network namespace target
with `d1ps4-roi-provider`; loopback service URLs and the retained local identity
stay unchanged. Original shared support containers stay stopped.

## Fresh pre-provision native baseline

The first disposable-provider boot returned from platform sign-in to the title
screen with `error.transport_method_invalid`. The access worker identified a
clone configuration error: the original ExtraHosts DNS mappings had not been
copied. Both owned processes were stopped; that boot never reached account
sign-in or the Director and supplies no entitlement evidence. After the provider
was recreated with all 35 original mappings, a fresh profile passed sign-in.

The intended Hunter reached stable orbit at level 40/Light 0. Ordinary Director
navigation opened Earth and hovered King of the Mountain. Its actual tooltip
again showed red **Requires Rise of Iron**, **Level 42 Story**, **Recommended
Light 280**, **Impossible**, and Cross **More Info**. No activity launch occurred;
the last native state was `setup:orbit`.

The [lossless tooltip crop](roi-owned-king-before.png) and
[baseline record](roi-owned-playthrough-before.json) retain source/crop hashes,
the fixed executable identities and public equipped-item/talent-state hashes.
The access worker reported zero entitlement rows in the copied provider at this
point. Both owned baseline processes were stopped before operator bootstrap or
provisioning. Native `sceAppContentGetAddcontInfoList` calls were logged, but
that log does not expose their result count.

Post-provision behavior is not yet claimed here; later observations will be
appended after the supported local provider operation and a new native boot.

## Supported provider grant and post-provision native result

The access worker provisioned copied gameplay UID 1 through the provider's
normal authenticated operator interface: title `CUSA00219`, service 0, label
`DESTINYRISEIRON1`, unified, active and nonconsumable. The provider row count
changed from zero to one. An authenticated read-only query returned that active
unified row, while the gameplay user remained non-admin. This is a private
provider sandbox grant; it is not a signed Store license or external account
change.

Before the new boot, read-only assertions verified identical character rank,
Light, equipped public item hashes, talent-state hashes and progression hash.
The copied baseline/post profile configuration and user files also compared
byte-for-byte equal. The same server/game binary and game DB were retained.
Both rank/equipment state and the original source DB compared unchanged again
after the trial. No item, offer, cache or progression fixture edit was made.

The new native profile passed platform/account sign-in, selected the same
Hunter and reached orbit. Ordinary Director navigation hovered the same King
node. The [post-grant tooltip](roi-owned-king-after.png) still showed **Requires
Rise of Iron**, **Level 42 Story**, **Recommended Light 280**, **Impossible** and
Cross **More Info**. Ordinary Cross opened **Destiny – The Collection**, with
**Includes Rise of Iron**, **Purchase** and **Enter Code**. The compact
[title/action comparison crop](roi-owned-king-cross.png) retains those native
pixels; neither purchase action was selected.

After ordinary dismissal, the last real native state was **setup:orbit**.
There was no `setup:activity_session_creation` or `activity:in_world`, and the
server retained only its main `connection-000` trace. No activity connection,
King world admission, controls, combat or campaign progression occurred. The
[post-grant record](roi-owned-playthrough-after.json) preserves unchanged-state
checks, final source hashes, exact native UI and lossless crop provenance.

The access worker's first post-sign-in inspection found no automatic
Entitlements/Commerce provider requests before its separately marked manual API
probes. The provider's positive API result therefore does not prove native SKU
consumption. This experiment establishes that the supported private provider
grant alone did not change this client's King gate; it does not test the King
mission script or prove a particular missing license-file format.

Both owned post client and game server are stopped, with no assist or debugger
active. The access worker owns restoration of its disposable provider/catalog.
The original shared support services and source character DB remain preserved.
No unrelated base-destination replay was made after this unchanged gate.

## Final provider audit and teardown

The access worker's [sanitized provider proof](roi-provider-entitlement.json)
and [operator/rollback record](roi-provider-entitlement.md) retain the supported
grant and authenticated query. Its final audit through King Cross found exactly
two Entitlements requests, both explicitly marked manual probes, and zero native
Entitlements or Commerce requests. Both native runs made three AppContent
enumerations, exposing only the locally determined `E0000001`/`E0000002` entries.
Those observations do not identify the two entries as Rise of Iron ownership.

The temporary operator API was disabled, its active administrator list and API
key restored empty, and absence of its 31350 listener verified before stopping
the copied services. The gameplay user stayed non-admin. All original and
copied provider/catalog containers are stopped; all six owned failed/baseline/
post client/game-server containers are exited with PID 0. The single sandbox
grant remains only in the inactive disposable provider copy for reproducibility.
Original provider/account/configuration and its zero-grant state are unchanged.

The practical boundary is still the native King ownership gate. A supported
provider API grant has been demonstrated, but a normal native path that consumes
that ownership has not. No King playthrough or campaign progression is accepted
from this comparison. Character rank/equipment, the original fixture and the
game executable remain unchanged.
