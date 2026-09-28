# September 27: staged mission publication, dynamic spawn trial

Scope: current Guardian ordinary encounter, first carrier drop, then another
spawn path in the same session if successful. No unrelated destination work,
commit, push, deployment or client patch. The native mechanism and remaining
indirect-registration limit are in `2026-09-27-spawn-lifecycle-re.md`.

Candidate on a3950x:
`/home/nickgregory/d1-generated-acceptance-20260926/check-mission-stages`.
Source manifest SHA256
`0542c6ddb2b00fed1474dfc77ea9ef197ae4f316a7cbfe9a253b04e4fcab7b5c`;
built server SHA256
`ecb17303564aa5f34dae9666f1b1cd31d0e3dbe15050f8107bde901204b29ecc`.
Existing full Go/staticcheck/race/offline checks retain their exact documented
scope in `2026-09-27-mission-application-stages.md`. This trial changes only the
owned observer and disposable runtime state, not production implementation.

The new read-only observer source and offline guard receipt are durable under
`captures/rpcs3/analysis/20260927-spawn-stages/`. Every sample resolves stable
resource/sensor/carrier handles and verifies the same storage/identities before
and after reading. Relocation receives a new storage epoch; torn samples are
discarded and bounded retries cannot silently accept identity changes. Recorded
old/new -5136-byte relocation passes, while mixed relocation, changed owner and
retired-sensor samples reject. This scoped replay does not establish live cadence
or close the native callback-registration gap.

Existing owned3950 runner/client2 are reused. Before installation, original
binary/start script/config/tools were preserved under `spawn-stages-20260927`.
New server DB `server/spawn-stages-20260927.sqlite` is a SQLite backup of the
immutable actual-created-before-intro backup (SHA256
`0e9dc0af1c3217b29733c22a2d2847d93dcefda956c38d13ec8596fd915dd99d`).
It retains the actual female Awoken Titan2000000010f35fc8 and fresh progression;
no old in-memory respawn checkpoint is assumed. Runtime mounts are binary,
certificates and state, cwd is empty, no capture mount or manifest argument.

First server start lacked the container's ephemeral STUN address aliases and
failed before game startup. Reapplied the documented172.29.26.11/.12 addresses
in the owned namespace, then all endpoints listened. This is a harness setup
failure, not a generated-protocol result. Both persisted/effective client configs
verify PPU/SPU LLVM, Vulkan and owned172.29.26.10/.11 redirection. Runtime ELF
SHA25681d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c;
patch provenance remains
`patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Strict login/manifest/actual-created roster succeeded. Deterministic fresh-trace
menu helper selected the Titan and sent ordinary movie-skip inputs; the visible
opening continued through Ghost search/awakening, then reached playable112.
No claim that all movie duration was skipped. Current player owner402358735,
pid74, was verified before scaling original65/65/85/85 vitality limits100x.
Receipt `client2/shots/stages-vitality-baseline.json` is the restoration source.
The first bounded600second combined maintenance began1790536938.69 and verified
the same owner/scaled limits before the26-hop measured route started. Controller
movement and assist are separate; no enemy, objective or completion writes.

The previous35MiB local trial mirror was removed only after identical SHA256
verification against both remote full trace and preserved supervisor archive;
its local `.archived.json` receipt remains. Current bulk trace is remote, with
the established append-only local mirror solely for route freshness guards.

All26 opening hops passed in437.75s. Pickup frame1477 published the owned rifle
in frame1479; DB equip key6dc0510af45e9055 belongs to the actual-created character.
The acquisition verifier retains `usability_verified:false` by contract, while
the separate firing screenshot shows24 rounds after the actual route fire input.

Ordinary non-carrier control passed: fresh Vandal owner922452722/80cd02c5 was
visibly attacking with a full health bar, then collapsed after a bounded4s actual
L1/R1 burst with camera assistance. Ammo24→10 and native2396 in frame2581 at
1790537650.3728025 corroborate one kill. Durable ordinary-vandal before/after
screenshots are beside the observer source. This is assisted gameplay evidence,
not an unassisted-combat claim or the carrier acceptance result.

The measured110 crossing uses the previously observed3s+2s ordinary strafe at
current FPS; an initial5s combined action failed validation before any write.
North118's heading loop stopped0.526rad short after its relocation applied;
only remaining ordinary face/walk actions were performed, verifying110/118.
The first600s assistance completed cleanly; second600s began1790537580.43 after
same-owner/readback checks, retaining the original baseline receipt. The full23
remaining Breach connectors are now running with one controller.

The23 connectors reached the fan but their bounded forward input stopped before
Current changed; the applied relocation was not repeated. An additional2s
ordinary forward input crossed24→96 on the same connection1. The second vitality
window completed cleanly; third600s began1790538381.40 with the same owner and
limits, retaining original baseline. Observer bound at1790538386.02 to
9243dffb/2/5 and1/14, expected four schemas and initial_pending=false for both.
First295 baseline samples measured3.996Hz, median3.80ms coherent read, no rejected
samples. Carrier activation and active cadence remain pending at this milestone.

## September 27 — dynamic spawn acceptance and teardown

The objective tunnel's bounded input stopped before cue 38; only the remaining
2 seconds of ordinary forward movement were performed. Cue 38 and Ketch 24 then
passed. The read-only observer was renewed before carrier activation because its
original launch-based wait deadline was approaching. Both logs are preserved;
no game/trigger restart occurred. Cue 29 started the first carrier. The route's
later cue 30 did not occur within its initial movement bound; subsequent ordinary
Luna movement reached it and started the second carrier in the same session.

**First drop passed.** Actual S05 frame 9295 carries objective + route; 9296
carries actor 5's cohort and squad 14's demand together, sent at
1790538688.0394754. Native generation 1/demand [3,1]/carrier phase 3 appeared at
1790538688.2177339. Members appeared at .2965505, .5372338, .577443 and .9417362;
phase 5 followed, then phase 0 after release. The observer captured 745 active
samples at 24.947 Hz, median 12.607 ms reads, no rejected samples, following three
storage epochs. It ended at actual carrier lifetime retirement rather than
accepting a different actor. Available-slot return values and every intermediate
reservation were not instrumented; no claim is made about those unobserved values.

Luna's bounded 150-second visual session ended after visible engagement, without
claiming a kill. Its conversation/output remains in the supervisor archive.
With that controller stopped, guarded camera assistance and ordinary controller
fire killed independently resolved squad-14 Dreg 1526432593: full health bar,
25→14 rounds, collapsed body and +55. C12 kill 2396 is frame 10441 at
1790539019.645606; squad 14 field 3 changed 4→3 at frame 10444. Earlier transient
4→3→4 is not credited as a death. No enemy health or mission progression writes.

**Second drop passed its bounded population check.** Actor 11 reports path
1→2→3 at 9789/9870/9944 and passenger 1→2 at 9877/9934. Its coherent actor/squads
S05 is 9872; unload is 9936. Independently guarded ownership reads resolve squad
15 to two members and squad 16 to three, distinct from the first group. The
second-drop screenshot shows multiple attacking Fallen, with aimed owner
2096857956 independently bound to squad 16. No second-group kill or complete
encounter/mission completion is claimed. All 3,748 sense batches in the retained
inspection report decoded without failures.

A late local scratch-space failure stopped the append-only trace mirror and
prevented uv scratch creation. The next aim precondition rejected stale traffic
before a write. Owned route images were copied remotely and byte-hash verified
before local removal; mirror resume verified its exact prefix. The final aim
used the existing uv-created environment, with no dependency/setup change. This
was a tooling-space failure, not a protocol regression. All remaining supervisor
artifacts were subsequently copied and verified remotely; redundant local bulk
PNGs/mirror were removed only after that verification.

Third 600-second assistance completed cleanly. A final 300-second window began
1790539013.497 with the same owner and original scaled baseline, and was
interrupted for teardown. Controls were cleared, original 65/65/85/85 limits
restored with verified readback at 1790539216.635, then RPCS3 pid 74 stopped.
Both clients and server containers are exited. Original binary/start script were
restored byte-identically; persisted client config hash 4088a5a6593da7c3d78ff5a33c54c2f5fa0b31614a21bff6217f80224e9a1b9b
is unchanged. Observer, mirror, controller and assist are stopped. Existing
current tools remain under `source/tools`; exact candidate tools/source are
`check-mission-stages`. No unrelated containers, binfmt entries or deployment
were changed. No commit/push.

Compact evidence and full hashes:
`captures/rpcs3/analysis/20260927-spawn-stages/{README.md,acceptance.json,final-artifact-hashes.json}`.
Raw trace SHA256 e6cc2dc973678d4556eec0175970687c2ea2e22eb002584bb74e6287ac96681c;
disposable final DB SHA256 56f4ae8de58965da231123cf2c96c6597ed484f104ad1077aba38eaac9e74360.
Remote base remains `/home/nickgregory/d1-generated-acceptance-20260926`;
`spawn-stages-20260927` holds the verified candidate, observer logs, full decoded
reports and `local-supervisor-evidence`. Full trace/state remain in
`server/spawn-stages-20260927-traces` and `server/spawn-stages-20260927.sqlite`.
The immutable pre-intro backup retained its original hash. The compact wire
index includes all boundaries in the two drop windows and full small effect
records; repeated full refresh bodies remain in the hashed remote full report.

This stage changes only its read-only observer/evidence and current documentation.
Production Go remains the checked 0542c6dd candidate, binary ecb17303. Observer
preflight passed before gameplay; final JSON parsing/hash consistency, local
Markdown links and `git diff --check` were checked. Existing exact-candidate
Go/staticcheck/race/audit results remain those in the application-stage log.
Current general model is `notes/enemy-spawning.md`; full Guardian completion,
City/Tower arrival, unrelated mission gameplay and unresolved native details
remain explicitly outside this accepted boundary.
