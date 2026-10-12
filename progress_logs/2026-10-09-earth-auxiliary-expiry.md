# Earth auxiliary expiry investigation, 2026-10-09

The ordinary Director Will 300 trial on server a14e924e retained the independently
proved replication-recipient ledger and still ended at client EOF. The exact
selection was `08d3e0f7df0f1087ba8ba80f`. Actual movement crossed Current 88 to 72
on the unchanged custom emulator, and NPC attacks caused a genuine owned death
on the earlier validated lower floor. No player or enemy assists were active.
Auxiliary C0e at 1791542499.969441, empty source9 C20, and accepted C24 preceded
EOF at 1791542500.064 without a server request error. The primary's later generic
purge and Current 72 happened after checkpoint cancellation; they are not
checkpoint completion. Will final encounters/results/rewards remain pending.

The live patched game used
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`;
the immutable analysis ELF hash is recorded separately in the native artifact.

Exact build/test provenance is in
`captures/rpcs3/analysis/20261009-earth-peer-recipient-build/validation.json`.
The schema-only failed stream is
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-retained-recipient.json`.
Both owned epyc2 containers were stopped, pad/controller/assists stopped, and
the stopped disposable DB was backed up consistently with integrity OK and no
foreign-key violations. The small expiry artifact records its hash; private DB
and bulk screenshots remain ignored on the owned host.

Bounded read-only Ghidra exports and independent raw PPC recover the native
leave timeout and actual socket-close chain. State 7 dispatcher 0033aba4 queues
event 0x1f via 0092c4d4. Schema 018f2c68 decoder 0104af98 and registered
callback 0092c8e4 reaches 003355e8/0033545c; active handle cleanup continues through
0048de38/00476550/008c6c14/0011a068/0011ba14/00bfb0d8 to import 010a4d04,
named socketclose. The selected-account observer unbind at 00271d44 is a
separate method and was not mislabeled as the socket close.

The clock wrapper 00106618 uses sys_time_get_system_time through 000bd3e0 and
the reciprocal division by 1000, giving milliseconds. A coordinated read-only
two-word PINE inspection on the a3950x owner's immutable client resolved the
config pointer and timeout 100ms. No controller, write, debugger or process
action occurred on that host. The failed Earth trial did not instrument the
event hit, so runtime EOF attribution remains qualified.

Durable compact raw instructions, OPD joins, symbol names, clock observations
and limits are in
`captures/ps3/analysis/20261009-checkpoint-release/peer-leave-transport-expiry.json`
and its sibling native text. No emulator patch or new lifecycle change was
made during this diagnosis. The next work is to map native replacement slot
creation and propose expected-expiry continuation that preserves the primary
checkpoint operation while fully retiring the closed auxiliary's lease.

## Proposed lifecycle boundary, before implementation

The close exception applies only to clean EOF at a complete framing boundary
after an exact owned checkpoint peer withdrawal was delivered. A partial
packet, protocol error, writer failure, canceled connection context, primary
loss, changed selection or checkpoint serial retains normal cancellation. The
operation proof must be captured before the closing session is marked closed
and its context canceled; it is rechecked against the still-live primary before
preserving the checkpoint. No old auxiliary authentication or service lease is
retained. Registry removal, publication retirement and normal close cleanup
still run.

The primary retains the same checkpoint state, release readiness, frozen
pending delivery, player admission and retry event. The source-separated purge
and acquisition continue through their existing publication guards. The actual
primary Current72 report after EOF in the failed fixture should therefore
reach the checkpoint planner, rather than the generic post-cancellation bubble
handler. It can deliver the existing scene/readiness response; this does not
invent an unsolicited replacement service response.

An expired auxiliary receipt would contain only operation-bound primary,
selection, account/character/catalog/player, role and Current identities. A
replacement obtains ordinary fresh authentication, service-select and C03
admission. Its first exact Requested/Current reference can bind the expired role
only within the same checkpoint and after delivered primary source acquisition.
It inherits no old authority, sensed state, reservation bitmap, codec epoch or
clock. Requested permits preload only; successfully published exact Current
and new owned source authority gate gameplay. The receipt is invalidated on
cancel/rearm/selection change and consumed after the fresh publication commits.

Proposed encoded regressions use the independently captured C0e/empty C20/C24
and subsequent primary C15, then a normal fresh service lease/C03/Current
sequence. They must cover complete EOF versus partial framing; failed withdrawal
delivery; primary/writer/protocol loss; foreign identity/token/role/catalog;
new checkpoint serial; incomplete primary acquisition; failed replacement
publication; and old callbacks/releases/close after replacement allocation.
No source edits have implemented this proposal yet.

The remaining native limit is the fresh-slot request gate after inactive slot
cleanup. The older note's 00338010 is an interior store in constructor/restore
00337fc8, not a new-slot creation entry. Raw writer inspection instead finds
00334d70, called through00334ff4 from world/session paths. Their exact checkpoint
publication relation is still being resolved. The independent reviewer accepts
the proposed retirement/ownership constraints, not this unresolved native gate.

The independently justified framing prerequisite is now implemented separately.
`ReadFrame` normalizes EOF during a declared body to `io.ErrUnexpectedEOF`;
only EOF before the next header is an orderly between-frame close. Independent
literal prefix tests include a complete header with zero body bytes, all partial
header/body lengths, a complete nonempty frame, and an empty-body frame followed
by EOF. Focused framing/crypto checks passed 14 tests/subtests in 0.319s; existing
authenticated admission consumers passed 10 in 0.376s. The isolated two-leaf
source manifest and validation are under
`captures/rpcs3/analysis/20261009-frame-boundary/`. This does not implement
checkpoint expiry continuation or establish native wipe recovery.

## Implementation and bounded static acceptance, 2026-10-09

The fresh native slot path is now preserved in
`captures/ps3/analysis/20261009-checkpoint-release/peer-leave-slot-recreation.json`
and its compact independent raw-PPC sibling. Initializer00334d70 requires the
mapped primary state 6 for role1. Session/world paths 003542cc/00339d94 reach
0048e0f4, which can allocate a new manager connection after the old handle
becomes inactive. The error recovery machine 00536080 is recorded separately;
its fallback is not claimed as the ordinary checkpoint path. No runtime
function-hit trace establishes the exact role/bank attribution in the failed
Earth trial.

The implementation captures the operation receipt only on exact io.EOF before
connection cancellation and only after delivered owned auxiliary withdrawal.
It retires the old manager and authentication normally while preserving the
live primary checkpoint planner. A new authenticated Current service can bind
only the exact receipt and full world reference, with independent lease,
account/character/catalog/player/selection/serial checks and delivered primary
source acquisition. It inherits no departed reservations, authority or clock.
The real C03 test identified intentional deferred globals: Published cannot
gate the first C15 binding because that world publication requires a reference.
Actual Current/source delivery remains the final gameplay gate.

Captured primary Goal0 frame 951 and sparse Current72 frame 955 now exercise the
existing scene/readiness continuation rather than an invented replacement
response. Fresh lease/C03 tests retain the legitimate initial 100 reservations
and prove an old distinctive reservation/authority/clock is absent. Tests also
cover changed same-index Hash/Ordinal/Kind/Mode after binding, failed Current,
late expired callbacks/cleanup, partial framing, cancellation and foreign
ownership. The isolated first focused expiry suite passed in 2.278s. The broader
exact overlay and native wipe are still pending; this record does not claim
Will completion, rewards or checkpoint recovery.

The final isolated Will overlay is now statically accepted and built. Source
manifest SHA ee400424151679bdb33b917333144d37c02964883e1aa34e75db040c44408553
contains 1728 files; binary SHA
a54996f791006676c75628bc256ca08b027541d57f596d90b6b2847211b48a2a.
Focused 104 tests/subtests passed in 4.226s. Full BAP 41.733s/game 19.846s/wire 0.036s
and the server build passed; all manifest hashes remained unchanged afterward.
Exact provenance is in
`captures/rpcs3/analysis/20261009-earth-peer-expiry-build/validation.json`.
The optional SABER overlay was removed from this older causal a14 baseline
after its quest test exposed a missing newer game factory. Only hash-verified
accepted Will earned-travel leaves and their test helper/fixture were added.
The original 18-file reviewed overlay remains separate from the final 15-file
overlay; independent review covers the unchanged nine transport/framing Go
leaves. No full CI/PostgreSQL/browser or native recovery is claimed.

Preparing the fresh owned fixture first rejected an incorrect zero-runtime
assumption before replacing any state. Own containers briefly restarted with
the previous binary, then were stopped without booting the game. The corrected
preparation reset only the copied fixture's four disposable runtime tables
(1 instance, 3823 events, 3744 receipts, 0 sessions), requiring zero activity awards.
All 43 other table digests remained identical; integrity/FK checks passed. The
source fixture and previous DB/traces remain unchanged or archived. The owned
Earth binary was then replaced and RPCS3 booted with unchanged custom LLVM
build/ELF. Native wipe testing is in progress, not accepted.

## Native early reset progress and generalized axis repair

The targeted a54996f7 trial launched ordinary Director300 with exact selection
08d3e0f7df0f1087ba8ba80f. Three guarded known floor hops plus ordinary forward
movement admitted Current72; the lower authored row368 hop passed unchanged
guards. No player or enemy assists ran. Native C12 frame1013 carried terminal
606/1484/1662/2184 with the owned victim, attacker key zero and combatant hash
f0b819f4. Its context position was near the lower authored floor. The trial
showed THE DARKNESS CONSUMED YOU, with one persisted death and zero kills.

Primary reports1042/1053/1067 retain Extra and Goal start tick4928 independently:
Extra1/Goal1, Extra2/Goal3 with Requested72/State2/Flags3, then Extra3 alone.
The old auxiliary closed cleanly at1791549522.443. The primary remained in its
checkpoint until the next Extra3 triggered the former cross-axis phase guard.
Later connection3 is a primary reconnect after that fatal cancellation, not
proof of fresh auxiliary admission or checkpoint recovery.

Both owned containers, pad, emulator and trace mirror are stopped. The final
SQLite backup SHA223be32ad624255b3319ecf1d3bc106e82100d19b46800ef8de6a7449973d0a6
passes integrity and FK checks. The complete ignored trace is 1,092,098 bytes,
SHA6532b13420b558182ca2eea0bd0b066f7f26a8774d96148e9b650a09bf1c2c3b.
The compact native schema fixture is
`captures/ps3/analysis/20261009-checkpoint-release/will-independent-axes.json`.
No completion, reward or recovery claim is made.

The reviewed transition model retains independent reset/Goal progress in begun
operations. Initial proof and each machine's identity remain required. Owned
release/purge, delivered acquire, full Current/State5 readiness and fresh player
admission remain publication prerequisites. Lower snapshots cannot erase the
highest phase or reinstate an unloaded tuple after delivered convergence.
Tests cover all 420 internal-order-preserving axis/release/purge interleavings,
144 split readiness permutations, coalescing, duplicates, foreign identity and
early completion negatives, and an identical frozen batch after failed writes.
The six-leaf source overlay is frozen in
`captures/rpcs3/analysis/20261009-earth-checkpoint-axes-build/overlay-manifest.json`.
Focused 732 tests/subtests passed in 4.708s. The final exact receipt and native
qualification are separate follow-up work.

Review exposed a pre-convergence regression: separately received Current,
Requested and State5 could be overwritten by an earlier full tuple before
Goal0. Equal-phase and axis-free retransmissions have the same ambiguity because
C15 carries no per-field sequence. The corrected planner retains each witnessed
readiness field after delivered acquisition for this exact world/operation;
forward missing fields still merge. Foreign positive/empty references,
generation, machine ticks and lifetime are validated before retention. Sparse
acknowledgments serialize the accumulated tuple, preventing an older input from
reinstating unloaded references in output. Cancel/new arm clears readiness.

The revised six-leaf overlay SHA is
4920f9c2311d67df69794f76759ef48695b0e42152e2142a5fdf476580ebf96a.
Focused 737 tests/subtests passed in 4.900s. The original 2d546ed6 overlay and
e566bb4f draft manifest/validation remain under the build evidence's
`draft-2d546ed6/` directory. That draft was never deployed or accepted. Its
checkpoint.go was reconstructed with exact original SHAcd9434937925664811c2f4e4998c608ffb65b0ed207214bb77293d9e911ffe53
for a separate negative-control test, rather than labeling a mutated source as
the prior frozen draft. Final full checks/review/native qualification follow.

The final exact source manifest 48e5b9220dd6b541f55ac86d12f7394cb8f0c38aa5967f40e773df62fe5fe9a1
contains 1730 files. Binary cd344c6957395fb9ffc51eef041b5028f22ca1122ce73d34b51f9ccd0b4b7a10
passed full BAP 42.564s/game 18.690s/wire 0.033s and build; 2818 test events passed.
The reviewer independently verified the six overlay hashes and retained
acceptance in the build evidence's static-review.json. The exact prior planner
fails the partial-readiness regression in both orders, while the corrected
source passes. This is a bounded static negative control, not a native order
claim. All source hashes stayed unchanged through the final checks.

Preparing the stopped owned fixture initially halted on its remaining shared
memory sidecar, before replacing live DB/traces/binary. The consistent final
backup was already retained. After verifying the failed staging copy contained
only the expected four-table reset, preparation preserved the old raw database
and both sidecars together, then installed the fresh copied fixture. All 43
nonruntime table digests remained identical, integrity/FK passed, and the prior
traces/binary remain archived. No other host session was altered. The fresh
ordinary Will300 targeted wipe trial is booted on the same custom LLVM client;
rendered title 30FPS and actual Cross accepted. Native recovery remains pending.


## October 9: primary reset completed; neighboring preload admission gap

The cd344c69 binary on the unchanged custom LLVM epyc2 client launched ordinary
Director Will300. Guarded known approach hops and ordinary forward movement
reached Current72. The authored lower row368 hop passed unchanged identity,
loaded-bubble and settle guards; a real unassisted owned death exercised reset.
Primary frame1010 reported Extra3, frame1012 Goal0 with Current72/empty
Requested/State5, frame1034 Extra4 and frame1038 Extra0. The retry persisted
sceneEpoch2 to3 and interruptedfalse. No health/super/enemy assistance was active.

Stable playable recovery is not accepted. Fresh auxiliary connection3's first
world delta (frame1125) carries private Current72 with no peer and public
Requested88 with a zero owner. The next sparse delta (1131) assigns that Requested
to the new auxiliary. The completed source72 expiry receipt falsely installed
a withdrawn reload proof, which rejected Requested88; primary1133 subsequently
reported no live auxiliary lease. Exact server selection/build/source and the
sanitary decoded chronology are in
`captures/rpcs3/analysis/20261009-earth-post-reset-preload/native-sequence.json`.
The fixture omits authentication, profile and descriptor material; it reconstructs
known world delta fields, not the whole native packet or its timing.

Both owned trial containers were stopped, pad cleared, and all helpers absent.
The consistent final backup passed integrity/FK checks. Its SHA256 is
e05f6aa8d2d34fdbfe91efdca803f65374e4a8a629edf8e74a6b3fc1db35c8cd;
the full ignored trace SHA256 is
b961bd4d30138ad1fd47a6d93b630a03995467a6dd78aeea22d1ba37dc722790.
Normal public-target routing is being tested both with and without a prior wipe.
The primary completed-operation fence must remain to absorb late generationless
release masks. Genuine bound delayed checkpoint reconstruction remains separate
from a completed unbound receipt and from normal neighboring preload admission.


### October 9: reviewed post-reset public preload and second-cycle participation

The captured first fresh C03 followed by private Current72/public Requested88
now follows ordinary authored target routing, equally with or without reset
history. Delivered step7 retires only unbound old-role expiry receipts; bound
delayed publications and primary late-mask protection retain separate lifetimes.
A production-path second-cycle test reproduced premature authentication
retirement after C0e. The corrected proof separates exact private checkpoint
context from the auxiliary's validated public source and requires its own
successful Current publication before gameplay resumes. No private authority is
inferred from context. A pending fresh admission installs no partial reload
state before delivered primary acquisition and can retry normally.

Frozen overlay13 `8c2b91a3…`, source1735 `257e69d7…`, binary `9c72fb79…`;
focused87 cases passed5.129s, relevant full2860 test events passed
(BAP43.566s/game18.758s/wire.102s), build and postcheck hashes passed.
Independent static review accepted the exact leaves. Durable evidence:
`captures/rpcs3/analysis/20261009-earth-post-reset-preload-build/`.
Native acceptance is pending; this is not a full CI or gameplay-completion claim.
The next trial is a bounded reset/preload check followed by ordinary progression
in the same game session if recovered. Prior cd344 trial evidence stays intact.

### October 9: integrated native reset and normal preload accepted

The coherent current source056bcd6b…/binarya9902869… passed formatting,
staticcheck0.8.1 and full SQLite/isolated PostgreSQL checks before deployment.
Causal9c72 remained saved and never booted. Only the stopped own epyc2 Earth
server binary changed; custom be149/LLVM PPU+SPU/profile/network110 stayed fixed.
The ordinary Director Will300 launch reached Current72 using the known guarded
Shore route and ordinary boundary movement. The accepted lower row368 hop then
preceded a real unassisted owned combat death, without health/super/enemy assists.

Extra3 and Goal0 converged with exactCurrent72/emptyRequested/State5, followed
by Extra4 and Extra0. Retry retained sceneEpoch3/interruptedfalse/deaths1. Fresh
service C03/full Current72+Requested88 frame1177 and sparse ownRequested88 frame1183
were accepted; both primary and fresh auxiliary continued traffic over100 seconds.
An ordinary1.5-second forward input moved the owned first-person player6.062m.
Root accepted this bounded wipe/preload recovery. Compact sanitized evidence:
`captures/rpcs3/analysis/20261009-earth-native-recovery/proof.json`.

The same game session continues into actual combat with bounded health/super/ammo
assists. Fourteen exact mandatory Fallen body pairs passed the unchanged read-only
helper before two strictly positive body writes per actor; other pools stayed
untouched. Real weapon attacks, not writes, produce the terminal kill credit.
No complete Will/results/rewards or all-mode/fireteam claim is made here.
