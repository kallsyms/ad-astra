# 2026-12-01 native cooperative feature projection

The unchanged build56578 client can have a successful private platform
`sceNpCheckPlus` result and still display the cooperative subscription upgrade
modal when its separate investment account feature is absent. This is distinct
from the RoI and TTK commercial ownership flags.

The [source contract](roi-native-cooperative-access.json) is reproduced with
`tools/ps4/cooperative_access.py` from the installed packages and exact normalized
ELF SHA `672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`.
It qualifies the following chain:

- Native `59f520` obtains the current controller platform identity at `59f943`,
  queries `2457f0` at `59f94b`, and appends `E0000002` at `59f96c` only when its
  bit15 result is true. This is the same feature bit independently observed in
  [the private platform observation](roi-native-plus-observation.json).
- Installed `80a63a79` purchase row4 names `paid.tier`, key `E0000002`, and packed
  scope2 operand `00020342`. Source metadata joins runtime834/public`af32cee7`
  to native account source slot12. The native two-bit enum has bias1: allowed
  decoded2 is wire3; denied decoded1 is wire2.
- Wretched426/428 and normal Wrath380 explicitly reference global requirement
  `99ca0b68`, installed `80a5ffb0` row`3c0`. Both leader and fireteam require
  `flag834 OR (flag833 AND NOT flag830)`. The separate activity-local access
  expressions retain the RoI/TTK license requirements.

The informational strike/raid type UI list separately uses platform flags833
and830 for its installed “PlayStation®Plus Required” text. The label join is
independently preserved in `roi-strike-platform-requirement-labels.json`.
The actual Director launch component is `9e7200`; its type-level `+50` launch
predicate list is empty for these normal variants. Earlier `57ae30`/`57b160`
analysis belongs to joining a peer's fireteam, and is not evidence for this
Director modal.

Before the change, the isolated Wretched account's actual native account rows
fo11/15/24 carried RoI254 and TTK249 wire3, but native12 was absent. Its provider
approved only the two DLC keys. A legacy raw3 paid-tier row also existed in the
database, but belonged to the other seed account: joining `platform_offers` and
`account_offers` by account yielded zero rows. That seed value is not authority
for the authenticated character and is not copied.

The implementation uses the provider's explicitly enabled, bearer-bound
`private_features` decision for the same current user, title `CUSA00219`, service0,
policy `authenticated-private-network`, and OAuth-bounded expiry. It intersects
an affirmative decision with the actual native `E0000002` report. This represents
the declared private network feature; it does not represent a retail subscription.
Missing/denied/expired/wrong-scope decisions cannot publish native true.

The feature lives only in the authenticated BAP Session. It never enters
`platform_offers`, changes a legacy cache, grants a DLC license, or survives a
reconnect. An ordinary refresh explicitly publishes false on revocation or a
missing native key. Normal resource clocks publish false at expiry and retry a
failed whole write. Commercial ownership remains independently provider-verified
and durable. Full account publication can include only that session's current
feature value.

Provider implementation and its default-disabled per-title policy are owned by
the access lane. The first native acceptance trial must preserve the same
Wretched database/equipment and use fresh OAuth with only the agreed private
feature/provider and server changes. Ordinary Select acceptance is recorded below; world entry remains a separate
acceptance boundary.

### Native boundary and follow-up

The strict same-database comparison passed on server `a34b01ae…` and provider
`052670dd…`: actual outgoing native field14/slot12 became raw3 at frame15,
commercial stored keys remained exactly `E010000C` and `E010002E`, and ordinary
Wretched38/Easy Select opened its green Launch pane without a subscription
upsell. No key, gear, quest or progression fixture changed in that comparison.
The [controller receipt](roi-strike-native-private-feature-ab.json) keeps that
boundary separate from later world entry and combat.

A later full character selection originally omitted the ephemeral slot. The
unchanged native client retained the prior sparse delta in this trial; the
follow-up serializer now explicitly forwards the same session's current feature
for full selected/created character publications too. The real outer inventory
publisher regression checks true before expiry and explicit false after expiry
(`bap2.108s`, including the feature/purchased-offer/Wretched cohort). Follow-up
binary SHA is `5a76066bde1d657cfac9b6accda5f2274a76972a74f9f48084e861329ac9c7fd`.
The scoped [build record](roi-private-multiplayer-build.json) preserves both
cohorts. The first positive comparison remains pinned to its original binary.

Initial focused checks passed BAP1.449s/DB0.367s/app0.288s/investment0.066s;
the feature/purchase race cohort passed BAP22.251s/app3.498s. Source validation
rejects five altered key/operand/predicate/group/native-branch controls.
Pinned staticcheck v0.8.1 reported only two capitalized error strings already
present in the frozen Siege base; that owner had corrected them in the shared
tree. No feature-file finding was emitted. No push was made.

The follow-up binary also emitted native12 raw3 in both the ordinary C15 delta
(fo15) and the subsequent full selected-character account publication (fo26).
The current shared feature/fresh-native-defaults/creation cohort passed
BAP1.604s/app0.315s/DB0.376s after supplying its unchanged source fixture.

The current shared tree subsequently passed pinned staticcheck v0.8.1 across
BAP/DB/app/shadnet/investment and the lockorder-tag feature/purchased-offer
cohort (`bap1.628s`). The frozen first native comparison remains unchanged.
