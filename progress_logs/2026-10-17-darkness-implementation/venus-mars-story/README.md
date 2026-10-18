# Venus/Mars story Darkness implementation

Source and guide contracts are recorded in contracts.json before production edits. The scope is fifteen ordinary story activities, with recovery independent of restriction and no dialogue changes. Detailed implementation/tests and native boundaries will be appended after verification.

## 2026-10-17 offline implementation milestone

All fifteen ordinary activities now declare restriction separately from checkpoint capability. The current per-activity contract is `contracts.json` → `retail_refinement_2026_10_17`; initial proposal fields remain as history. There are thirty checkpoint scene registrations. A Kell Rising now reconstructs the earned Den defense; Queen's Ransom reconstructs Citadel, Juncture and Terminus. Both existing Wolves' Gambit checkpoint policies remain.

The shared native contract proves `HardWipeState.RespawnRestricted` plus the current native map's equality with `ActivityLifetimeState.MapBubble`. The callbacks publish no guessed wire fields. Common runtime owns current admission/ownership, clear-before-reset, fresh-readiness rearm and qualified solo/party death. These activity tests used an isolated declaration of that API, not the still-changing shared transport implementation.

| Retail boundary | Implemented policy |
| --- | --- |
| Archive Ghost door → Archive entry | Hall access on, earned opened-door travel off, Vault admission on |
| Exclusion outdoor opening → two earned departures | Opening already on outdoors; assault clear and key-earned departure off |
| Buried City atrium stairs → Overwatch | Earned atrium-exit travel off, penthouse admission on |
| Garden's Spire opened gate → warbase | Gate-scan off, including immediate `reach-warbase` and reconnect `travel`; warbase on |
| Rising Tide Freehold exit → Tharsis | Restriction remains on; narrow Playing map12 correction preserves F32 destination22 |
| Black Garden Hydra → lower clusters → Heart movie | Hydra clear off; existing lower approach volume on; movie off; actual retirement on |
| Queen Citadel → Juncture lift → Terminus | Citadel current-map4 correction preserves destination12; earned lift activation off; Terminus on |

[Retail receipts](retail-boundaries.json) retain exact video/clip hashes, timestamps and seven small [HUD crop pairs](retail-evidence/). All nine original target/current-map cases are resolved in [the mismatch table](lifetime-map-mismatches.json): two narrow map corrections and seven off intervals. The F16 fixes preserve every other lifetime field, including phase/hash, `Unknown4C4`, spawn override/name and all F32 commands. No generic map normalization was added.

Full-resolution review matters. A small contact sheet hid Exclusion's outdoor skull and led to a rejected delayed-entry hypothesis. Native-resolution crops show it present before vent interaction. No extra trigger was added. A geographic subtitle alone or an absent skull during a quiet HUD fade is insufficient; paired visible shieldbar, region/Darkness presentation and objective chronology support the retained boundaries. Release-era retail video is independent intended-behavior evidence, not an exact PS3 1.24 original-server packet capture.

Queen reset also re-enables the already earned lift entity before motion and retains all ten earned native timed-platform controllers for later recovery. Their native templates and timer arguments remain unchanged. A pending capture cannot fabricate deaths, completion or rewards; fresh bound actor evidence remains necessary.

Modern interruption requires the production `checkpointWipe` decision. Existing journals retain their original absent-field fallback and original phase scope. The newly added Kell/Queen handlers ignore unstamped historical deaths. In all fifteen scripts, a matching marked `checkpointCancelled` revive clears only interruption, preserving observations, NPC demand and earned state. Wolves modern death defers destructive Oracle reset until committed retry; cancellation retains the exact partial window, deadline, revision, object observations and production authority. Legacy unstamped death keeps its original immediate Oracle reset.

[Exact overlaid source hashes](offline-overlay.json) cover thirty-five owned leaves plus two shared JS helper dependencies. The immutable baseline was `epyc2:~/d1-population-rollout-integration-20261017/candidate3/checktree`; the isolated lane was `epyc2:~/d1-darkness-story-venus-20261017/checktree`, with `GOMAXPROCS=4`. Shared transport was intentionally excluded using the approved policy type declaration and factory field only.

The final owned regression passed **842 cases** across BAP/game (13.961s/2.759s): [summary](offline-test-summary.json). It exercises actual source-resolved constructors/projectors and script gates, partial enemy restoration, current/Started readiness, stale/foreign and reordered inputs, historical replay, current-map transitions, cancellation and committed reset. Removing only either production map correction causes its corresponding test to fail: [Queen control](queen-old-projector-control.json), [Rising control](rising-old-projector-control.json). Exact source is restored after each isolated negative control. Formatting and owned diff whitespace checks pass. Root owns the coherent integrated full-suite/staticcheck/build and native release.

No new native Darkness trial has run at this milestone. A targeted a7950x Queen harness is reserved for current-map restriction, death/readmission and the short earned lift off interval when qualified. Boot/profile configuration is held pending root's cross-host account collision audit and combined candidate release. Previous full mission completions remain accepted separately; none is relabeled as Darkness validation.

The [bounded Queen plan](native-queen-plan.json) records the cold Citadel route and optional exact earned514 Juncture continuation, provenance, admission/death/native-reader checks, and teardown. The [a795 account check](native-preparation-account-check.json) found only zombie RPCS3 entries in old running clients; root's independent cross-host assignment still gates configuration and boot. No unrelated process was stopped.

### 2026-10-17 integrated membership-epoch fixture follow-up

Frozen shared candidate1 exposed the unchanged Wolves checkpoint terminal fixture’s captured membership epoch8 versus the offline trial’s delivered epoch0. The whole-batch rejection was correct. The test now retains the untouched captured body as a stale-epoch negative and translates only the eight-bit epoch for the current-terminal copy, independently comparing every decoded record except its derived LoadEpoch. Whole cold write, pre-seed rejection, received identity, sole intro clear, unrelated cohort identity and duplicate controls remain enforced. Three repeated integrated runs passed; broader Wolves/15-lane/Queen/Kell focus passed BAP8.685s and game0.926s. See `wolves-integrated-epoch-regression.json`. No production change was needed.

Queen preparation is complete under the assigned a795 root/profile/network. Both new containers remain stopped with no v2 binary staged. The known working invocation/profile comparison and a read-only clone preserving all49 logical DB tables are recorded in `native-preparation.json` and `native-database-clone-logical.json`. Native release remains with root.

### 2026-10-17 source-only strike travel support

At root’s request, `strike-retail-support.json` cross-references bounded independent2014 Nexus and Dust Palace footage with the current source identities. Nexus keeps a visible skull through earned N/GEN travel; the later Dig Site entry has visible bars without the skull before cave reentry. Dust’s final blue security gate similarly has positive skull before opening, complete visible shield/overshield bars without skull during passage, then Cortex skull/Darkness presentation. Seven small unscaled HUD/context crops retain absolute source times. These are presentation evidence with explicit fade/control-consumer limits, not native B0 samples. The earlier Dust door2/numeric-room join remains unresolved; a preliminary515s interpretation was corrected before any production change. No strike source was edited.

### 2026-10-17 first native Queen check and ordering regression

The released candidate2 normal Queen215 cold launch created a new instance. Native Waking224 restriction was off, and an actual Hobgoblin death used ordinary Square respawn without a checkpoint reset. Three guarded resident224 hops passed physics/readback, then ordinary road movement entered Citadel32. Its restriction incorrectly remained off. The shared decoder independently found fresh map4 Ready/Started sequence6 arriving2.829ms before Current32; initializing the restriction admission floor at that sequence left the sparse client waiting for a report it never repeated. No checkpoint death was attempted and no activity policy was changed. See [the negative receipt](native-queen/candidate2-negative.json), guarded samples and [qualified route proof](native-queen/route-proof.json).

Both owned candidate2 containers and emulator were stopped cleanly, with the private original DB/prefix preserved. A fresh stopped candidate3 harness uses a separate root/network, the original unchanged49-table cold DB clone, our stopped warm profile/cache, and reused read-only game files. [Preparation](native-queen/candidate3-preparation.json) and [complete configuration comparison](native-queen/candidate3-topology-comparison.json) pass; boot awaits root’s reviewed shared fix/release. Queen checkpoint reset/rearm remains a native gap.

The strike owner’s [Dust door2 follow-up](../strikes/dust-palace-door2-followup.json) supplies the earlier second-atrium gate evidence missing from the first bounded support excerpt. Its full visible bar/skull422→ordinary423/424/430→Darkness451/455 sequence and source gate join are now linked from `strike-retail-support.json`; the older uncertainty remains in the historical assessment. No strike production source was edited here.

### 2026-10-17 candidate3 native entry accepted; recovery failure preserved

The full-pass released candidate3 reproduced the exact early-Started order on an ordinary new Queen215 instance. Waking224 was unrestricted. Three qualified road hops passed, ordinary input crossed to Citadel32, and the native reader plus visible skull confirmed restriction on. Independent wire decoding found map4 Ready/Started17.954ms before Current32; corrected Playing map4 and restriction published without requiring another sparse F12. This closes the earlier admission-order regression.

An actual Axis Goblin attack then killed the player near the measured Citadel stairs. Recovery did **not** start: native restriction stayed on, the timer remained idle, the UI showed Square Respawn, and only the death statistic was persisted. The primary connection supplied F12 Dead, while the actual death incident arrived on the current-world connection. The shared owner independently identified the existing ambient statistics-only fallback as the missing checkpoint dispatch path. No activity policy was changed or recovery pass claimed. The [compact native receipt](native-queen/candidate3-native.json) retains exact prefix/DB hashes, guarded samples, unscaled HUD crops and the failed boundary.

The first candidate3 process had stalled before Current or C06, with no controller response/client heartbeat, sleeping PPU threads and spinning SPUs. Its correct initial controls and bounded sample are preserved separately. Root authorized one clean owned-client restart on the same binary/profile/network; that restart reached the accepted entry and actual death. No combat progress was transferred.

All owned Queen3 processes/containers are stopped, the trace monitor is closed, and no health or enemy assist was enabled. Account7KC was explicitly released to the paired reviewer on network129. The stopped Queen3 profile/network130 and qualified route remain available for a fresh reviewed common death-dispatch fix and the still-required death/off/reset/rearm/control retest.


## Candidate6 Queen recovery retest, 2026-10-17

[Exact normal candidate6 receipt](native-queen/candidate6-native.json): fresh cold215→224, three qualified floor hops and ordinary Citadel32 crossing again produce native restriction on. Real Vex fire now reaches qualified death/interruption, a four-second native wipe countdown, the Darkness Consumed reset UI and explicit restriction off. This closes the previous world-origin death-dispatch gap. Checkpoint convergence still fails: the client stays Restarting From Last Checkpoint, with no new readiness, rearm or regained control. The server also rejects an auxiliary world withdrawal; the final reviewer owns the exact missing-convergence diagnosis. This is a partial boundary result, not completed recovery or mission acceptance.

All owned Queen6 RPCS3/server/client containers, probes and guard monitor are stopped. Status confirms no RPCS3 process/PINE and both containers exited/PID0.7KC was explicitly released to the next root-assigned TTK trial; no assist or authentication caveat remains. No Queen replay will start without a concrete reviewed fix. Source and activity policy were unchanged.

The separate [mission interaction ownership consult](interaction-ownership-consult.md) records typed2805's distinct reporter/player fields, the real cooperative counterexample,2934's header-only limit and the target/current/party guards required before broader mission-helper adoption. No universal native producer contract or unrelated personal-action policy was inferred.


## Queen checkpoint acquisition fix, 2026-10-17

[Offline validation](checkpoint-acquisition-validation.json) and [three-file source freeze](checkpoint-acquisition-source-manifest.json) close the concrete primary acquisition deadlock. Native producer tracing proves World.State2/3/4 are timing/readiness outputs that need not each be sampled. The planner now accepts exactly that set at its existing begun-operation Goal3/emptyCurrent acquisition boundary. The raw failed Queen sequence acquires once at firstState3; omitting that one sparse record also acquires once at originalState4. The old planner stalls on both. No later Goal0/readiness or runtime success is manufactured by these tests.

Focused tests, broader checkpoint/state tests and focused race pass on immutable candidate6 plus the three exact leaves.360field-order cases, coalesced tuples, negative scope/operation/state cases and actual frozen acquisition-write retry preserve the existing gates. Initial phase-two admission, independent clocks, fresh-player completion and auxiliary leases remain unchanged. Root candidate9 owns combined source checks/build and any separately released native retest.


## Candidate9 Queen acquisition retest, 2026-10-17

[Native receipt](native-queen/candidate9-native.json): reviewed normal candidate9, strictly authenticated vzMF423109 and the original cold Titan fixture, with exactly one external identity-field rebind. A public Hobgoblin death used normal unrestricted respawn; no guarded relocation write was applied by the two rejected early attempts. The qualified route then reached Citadel32/native restriction on, followed by real unassisted Vex death and reset/off.

The acquisition fix is now independently proved natively: State3 frame2006 produced Load2/Goal3 target32/hash ee9a1f90 at2010. Client Goal0 followed at2014. The next current/request swap did not occur: Requested32 remains, no exact Current32/emptyRequested/State5 or fresh player/retry/rearm/control. This is acquisition-boundary acceptance and continued recovery failure, not a complete checkpoint pass. The short wipe-countdown interval falls in a native-probe sampling gap; do not claim a direct candidate9 countdown sample.

Full trace, consistent DB, native probes and final HUD are preserved. All owned Queen9 processes/containers/probes are stopped/PINEoff, and vzMF was explicitly released to the next root-assigned trial. The final reviewer is tracing the swap prerequisites before any further implementation or native replay.


## Queen auxiliary continuation, 2026-10-17 candidate10

[Diagnosis and bounded contract](queen-auxiliary-reentry.md) and [validation receipt](queen-auxiliary-validation.json) document the exact same-source unbound manager gap. The native conn3 owner32 now retains its lease while retiring old peer state, and its one-shot Requested survives until the primary whole-acquisition receipt. Frozen output retries once without replaying semantic input; actual writer tests reject stale queued bytes after cancellation/replacement and accept a valid write while the activity lock is held. No authored socket or primary convergence gate is granted/bypassed.

Original focused/broad checks pass. A first cold race setup exceeded the existing request deadline; the separately recorded test-only metadata preload fixes that setup without changing the timeout, assertions or eight frozen production leaves. Final affected normal tests pass5.700s and race passes71.285s. Original failures, original freeze, test-only delta and final hashes are retained. Native recovery remains unaccepted. Conn2 own224/foreign32 remains a separate target-admission question, and the confirmed authored-socket one-shot gap is assigned a distinct candidate11 follow-up.

## 2026-10-17 addendum: candidate11 bound preload continuation

The shared same-source Requested continuation now supports an already bound
authored CurrentWorld socket as well as the existing unbound Queen path. The
original Will State2 report is pinned independently; the actual-handler test
deliberately processes that one report before primary whole acquisition, while
preserving exact ownership and Current/readiness gates. Native capture timing is
qualified separately. See [the contract](bound-auxiliary-requested.md),
[seven-leaf freeze](bound-auxiliary-source-manifest.json) and
[validation receipt](bound-auxiliary-validation.json). Focused and broad normal
checks pass; both affected race groups pass with all 19 continuation tests.
Candidate10 artifacts remain immutable. No new native recovery pass is claimed.

### October17 source-release checkpoint follow-up

Candidate10's first Queen reset remains a recovery failure. The complete native source C20→C19→C0e prefix explains why its admitted source32 manager was retired; the previous regression began at C0e and missed this lifecycle boundary. See [the retained source-release contract](source-release-contract.md), [native receipt](native-queen/candidate10-native.json) and [six-leaf freeze](source-release-source-manifest.json). This is a separate scoped follow-up to the immutable candidate11 bound-request work.

### October17 delivered-claim continuation follow-up

Candidate12's exact oldclaim acknowledgement and independent Requested component
are documented in [the oldclaim contract](old-claim.md) and its immutable
[validation receipt](old-claim-validation.json). Candidate13 then delivered that
first S18 natively, but its second delivered contribution exposed the next
recovery failure. The [native receipt](native-queen/candidate13-native.json)
records real death/OFF/first acknowledgement and stopped teardown; full recovery
has not passed.

The [generic contribution fix](multiple-claim.md) preserves each delivered S17
obligation and frozen acknowledgement while keeping the first readiness barrier
separate. Its [eight-leaf freeze](multiple-claim-source-manifest.json) and
[validation receipt](multiple-claim-validation.json) distinguish the full native
prefix regression, ordinary two-claim control, queued writer guards and later
valid-protocol Current tests from native completion. No Current, fresh player
readiness, retry, rearm or regained control is inferred from the captured tail.

### October17 retained Requested worker follow-up

Candidate15 delivered both old claims but stopped before source preload.
Sequential all77 selected controls pass; native causation remains unresolved.
An independent lock-contention test proved a lost automatic wake, now repaired
through the existing publication worker. The [contract](continuation.md),
[five-leaf freeze](continuation-source-manifest.json) and
[validation receipt](continuation-validation.json) distinguish that proven
offline fix from still-unaccepted native recovery.

### October17 candidate18 first native cycle

[Queen18](native-queen/candidate18-native.json) reached actual Current32 with
native restriction ON, one real enemy-damage death, countdown and OFF. Both old
claim acknowledgements were delivered; reset/rearm/control still failed. The
context224 stream's Requested32 was rejected and closed, followed42ms later by
the owned32 stream closing. Primary acquisition followed about6s later. No
preload to an already closed source is itself a live-worker failure; the exact
departure/reentry lifecycle is now the offline diagnosis target. All owned
processes stopped and the account was released. No unchanged native rerun.
