# Equipment trial history

## 2026-10-26 trial001 startup prerequisite

The source baseline is main HEAD 321cf163 plus the coordinator's retained overlay,
digest c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659.
The server SHA256 is dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f.
The assigned a7950x slot A/row 2 has a disposable tower-solo-gold DB and separate
Docker network/profile/RPCN identity. Exact paths/ports are in the infrastructure
lease. No game-state, vitality, super, idle or teleport assists were used.

Preboot discover/status found no RPCS3 process. The launcher explicitly selected
the required custom runtime be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a;
the discover helper's nonexistent Mac default was not used. The installed boot
ELF SHA256 is 81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c,
with provenance at
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Both PPU and SPU used LLVM recompilers. The owner installed the supplied NVIDIA
ICD in only this client container and verified the supplied hashes.

The first RPCS3 PID 609 displayed the first-run welcome dialog while precompiling
neighboring installed patched ELF copies. It was stopped through rpcs3ctl with
no native controller input. The infrastructure-qualified welcome preference was
set and only cache/ppu_progs/spu_progs were independently copied from the approved
same-host runtime to the actual config-root cache paths. No source cache,
credentials, logs, game files or license material were changed/copied. The cache
receipt and initial screenshot/log were retained remotely.

The second owned PID 823 finished compilation, reported Destiny NPUB31202/01.24
and running through PINE, supported D1 remote-pad protocol v1, and displayed the
native Destiny title. One bounded Cross 0.12 s produced the native attention
dialog: PSN sign-in required, error`buffalo`. The exact RPCS3 log says the RPCN
server returned protocol 34 while the custom build expected 32. The nonsecret
RPCN Host field is`np.rpcs3.net`. The local server remained at listening-only
startup logs with no login/BAP traffic. Rendering and input capability do not
establish gameplay or any equipment semantic.

All original screenshots/logs and the startup receipt were streamed directly
to the agreed NAS relay. The title PNG SHA256 is a6566c5a2112b5d4ec0df63674990363151b09745cd98f804b77af0d2dcdaa95;
the buffalo PNG SHA256 is 70117f8c513d7ef1a10494f7fa533b5df9f50828312edcd8447668e6801865db.
The receiving files were independently hashed after transfer. Small nonsecret
receipt: `trial-001-startup-result.json`. Bulk path:
`a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-001/`.

The owned RPCS3 and server were stopped and PINE status confirmed processes [].
The display-only client container remains available to its owner. Root and
infrastructure received the exact RPCN failure for a coordinated custom-runtime
repair. The initial inventory/equip/lock cases remain queued; no equipment field
or enum value has a current-run pass.

## 2026-10-26 isolated lock fixture preparation

Root authorized a separate mutable source copy, two Go CPUs and at most two
production variant builds. Infrastructure provided the exact baseline copy at
the equipment lock-source path on a7950x. The shared probe installer and the
narrow equipment_lock adapter were installed there only. All five changed/new
Go files were formatted remotely and hashed. A shared-template resynchronization
before compilation confirmed the same already-current framework hash.

The focused offline tests passed, including wrong-field and stale-item-context
rejection, exact selected-reference lock projection, database commit surviving
controlled whole-write failure, and restoration. The first run's test-only
Session fixture lacked a persisted ActivitySession row; the row was added and
the seven selected tests passed cleanly. This does not claim native visual
acceptance or a real network/game Session.

Production variant 1 then built successfully with Go 1.26.3, GOMAXPROCS=2 and
`go build -p 2`. Its source/test/binary hashes are in
`lock-build-001-result.json`. The existing baseline launcher/binary remain
unchanged. The Go slot was released and root/infrastructure received the build
result. The compiled private binary has not been launched and no typed lock
request has been submitted. Native ordinary equip remains the first queued
equipment case after the coordinated RPCN 34 runtime rollout.

## 2026-10-26 trial002/003 runtime recovery and ordinary equip

The coordinated custom RPCN34 runtime (SHA256
fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a)
passed actual public RPCN login, SignOn, signed content and encrypted BAP. Both
PPU and SPU used LLVM with Vulkan on the owned RTX3060Ti. Fresh Bounds,
brightness4 and subtitle-default screens were completed through bounded input.
The low-gain generic cursor helper falsely selected bright character geometry
and exhausted its guarded steps without clicking. Later the roster stopped
responding to bounded inputs: exact decoded pixels repeated despite PINE,
rendering and BAP heartbeats. No helper/modal remained, and exact game-window
focus did not restore input. The owned game was stopped. Its receipt is
`trial-002-stall-result.json`; repeated audio-device errors are a correlation,
not a proven cause.

At the stopped boundary, only Audio.Renderer changed from Cubeb to Null, with a
deep config comparison and saved original. Restart restored native UI progress.
The diagnostic remains disclosed and fixed through comparisons; it does not
qualify audio behavior. Receipt: `trial-003-null-audio-diagnostic.json`. The
original Cubeb configuration must be restored after stopping the final run.

The first real native equip changed Marshal-A to carried Khvostov. This also
settled stale tower-solo-gold Light8 to computedLight1, so the warmup and reverse
were excluded from Light causality. Stable Marshal-A → Khvostov → Marshal-A
then held Light1 throughout. Native generated0193 requests, whole resource
publications, persisted item membership/equipment, and menu-reopened equipped
icons agree. Independent native-schema decoding shows slot6 of selected field5
and world field3.6 returning to the original key. Complete investment state
returns except ordinary UpdatedAt timestamps. The retained old tooltip after
equip is avoided by closing/reopening the preview before visual acceptance.

`eq-equip-primary-001-result.json` records exact request contexts/orders,
source/runtime hashes, item identities and screenshot hashes. Native Khvostov
tooltip5Attack and Marshal12Attack differ from saved PowerLevel1/2: these are
definition/UI associations, not field equality or causal Attack proof. Preview
bloom and giant green/purple geometry exclude model/material verification.
No firing, magazine, required-level rejection, class, rarity or talent claim is
made. Originals and decoded publications are at
`a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-003/`.

After this baseline case, the owner stopped game/server, saved the same DB,
archived baseline traces and changed only the owned launcher to the already
tested lock variant. The exact switch receipt is in private-fixture evidence;
baseline binary and launcher remain preserved. No lock request had been sent
at this transition. The next comparison must distinguish DB commit, completed
native publication and actual native lock indicator/behavior.

## 2026-10-26 typed lock result and reusable item fixture

The same carried Khvostov false→true→false lock contrast passed. Native tooltip
padlock appears only in B; selected reference slot93 Meta2 decodes1 then0, with
sibling94 unchanged. Receipts separate DB commitment and completed publication,
and complete investment returns apart from UpdatedAt. The root independently
reviewed all three images and raw wire publications. This proves the native
indicator only; dismantle protection and external API/import/grant aliases
remain separate. `eq-lock-001-result.json` and `runtime-semantic-cases.json`
retain exact AST/enum IDs, claims and limits. Both native results and screenshots
are archived under NAS trial003.

Striker inspection found acquired Flashbang and partially available Lift at
XP3210. Bounded Cross on Lift left talents unchanged and sent no native node
purchase. Root approved the second reusable typed fixture. Eleven focused tests
passed, including source/bounds/stale guards, native Lift purchase plus explicit
current-state restoration, exact quantity copies/order/header, and ordinary
transfer/reversal. The variant built once at SHA256
f40c003a0daf440e32fcbfad958cab11d549bf76e6755e0f4b7ddf81a8fc0333.
This consumes the second and final currently authorized variant build.

Before switching, owned game/server were stopped, the same DB was backed up,
and variant1 traces/launcher were preserved. Item variant2 changes only the
owned launcher selection. The request path remains the private lock-request
path, shared by typed domains; no production API/flag/source is changed.
Details and fixture limits are in `item-fixture.md`.

A read-only scan of22 retained hardware-path files (75,271,609 bytes) found707
complete same-body runtime-item level tuples,170distinct. There are130 explicit
decode exclusions for sparse/unsupported runtime rows. Exact hashes/examples
are in `hardware-item-level-tuples.json`. Khvostov is base1/required1/quality0;
Marshal-A is base2/required2/quality5; Spektar gauntlets have base0/required40.
These establish source associations, not causal effects or global bounds.
Historical creation-level300/335 fixtures cannot establish Attack semantics.


## 2026-10-26 dated effective-audio correction

The earlier requested Audio.Renderer Null diagnostic did not disable audio.
The unquoted YAML token parsed as null; independent infrastructure inspection
of the exact custom RPCS3 loader confirmed that string conversion rejects null
and leaves the default Cubeb renderer. The owned profile has no per-game
override, and the active41157 log repeatedly identifies selected BackendCubeb.
This also corrects the earlier restart/canary assistance story: native UI
progression returned after restart, but no audio-cause explanation is supported.
Original diagnostic receipts and chronological entries remain preserved.
`audio-provenance-correction-2026-10-26.json` records their hashes and affected
lifetimes18796/27185/41157. Current result views link this dated correction.
Effective Cubeb stayed fixed through each accepted A/B comparison; no audible
behavior was accepted. Quoted string "Null" and a verified BackendNull log are
required before a future disabled-audio assistance claim.

## 2026-10-26 item scalar acceptance and qualified XP visibility

Root independently accepted the three same-Khvostov scalar contrasts. Base
level1/2/1 gives displayedAttack5/10/5; quality0/5/0 gives5/7/5; required
level1/3/1 controls red requirement/equip availability at characterLevel2.
Required3 rejects both bounded nativeCross (no0193) and the existing API equip
operation (noDBcommit, unchanged snapshot); restored1 permits actual native
0193 equip. A subsequent ordinary nativeMarshal equip restores the original
primary. Exact native runtime-item changes are only2.0/2.2/2.1 respectively.
Each scalar A2 snapshot exactly equals A. Frozen473636-byte trace
828de5bfdfbf3c16da8508abcf6e843febf2341c43dd3cc55305a356b1e2b003 and
all source IDs/images/receipts are in the three result files and NAS trial003.
Source comments were added only to TalentState's three fields; no behavior,
types or JSON changed and no global PowerLevel rename was made.

Striker XP0 alone3210→4999→5000→3210 controls native Lift XSelect visibility
at the exact5000 threshold. Nodes/abilities remain unchanged, and A2 exactly
restores DB input. The progress ring retained filled presentation on decrease,
so ring reversion is unresolved. This is qualified Select visibility, not a
native purchase or gameplay Lift claim. Result: eq-talent-Lift-001-result.json.
The later attempted purchase never sent0321/0322 and created no talent receipt.

An original-file pixel audit showed all images90onward byte-identical at
SHA256bae9af46af30cbfc07a49a5592c00b6c95cfee7169cf51715964b2c8c3b53815.
Some tool previews misleadingly appeared black; no Circle-reversible state
transition is established. PINE/BAP heartbeats continued, but direct inputs,
connected-neutral flow, exact-window focus and bounded stick did not advance
the UI. Thus input lifecycle controls are inconclusive under an actual native
UI stall. No common controller helper changed. A bounded X11 screensaver reset
and timeout0 diagnostic also did not change pixels; restore600 at teardown.
The current-key UI widget was read-only observed at context4/resolver1/action4/
reason-1 with exact ELF/code/vtable/process guards; no guest writes or breakpoint
were used. Its first reader rejected a too-narrow key-prefix assumption; the
source-validated owned cache+840 and widgetvtable were then used explicitly.
The stall receipt is eq-Lift-purchase-stall-001-result.json.

Owned PID41157 was stopped and the same profile/server/binary restarted as
PID66446. XP5000 remains a disclosed precondition, with Lift0 unacquired and
no ability3 binding. No node, completion or earned counter was granted. Effective
Cubeb is held fixed; requested unquotedNull remains a known configuration error,
not disabled audio or a recovery cause. The standard flow's preconnect/neutral
mode is used to reduce input ambiguity, without claiming it fixes the stall.

### 2026-10-26 — fresh Lift acquisition and material count

A fresh client lifetime accepted an ordinary native Lift purchase at the disclosed
XP5000 prerequisite. Request frame752/context109, world/item publications753/754
and success755 agree with the saved acquired node0 and selected ability slot3.
The native editor changed to a blue acquired Lift node. This is a joint native
purchase/menu result; gameplay Lift remains untested. The complete frozen trace,
original114/115 screenshots and read-only snapshots are retained on the NAS under
trial-003/cases/eq-talent-Lift-fresh-002. Root independently reviewed and accepted
this scope.

A disclosed grant then prepared one Weapon Parts stack. The same instance showed
count2 →5 →2 under a typed logical-count fixture that preserved its storage and
reference-count invariant. Only those two copies changed in the DB and only
selected-reference Meta[0] changed in the native body. The complete investment
snapshot returned exactly to baseline. See eq-material-count-001-result.json.
A subsequent real Square hold submitted material Discard0192, but current server
handling rejected it through the bounty branch; the settled DB remained exactly
unchanged. This unsupported action is separate from count-display verification.

### 2026-10-26 — supported native dismantle and naming correction

A fresh disclosed Cydonia-AR3 grant supplied a disposable supported weapon.
Locked state suppressed its native Dismantle action; a bounded Square hold left
saved state unchanged and emitted no use request. This is UI suppression, not
an invalid-request test of the server lock guard. Native R3 Unlock emitted0196
and received a generic success while saved state remained unchanged. Existing
SetLockState prepared the unlocked control; the menu was reopened before the
measured positive action to avoid stale open-tooltip presentation.

Native Square then sent0192 with that exact key/count1. The reply retired the
same runtime identity, cleared its reference and awarded one Weapon Part under
the documented reconstructed minimum salvage policy. The weapon disappeared and
a Weapon Parts toast appeared. Later R1/stick/Circle controls produced identical
PNG/RGB frames; the client was stopped after bounded checks. No stall cause or
post-action menu responsiveness is claimed. The frozen case and immutable NAS
originals are summarized by eq-weapon-dismantle-001-result.json. Root reviewed
and accepted the scoped UI/action outcomes.

Root approved a naming-only correction from package-specific0192 names to
UseItemRequest, ParseUseItemRequest, GeneratedTokenUseItem and ItemKey, plus
shared handler/log names. Eight Go files changed; routing and wire bytes did not.
An initial remote overlay ordering error copied a private registry hook into
main server.go. Focused compilation caught it before execution. Its exact
pre-edit hash was restored and only approved names reapplied; a completed
explicit transfer superseded the failed overlay. Focused parser/bounty/dismantle
checks then passed for bap, db and investment. The 2,513-file source overlay
matched exactly. See0192-rename-provenance.json for hashes, commands, historical
AST IDs and all10 changed source-ID mappings. No serving binary changed.

Source-review correction to the earlier material Discard paragraph: its actual
Count2 request failed the early Count!=1 guard before bounty dispatch. Only a
hypothetical Count1 non-weapon request would continue to bounty handling. Generic
material discard remains unsupported in either branch; the observed rejection
and unchanged state are unchanged.

### 2026-10-26 — guarded continuation preparation

Closed original trace files and a consistent DB backup were preserved before
continuation. Preparation then failed removing a root-owned probe request; my
orchestration wrongly continued startup. That client was stopped before input,
and its reused live trace path is separately labeled as an aborted restart.
The corrected preparation ran through the owned container, cleared only that
expired request, verified DB/binary hashes and installed an atomic nonexistence
guard for the fresh trace directory. An immediate listener readiness probe failed;
fail-fast orchestration withheld the client until bounded readiness succeeded.
The qualified unchanged item-probe binary now serves fresh trace directory
variant2-run002-traces. See trial-004-guarded-preflight.json. Accepted frozen case
traces and NAS originals remain unchanged.
