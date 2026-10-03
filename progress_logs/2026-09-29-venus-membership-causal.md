# Venus membership and publication causal audit

This follows the peer startup checkpoint. No game, console or server runtime
was started; no gameplay ELF changed. Native analysis provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json` and
`captures/ps3/analysis/peer-parity-20260929/native-startup.txt`. New bounded native
findings are in that directory's `native-role.txt`.

The initial July28 remote-host and July30 local-host secondary admissions do
not differ in their membership role defaults. Native00351df0 instead projects
requested member Owner/Ready into the local-fallback controller fields. Both
runs use Owner1. Generated readiness incorrectly required State3, missing a
private direct State4 and clearing readiness on omitted State. The correction
uses explicit3/4, retains absent state, and suppresses the coupled member/load
block only when unchanged after peer projection. The load-only edge extends an
existing cinematic-load behavior regression; it is not a separate golden suite.

Actual-handler offline checks restore preceding C03 identity, membership,
globals and sensor publication history with a real issued admission. Targets
are never restored. July30 GateLord uses the shared Venus registry through the
supported Ishtar admission, so this does not prove GateLord mission generation.
The original startup source was run using a Go overlay against the same new
oracle:3/5 S0b bodies fail (Ready and sparse member block); the fix passes all5.
They are1680-byte bodies at27879/13902/28050 and116-byte bodies13921/28068.
Service-token substitution is explicit, and preceding outer contexts are read
only from earlier rows. This is two independent retail runs, not five runs.

## Publication correction discovered while expanding the oracle

A whole-target-packet assertion caught an error in the initial classification:
sparse13921 and28068 contain S01/S02 as well as S0b. State-only early targets
contain only S0b, but later globals follow them. All those S01 states remain
byte-identical across their respective neighborhood. An attempted successful-
write dirty-cache suppression was therefore removed rather than presented as a
fix. Publication demand/flush timing needs its own state model. In July30 the
28064 globals and one sensor update occur between28063 and28068; companion
1e/1f handshakes occur in both sparse windows. C24 accompanies both C15s and is
a membership revision acknowledgment. No C11 refresh appears in those windows.

Earlier client Current24 at27889 plus full stream-start27890 explains the
apparent extra generated July30 scene snapshot: the audit was missing that
prior client history. Restoring it fixes the audit setup, not production policy.
The broader publication window remains work in progress. No live acceptance or
complete multistream parity is claimed.

## Checkpoint commands

Owned remote base: `a3950x:/home/nickgregory/d1-generated-acceptance-20260926`.
Checkout: `check-peer-parity`. Local source is streamed without local archives
using `.d1/runlogs/generated-acceptance-20260926/stream-peer.py LABEL`; manifests
include dirty/untracked source and CI/Docker/deploy scope. Snapshot1199 files
`6feafc2478941215c669a7580951dde5640cb6cf0d02d1becd518a860344286f`
passed focused readiness/load/Tower/public tests and the five body oracle.
Logs: `venus-membership-focused-load.log`, `venus-membership-history.log`.
`venus-membership-causal-baseline.log` preserves the expected original3/5
failures using `membership-baseline-overlay/overlay.json` extracted from
`source-peer-startup-handoff.tar.gz`.

The later temporary cache snapshot1201 files
`a48b2e62d2ba090a26317b99e534411767f6b87eb4d934c95705befba851cb0c`
intentionally exposed the full-target failure in
`venus-membership-complete.log`; its chained race/staticcheck did not execute.
That cache implementation has been removed. Final source/check evidence will
be appended after the publication boundary is resolved. No broad DB/UI suites
were repeated for this protocol-only checkpoint.

The intervening July30 S05 at28064 is the unresolved scoreboard reference:
41-bit non-reset update with+4460 scalar221 and absent token. Same-prefix
scalar history is0 through initial scene publication, then1,16,26,56,86,
100/101,131,161,191,221; after activation its changes approximate10 per second.
This is evidence for a clock-linked value, not a license to infer its origin,
rate or pause policy. July28 remains0 in the bounded window. Native lookup now
targets actual+4460 constructors/consumers; no fitted clock or counter was added.

Proven membership checkpoint after removing the cache draft:1199 files,
manifest `9aeeb7e9d1eddab3e13693305299706690079c8e51a4e322e5e933887b0cc6ce`,
archive `source-peer-membership-proven.tar.gz`. Focused race passed8.756s
(`venus-membership-proven-race.log`); five-body oracle passed1.441s
(`venus-membership-proven-causal.log`); pinned staticcheck0.8.1 passed for
`./v2/internal/bap` (`venus-membership-proven-staticcheck.log`). All674 present
tracked/new Go files pass gofmt and `git diff --check` passes. The separate
`TestOfflineMembershipTargetPackets` strict diagnostic retains the unresolved
packet grouping/global flush mismatch; passing the body oracle does not hide it.

## Clock-owner checkpoint

The interval trace completed without a gameplay run. S02's float+04 is the
world tick interval in milliseconds; S04+190 is a sampled clock anchor, not a
rate. The native event/consumer chain is recorded in `native-role.txt`.
`admission-clock-corpus.json` records all61 admissions from the existing eight
independent retail runs. Every first S05 is exactly anchor+1, including occupied
Tower/rejoins with large retained anchors. Fresh9/10 is not an invariant and is
not substituted as a constant. The scoreboard's97-bit block is now named
ClockReference{Ticks,WorldID}; its general time conversion is proven, while
fresh versus running/pause publication policy remains to be integrated.

The existing mission-clock builder now uses the shared typed scoreboard codec.
Its three independent hardware records still match exactly. S04 construction
moves after mission ownership restoration, shared Tower retains its clock tuple
in the room across promotion, guest initial S05 follows that retained anchor,
and strike guests sample their actual host. No new gameplay timer was added.
Fresh clock origin still starts at the existing local boundary; this checkpoint
does not claim to generate retail's original9/10 without earlier time state.

The corpus survey ran on1199-file manifest
`c348dcd09a2e692344fa92d21fc6c940a7f494366c995268903d85dd30f7cc65`.
The first focused clock-owner checks passed on manifest
`537822cf274551031acc395afb92681c3f9e3e8d8a323f7e144cfa3a76d1fb60`
(`source-peer-clock-owner.tar.gz`, `venus-clock-owner-focused.log`,0.789s).
A test extension for retaining a known clock origin under a restored high-water
sequence follows in the final checked snapshot. These are bounded checks, not
full repository or live acceptance.

Final clock-owner source1199-file manifest:
`100a583251e8fc71f78a629ef8ad1551976c9499b95c94d20471b64b9347ea2b`,
archive `source-peer-clock-owner-checked.tar.gz`, same `check-peer-parity` checkout.
Focused affected BAP race suite passed10.834s (`venus-clock-owner-race.log`);
all five causal membership body targets still pass1.440s
(`venus-clock-owner-causal.log`); pinned staticcheck0.8.1 BAP passed
(`venus-clock-owner-staticcheck.log`). All674 existing tracked/new Go files were
gofmt-clean and `git diff --check` passed. One attempted staticcheck command
used an absent binary path; the pinned `go run ...@v0.8.1` invocation replaced
it successfully. No broad DB/UI/runtime suites were repeated.

Coverage limitation: shared Tower and reserved strike guests have explicit
world owners, and primary mission replacement restores the previous owner
before S04 construction. Patrol/Venus `publicWorldState` retains encounter
state over a broader catalog/character/selection scope, not proven protocol
world identity. Scene identity alone must not make a new world inherit an old
clock. Auxiliary pre-C03 world binding and fresh time origin remain queued;
this tranche does not claim all auxiliary rejoin clocks are solved.

## Fresh paused gameplay reference

Fresh story, strike and cinematic admissions now initialize the existing paused
clock at zero with the admitted world reference. This follows authored activity
category and the independently decoded initial records, not payload sizes or a
City/Guardian hash branch. Running social/patrol worlds remain separate. Sparse
mission elapsed updates retain the full reference for a later reset, statistics
replacement preserves it, and completion samples the persisted receipt time.
A reserved strike guest replaces its provisional reference with the actual host
reference (including absence); the auxiliary stream owns no activity scoreboard.

`captures/ps3/analysis/peer-parity-20260929/fresh-clock-reference-comparison.json`
records33 comparable initial scoreboards:11 now match complete record bytes and
bit lengths across six independent retail runs (May28, July30, both June16 runs,
July28 and July29). Before this change those paused records omitted97 bits.
The remaining22 include running social/patrol references and occupied Tower
roster/history differences. The direct admission diagnostic takes the earlier
captured C03 identity/token as inputs and selects the activity comparator from
its decoded activity index. It does not initialize from expected scoreboard
state. This proves a record boundary, not whole S05, service epoch, context,
scheduling, encryption or original fresh-clock origin parity.

The corpus ran with1199-file manifest
`45f447e34b243a90d997f80a5f631f2b15fa0a6b2013e5f29b945cb21a9ff7bf`
(`source-peer-clock-initial-reference-reviewed.tar.gz`).
`D1_ADMISSION_CORPUS=../multidestination-corpus.txt
D1_ADMISSION_CORPUS_OUTPUT=../venus-clock-reference-admissions.jsonl
go test -tags offlineaudit ./v2/internal/bap
-run TestOfflineDestinationAdmissionCorpus -count=1` passed1.156s; logs/output
are in the owned remote base. Two new-test errors were corrected: treating a
record map as a slice, then assuming an auxiliary strike stream owns the primary
scoreboard. Neither correction changed the corpus's generated output.

Final Go checkpoint1199-file manifest
`496434f55436a573be7acf44a0fa7ce7fb63290aad614fd5502b0cab1d01fd41`,
archive `source-peer-clock-initial-reference-final.tar.gz`, remote checkout
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity`.
`go test -race ./v2/internal/bap -run
'Test(GameplayClock|MissionClock|MissionContinuous|MissionSense|SelectedAccountAdmission|SelectedAccount.*Retain|GeneratedMissionsBind|SharedTower|City|Guardian.*(Cinematic|Framing)|StrikeGeneratedGuest)'
-count=1` passed8.386s (`venus-clock-reference-race.log`).
`go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./v2/internal/bap` passed
(`venus-clock-reference-staticcheck.log`). Subsequent edits clarify notes and
one Python audit limitation string only. No gameplay or broad DB/UI rerun.

## Pending publication and typed peer diagnostic checkpoint

Selected-account publication now separates retained input state, immutable
prepare, enqueue/context allocation and successful-write receipt. Normal sparse
membership/globals coalesce; member/load changes publish urgently without losing
older optional fields. Immediate membership producers reconcile only older pending
revisions and only global kinds actually covered by their outgoing batch. Scene
and command batches stay coupled, including transactional entity write failure.
Admission retirement cancels timers; old timer/write callbacks cannot settle a
replacement admission. The local normal flush interval is500ms; this is a declared
scheduler policy, not reconstructed retail dispatch chronology.

Five complete S0b bodies and five complete target selected-account row sets now
match across July28/July30 under explicit prepare/flush events. The audit runs
inside virtual time, uses actual writes and joins its writer before reading output.
It does not prove complete response windows: July30 still lacks the intervening
S01/S02/clock S05, giving its final sparse target a three-context offset. Service
credentials remain explicitly mapped. No target clock221 or target-derived startup
completion is injected. July30's GateLord comparison remains shared policy coverage
through Ishtar, not authored GateLord lifecycle acceptance.

The invalid playerless kind9 JoinRequest constructor and serving emission were
removed. Native reason21 rejects that role; a transport diagnostic must not invent
a player to bypass it. Valid worldwire join codecs and captured offline evidence
remain. Existing opt-in peer flags now clearly describe transport/control-only
behavior. The next native trial uses neither flag and follows the independently
traced Ready local-controller fallback.

Integrated publisher audit/race/staticcheck passed on1201-file manifest
`172289240cfe167db8d8c3958ac6e7a7d64ed9c1cefddb48cc738a6aeb1055f2`:
`venus-publication-integrated-causal.log`28.579s (race, five body plus five row-set
cases), `venus-publication-integrated-race.log`4.949s and
`venus-publication-integrated-staticcheck.log`.

The broader check on manifest`9a34d039e5a00e6aa80717a60f061d27e8ba88c424dff04a2c2dd2de84b9ae4a`
exposed two stale tests: scene lifetime used a fake successful writer and assumed
immediate output; fresh Guardian state equated scoreboard presence with inherited
counters. The owned BAP test was stopped with SIGQUIT to preserve its waiting stack
in `venus-static-trial-focused.log`. The existing tests now use real write receipts,
virtual/explicit flush scheduling and zero-counter assertions. Shared startup test
writer teardown is joined. No production behavior changed for these corrections.

Final1201-file manifest
`ec0da80072651189cd28ff382cae5a7061496a95685dece111dd2f6ac40d040a`, archive
`source-peer-venus-lifecycle-checked.tar.gz`, checkout
`a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity`.
Checks in the parent remote directory:

- `venus-static-trial-focused-final.log`: full BAP19.545s, STUN0.073s,
  peerprofile/worldwire0.003s each, app0.193s, server command builds.
- `venus-static-trial-shared-race.log`: shared Tower/strike/entity transaction,
  mission stage and publisher/scene lifecycle regressions11.033s.
- `venus-static-trial-peer-race.log`: STUN1.168s, peerprofile1.021s,
  worldwire1.022s.
- `venus-static-trial-staticcheck.log`: pinned staticcheck0.8.1 passes all affected
  packages. Test invocations bounded with120s package timeouts.
- All676 present tracked/new Go files are gofmt-clean; `git diff --check` passes.

Full repository/PG/UI checks are deferred to final integration; no emulator had
started at this static checkpoint. Subsequent prose-only log edits are outside the
source manifest scope. Runtime acceptance is recorded separately below.

## Default no-peer Ishtar native trial

One launch used the checked source above, candidate binary SHA256
`5092731be2bd8d731e1aa7286ce1d1d01d93f3763e8d7484608a01115bcb88cc`.
The imported/provisioned Titan destination DB was backed up to a new disposable
DB; its starting SHA256 was
`3b36b5dd008736b065584aa53c7b00def2f2d3f4633c0f6818c64920b53faa86`.
This is not a naturally earned progression claim. No peer diagnostic flags,
world override, force patch, memory edit, assist or account mutation was used.
Both decoders were LLVM. Custom RPCS3 SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`,
ELF SHA256`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
patch manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No runtime patch files or diagnostic marker files were active.

The runtime image lacks `ip`; the first server setup exited before login.
The same trial was started with a15-second setup window and host `nsenter`
assigning only its owned STUN aliases. This was not a gameplay retry. Title,
character and orbit setup used the normal controller helper. The historical
Venus timing-only flow missed the current cursor, and generic cursor detection
mistook ship geometry; both were stopped before bounded measured controller moves
selected the visually confirmed Ishtar Collective card. Director frame283
confirmed hash3399843403/type1686739444. No launch through debug API/DB occurred.

Result: atmospheric Venus flight and dialogue, but **no Current, C06 or HUD**.
Primary C15 requested scene80, then State3 at frame362 and State4 at376. Generated
membership at363 has Ready=true; auxiliary391/393 likewise has Ready=true.
The native client creates its own Requested peer and opens auxiliary connection2,
but attachment does not finish. About26 seconds later it retires that attempt and
repeats internally, roughly38 seconds between auxiliary admissions. We did not
relaunch. The run was stopped after this repeated boundary was clear; no movement
or gameplay acceptance is claimed.

First auxiliary response composition is concrete: frames385–388 contain
S04/398, S05/43, S00/1536, S0b/7297; subsequent messages are memberships and empty
S05/6 responses. There is **no S01/S02 or record-bearing initial S05**. The known
retail auxiliary initial burst includes those missing rows. Next static work is
therefore the role-specific initialization trigger and complete auxiliary burst,
using prior primary/lease/world state. A new service token alone is not proof of
same-world clock retention.

Compact non-secret proof with trace/source hashes and decoded Ready/member fields:
`captures/ps3/analysis/peer-parity-20260929/venus-local-host-trial.json`.
Ignored screenshots are `.d1/runlogs/venus-parity-20260929/ishtar-hover.png`,
`before-launch.png`, `loading.png`, `world-check.png`, `flight-final.png`.
Remote evidence under the owned base: `venus-parity-20260929/{server.log,
first-attempt.jsonl,baseline-receipt.json,runtime-provenance.json,cleanup-receipt.json,
post-trial.sqlite}` and `server/venus-parity-traces/decrypted_bap.jsonl`.
The temporary read-only observation test used existing Go decoders and was removed
from the checked remote source after analysis. Both owned runtime containers are
stopped; original binary/start script/client config/launch hashes were restored
and verified. Unrelated containers and host configuration were preserved.

### Auxiliary survey correction and next causal boundary

The native-trial paragraph's “record-bearing initial S05” wording was incorrect.
Strict decoding of the retail Venus339-byte S05 shows30 enabled ownership entries,
no optional count, stream_start=false and **zero records**. The preceding43-byte
S05 starts the stream with count29, no owners and zero records. This distinction
is identical in July28 Ishtar and July30 GateLord. Later scene initialization is
separate (July28 first later S05/6 still has no records; July30 S05/3698 has89).

`captures/ps3/analysis/peer-parity-20260929/auxiliary-initialization-survey.json`
now records18 admissions across four independent retail runs. None sends C25
before initial S01/S02;15 have only C03, three interleave C11/C15 (one also C0f).
Initial output order is consistently S04/S05/S00/S0b/S01/S02/S05, generally split
into three packets: admission triple, membership, globals/ownership triple.
The server's C25-only publication trigger is therefore a confirmed missing
auxiliary initialization path. Existing ownership/global helpers can generate
these fields; earlier primary/lease/world state and explicit publication events
must drive the complete-output oracle. No next live trial is authorized by this
finding alone; finish the static boundary first.
