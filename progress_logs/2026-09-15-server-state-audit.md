# Server state audit — 2026-09-15

Work in progress; this log does not imply all tests or live trials passed.

Started from main `0ad5fa3`, clean worktree, after removing the oversized pcap
from the unpushed branch history and pushing. The pcap remains on disk and is
locally excluded. No emulator or game binary changes in this audit.

## Remote baseline and candidates

Used headless client `d1-tower-pair-1-20260913` on a7950x. Custom `/run/rpcs3`
SHA-256 `1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`.
Game ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Controller operations use `tools/rpcs3ctl.py` through the existing Remote helper.
Original client network configuration is backed up inside the container at
`/run/config.pre-state-audit.yml`; restore it when finished.

Created isolated server `d1-state-audit-20260915`, IP 172.30.13.6, network
`d1-tower-pair-20260913`. Server binary/DB/traces under remote
`/dev/shm/d1-state-audit-20260915`; local temporary evidence under
`.d1/runlogs/state-audit-20260915`. These paths are temporary run evidence,
not shared artifacts. Other running clients/servers were not stopped.

Baseline reached orbit. First attempt hit Marionberry because the runtime image
has `/bin/true` as ENTRYPOINT; fixed server launch with `--entrypoint /bin/sh`.
Candidate 1 reached orbit, rendered inventory and character preview, then loaded
Tower with following camera mode 0 at approximately (0.096,-44.828,0.416).
It stayed connected through the idle check. Tower setup automation initially
failed because Pillow was absent from the client container. Installed Pillow
only into `/run/state-audit-pylibs`; its temporary user-site .pth must be removed
at cleanup. The launch button needed a short manual controller correction.
Candidate 2 (native selected progression rewrite included) reached orbit.
Further live validation is ongoing; do not infer success of later builds.

## Findings and implementation in progress

- Demo DB contained two weapons while transport fixtures supplied twenty items.
  Exported explicit demo seed records and materialized them once, with a persisted
  version marker. New/imported accounts do not receive demo possessions.
- Whole destination inventory fixtures, fallback armor/weapon templates, partial
  equipment overlays and import-only membership cleanup retained captured gear.
  Added full 80801732 item codec and DB-owned item projection; membership and
  equipment fields now replace captured fields in place.
- Account vault/currency projection was imported-account-only, and ordinary
  API inventory refresh included unrelated account initialization. Shared refs
  now come from the scoped account, including empty slots and current balances.
- Character-scoped inventory/talent queries shared other characters' Postmaster
  contents. Only vault is shared now.
- Non-imported items had no persisted talent baseline. Grants initialize it from
  package definitions. Changing raw kind resets incompatible talent state; same
  kind re-grants preserve earned state.
- World character level was captured. Projection now uses DB level.
- ActivityState response reused the captured client report; now echoes live report.
- Native equip/vault handlers resent full initialization and treated vault
  withdrawal like deposit. Known June 9 action selectors now dispatch validated
  DB mutations and safe inventory deltas. Unsupported selectors reject.
- Exact-capture Sterling, Rahool and quest turn-in handlers could fabricate
  ownership/progression/rewards. Removed their normal gameplay replay mutations;
  unsupported actions reject instead. Explicit sandbox capture-analysis builders
  remain. This does NOT implement a general vendor/decryption reward policy.
- Recompiler schema metadata exposed unrecognized scalar arrays in the offline
  decoder. Added structural metadata export and Go field-span decoder. Full
  Tower and intro selected bodies now parse to their padding boundary.
- Native progression root.8 uses its declared count (37 in the demo), not always
  the capacity 127. Corrected sparse builder and added complete stored projection.
- Old Director three-bit probes actually span two value bits of root.11 and the
  following presence bit. Root.11 is the same 2048-entry array used for completion
  receipts. Stored legacy probe values remain compatible via raw >> 1, without
  rewriting presence bits. This supersedes earlier notes treating the two as
  independent arrays. More durable schema/capture evidence and note corrections
  are still required before completion.
- Added identity enums and a numeric literal inventory command. Enumeration and
  review are not yet finished.

Tests are being updated where they asserted captured inventory, exactly two
starter items, borrowed roll templates, or incorrect progression lengths. Several
new regressions exercise projection idempotency and deletion/move/reconnect across
all destination fixture profiles. The full suite is not yet green.

## September 15 addendum — candidates 2 through 10

Candidate 2 reached Tower and completed a controller-driven vault round trip:
Khvostov deposited (vault showed 1/108) and withdrawn, with DB location and UI
agreeing. Candidate 3 omitted selected timers/ancillary counters and still
reached orbit/inventory/Tower. Candidate 4 deliberately stored level 5, Light 17
and Grimoire 321: the selector was correct but inventory still showed Light 8.
This identified a second cached Light stat. Candidate 6 updated stat ID 0 and
inventory showed 5/17/321; native Change Character also returned to the selector.

Candidate 7 removed further unowned world/selected metadata and created a new
Awoken/female Warlock through the controller UI. Its exact customization and
class/race/gender persisted, and the opening cinematic began. The post-cinematic
load did not reach gameplay. Investigation found that Change Character retained
initialization request counters. These are now reset with the character cache;
subsequent gameplay verification is still required.

Candidate 8 omitted unknown account fields. A fresh preferences block caused
first-login screen bounds, brightness and subtitles setup. Selecting choices
(rather than dismissing, which goes back) completed it and emitted C02bd. Static
schema analysis and July 30 hardware frame 2466 establish that the 1092-byte
request is a two-byte token plus exactly 8718 bits of 80801716 and two padding
bits. This is account root.5, the client-writable settings schema. Added scoped
DB persistence with presence-aware merges and native P4 acknowledgement.
The test vector contains only these local controller-selected settings.

Candidate 9 caught a revision error in that new native response: bootstrap P4
revision 63 was followed by settings revision 1, causing Porpoise. The typed
allocator now considers all outbound page revisions; the DB allocator is a
single upsert, avoiding a concurrent read/update allocation race on PostgreSQL.
The saved settings survived that disconnect. Candidate 10 cold login skipped
setup and displayed two distinct DB characters (Warlock 1/0, Titan 5/17).
An additional roster bug had made both cards Warlock: fixture identity rewriting
ran after roster synthesis and aliased the Titan's legitimate key. Membership
is now synthesized last, with a complete outbound-pipeline regression test.

The full SQLite suite passed after candidate 9, and the full PostgreSQL suite
passed with settings persistence. Focused tests cover the allocator correction;
later final validation is recorded below when complete. Candidate 10's Warlock
intro trial is underway. Temporary evidence stays in the isolated run directory
until selected sanitized artifacts are copied into durable capture analysis.

## September 15 addendum — regression isolation continues

Candidate 10's first selection accidentally chose the Titan, which reached orbit
and displayed 5/17/321. Its preview had rainbow material corruption. The ensuing
Warlock selection (after native Change Character) ended in Weasel before activity
admission. Candidate 11 cold-selected the saved Warlock and reproduced Weasel.
Candidate 12 tested explicit wire-value-1 history entries for that character;
it did not fix the failure. This was an isolated DB experiment, not a claimed
history-policy implementation. The two-bit history scalar has aux0=1, so raw
wire values and decoded semantic values must not be conflated.

The material review found missing manifest default/locked palettes. Existing
world equipment serialization sent empty palettes for an item with no explicit
instance overrides. Added default/locked/custom palette lists to the existing
catalog (same kind-table and manifest checksums), resolved through current
channel/color maps, and combined them with instance overrides/equipped shader.
The Khvostov and Lightmail palette mappings have independent manifest tests.
One manifest palette for raw kind 8bbc is absent from the active color catalog;
it cannot be synthesized and is skipped, rather than substituted from a capture.
Field9's empty visual-selector initialization is now generated for P0 too.
These render changes still need their final live comparison.

Baseline 13 used the untouched 0ad5fa3 Linux binary (vcs.modified=false) against
the same saved Warlock. It starts the opening cinematic, proving the new earlier
Weasel is a regression. After one Circle skip it remained in a loading camera;
that alone is not a successful intro gameplay check. Candidate 14 temporarily
retains account fields7–25 to isolate the admission dependency. This temporary
ablation must be removed/replaced with owned/default state before committing.

Settings research also matched May 29 helmet deltas exactly to
account.5.1.1.8 (wire2 always / wire1 hide in social). Account settings now persist
that mode with owned appearance updates and apply it to newly created characters.
The native response publishes current P0/P4 appearance and account preferences,
with the completion fenced by the new P4 revision. DB/codec tests pass; live
helmet UI validation remains outstanding.


## September 15 addendum — request ordering and intro preparation

Candidate14 retained account7–25 and still produced Weasel. Candidate15
restored omitted selected/world ancillary fields (account7–25 omitted again)
and reached Warlock orbit, not the opening cinematic. Both are temporary
ablations; all optional-state ablations are now removed from the source.

Baseline13's client sends 0069 then status12 before its second 02be. Candidate14
sends 02be twice before status20/0068/status12. The latter order arms the generic
Director-status deferral and injects TowerSolo0068Director during the intro,
a stale activity snapshot that the guardian generated handler never requested.
Candidate16 acknowledges status20 directly for the intro, keeping its own
preparation adapter in control. A focused test covers status20 both before and
after acknowledgement and verifies status12 cannot inject the orbit page.
Character-change also clears pending Director contexts, so an earlier character
cannot leave a deferred status behind. Live candidate16 verification follows.

## September 15 addendum — sparse activity participation is not ancillary investment

Candidate16 acknowledged intro status20 without injecting Tower state. It
reached orbit, but did not auto-launch the cinematic; a later ordinal-5 sync
jumped compact-activity P2 from37 to39 and caused Porpoise. The allocator now
uses consecutive live revisions once a parent is initialized, regardless of
unused pages between the fixture revisions. Candidate17 reverted the isolated
all-wire-1 history experiment (Warlock now again has no stored history baseline),
and still entered orbit. Candidate17 does not yet contain the revision-gap fix.

Decoded selected field7 is 8080193c -> 808018dd activity participation, including
connection descriptors, account membership and the 78-byte network join record;
it was incorrectly classified as ancillary investment. The original activity
preparation adapter already rewrites this record from live join identity/times.
Candidate18 omits field7 from full inventory snapshots, but allows sparse
admission/retirement deltas to remain under the activity adapter's control.
It includes the consecutive revision fix and session-derived service locators.
This corrects the earlier notes' field7 classification; live verification follows.

## September 15 addendum — native definitions and remaining initialization checks

Candidate18 remained connected through native Change Character and showed saved
5/17/321, but the Titan preview remained rainbow-corrupted. Candidate19 retained
world build optional metadata except the projected Light stat; this did not fix
rendering. Candidate20 retained selected metadata9/10/12–16; it did not fix
rendering or the Warlock's automatic intro. Candidate21 retained account7–25;
the Titan still rendered incorrectly. These temporary ablations were removed.

Candidate20's controller-driven helmet choice changed Off in Non-Combat Zones
to Always On. SQLite recorded helmet_mode2; the choice survived Change Character
and the next cold login, and the Titan now wore its helmet in orbit. This verifies
the native C02bd persistence path beyond the earlier screen-setup test.

The May28 hardware Warlock inventory has objective selector490 for kind975d.
Extracting component80801a06 at inventory root+0x28 from package0131_4 established
that its 808019c3 array contains the native selectors. All744 existing public
quest/bounty catalog entries map with matching objective counts. Added generator
`tools/generate_quest_selectors.py`, definition indices and source hashes to the
catalog, and full-array projection from that catalog. This replaces the manual
single packed-tail selector and two bounty row exceptions. Starter class quests
are now Hunter974d/Titan9755/Warlock975d, confirmed by the same package/public join.

Candidate22 retained initial selected field7. The Warlock still entered orbit.
Changing only its isolated DB native_history to the intro fixture's complete
history and reselecting via the menu restored the automatic opening cinematic,
then the in-world cinematic (camera4, position3.0974,-16.8163,-5.7573). This is an
ablation, not a valid fresh-character history policy: the fixture includes
completed/available flags whose ownership/default rules still need isolation.
The source field7 ablation was removed before candidate23.

A native world-equipment diff found that pattern/arrangement/material indices
match for the Titan, but retail emits explicit unused channels (armor3/4,
weapon8/9, ship11–13, shader/emote/horn0–2), each palette -1. Candidate23 tests
these explicit empty channels and a DB history experiment containing only
slots0–2 raw2, with the remainder raw1. Neither experiment is yet a claimed fix.

Headless Ghidra/static PPC identified C02be builder00472924, taking selected
participation schema8080193c from offset29c0 (caller002aac98). Live C02be is
2403bytes, not merely a trigger/counter. Existing ordinal-driven replies must
not be mistaken for a decoded client-state implementation. Ghidra may truncate
functions that begin with the shared register-save helper; check disassembly.

Correction to the candidate22 observation: the camera4 pose was a residual
preview camera while the opening pre-rendered video played. No C0069 or
activity-stream admission had occurred before that run stopped. It proves
automatic video selection only, not in-world mission admission. Candidate23
with only history0–2 raw2 did not select that video. Its empty-dye-channel
experiment also did not fix the preview. Both source experiments were removed.

Untouched baseline24 (0ad5fa3) against the same DB reproduces exactly the
rainbow armor/weapon rendering. It also shows stale2/8/120 and the Eververse
opening popup. Preview corruption is not an audit regression; no emulator
changes are being made in this work.

## September 15 addendum — participation reports, clocks, and intro isolation

The full captured history is unnecessary for video eligibility: candidate26
with only its17 true entries and all other entries wire1 played the opening
movie, as did candidate27 with only341,673,688,693,706,795,806,808 true. These
are isolated DB experiments, not the production history policy. Candidate28
is testing only341 true. None of these movies is yet proof of world entry.

C02be decodes completely as8080193c (2401bytes after the token). Retail intro
frames431,456,472,529,609 report phase/state pairs2/4,5/4,0/5,0/5,2/4;
root.1.1.6 becomes1 after preparation at529. A fresh client reports0/0 while
the movie plays. Added a bounded structural decoder and intro progression
based on those states, ignoring repeated reports rather than exhausting five
captured steps during the opening movie. Candidate26/27 send the preparation
steps at their corresponding live reports, but still stall before player-ready.

Candidate27 initializes only the participation transform (unit scale, otherwise
zero) and omits its old network session. This did not resolve the later stall.
Candidate28 retains the captured world build optional fields except the
synthesized Light vector as a temporary ablation to identify that dependency.
Do not keep this ablation as a final state owner.

Generated Summary (00cd) carries a64-bit Unix clock at payload bit102;
ProfileGate(01f7) embeds it at bit262. Hardware intro frames446/364 values
1780038064/1780038046 exactly equal floor(frame_ts). Outbound replies now use
the current server clock, preserving other opaque protocol parameters. Added
focused clock and repeated-report tests. All SQLite tests pass in all-tests-9;
that run includes the temporary world-build ablation, so final baseline checks
remain necessary. Staticcheck-5 passed before that ablation. The previous test
failure was an obsolete showcase expectation reusing selector945 for unrelated
quests; package-defined selectors are922,923 and682 for98e5,98e6 and980e.

Candidate28 with only341 true entered orbit; reselecting with only673/688/693
true started the movie and eventually reached player-ready/player-started.
Candidate29 isolated only673 true: the movie starts, but with the temporary
captured world build it stalls after authority4. Candidate30 removes that
ablation, synthesizes build.4 from stored talents, and reaches player-ready
10:13:57.931Z and player-started10:13:58.263Z. Screenshot/pose now shows the
actual Cosmodrome cinematic (camera9,358.476,-859.394,7.444), unlike the earlier
residual preview pose. Subsequent intro and gun validation are in progress.

Native ability records (16 bytes) at each talent property have the active
pattern at signed byte11 and slot at signed byte12. Titan Striker node9 gives
pattern7 in slot2; Warlock Voidwalker node10 gives16. Both have pattern13 in
slot4. The importer catalog formerly discarded byte11. Generator now preserves
all ability patterns, and projection resolves stored node/step/ability indices
plus modular random property choice for equipped items. This is definition-
derived initialization, not a class-specific replay table. Initial tests verify
both classes and that deactivated nodes do not emit an ability.

Native C02be reports can skip the transient5/4 stage on a warm load. The handler
now catches up missing preparation stages in order and emits one completion;
repeated snapshots do not consume later stages. Canonical P4 allocation also
uses the typed parent allocator, avoiding separate DB revision sequences for
the captured versus owned account key. Initial revisions start at one, as the
existing DB allocator requires. SQLite all-tests-10, PostgreSQL-6/7 and
staticcheck-6 pass. Candidate31 is prepared to test explicit empty unsupported
world vectors (preventing previously cached modifiers from surviving reset).

Candidate30 completed outside gameplay and the wall transition, then the
24-hop route stopped at its rifle-pickup OCR guard (328.75s). No weapon grant
was fabricated. The Ghost family4 acknowledgment arrived in frame1012 with
only a preceding family1:77 record; the old combined decoder required a
family2:87 prefix. Its exact complete82-byte body is now a regression test.
The parser accepts the independently framed family1 prefix alone or after
family2, still validates the complete Ghost payload/padding, and rejects
truncations or altered identity. Candidate31 retests this with generated empty
unsupported world vectors, stored talent-derived abilities and unchanged
one-flag initial history. The legacy alternate-subclass container is also
corrected to inventory; its synthetic class_ability bucket is never a second
active ability source. All trial changes are server-side, not guest-code patches.

Candidate31 did not reach player-ready after authority4. Unlike candidate30,
it explicitly cleared all unknown world vectors. That experiment is removed:
these are optional deltas with native definition defaults, not fields whose
empty serialization can be assumed harmless. Candidate32 restores candidate30's
omission policy, retaining stored active abilities and the Ghost decoder fix.
Do not treat the unknown stat/perk aggregation as implemented or the empty-vector
experiment as a valid state owner. Candidate32 also includes a locked, conditional
backfill for pre-audit game-created characters missing native history, without
resetting any existing or imported history. SQLite all-tests-12, PostgreSQL-8,
staticcheck-7 and the focused PostgreSQL history-backfill test pass.

SignOn HTTP captures independently establish root12 as server Unix time and
success.5 as expiry: May29 06:59:39 -> May31 06:59:39; September12 02:06:16 ->
September14 02:06:16. All five inspected responses use172800seconds and satisfy
expiry=root12+success.11 exactly. The implementation previously returned static
May27 times even with fresh DB-issued login credentials. Responses now use a
current timestamp and configured lifetime, sharing the exact expiry with the
DB issuer. Root14 stays1803707146 across May/September and is retained as opaque
configuration, not misidentified as a timestamp. Retail feature-flag overrides
are also honored. Focused SignOn/HTTP tests pass; next reconnect exercises this.


## September15 addendum — host pressure and final verification

Candidate32 reached player-ready/started and a controllable Warlock outdoors.
The route passed cars and interior stairs but failed during the Breach boundary
when SSH to a7950x stopped sending a banner. This is an incomplete trial, not a
pickup success. A recovered shell showed about296 MB available memory, no swap,
load near100; the emulator used13.7 GB RSS. Our run directory was only84 MB.
Stopping only our tracked emulator freed13 GB and restored SSH. Unrelated QEMU,
Ceph and Java processes were left alone.

The remaining trial moves to the already-idle client1 on a3950x, with48 GB
available. It uses the exact same custom RPCS3 binary SHA above at temporary
`/run/state-audit-bin/rpcs3`, the same ELF hash
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`, and
copied emulator settings. Original a3950x settings are backed up at
`/run/config.pre-state-audit.yml`. Current standard control sources are copied
to `/run/state-audit-tools` because the pre-existing `/run/tools` mount is
read-only and older. Server and isolated DB are under
`/home/nickgregory/d1-state-audit-20260915`, using the same container/IP.
The first copied executable basename caused process discovery to miss it;
renaming it to `rpcs3` in the temporary subdirectory fixes discovery. The
original a3950x binary and source tree were not modified.

Candidate33 additionally uses current SignOn clocks/expiry, and prepares one
owned Invincible bounty at30/30 on the Titan, with no supplied XP baseline.
This is an offline trial seed, not a claim of naturally earning those kills.
The initial progression values for reward slots3/17 are both zero. Redemption
and reconnect checks remain to be completed.

The numeric inventory now has18,469 non-test Go literals:12,550 review,
5,075 zero/one,496 named constants and348 generated/capture entries. Known
identity, HTTP status, history and operation values use named constants;
unknown protocol offsets were not assigned invented semantics.


## September15 addendum — initialized Warlock admission variant

Candidate33 reached setup/authority4 but stopped before player-ready. Its
client did send a complete family12 report (frame166),43 bytes after the
selected envelope: `8028f0d81c03600170000001d02393b8b240fe000000000000000000000000060000080000000000000010`.
Auxiliary bits134..136 are4, metadata137..138 is2, health is1. The decoder
mistakenly accepted only auxiliary1/2. Candidate32’s early report had1 before
P0 arrived; its later post-P0 report had4 too, but admission was already done.
The difference is scheduling, not evidence that missing world vectors or
ability pattern omission alone controls readiness. This supersedes the earlier
causal interpretation of candidate30/31: those trials are confounded by whether
the P0 build arrived before the ready report.

Candidate35 accepts this observed auxiliary4 variant while still validating
identity/framing, actual readiness bit and started bit, health, padding and
other opaque fields. No capture-derived world vectors were restored. The full
enum meaning remains unconfirmed (its values correlate with initialization and
class, but that is not enough to publish a complete semantic enum). Exact
live-report, truncation and altered-framing regressions pass. The now-unreachable
ordinal-based Guardian C02be branch was removed from the other handler.


Candidate35 accepted the initialized Warlock’s ready/start sequence at
11:14:09Z, then cinematic1 retirement11:15:49, cinematic2 retirement11:16:37,
and gameplay spawn11:16:41. The first-person actor is at
(376.950,-958.500,9.8483), camera at(378.5875,-960.3248,11.2824) during transition,
then camera mode4. This confirms the admission parser was the stage blocker;
unknown world vectors remain omitted. The checked-in24-hop route is now running.

The final API pass also found stale imported emblem paths and old aggregate
stat totals after equipment changes. Paths now survive only for the same equipped
emblem; unmapped replacement art is empty. Only locally implemented totals
(Light) are presented as current character stats. Historical provider-only
fields remain stored. Focused projection regression passes.


## September15 addendum — a3950x boundary timing

Candidate35's original route stopped at hop11: at roughly20 FPS the four-second
controller input reached x350.46, short of the Breach boundary. The emulator
was still playable without a loading/error overlay. One additional four-second
forward input reached x357.38 and triggered bubble24 at11:24:21Z with native
wall-snapshot/ownership. No server or client changes were needed. The original
failed summary is preserved; the route resumed with all guards at
`breach_contact`, rather than claiming an uninterrupted24-hop pass.

The remaining final code changes clear stale API emblem artwork/stat aggregates,
remove an unreachable ordinal participation branch and use existing bounty kind
constants. Candidate37 includes these changes. Final numeric inventory:18,459
rows (12,540 review,5,073 zero/one,498 named constants,348 generated/capture).


Candidate35 resumed through the rifle checkpoint but did not grant it: the
Ghost acknowledgment was still unrecognized. Frame1377 contains family1:86
(111bits), compact family2:87(137bits) and the same valid family4:0 acknowledgment.
The earlier commentary interpreting sent Ghost cues as an accepted acknowledgment
was incorrect; no light/arming cues followed. Candidate38 recognizes these
additional complete auxiliary forms, with independently variable trailing
sequence words, bounded to two prefixes and no payload scanning. Altered state,
framing and all truncation tests pass. This remains a bounded scene decoder, not
a complete family1/2 implementation. SQLite BAP+DB race suite passes before
this last parser extension (153/18seconds).


Candidate38 cold login again admitted the Warlock, completed cinematics and
spawned at(376.950,-958.500,9.8483). The route's local a3950x trial variant uses
two four-second forward inputs at the Breach boundary; a single eight-second
action was rejected by the route validator before any movement. The measured
positions and all activity/actor guards remain unchanged. Bubble24 snapshot and
ownership arrived11:39:49Z. At11:41:44Z the actual Ghost acknowledgment released
Ghost;11:41:49–53Z emitted all lights and the first weapon scene cues. This is
the first successful live acknowledgment check after the auxiliary parser change.
The candidate35 packet is preserved as
`captures/rpcs3/analysis/20260915-state-audit/guardian-ack-variants.json`.


## September15 addendum — package-owned weapon gameplay stats

Candidate38 granted and equipped the new owned Khvostov at11:43:07Z, key
6bf247afa5da9548, with a durable Warlock-only receipt. The last route OCR failed
because the visible magazine was12 rather than25. This was a real regression,
not an OCR failure. The character later returned to orbit for inactivity during
analysis; the attempted late fire check did not exercise a weapon and is not
recorded as successful.

The reference `guardian-grant-p0` has raw weapon stats in world build field13,
which the audit had omitted. Active package item80a61be2 in coherent0130_4
contains component0x20 ->8080178b -> counted8080190c array. All12 non-Light
values match the reference exactly after Attack is taken from stored item level5.
In particular, raw stat23=32 becomes displayed magazine25; API display25 must
not be sent as the raw input. The initially found0130_5 row at the same tag has
a different public identity and was rejected. Existing extraction tooling at
a7950x `/dev/shm/d1-collection-pkg` extracted1,012 matching active weapon rows
from its coherent `pkg4` view.920 have base stat arrays;92 have none. Only numeric
definition data and provenance hashes are tracked in `weapon_stats.json`.

The native Khvostov talent property also declares compact passive perk417 in
its80804628 array, matching world build field9. The talent generator now exports
these lists; world projection resolves active stored nodes/random properties,
deduplicates the list and checks the16-entry wire capacity. Primary/special/heavy
base stat vectors are rebuilt from the equipped items; empty slots clear prior
values. Additional talent-stat arithmetic is still unsupported and is not inferred
from public display bars. Tests compare the raw world grant to package values,
change owned Attack to37, clear unequipped slots, and disable the intrinsic node.
SQLite BAP/investment tests and the full PostgreSQL suite pass. Candidate39 is
a cold reconnect retaining the earned gun and unclaimed test bounty.


## September15 addendum — candidate39 cold persistence and bounty claim

On a3950x, candidate39 reconnected with the earned Warlock gun and showed25
rounds. A controller R1 press fired it and reduced the magazine to24. Native
Change Character returned to the selector, where the Warlock held the earned
gun, and selecting the Titan showed its independent level5/Light17 loadout.
The fresh DB-seeded Invincible6001a0d170000001 appeared Completed with2500 XP
and50 reputation. Cross redeemed it at12:11:22.360Z, reducing Titan inventory
from21 to20 and bounty count1/16 to0/16. One applied claim receipt persisted;
zero baselines became slot3[2500,2500,2500] and slot17[50,50,50], with history1491
true. Warlock rewards/claims remained empty and its gun receipt was unchanged.
Small screenshots and sanitized DB state are preserved under
`captures/rpcs3/analysis/20260915-state-audit/`. Candidate40 restarts the same DB
for final cold-reconnect and Tower checks. No client patches were added.


Candidate40 cold-selected the Titan with level5/Light17 and displayed0/16
bounties. Sanitized DB evidence compares exactly equal to the post-claim state,
including balances, receipt and the separate Warlock gun. Full SQLite tests and
staticcheck pass on the final build. The full PostgreSQL suite passed after the
weapon-stat changes; the final API snapshot-clearing regression passes as well.
Final Go literal inventory:18,479 entries (12,547 review,5,084 zero/one,
500 named constants,348 generated/capture). Earlier counts above are historical.


Candidate40 reached the Tower and rendered the owned Titan with live NPC markers.
The setup helper's first mode0 screenshot was still black during spawn; the
subsequent `tower40-ready.png` is the visual proof. A guarded vault relocation
validated the pre-write player/physics state and wrote the target, but its
post-write reference check failed (`player entity references do not agree`).
The evidence therefore remains unverified as a memory jump. Controller movement
and screenshots show the character at the vault; no server disconnect occurred.
This is not claimed as a clean memory-helper pass.


The final vault interaction succeeded after facing the console: live component
80c99190 at(8.209,-14.819,1.0495). From body(6.099,-16.153,0.002), a guarded
angle-only change to yaw0.564/pitch0.15, half-second forward input and four-second
Square hold opened the native0/108 vault. The earlier attempts faced away from
its interaction cone; no rejected vault mutation had reached the server.
Start opened character inventory; native Cross Store moved Titan Khvostov
60000019d4579372 to vault and displayed1/108. Cross Take removed it and showed
the acquisition toast. DB returned the identical instance to backpack; the
sanitized final character/inventory/receipt/reward state exactly equals the
pre-vault snapshot. This completes the final-candidate transfer check.

The a3950x renderer also showed intermittent preview/world color corruption
(rainbow preview and a bright Traveler rectangle). This audit did not change
RPCS3 or shaders and does not claim graphics correctness on that GPU. Numeric
inventory, appearance persistence and gameplay evidence are separate from that
uninvestigated rendering observation.


Returning from character inventory to the vault repainted the count to0/108;
`final-vault-empty.png` preserves that final UI check. The server and emulator
were stopped after testing, and the a3950x RPCS3/RPCN configuration backups
restored. The a7950x emulator/server had already been stopped and its original
configuration restored; its separate RPCN service was left running. The audit's
temporary PostgreSQL container and local forwarding tunnel were stopped.
