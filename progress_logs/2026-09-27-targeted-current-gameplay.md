# Targeted current-candidate gameplay — September 27, 2026

Bounded follow-up after offline multi-capture corrections and deployment checks.
One orbit bootstrap on a7950x, then one instrumented Guardian first-Divide-drop
trial on a3950x. No host binfmt changes, production deployment, commit or push.
Use the existing stopped headless infrastructure, no obsolete setup scripts.

Candidate: exported from server-amd64 image
`sha256:dd074fd566a49889b93c99a7c170d7a39de4ea139c72017943ce77fe83efcc47`,
binary SHA256 `efe4dfa66130be11b4fc49042809b59824cf0ebf045f2ba5f4bd64e932d3d123`.
All production inputs match command-delta manifest b247c995…; complete current
source/tools/deployment manifest13b733a4… is documented in the deployment log.
The binary is run through the existing owned runner so network/auth startup
remains unchanged. On each host prior binary/start script/tools are retained in
`/home/nickgregory/d1-generated-acceptance-20260926/targeted-current-20260927`.
Current tools replace only the owned `source/tools` copy. Runner mounts only
binary, certs and state; cwd is a new empty directory with explicit DB/trace
paths and generated embedded manifest default. No captures mounted/read.

7950 DB `server/targeted-orbit-20260927.sqlite` is a SQLite backup of the prior
explicitly provisioned destination fixture (not newly earned progression).
Guardian DB `server/targeted-guardian-20260927.sqlite` copies the untouched actual
created-character backup SHA2560e9dc0af… (full provenance in prior Guardian log).
Character2000000010f35fc8, female Awoken Titan/Striker, starts fresh level1 with
intro enabled. Native respawn state from the old process is not used: the current
mission authority is in-memory and a new selection starts fresh. Original DBs
and the immutable creation backup remain unchanged.

7950 had16GiB disk/12GiB available RAM before start; unrelated containers remain
untouched. Preflight caught stale persisted/effective127.0.0.2 network swaps
before boot; corrected only owned DNS/swaps to the known172.29.26.10 server and
.11 STUN. Original configs saved beside each edited file. Both CPUs are LLVM,
Vulkan, public RPCN identityRPCS3_7KCJ0UIUcU. Four TCP endpoints reachable; plain
socket probes produced expected unauthenticated log entries, not game rejection.
Actual boot ELF81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c,
patch manifest `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Compiled naturally to title; effective log confirms both LLVM decoders. No
controller inputs during compilation. Ordinary Cross then starts strict login.

The prepared read-only `guardian-city/ship-fast-watch.py` validates exact client
UUID, authored actor/squad schemas and lifetime guards, resolves current carrier
interface, and samples component phases/vector, authored delays/provider state,
authority/runtime cohort and squad counters. It will be bound before Divide29;
configured40ms cadence is not assumed achieved without measured durations.

Only prior local214,121,145-byte Guardian mirror was archived/deleted to free
space after exact SHA256 remote verification; receipt remains next to the former
mirror. Full prior content is `targeted-current-20260927/prior-local-guardian-mirror.jsonl`
on3950. New bulk evidence remains remote where possible.

## Current-build7950 bootstrap result

Strict login, generated manifest, correct roster and normal selection reached
orbit (camera9, Set Destination). The screenshot includes the expected
Venus-unlock/level-up overlays from this explicitly provisioned fixture; no new
destination was launched. Accountgenerated-destination, character
`generated-destination:titan-light8`, level40/light8, first-run movies already
played. Durable proof: `captures/rpcs3/analysis/20260927-targeted-current/7950-orbit.png`
and `7950-orbit-proof.json`; raw traceSHA256
`47485afa24335ce70d48f13b1e8f10923246e3a8deb7708bbfac19bda7b4e670`.
7950 client/server stopped and prior runner binary/start script restored before
3950 starts. Current copied tools and corrected network config remain owned
preflight improvements; prior copies retained.

3950 startup again encountered only the owned stale Xvfb99 lock/socket. After
proving no Xvfb process existed, removed those two paths and restarted its virtual
display/window manager. No emulator restart was needed. Current persisted and
effective LLVM/Vulkan/swaps passed; signed ELF same81d64ef7…; public RPCN
identityRPCS3_zW1vui6EYA. Profile preflight passes with DB ID
`character-2000000010f35fc8` (wire key2000000010f35fc8), level1/light0 and no
weapons. Initial preflight mistakenly supplied the wire key as DB ID and rejected
without writing; corrected the argument. Generated manifest then accepted;
normal menu helper uses only this fresh trace and will use ordinary movie skip.
Observer sourceSHA2565867e6b2263a303b92d2010137ee44ba196cd7d25c4b9fa40148f7a7cadd4be6.

## Current3950 Guardian trial

Fresh activity connection1 reached playable exterior112 with camera4 after
ordinary movie skips. No durable respawn checkpoint was assumed. The measured
route physically crossed112→24 and reached the upper Breach walkway. Current
owner167477711 was independently verified before assistance/controller start.
Diagnostic vitality limits were scaled100x from65/65/85/85 and maintained by a
bounded600second combined helper; original restoration receipt remains
`client2/shots/targeted-vitality-baseline.json` on3950. No enemy/gameplay counters
or sensor writes are involved. Route and assistance journals are retained in
this trial's ignored evidence; one controller operates at a time.

The26-hop opening route passed in436seconds. Owned rifle key6dc0510af45e9055
was granted/equipped; normal firing changed25→24. `guardian-weapon.json` retains
its automated `usability_verified:false` because that verifier checks grant
publication/ownership, while the separately reviewed controller/screenshots
prove firing. Durable first-fire and weapon proof are under
`captures/rpcs3/analysis/20260927-targeted-current/`.

The existing110 corridor action stopped before its trigger at~20FPS; only the
remaining2seconds of ordinary strafe were sent, then110 was independently
observed. No relocation repeated. North118 passed. Guarded camera aim at the
visible Vandal1945862902/80cd02c5 followed by4seconds ordinary L1/R1 caused
ammo24→7, collapsed body and native2396 at1790529156.8029916. Durable
`vandal-before.png`/`vandal-after.png` preserve this actual kill. No claim of
unassisted combat. First bounded maintenance stopped/reviewed; second600s
maintenance uses same verified owner/limits and original restoration receipt.
All23 measured remaining Breach connectors retained; read-only observer armed
before Divide arrival, with actual binding/cadence still to be checked.

All required Breach connectors passed. A four-second heading loop stopped
0.109rad short in the west tripmine room; its relocation had applied. Only
remaining face/walk actions were completed, independently confirming116. The
fan boundary likewise required2seconds additional ordinary forward movement
at~20FPS, then24→96 committed atframe6894. No relocation was repeated.

Observer bound before Divide entry29 to9243dffb actor2/5 and squad1/14, exact
auth/sense schemas checked and both initial_pending=false.156 baseline samples
spanned38.8s with median250.26ms interval/max250.66ms and median0.386ms read;
this is the intentional4Hz pre-carrier mode, not the later configured25Hz.
Initialgeneration/demand/members were0 and actorhandleFFFFFFFF. Durable
`drop-pretrigger.json` contains identities/state and timing. Third bounded
maintenance600s renewed with original baseline and same player owner; previous
helper exit reviewed, no overlapping helpers or repeated scaling.

## Bounded outcome and stopped handoff

Current candidate still fails the first Divide troop drop. After Ketch23/24,
measured yard movement triggered29 and enabled the carrier. The central30 route
assertion was not observed; that alone does not distinguish movement from game
policy. Independent native squad evidence establishes the narrower drop failure.
The visible yard screenshot is `drop-yard.png`; it is not proof of every camera
direction or encounter clearance. No additional trial, RE or production edit ran.

Original observer stopped correctly when carrier component storage changed.
Actorhandle1626701843 and entityowner939230021 remained identical, but old
component1614731216 changed header from[0,2160868537,12,2155874566] to
[4294180864,2130364667,4294967295,939230021]. The unchanged observer was invoked
once more in the same game, re-resolving all schema/interface/actor/entity
guards to component1614726080/object1614732720. No guard was weakened; no
trigger/input replay occurred. The86.149s interval between last valid original
sample and fresh sample misses transient callback/phase behavior.

The fresh bounded watcher recorded1498 samples across59.993s: median40.077ms
interval, maximum41.471ms, medianread0.704ms/max4.934ms, no guard errors.
Authority/runtime cohort generation1, execution cursor7, authority/runtime
demand[3,1], active0/stage255, carrierphase0/0 and zero reservations/members
persist. Provider state/definition are retained raw; no native available-slot
enumeration or candidate-return count is claimed. Durable `drop-result.json`
contains the guarded old/new bindings, missed interval and full first/last
settled states. This does not establish the remaining causal protocol defect.

All three bounded vitality maintenance helpers finished or were deliberately
stopped and reviewed. The original65/65/85/85 limits were restored with
current-owner167477711 readback at1790530238. Controls cleared; RPCS3 stopped
through rpcs3ctl with empty process list. Both owned client/server pairs on3950
and7950 are exited; trace mirror and controller helpers stopped. No Luna driver
was needed in this known-route trial and no driver conversation remains active.
3950 original runner binary8d2aeb5c… and original startupscript18dd8ffa… restored
byte-identically; new tested candidate/startup retained separately. Current tools
and corrected7950 network setup remain, with their original copies preserved.

Reusable paths on3950:
- Current exact tools/source: `/home/nickgregory/d1-generated-acceptance-20260926/check-deployment-final`.
- Trial evidence/candidate/startup/final DB: same base `/targeted-current-20260927/`.
- Tested binary SHA256`efe4dfa66130be11b4fc49042809b59824cf0ebf045f2ba5f4bd64e932d3d123`;
  image`sha256:dd074fd566a49889b93c99a7c170d7a39de4ea139c72017943ce77fe83efcc47`.
- Production manifest`b247c995febd6d6c6e21152e36537937ff2bc95a1199e9c13dc44b3ea4e474b2`;
  full tooling/deployment manifest`13b733a4b6ba36cc80752f6d7a2f2007f23d7a5c24fbcc65a736e3201c4377fc`.
- Full trace: same base `/server/targeted-guardian-20260927-traces/decrypted_bap.jsonl`,
  SHA256`fd3d1b6c40e05c7b63b4a689cc8f7297d276180b884511aa2dc603a0227d825f`.
- Final SQLite backup: same base `/targeted-current-20260927/final-guardian.sqlite`,
  SHA256`02f5cf9785a56aa214b37bdf495c5630434ed177b88782f2d4ed0bef3f082733`.
- Observer source and every raw observer/result/restoration hash are in durable
  `captures/rpcs3/analysis/20260927-targeted-current/final-artifact-manifest.json`.

No Go/tooling changes in this stage; prior exact-source full checks retain their
recorded scope. This stage adds documentation and compact evidence only.
Bootstrap/orbit on7950 is a current-candidate pass; Guardian through weapon,
real early kill and Divide admission is a scoped current-candidate pass.
First-drop troop spawning, complete Guardian/results/rewards/City/Tower, other
mission/public/Lair gameplay, Mars exit and Venus transport remain explicit gaps.
