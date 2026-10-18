# Ordinary Nexus traversal population repair — 2026-10-16

Starting revision: `170db094dd7991916001e4551be0dbb07d74e16f`.
Scope: ordinary installed Nexus scenario `80fe00bf` and its existing
non-Taken Nexus aliases, without selecting alternate enemy tiers or arena waves.

The [source contract](../../captures/ps3/analysis/20261016-nexus-traversal/source-contract.json)
retains the independent controller bindings, source hashes, three candidate tiers,
placed initializer arguments, AI selector/policy rows and firing-area geometry.
It was regenerated from raw tags, independently of the Go population tables.
The original package view contained stale links to the retired tower-pair root;
a new read-only view was created from the preserved shared runtime using the
original signed manifest (`71b93e17…`). All 34 requested tags and eight compressed
blocks passed SHA1 verification before extraction. The source object hashes
match the earlier independently parsed full scenario catalog.
`build_source_contract.py` records the compact export procedure. Raw game tags,
full manifest reports and extraction output stay ignored/remotely retained.

The [2014 walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-03-venus-26/strike-04-the-nexus/)
places melee Vandals, Shanks and rear walkway Vandals after the three Servitors,
then small Goblin groups in the cave before the arena ledge. It supports that
ordering and ordinary enemy families, not wire identities or exact server demand.
The old five floor2 and four cave squad sensor rows existed, but all nine candidate
bindings and all positive demand were omitted from the serving mission catalog.

| Added cohort | Source category/choice | Demand | Available authored route selected |
| --- | --- | --- | --- |
| `97438d09:1:1` floor2 01 | Vandals / shock rifle | 4 | objective0, selector2 / row0, firing set38 |
| `97438d09:1:2` floor2 02 | Vandal / shock rifle | 1 | objective0, selector5 / row3, firing set41 |
| `97438d09:1:3` floor2 03 | Shank | 1 | objective0, selector6 / row4, firing set42 |
| `97438d09:1:4` floor2 04 | Shank | 1 | objective0, selector6 / row4, firing set42 |
| `97438d09:1:5` floor2 05 | Vandal / shock blade | 3 | objective0, selector5 / row3, firing set41 |
| `9cf47ad5:1:5–8` cave 01–04 | Goblin candidates | 1 each | objective4, selector1 / row0, firing sets33–36 |

Categories/choices/routes are extracted facts. Their assignment and finite counts
are explicit reconstruction policy. `shock_rifle`/`shock_blade` match the retained
named-choice hashes by FNV-1; no model or health inference supplies those names.
Upper firing areas are around Z34–41; cave areas are around Z12–20 and distinct
from the boss arena around Z−20. Candidate placement transforms are local identity,
so none of these values is treated as a safe player landing point.

The upper cohorts activate with the earned engineering-clear effect and open
route door. They are also reconstructed on a later engineering re-entry without
resetting the earned Servitor gate. Cave cohorts activate with the six arena
Minotaurs, remain optional, and retire at actual boss completion. Current-generation
optional clears are saved across scene reloads; unfinished Dig Site cohorts can
also reconstruct on re-entry. Stale/foreign reports cannot establish those clears.
No optional kill substitutes for a Servitor, arena guard, or boss terminal. The
existing boss/add/enforcer schedule and retry gates retain their behavior.

Offline checks: focused `TestNexus` and `TestVenusAliases` pass in BAP/game,
including the original native sparse-generation timeline, six-guard and three-
Servitor gates, fast health crossings, once-only boss terminal, enforcer occupancy/
30-second replacement, stale generation, retirement and earned checkpoint re-entry.
New checks compare categories/routes against the independent source contract,
exercise upper admission only after the third Servitor, preserve optional clears
on reload, keep cave cohorts out of the mandatory gate, retire cave demand, and
limit command capabilities to the three installed Nexus aliases. `git diff --check`
passes. These checks do not establish native allocation or retail schedule parity.

Native reservation: approved `a7950x`, RPCN username `RPCS3_7KCJ0UIUcU`, with
new isolated server/DB/network/client/profile and the preserved custom emulator.
The old Venus client was inspected and contains only sleep/Xvfb; it remains
untouched. The native check will use the integrated frozen binary (including the
shared Commons ambient repair), qualify fresh ordinary launch/Commons allocation,
earn or resume only proven Servitor progress, observe the new upper and cave
cohorts, use actual controller damage/kills with disclosed player assists, and
check retained gates/finite clear behavior across a short re-entry. Previous
full Nexus completion/rewards evidence remains accepted; no full boss replay is
required for this narrow population boundary.

Native trial startup (local date October16; UTC October17): root froze the
integrated source archive `efeeb542328a1225e67c1b2fa65207cbf1726aa4fb0688fa21c5ca2947b244cf`
and supplied Linux server `a280f242ec6370d150eb951c6ac34fced216008c699c3d1468e1068c09610af4`.
Its focused/full Go tests and pinned staticcheck passed at root. The assigned
custom emulator is `be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`;
canonical EBOOT SHA256 is `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
with provenance in
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The trial uses network `172.29.117.0/24`, server/client containers
`d1-nexus-population-server-20261016` / `d1-nexus-population-client-20261016` and
private run root `~/d1-nexus-population-20261016` on a7950x. Net116 was already
reserved by a separate fireteam trial and was not touched. Source/profile/license
and runtime mounts were inspected. The new profile uses LLVM PPU/SPU and its own
writable cache. A graphics-capability preflight omission caused the first custom
emulator start to fall back to unavailable GL before gameplay; adding the existing
runtime's NVIDIA graphics capability to only this trial container restored Vulkan.
No shader marker or guest/client code patch was introduced.

Fresh Vulkan compilation, SignOn, manifest and BAP admission succeeded. The
menu helper could not OCR the gray single-Titan card; its saved screenshot
establishes Titan40/light300. Its calibrated single-card controller stroke
selected that card and the subsequent helper verified settled Orbit. A first
Director stroke started before hovering Set Destination and left Orbit; that
attempt was not a launch. A bounded corrective stroke visibly highlighted
Set Destination, then the canonical Nexus selector opened the ordinary The Nexus
level14/Easy launch card. Actual launch queued node306 for the normal60-second
solo matchmaking interval and created fresh instance
`nexus-3320c2a6a10da7faeda164fe03d6360b`. No assistance or gameplay claim applies
at this startup boundary. Bulk screenshots, menu receipts and complete-line BAP
trace remain ignored in the trial roots.

The fresh ordinary client admitted Commons Current120 with camera4. Original
C06 chronology gives positive reference-matched member feedback for all five
reviewed shared-world rows:17 at frame347,19/21/28 at356,23 at366. The read-only
native member survey found owned members/positions for17/19/21/28; visible AI
moved and attacked. Slots23 and28 later reported zero plus consumed[1] at
frames522 and691. These facts establish allocation and exhausted quota, not a
player kill. One aimed rifle burst at the Commons Hobgoblin produced an orange
immune/recovery response; owned statistics remained zero. No ambient player kill
or ambient reentry pass is claimed. Existing qualified source travel and ordinary
stick input then earned Current120→56. The fresh Servitor fight remained0/3.
Player vitality/super assistance and inactivity-limit assistance were disclosed
and journaled; no enemy/counter/sensor write was made.

The coordinator approved an exact earned-prefix continuation instead of
repeating the already accepted Servitor prerequisite. The
[earned-continuation record](../../captures/ps3/analysis/20261016-nexus-traversal/earned-continuation/README.md)
contains the original server script extracted from its binary, all4,431 original
journal events and a replay helper. Full Snapshot equality passes against the
historical completed Nexus8 snapshot. First engineeringComplete is revision1,717;
recorded command deliveries settle the outbox at1,720. The derived prefix keeps
seven kills, zero deaths, three precision/seven primary kills and the travel phase.

A new instance ID preserves the original completed instance and every original
row. Only the copied ID and old transient scene admission differ. All three
Servitor clears remain earned. No reward, inventory, account binding or unrelated
table is altered. Actual Store.IssueLogin/AuthenticateLogin on a throwaway copy
resolves the signed issuer/user397255 to the existing generated-destination Titan
runtime2000000011f35ec8, matching the proven fresh native launch. Display names
alone are not treated as authentication binding.

The first private bootstrap used a Pits-shaped destinationStartup declaration;
native activity admission rejected its incompatible gameplay-common layout with
honeydew before world entry. No gameplay claim follows that failed trial. Nexus
uses strike commonf29221f5. The corrected disposable overlay retains ordinary
Nexus startup and cold-projects only its already earned travel objective. Tests
exercise actual Session admission, publication and full scene serialization, as
well as exact snapshot/identity/alias guards, ordinary fresh upper projection,
script reload preserving earned State, old dedupe receipts and later reentry
lifetime preservation. The incompatible bootstrap and rejection receipt remain
under the durable private record.

The corrected private binary is
`c75586d1860bcd0d05084c16c5a06bb7b64616605fe83e4f9dd19ce7ce9ef742`,
production candidate1 plus the reviewed launch-ID hook and isolated restore file.
The corrected overlay is
`3fbf19b6a9ad80fd9d780ce190652da45f22e28860860139da42645c49ec100d`.
It uses a newly prepared untouched DB
`12003ad9a475c907ae1dd4321af4a6ceda9a53aef2802718c391e9a15471231d`,
with exact derived state bytes
`f94f47b53979bccdd8be5b9225b4e372125298096f45e8a155f26f338cb88f64`.
The trial has separate profile/server/client at `earned-trial2`, addresses
172.29.117.50/.60, and container names `d1-nexus-earned2-{server,client}-20261016`.
Both failed trial processes were stopped before the reserved identity restarted.

Corrected trial2 admitted actual Current56 at primary frame293 and a fresh
owned camera4 player at the map7 default spawn. The ordinary fresh scene-ready
handler advanced sceneEpoch4→5, retained engineeringComplete/travel and allocated
all five new upper squads. Native membership counts were exactly4/1/1/1/3.
Original C06 feedback independently reached those positive reference counts;
read-only native owner/position samples and subsequent moving/attacking AI
establish allocation and use. These counts validate the reconstruction, not exact
retail population parity.

The authored map7 player-spawn table8100504f row0/group9cf72403 supported the
upper relocation with all unchanged guards. It is now reusable as
`tools/input_examples/routes/nexus_ngen_upper_player_spawn.json`. One continuous
Luna fast/low conversation controlled only screenshots and bounded game input.
The initial apparent wall was a melee Vandal body clipped against the player;
a bounded real Striker super produced three Orbs and three original kill reports.
The ordinary optional05 clear was persisted. Subsequent screenshots visibly show
level14 Shanks, rifle Vandals and their projectiles on the upper walkway.

A bounded camera-only assisted aim and actual1.2-second L1/R1 burst killed one
Shank. The helper stopped when its target lifecycle changed; this was not treated
as an extra attack or an enemy-state edit. The independent native incident and
persisted primary kill corroborate the death. Four original native request bodies
match the SHA256 facts in server combat reports: three melee Vandal super kills
and one primary Shank kill. Final statistics are11 kills,0 deaths,3 precision,
8 primary; the resumed prefix already held7 kills/3 precision/7 primary.
Optional04 and05 are durable clearedApproachGroups entries. Mission phase stays
travel, engineeringComplete=true and completed=false.

The existing measured N/GEN exit route was attempted only under its unchanged
loaded56/source/owner/physics guards. Automatic body discovery rejected the
pre-write posture check under continuing ranged impacts. No position journal
was created and the player pose remained unchanged. One bounded ordinary cover
step did not displace the player. Fresh read-only discovery briefly qualified
after the Shank kill, but the final route preflight again refused before any
position write. Both refusals remain as compact receipts. No physics guard,
identity guard, enemy vitality or mission sensor/counter was bypassed.

The coordinator closed this narrow native boundary after that bounded final
attempt. Upper allocation/behavior and four real traversal kills are accepted.
The four cave groups remain source/AI-route/catalog/offline-policy verified,
without native cave allocation/damage or a new native reentry claim. The original
full Nexus8 boss/reward result is retained and independently replay-qualified;
it was not re-earned in this optional-population review.

The [native receipt](../../captures/ps3/analysis/20261016-nexus-traversal/native-review.json)
links original native kill bodies, positive/terminal C06 chronology, native member
allocation and final persisted state. Bulk traces, assist journals, RPCS3 cache
and trial databases remain ignored/remotely retained. The owned game, server,
client containers, driver and600-second vitality/super helpers all ended. Only
the pre-existing unrelated sleeper/fireteam/old Venus containers remained running;
no shared emulator/game root, dated dependency root or old trial was removed.
