# 2026-12-01 native inventory reference projection

The ordinary Wretched Eye prerequisite fixture owned step public `16529350`
(canonical `a202`, native item index 8445) but the on-orbit Quest tab showed 0/32.
The selected reference was persisted at canonical slot 280. No virtual parent
quest, mission history or unknown scalar baseline was added for this diagnosis.

Installed `80a5ffb6 / 80801766` declares 39 reference ranges. The independent
`80a5e238 / 80801937` public hash order identifies those ranges. Its twelve-slot
Ornaments insertion is absent from the older canonical layout. Native Bounties
start at 262, Artifacts at 280, and Quests at 290; the corresponding canonical
starts are 250, 268 and 278. Thus the owned step at canonical 280 must project to
native 292. The step definition `80a65e52` independently names bucket index 37,
the native Quest bucket. Parent `80a65e50` has no ordinary inventory bucket
(`ff`); granting that parent is not the proposed repair.

`tools/ps4/inventory_layout.py` exports the installed ranges and public hash join.
The layout resource has SHA256
`72b11ece4938b204ae67ee11f1c507b45b5aa9836427338871e1265e32ab0cf3`;
the hash resource has SHA256
`fcd6a87a1e36675792d515124c2f770decd100230976641ed8f016afb757c33a`.
The layout row count is at `8c`, with twenty-byte rows from `90`. The hash array
at `8` is class `808016c6`, stride four. The independently exported executable
wire path is `80801714.field3 -> 80800f9f.field1 -> 80800fa1[340] -> 808016e0`.
The exact wire descriptor input SHA256 is
`50c1bc63f03c627e555c54d88559fe3e5bf644f5ad0eabe7b62949ee3c53372d`.
All offsets above are hexadecimal. The embedded JSON retains source row offsets,
hash order, unknown row tails and the complete native reference-array descriptor.

`orbisStoredReferenceEntries` preserves the existing canonical reference policy,
owned identity, order, quantity, lock and tracking metadata. It projects only
known nonshared public buckets by their relative position, rejects a conflicting
bucket/range, and explicitly clears every empty native reference, including the
Quest range above canonical capacity 320. Neither stored references nor the PS3
serializer change. Normal initial profile and ordinary mutation publication both
use this projection.

The source validation report retains 39 joined ranges and seven rejected input
mutations. Focused Go tests exercise shifted and unchanged buckets, shared/new
bucket refusal, empty retirement entries, preserved metadata and the actual
Store grant/progress-to-profile path for Wretched. They also prove the canonical
database references remain unchanged and the unqualified native scalar vector
remains absent.

## Bounded native comparison handoff

The native comparison source is a private copy of strike's frozen `a16697b2`
source at `roi-catalog/quest-ui-src`. Only the six reference projection source,
test and embedded-data files were overlaid. The existing `orbis_investment.go`
diff consists of using the native reference builder and named 340-entry capacity.
The manifest is `roi-native-inventory-reference-build.json` in this directory.

The resulting server is
`/home/nickgregory/d1-ps4-lab/roi-catalog/bin/d1-v2-server-20261201-native-reference-buckets`,
SHA256 `3f41c75b9532d99c1c3f1b4b5e2b6266b61d265d284f31fcfd596bc4995e0eac`.
`go test ./v2/internal/investment ./v2/internal/bap -run
'TestOrbis|TestPS3InventoryRefusesOrbisOnly' -count=1` passed (0.011s/0.673s).
Strike owns the unchanged-state native Quest-tab and Director comparison. This
handoff does not yet claim a native UI or activity-launch pass.

## Director location and remaining boundary

The independent public Earth book `2707330101` places Wretched node
`4119517070 / f58ad78e` at `(1079,328,0)`, with bundle `3101766066` joining normal
426 and variant 428. The node hash equals the installed `strike_oath` symbol's
FNV1 hash. The public book supplies ordered state identifiers, but strips their
predicates; it does not authorize inventing a completion or visibility flag.
The public world input SHA256 is
`3ce3f398ff6f5b209e7690565bdfd6859f7dbb1e1ea3754dcd70984a3a4ee262`.
Access's independent native access-root decode at descriptor `260b0`, root
`69ca0`, requires only RoI flag 6029 and TTK flag 5021. Admission and Director
visibility remain separate predicates. If the correctly placed owned step still
does not expose the node, its actual native state expression must be recovered
before adding any prerequisite fixture.

## Deferred Results reserve correction

Strike's integrated terminal/award/return regression exposed a second valid
membership policy before native completion: a pending reward's final item bucket
can be Primary while its selected reference intentionally occupies Results slot
163 or 164. Installed public bucket `1626737477` independently retains range
163..167 in both builds. The initial translator rejected that intentional reserve.

Normal native profile publication now reads actual `PendingActivityAwards`.
Only an exact deferred receipt's owned runtime key and original selected slot
authorize the installed reward reserve. A normal item cannot claim it by its
position alone, and a receipt for another reserved slot is rejected. After the
ordinary once-only return transaction moves that identity, its final public
bucket projects normally and all old reserve entries clear. The isolated `3f41`
Quest-tab comparison source/binary remain frozen; this follow-up is tested in
the separate `roi-catalog/quest-ui-reward-src` checkout.

The actual Wretched terminal/Results/return/failed-write/retry regression and
native/PS3 inventory cohort pass (investment0.012s/BAP1.037s). The broader normal
caller cohort also passes (BAP3.914s), covering all five campaign adapters,
Wretched, films, mission delivery/rewards and quest-inventory publication. Its
first run lacked three unchanged source/hardware fixture files in the copied
checkout; after those were copied, there were no remaining failures. The
follow-up binary is `roi-catalog/bin/d1-v2-server-20261201-native-reference-rewards`,
SHA256 `875fde73920dfc973fd97f711ce9ba2bda2da6d07429ed0697f0e990d825e3a2`.
Native completion is still unobserved.

## Native Quest-tab result

Strike's sole-controller unchanged-state comparison on the frozen `3f41` server
is positive: the ordinary on-orbit Quest tab now shows **3/32**, including
Kovik's Sin step 2, **The Wretched Eye**, alongside both pre-existing baseline
quests. Before this projection it showed 0/32. Canonical database slot 280,
owned items, quest counters, provider grants and scalar/history state are
unchanged. No virtual parent was granted. The private screenshot is
`runs/roi-wretched-eye-native/slotfix-quests.png`. The Earth Director observation
is a separate subsequent check; this result establishes owned journal display.
