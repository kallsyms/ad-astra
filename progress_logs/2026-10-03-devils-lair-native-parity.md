# Devils’ Lair generated native parity — Y

## October 3: starting state and setup

The unchanged production snapshot is
`fb5369fdec473632912ec54a054f3792c8eb239e16345d9ef985e7c979dcce0e`
(1,287 files), binary
`26d279aef52eb43d1b8d36f412cfa8674764d446060af58481b243534a1f8371`.
The isolated trial uses the existing owned server/client2 containers on a3950x,
custom RPCS3 with both LLVM recompilers, and the consolidated owned launch
preflight. No serving overlay or additional client patch is used. ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The immutable historical input is the pre-AC `server-after-ab.sqlite` snapshot,
SHA256 `0d1eef11a66f592c0d750b1a065a30b754c38f6cb5edbd2c24bb06aea205db69`.
It contains Titan40/light335, 33 items, 25 talent rows, 128 earned awards and
character-level progression slot5 XP352765. Its existing historical Striker
unlock and armor preparation are declared prior test state, as documented in
the September18 Lair log. No new equipment, talent or progression edits were
made. Previous failed Lair instances remain; ordinary Director admission must
create a fresh instance. Completed AC output was not used as input.

Normal migration preserved every original item/talent/award/progression/quest/
equipment/reference/account row. A current-serializer preflight compared all33
complete item records and the retained account against AC resources preceding
its first Director request (frame614). Sixteen of18 selected-character fields
match. The two differences are session-owned activity state (+29a0), which is
supplied by ordinary admission, and the explicit legacy-demo native-values
baseline (+5800), now filled by migration8. The migrated fixture hash is
`38deaaad9fc6dc56f3b2bc20585f763fab942b77c694ec03969960ff1488db1b`.
Current RPCN binding is setup-only. No capture-driven resource fallback is used.

Acceptance requires actual Ghost/mesh layers, Walker, guards, Sepiks and both
reinforcement rounds, plus a meaningful unfinished-encounter death and ordinary
checkpoint recovery, results/rewards and held Continue to populated Orbit.
Player travel/camera/vitality/supported Striker assistance will be journaled;
all interactions and attacks use controller inputs. Numeric counts are observed
outcomes, not forced targets. Runtime evidence remains pending.

## Y: failed Refinery entry and bounded correction

Fresh instance `devils-lair-e90841c3ad8a503973d98b335c408afe` reached playable
Rocketyard. Ordinary Select displayed ENTER THE DEVILS’ LAIR and its waypoint.
The Striker helper recognized the existing unlocked component. One600-second
vitality/damage window and one600-second super-refill window ran; no attacks
were issued. The first route invocation stopped before any write because it
needed `uv`/Pillow; the corrected invocation made six guarded travel writes and
ordinary boundary movement, then stopped at the console objective check before
its Ghost interaction. One further0.5-second movement did not change the phase.

Y Current152/frame957 produced179 scene records at963, including enabled entry
triggers, but its lifetime still named Playing/phase00/map20. Across every
admitted stream there were no Refinery-local sensed records or42/43 trigger
reports. Successful historical AC Current152/1257 instead published
Playing/phase01/map19 in179-record scene1260, then received first local squad
sense1266. This separates a lifetime-entry defect from merely missing OCR text.
The small correction prepares the authored private entry phase before scene
serialization, retaining other live fields and committing through the existing
whole-write receipt. Preload does not advance it; later encounter phases cannot
be rewound by duplicate Current or refresh. Native confirmation remains pending.

Y helpers expired normally; the exact scale receipt restored the original
player limits. Standard control stopped the emulator; both owned containers
were stopped and four baseline file hashes/tools restored. Compact evidence:
`captures/rpcs3/analysis/20261003-native-lair-y/proof.json`.
Cleanup SHA256:
`91519cf572c53e6c56c24428fdb2e8154a51f4b94a7380f28e0615553cf0eeac`.

## Z: reviewed fixed source

Final shared entry lookup is used by both normal Current publication and fresh
checkpoint construction. The known policy field is now `EntryPhaseIndex`; an
unsupported checkpoint scene returns an explicit error rather than falling
through to Blast. Source manifest SHA256:
`f5bd3e1837865852adf637d117f9b302fd2238955898fda566c99e17581d0f5a`
(1,288 files). Fixed production binary:
`95d4cc26e5197e24f81f32bca7dc15032ad9906133e0657c1095158e830aaf10`.
Focused tests passed1.054s; the final exact snapshot passed full BAP22.035s and
focused race8.443s. Root independently reviewed code, source hashes and Y proof.
Z uses the same accepted migrated starting fixture; no new progression changes.

## Z: native AI initialization boundary

Z published the corrected Playing/phase1/hash45bc13af/map19 at frame918, but
still produced no Refinery-local sensed report or console prompt. The guarded
route stopped before Ghost. Read-only native catalog inspection showed43 local
resources applied and25 awaiting initialization: AI21–23, objects0–19/66 and
filter67. These follow the first AI20 in the generated stream.

Independent ELF descriptor808040b9 proves24 optional seven-bit scalar entries,
not the previously modeled signed-byte vector. Lair's explicit -128 values
encoded zero bytes: the consumer read24 absent entries and consumed29 of the
record's228 bits, then stopped on the next zero. This corrects the earlier
September20 constructor audit's interpretation; ordinary present-zero encoding
had happened to use the same byte shape. Unknown lifetime+4c4 remained a
negative lead; no clock policy was changed.

The shared codec now represents optional values explicitly and checks the
seven-bit bound. All existing nonnegative initial policies retain their bytes;
Lair normal/checkpoint initializers publish complete present-zero vectors.
The independent continuous-consumption audit reaches all four AI objectives
and the following squad header without seeking to their declared ends. Actual
C15 and checkpoint tests cover initialization plus absent/zero/127/128 edges.
Focused1.110s, fullBAP21.537s and focused race13.978s passed. Candidate source
05c4727ac6040937015b976c62235bdc8a0bee71411c2764add3233fec9c38c8;
binary41a988cc05b7f17d997d48f2c14dc2cc3f886b624d35235c4ee77bcef0cdbb4d.

Z had six guarded travel writes, one bounded600s player-vitality window, and no
combat/super or Ghost interaction. The helper was stopped and original limits
restored from the exact receipt; both owned containers and four baseline hashes
were restored. Evidence:
`captures/rpcs3/analysis/20261003-native-lair-z/proof.json`.
Fresh native confirmation is required; Z is not a mission pass.

## AA: native consumer correction trial

AA starts from the unchanged accepted38deaaad fixture, with normal RPCN binding
and candidate05c4727a/41a988cc above. Root independently verified all1,288 source
entries,13 Z artifacts, continuous schema consumption and passing checks before
boot. Consolidated display/network/LLVM preflight passed, custom emulatorPID63.
First required checkpoint is clearing native AI/object initial-pending flags,
real local reports and Ghost interaction; mission/checkpoint completion remains
pending at launch.

## AA: loaded filter authority and complete stream audit

AA confirmed the AI fix: all four AI objectives and all 21 objects initialized.
Only actor filter4c63792c:33:67 remained initial-pending (67/68 local resources
applied). Independent ELF decoding consumed all179 records and the terminator;
this was an authority applicability defect, not another framing defect. The
initial global reset preceded native loading; the actual loaded scene855 sent
reset=false. Native001df644 discards such authority while initial-pending.

Full retained ObjectFilterState now shares mandatory reset policy with other
complete authority vectors. Repeat updates retain their current predicates;
the direct Sepiks update also uses this policy. A survey found620 hardware full
filter updates, all reset. The former generated AC nonreset repeat is not a
retail counterexample. No lifetime clock/default was fitted.

The first check iteration exposed an old blanket no-reset assertion; it was
refined to retain exact filter/door identity and no-sensed-state guarantees.
Final focused0.838s, fullBAP22.522s and focused race10.831s passed. Independent
continuous ELF consumption then verified all six generated Refinery/Blast/Lair
entry and checkpoint streams:848 records, terminators and padding. Ownership
headers are absent/unsupported by this bounded reader; residency and gameplay
still require native validation.

Source e3c217a0a30ce20355f2f5fa5341570b3f3b1759746ca40c4e48a3d7cb94938c;
binary6f2b392c6594524adc60cfc949ecc359e57b11e4a0ec97af8a22cf04185473f8.
Root independently reviewed source, checks and six-stream audit. AA cleanup
restored both containers, four baseline hashes/tools and exact player limits.
Proof: `captures/rpcs3/analysis/20261003-native-lair-aa/proof.json`.

AB now starts from the same accepted migrated38deaaad fixture with only normal
RPCN binding, this reviewed production binary, and consolidated launch checks.
No selector overlay or new client patch. First native acceptance boundary is
all local initial-pending flags cleared, actual local reports and real Ghost.
Full mission plus actual checkpoint death/recovery remain required.

AB native entry passed: all68 Refinery local resources and all170 resolved
resources cleared initial-pending. Real local reports advanced barrier/epoch1;
the measured route found the console prompt and ordinary held Square advanced
refinery_wave_1. The visible first HUD showed ENTER THE DEVILS' LAIR plus waypoint.
Combat uses bounded player vitality and supported Striker refill, known measured
combat landings, and visible-target camera aim followed by actual rifle fire.
One evidence-label correction: snapshots wave2-super1/2 followed two short
L1/R1 aim/fire inputs, not supers. Actual manual casts use L2/R2, matching the
existing shared controller alias; those casts produced the observed kills.

AB ended as partial progress, not completion. At51kills a real Thrall melee
killed the player after the second bounded assist windows had expired. Ordinary
Square respawn retained mesh2/3 and stage3b; the new player had original limits,
and unfinished Hive reactivated after re-entry. Subsequent actual combat reached
56kills/3primary/2precision/1death. The client then explicitly returned to Orbit
with STILL THERE?/inactivity. Assisted travel/supers and sparse rifle/reload
inputs did not satisfy its watchdog. This was a supervision/input-cadence
failure; no serving defect or mission pass is claimed. All remaining helpers
stopped on the changed player/camera lifetime, standard control stopped RPCS3,
and both containers/four baseline hashes/tools were restored. Proof:
`captures/rpcs3/analysis/20261003-native-lair-ab/proof.json`.

Normal new Director launch uses a random instance ID for a new launch context
(`activity.go`), so AB's stages cannot resume legitimately across Orbit. Its
earned DB is preserved in the remote trial archive. AC uses the same accepted
38deaaad starting fixture and unchanged e3c217a0/6f2b392c source/binary.
The isolated sequential controller now adds guarded ordinary stick movement
and an actual jump before every inspection/attack, and at each measured route
hop. It never runs concurrently with another controller or retries failed
writes. This follows the existing survey's required digital/movement cadence;
no watchdog change or progression edit. Full Lair and unfinished Walker
countdown/recovery remain required.

AC continuation (October3): the first wrapper version appended four actions to
already bounded hop actions and was rejected before mutation. It now executes
unchanged original single-hop routes with separate guarded ordinary movement
and jump blocks, preserving the four-action limit. At mesh2/3, stage3b,
50kills/3primary/1precision, actual Thrall melee caused the first death. This
was not assist expiration: vitality window4 stopped at451.6seconds on
`limits changed before write; inspect again`. The exception/terminal journal
are retained. Ordinary Square respawn preserved both earned meshes and stage3b;
the fresh owner had65/65/85/85 limits. Both old helpers were stopped before
explicit fresh-owner scaling and bounded window5. The controller now checks
exact helper process/output identities as well as deadlines before combat;
a stopped helper causes an inspection stop, never automatic guard bypass or
reattachment. Re-entry reactivated unfinished Hive; real attacks cleared them
and reached stage3c at56kills. Full mission/checkpoint evidence remains pending.

### October 3 continuation — AC mesh and Walker

AC retained completed mesh through ordinary Refinery respawn, then reached Blast with all required mesh groups cleared. A deliberately unassisted real Walker death produced the ordinary free-respawn UI, not the checkpoint countdown. The immutable trial's `-shared-tower` setting intentionally excludes the isolated checkpoint adapter; this gate also exists in pre-removal source. It is not a publication regression. The remaining checkpoint acceptance is a separate isolated-solo Refinery trial after this full mission.

Walker targeting took a long controller loop. Closed red front-shell fire was repeatedly misidentified by the visual driver as exposed-core fire; these descriptions are rejected. Actual orange neck exposure was visible earlier, but later upright-shell images do not establish it. Supervisor measured an ordinary x=-0.8,0.2s look pulse: yaw0.523785→0.584741 (+0.060956rad). Camera-only reacquisition and ordinary leg shots produced visible17 damage, without any enemy memory writes. Final useful discriminator was distance: the huge model looked close while the player remained9.99m away. Ordinary3.5s forward sprint plus actual simultaneousL2/R2 cast reduced the remaining bar; camera reacquisition and another ordinary4s approach/cast subsequently advanced `walker`→`reach_lair`. Snapshot `ac-state-walker-contact2.json` records tank clear,102kills/3primary/1precision/2deaths,pending[]. A new shutter waypoint is visible. This is encounter-state/real-action proof, not a kill-count shortcut.

Assist13 completed its bounded windows. Super14 stopped on `component moved before write`; no blind reattachment occurred. Fresh guarded inspection supported super15, while vitality14 was explicitly stopped and renewed as15 with the same owner1341883039 and retained6500/8500 limits. All journals remain in the ignored AC run directory pending compact final packaging. Same native session/source/binary throughout; no runtime gate or production change.


## October 3 continuation — AC full completion and cleanup

AC completed the unchanged generated strike on source manifest `e3c217a0…`
and production binary `6f2b392c…`. Real combat cleared the ten Lair guards,
then Sepiks health selected two reinforcement rounds with four fresh owner IDs
per round. Both rounds earned new clears before the final boss death (squad
state2/sequence234). Final actual statistics were121kills/14primary/4precision/
2deaths; `mission.countdown.elapsed` revision7486 and its delivered results
command7487 left the instance in postgame with pending[]. No count shortcut or
live progression edit was used.

The results helper refused before input because its generic OCR expected a
deaths label on the strike rewards screen. Actual rewards were visible; ordinary
R1/R1 and heldTriangle4s reached populated Orbit. Slot5 XP352765→354965 is
2200 mission XP (combat reports award0 under this strike policy), history71
raw1→3,33→35items,128→129award receipts. Shingen-C and Agema Type0 were
in the backpack with no pending rewards. Existing quest state was unchanged.
Current authored reward delivery, rather than historical AC's earlier no-item
policy or retail random-roll equivalence, is the tested scope.

Player-only guarded travel/camera aiming, bounded vitality/damage refresh and
Striker refill supported actual controller attacks. The nominal fusion attempt
was visibly rifle fire and is not claimed as fusion; a later ordinary switch
selected the launcher. Both real deaths are retained. AC's immutable SharedTower
configuration intentionally excludes isolated checkpoint recovery, as did the
pre-removal implementation; a separate bounded solo Refinery countdown/reload
run remains required. All helpers stopped after mission completion, final
player limits restored65/65/85/85, and both owned containers stopped. Binary,
start script, RPCS3 config and launch script match their four baseline hashes.

Compact durable evidence, source/fixture/runtime hashes, two-round identities,
DB receipts, milestone screenshots, controller/assistance caveats and cleanup:
`captures/rpcs3/analysis/20261003-native-lair-ac/proof.json`.
Bulk input/media/DB remain ignored on the owned host. No serving edits, commit
or push were made during AC.

October3 evidence clarification: combat reports carry2410 XP in aggregate; they
do not all contain0. `MissionCommon.strikeCombat.awardXP=false` suppresses those
combat XP awards. The persisted delta remains exactly2200 from the mission
receipt. This corrects the earlier report-value wording without a source change.


## October 3 continuation — AD isolated Refinery checkpoint

AD used the same accepted source/binary and prepared fixture as AC in a new
normal Director admission, with SharedTower omitted from this separate trial's
start script. One server-only startup exited on missing STUN aliases before
client launch; restart and alias installation were then performed together,
and the consolidated custom RPCS3/LLVM-both preflight passed. No game reset or
mission input occurred in that infrastructure retry.

The actual Ghost activated wave1a. A real3s rifle burst earned1kill/1primary.
Owned vitality process5143 stopped, and the guarded receipt restored original
65/65/85/85 before incoming Dreg damage caused death. Guardian Down showed0:03,
then The Darkness Consumed You / Restarting From Last Checkpoint, then playable
Refinery entry without Square/respawn input. Actual C20/C19 source19 and S18
were followed by source19 withdrawal/reacquisition and Current152. Player owner
251363338→805011459 and scene epoch1→2; barrier state retained1kill/1primary/
1death with pending[]. The post-reset player retained normal limits.

A second real Ghost interaction produced wave1a and ten fresh enemy owner IDs
(no reused owners), visibly attacking at Mesh0of3. During teardown after that
screenshot, unassisted Dreg melee caused a second death. Final DB1kill/1primary/
2deaths is preserved; only the first full countdown/reload is claimed. No new
mission reward/completion was expected, and no additional full-strike replay
was needed. Both containers stopped and all four baseline files matched.

Compact16-artifact proof:
`captures/rpcs3/analysis/20261003-native-lair-ad/proof.json`,
SHA`fafd1ca164cf4370dbc80bd8d3ffbab84a9fd9ddddd4b3c3b47baf778b5244af`.
AC's corrected23-artifact proof is
SHA`a193f3de8ecb60f9d926bb4b72b54e92d8e45e3d4d37a08ff864e7a1b7384618`.
All local artifact hashes verified and diff whitespace check passed. Native
Blast/Lair checkpoint variants remain bounded by the separately accepted six-
scene framing audit and focused behavior tests, not newly repeated native runs.
