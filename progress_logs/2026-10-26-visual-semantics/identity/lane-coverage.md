# Identity lane coverage — 2026-10-26

This is the final bounded lane summary after coordinator reviews 96 and 100.
The exhaustive roster remains [inventory.json](inventory.json), with 53 semantic
rows, all 11 named enum values, 16 packed appearance leaves, and 12,890 separately
inventoried content references. All 1,276 assigned declarations are classified;
51 semantic rows bind AST declarations and two rank rows bind positional writer
locations. The 198 path witnesses retain distinct encoding/consumer limits.

Current canonical status counts are 16 causal, 21 observational, three scoped
inconclusive, one qualified roster negative, and 12 awaiting a qualified native
witness. Those counts do not imply that every forwarding route was exercised.
Original receipts and immutable manifests retain their original hashes; later
acceptance is recorded in the coordinator ledger, not rewritten into old receipts.

| Names or fields | Confirmed values and meaning | Scope and evidence |
| --- | --- | --- |
| Playable class | Titan 0, Hunter 1, Warlock 2 | Native named picker/roster, original creation codes and stored identities; observational. [Forwarding proof](identity-code-forwarding-proof.json). |
| ClassAny | 3 is the installed item's class eligibility sentinel | Same ClassType 3 Khvostov actually equipped by Titan, Hunter and Warlock; observational, no class-3 character or wire field. [Index](class-any-cross-class-index.json). |
| Race and gender | Human 0, Awoken 1, Exo 2; Masculine 0, Feminine 1 | Native named controls/rosters joined to original code fields; observational, compatible appearance setup disclosed. |
| Helmet | 1 Off in Non-Combat Zones; 2 Always On | Bare face → equipped shell → bare face in roster, native setting text; causal for that context. Approved name `HelmetOffInNonCombat` preserves value 1. [Receipt](helmet-mode/receipt.json). |
| Face, hair, marking | Face 584/585; HairIndex 0/1; DecalIndex 0/1 | Individual Human roster A/B/A leaves with exact card restoration. Exo creator attachment 6 and color 2145 are an additional endpoint association. [Batch](human-roster-case-receipts.json), [creator](native-creator-exo-spikes/receipt.json). |
| Skin, lip, hair color | Skin 2349/2350; Lip 2367/2368; HairColor[0] 2412/2415 | Sensitive Human roster palette contrasts; causal, representative assets. [Skin](skin-roster/receipt.json), [batch](human-roster-case-receipts.json). |
| Eye and marking color | Exo EyeColor 2009/2010; DecalColor 2322/2323 on large marking 2 | Cyan/yellow eye lights and white/dark marking A/B/A; causal in those fixtures. Earlier Human eye negative remains inconclusive. |
| Level and Light | Level 2/17 plus 1,39,40; Light 8/42 | Stored scalar contrasts change native roster labels with exact DB/card restore. Derived native fields co-vary and do not gain independent meanings from these cases. [Level](level-roster/receipt.json), [Light](light-roster/receipt.json). |
| GrimoireScore | 120/1234/120 | Literal native GRIMOIRE SCORE tooltip; simultaneous selected/world publications each change only the score leaf and restore. Consumer precedence and earned score policy remain unqualified. [Receipt](grimoire-display/receipt.json). |
| CharacterDisplay.LevelFraction | .563414633/.25/.563414633 | World cache alone changes LEVEL and Orbit progress bars; XP3210, integer level2 and worldbuild held. Selected-only contrast leaves those widgets unchanged. [World](fraction-world/receipt.json), [selected](fraction-selected/receipt.json). |
| Effective rank 80801855.2 | 40/50/40 at level40/Light300 | First Firewall difficulty Impossible/Hard/Impossible; causal difficulty witness only. Admission, combat and formula crossover remain unqualified. [Receipt](effective-rank-case-receipt.json). |
| Account/character keys, selection, membership | Account key ...d13f; Titan ...5ec8, Hunter ...8648, Warlock ...8748 | Original keyed cards, vectors, selected links, persisted selection and native chosen avatar agree; observational binding, no numeric key treatment. [Proof](lifecycle-binding-source-proof.json). |
| Select, Change, Create, CharacterRoster operations | 01f8,01f9,01f5,00ce | Existing actual requests/publications/native UI: selected character loads; Change clears live selection and returns roster with persisted inventory retained; Create allocates the chosen owned identity. No universal lifetime/creation policy claim. [Receipt](lifecycle-binding/receipt.json). |

The primary-discovery history source615 case is supporting equipment-owned
evidence: 1/3/1 locks/enables/locks the native primary slot and permits a broader
screen build. It is not a direct renderer flag or proof of every history entry.
See [its receipt](primary-discovery-case-receipt.json).

## Source-only forwarding and exclusions

- [Import forwarding proposal](import-identity-source-forwarding.json) precisely
  maps ClassType, RaceHash and GenderType into the qualified stored identity
  leaves. Coordinator accepted all four exact source associations; the importer itself was not run.
  Zero race fallback, unknown-race rejection and gender normalization are
  explicit. Character Base.PowerLevel co-writes capped Light/Power; that input
  route and its clamp remain source evidence.
- [Power reader review](power-storage-source-review.json) finds storage/JSON
  exposure and co-writers, with no separate native display reader. The held
  Power 8/123/8 roster case changed no native card, while Light sensitivity was
  positive. This is a scoped negative, not a globally verified absence or a
  visible-Power meaning.
- Exact shared-leaf forwarding can reuse a naming witness. API/import/public/
  peer route functionality, distinct native consumers and field lifetime are
  explicitly separate; no wrapper is silently marked visually verified.

## Inconclusive or unqualified consumers

[unresolved-native-consumers.json](unresolved-native-consumers.json) binds the
source locations and evidence limits for all remaining groups:

| Fields | Current limit | Sensible next step |
| --- | --- | --- |
| FeatureIndex; FeatureColor[0..2] | Public spelling retained; native role unresolved. Native Exo **Head Feature** uses HairIndex/HairColor[0]. FeatureIndex no-effect cases had no qualified feature palette context. | Native source/consumer recovery or a genuine valid native feature fixture; no guessed values. |
| HairColor[1..2] | Human sole-leaf comparisons had no visible result; corresponding material regions unknown. | Identify a native asset/channel-sensitive region first. |
| Personality | Public uint32 value preserved; all retained creator requests use the same default. No sensitive behavior consumer. | Find a genuine alternate native value and its consumer. |
| Worldbuild fractional level; PlayerSensorState.Level | Distinct locations. Accepted source-only follow-up joins native sensed53.5/40 to world effective53.5/40 at displayed40; authority visual role remains unqualified. Cached bar proof remains separate. | Downstream authoritative consumer tracing before another mutation; no new run proposed. |
| Compact/public Class; stored Account.DisplayName | Correct source transforms exist, but no qualified remote class/name widget was joined to them. Self headers follow RPCN; presentation's separate member-name contrast was inconclusive. | A bounded paired remote-peer observation if that native UI is available. |
| CharacterCapacity | P4 value3 is published with three keys; P3 roster count and DB policy3 are distinct. | Identify the native capacity consumer before varying capacity with membership fixed. No full-roster rejection was run. |
| Effective-rank formula/admission | Fixed rank difficulty witness does not prove Light200/201 formula, rounding, admission or combat. | A separately qualified consumer and narrow boundary contract; no arbitrary scalar sweep. |

No additional live trial is currently justified for Feature/Personality without
the prerequisites above. All intended diagnostics used owned disposable state.
The retained original fixture is restored, all fraction/roster/rank trigger files
are absent, and both owned emulator and server are stopped. No build or RE lease
is held. No commit or push was made.


## Bounded native-source follow-up — October27

The four provider source-forwarding associations are accepted in the coordinator
source ledger, with no native import promotion. A later read-only follow-up found
a legitimate native sensed-player setter and exact existing packet correspondence:
Level40/Light335 publishes world effective53.5 and reports sensed53.5; the starter
Light1 context publishes/reports40. No intervening world-character update exists
before either sensed record. The precise provenance, native offsets and original
packet hashes are in [player-sensor-level-native-source.json](player-sensor-level-native-source.json).
The field comment now records that observed distinction from displayed level;
its name, serializer, initializer and behavior remain unchanged. Native cache
upstream transformation and downstream authoritative visual/combat effects remain
unqualified. The prior world-difficulty contrast is independent evidence.

For FeatureIndex, FeatureColor and Personality, the fixed appearance layout has
a concrete native copy/application path into an expanded record; no field-specific
material consumer or legitimate alternate UI value was found. The native creator
has an eight-catalog reset dispatcher, but its unresolved internal selector slots
were not assigned meanings from order alone. The adjacent84-byte package tag was
not established as that catalog. See [appearance-native-source-followup.json](appearance-native-source-followup.json).
No further live contrast is grounded by this follow-up. The emulator remains
stopped and the shared Ghidra lease is released.

The coordinator independently verified both original world/sensed pairs, all nine
frozen snapshot hashes and native setter/state-base instructions, accepting
`root-identity-player-sensed-level-source-001` in the source ledger. The precise
comment is accepted source evidence; native visual status counts remain unchanged.

## Legal feature-color contrast — October 27

Coordinator review 138 accepted `identity.appearance.FeatureColor[2]` as
`root-identity-featurecolor2-roster001`. In the fixed Human masculine Face=584,
FeatureIndex=0 native roster, 2385/2386/2385 changes the eyebrow region from pale
to darker orange/red and back. Original frames 11/74/91 change only card bits
276/277; the full 891-byte card restores exactly. The three full original PNGs
remain in the immutable remote case snapshot. The compact [receipt and manifest](featurecolor2-roster/receipt.json)
retain exact packet bodies, native-resolution crops, valid tuples, hashes and
independent review scope. The broader `FeatureColor` name remains unchanged.

The registered `investment_globals` root and its explicit child tables resolve
the earlier source gap. Current slot-config guard bytes disable FeatureColor
channels 0/1 and enable channel 2; no unused-field claim follows. The authored
Human creator row permits only FeatureIndex=0, and Face=584 has one variant in
each feature part category. The old Human 0→1 case was out of range; Exo
Face=572 has no corresponding feature variants. Those old no-effect cases stay
insensitive/inconclusive. This addendum supersedes the earlier unresolved claim
for channel 2 while preserving its historical provenance.

Current canonical counts are 17 causal, 21 observational, three scoped
inconclusive, one qualified roster negative and 11 awaiting a qualified native
witness. Shared array declarations and unrun import/selected/world consumers
are not promoted by the new leaf result. The comment in `appearance.go` now
records only the accepted Human roster observation.

The next source target is HairColor[1]/[2]. Their native guard bytes are enabled
and authored triples exist, but the tested Human hairstyle 1 had no sensitive
region. Before another trial, resolve the Face=584 hairstyle-1 part hashes
`d0af3ebf`/`e1daf0f1` through `002b6520` and identify which additional palette
input the final material reads. Guard-byte values are not assumed to be named
dye channels. No further live trial is ready on that evidence alone.

The full original DB restores to the exact logical preimage hash; all active
experiment files are absent. The owned emulator and server are stopped, the
baseline binary/flags are restored, and its next trace directory is fresh.
No other lane was changed. See [cleanup](featurecolor2-roster/cleanup-receipt.json).

### 2026-10-27: extra hair palette source bridge

The actor owner's two authorized read-only words bound the active InvestmentAssets root to `80a6a000`. Its separate part and resource lookup children resolve the exact Human Face584/HairIndex1 model hashes and both authored creator color triples. Native `0071f46c`/`0071efe8` build separate palette cache words from the extra selectors. The installed palette assets name channel1's pair `hair_*_cloth` and channel2's pair `scalp_*_decal`; this is a source association, with final shader/visible-region sensitivity still unresolved. Prior no-effect trials remain inconclusive and no new native trial is proposed.

The compact receipt is [hair-material-source-followup-002.json](hair-material-source-followup-002.json): eight pristine/boot-identical code windows, exact source-tag hashes and original opportunistic-read receipt. All29 bounded source extractions passed block verification. A metadata-only exploratory32-byte model-part stride was rejected against the native36-byte type and superseded in a separate raw receipt. No serving source/configuration changed; identity runtime remains stopped.

The bounded material follow-up is sealed in [hair-material-source-followup-003.json](hair-material-source-followup-003.json). All three396-byte materials share the same300-byte array and common106-byte resource→1040-byte program pair. Final palette-cache binding remains unresolved; no new insensitive trial. The next source target is roster capacity with legal membership held fixed.

### 2026-10-27: bounded source follow-ups sealed; lane stopped

No remaining identity field has a qualified sensitive UI contrast on the current fixture without new consumer research or a supported alternate context. [Remaining contrast summary](remaining-sensitive-contrast-summary.json) records the open cases and exact prerequisites. Capacity remains unsigned32/account+60 with a missing typed UI reader; its literal3 producer is independent from database policy3. The compact peer class/name widget lead remains unjoined; generic layout properties add no new visual obligation. No further trial, character creation or deletion was performed.

Both owned containers are now exited after a fresh standard rpcs3ctl status showed zero game processes/no tracked PID. [Cleanup](lane-final-source-cleanup.json) records an independent immutable comparison: all59 tables and full schema/columns/typed rows match the original pre-FeatureColor2 snapshot. SQLite file bytes differ, while logical content restores exactly. Ghidra is released; no other lane was controlled.

### 2026-10-27: capacity fixture and trial prepared

Root explicitly authorized a new copied2-character fixture after the source-only stop. The isolated typed setup removed the unselected native-created Warlock and14non-vault items only in that copy; all59-table schema/retained-row/FK checks pass and the retained original database remains byte-exact. This is setup, not a native deletion or earned-progression claim.

[Capacity trial plan](roster-capacity-trial-plan-002.json) is staged for root review before boot. The private server changes only the guarded capacity scalar. Independent native ELF decoding of offline2/3/2 publications finds the sole changed account-body bit230, exact9566-byte restoration, and identical full P3 roster payloads. The actual Create surface was reviewed in the existing two-card Hunter image. No new server or emulator boot has occurred.

### 2026-10-27: capacity contrast completed and restored

Root approved the staged plan, then independently reviewed the completed
fresh-client 2/3/2 contrast as review 152. Actual first C0c/P4 pairs 12/14, 79/81
and 134/136 publish only the capacity change at account bit 230; the full 9566-byte
account body restores exactly. Original full P3 resources 11/78/133 are identical
with Hunter and Titan membership fixed. Every leg shows **Create New Guardian**
and enters **Choose Your Class** after one visually qualified Cross. No class
choice, Finish or native 01f5 occurred. This is a scoped unchanged-surface result,
inconclusive for the field's name and visible meaning, with no ignored-field,
hard-cap or creation/deletion-policy claim.

The [receipt](capacity-roster/receipt.json), [34-file immutable manifest](capacity-roster/manifest.json)
and [independent review](capacity-roster/root-independent-review.json) retain the
original packets, nine full PNGs, native decoding and cleanup. The private copy
still has two characters; all character/account/item rows match the prepared
snapshot. Only ordinary session and resource-sequence bookkeeping differs across
the 59-table comparison. The retained original DB is byte-identical. Both owned
containers are stopped, the original launcher is restored, the capacity control
is disabled and the experiment directory is again 0:0/0755.

Current canonical counts are 17 causal, 21 observational, four scoped inconclusive,
one qualified roster negative and 10 awaiting a qualified native witness. No
additional capacity value or insensitive appearance trial is proposed. Any
remaining source-wrapper association must retain distinct consumer/encoding
limits; it does not require repeating an already-qualified leaf contrast.

### 2026-10-27: root176 hair control and current source-to-case limits

Root176 independently reviewed the readable back-three-quarter HairColor[1]
2413/2416/2413 control. The actual bootstrap P3 starts at packet bit53; its
891-byte character body starts at bit15173. Full roster, selected and world
bodies change only bits209/210/211/213 and restore exactly. No clear reversible
hair/scalp contrast is visible. This adds a scoped inconclusive context; it does
not establish unusedness or a wrong name. See the [review link](haircolor1-sideview-001-review-link.json)
and [independent bootstrap locator](haircolor1-sideview-001-bootstrap-locators.json).

The separate [HairColor2 source follow-up](hair2-decal-source-followup-001.json)
qualifies its authored selector → category3/cache slot3 → group30 vector7 →
material output3. The two supported HairIndex1 models contain exact category3
material sections. Its primary texture looks iris-like, but a shared atlas does
not bind the active mesh/UV region to eyes or scalp. ROI geometry layout is a
comparative lead only; no full renderer, new native trial or rename follows.
Root accepted this bounded source conclusion without visual promotion.

The existing [priority table](remaining-consumer-priority.json) and
[unresolved source table](unresolved-native-consumers.json) now carry the exact
case/source IDs and reuse limits. Their current reasons are:

| Canonical case | Canonical source ID | Remaining native limit |
| --- | --- | --- |
| FeatureIndex | `sym_1c71141d29d8d1ae1344de49` | All six supported creator rows expose only selector0; no legal alternate in this installed domain. |
| FeatureColor[0]/[1] | `sym_6395c2f10fcc1876bc019067` | Native config guards disabled; FeatureColor2's accepted eyebrow witness does not promote these channels. |
| HairColor[1] | `sym_bb25ac508ef8024caa4f3c2b` | Root176 scoped inconclusive; another trial needs a specifically sensitive material region. |
| HairColor[2] | `sym_bb25ac508ef8024caa4f3c2b` | Material input qualified source-only; active selected drawpart/UV/visible region remains unresolved. |
| Personality | `sym_a9e562c7e172ba818fa4bb38` | Known copied native word, with no legitimate alternate setter or downstream visible consumer. |
| PlayerSensorState.Level | `sym_42106f13fb8a958a6c0fedf0` | Source-only effective-rank correspondence; downstream authority effect unqualified. |
| Worldbuild fractional field | positional `80801855.1` | No named Go float field or distinct visible consumer; accepted cache-bar witness held it fixed. |
| CompactCharacterActivity.Class | `sym_cf3fd0c7e5e4ba3bf6966062` | Remote hover lacks Class; actual Inspect type1/fullprofile remains an unsupported route. Self roster is separate. |
| Account.DisplayName | `sym_1eec72cece290ef0e87d7246` | No exact conditional peer-provider-to-visible-label join; self RPCN and ParticipationMember names are separate. |
| CharacterCapacity | `sym_8af17f6b06498497cd593614` | Root152 fixed-membership2/3/2 left Create surface unchanged; native meaning remains inconclusive. |

Forwarding/import wrappers retain their exact source-only associations and do
not add independent visual passes. No identity trial is ready without a new
supported oracle. Both owned containers are stopped; original DB, launcher and
profile are restored, and no RE lease is held. The coordinator is selecting a
distinct feasible consumer for the available lane.

### Later cross-owner consumer verification — root179

The identity lane completed the separate actors-owned `PlayerFilterPredicate.Operation` and `ObjectFilterOperation` Include0/Exclude1 cases. In the held soloLair Hash-seeded external filter, appended Player0→1→0 changes **Deploy Ghost** present→absent→present. Exact outgoing bits, loaded cache, player/token/console and pose were joined; full authored original was restored separately. This adds no identity-appearance pass or blanket predicate/mission acceptance. [Result](filter-operation-result002.json), [root review](filter-operation-root-independent-review002.json).

### Later cross-owner consumer verification — root182

Root182 accepted only `equipment::eqenum_f2cd9898570c7ae18679`: native
subclass slot0 selects Striker → Defender → Striker in the Character menu.
Original selected and World slot0 publications join the two ordinary0193
requests to readable equipped names/icons; the other nineteen slots stay fixed.
Ability/perk publications are companions, with no gameplay effect promoted.
[Result](subclass-slot-result003.json),
[root review](subclass-slot-root-independent-review003.json).

The disposable level20/XP148000 fixture required account-history source1212
**Level 15**, prepared from false1 to true3 separately from character level.
This is a sourced setup fact. Earned milestone policy remains unresolved,
without a proven production defect. Both owned containers are stopped, and
the original launcher, DB and profile binding are restored exactly.

### Remote compact Light follow-up — October 28

The distinct `CharacterLevelDisplay.Light` remote GAME-hover consumer remains
pending. Runtime001 refused capture with zero writes; the private legacy C03
guard correction is documented separately. Runtime002 delivered exact 8/42/8
while the held correct remote tooltip stayed at8. Runtime003's B rehover sampled
the self tooltip and is not a remote negative. The existing owned-roster Light
acceptance is unchanged. [Evidence and limits](remote-light006/README.md),
[adaptive next flow](remote-light006/adaptive-rehover-plan015.json).

Both shared RPCN3/4 clients and server are stopped/restored, and the leases have
been explicitly handed back. No further pair runtime is active or planned
until the owners finish and a new handoff is given.

Runtime004 then used the returned pair for screenshot-guided horizontal
leave/rehover and an ordinary roster-tab redraw. The exact remote tooltip
remained2/+8/120 despite sole compact42, without superseding resource updates.
The supporting cache probe refused its descriptor guard; cache application
remains unproved. [Scoped result](remote-light006/runtime004-adaptive-hover-result.json).
Both leases were explicitly handed back again after original cleanup and
stopped/restored checks. No additional runtime is active.

Root192 independently accepted the remote004 outcome as scoped inconclusive
([review](remote-light006/runtime004-root-independent-review.json)); own-P3
Light causal evidence remains intact. All91 originals and complete native
restoration/no-supersession checks were reviewed. Future-only diagnostics022
adds refusal metadata without additional reads; no further runtime is active.

October28 source024 resolves the actual contact subclass and a nested CUI
integer accessor, with compact-Light fallback versus preferred raw-type0
configured-stat input. Its final GAME text binding and live provider branch
remain unqualified. [Source and limits](remote-light006/tooltip-source-followup024.json);
[immutable seal](remote-light006/tooltip-source024-seal.json). Root192 stays
scoped inconclusive, and no new runtime or pair lease is active.

Getter025 subsequently qualified the ordinary exact remote-name hover but
closed as [diagnostic readiness failure](remote-light006/getter025-result.json)
before native provider reads. The exact installed trace API rejects PPU LLVM;
zero-count placeholders are not armed points. No Light status changes. Both
shared clients/server are stopped/restored and leases returned. The
[observer-only interpreter diagnostic plan](remote-light006/diagnostic-interpreter-plan027.json)
requires actual arm and positive execution controls before any further pair.
