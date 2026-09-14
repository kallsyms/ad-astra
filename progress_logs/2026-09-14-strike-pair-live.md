# Two-player strike admission live trials — September 14, 2026

Continuation of `2026-09-14-strike-admission-re.md`. Requested acceptance is
native 2/3 matchmaking followed by mutual avatar visibility in the strike.
Static admission alone is not that acceptance.

Both custom RPCS3 instances run headless in A7950X containers
`d1-tower-pair-{1,2}-20260913`; this pass uses the isolated
`d1-strike-server-20260914` container at 172.30.13.4, with alternate STUN
172.30.13.5. The preexisting Tower server at .2 is untouched. Local evidence is
under `.d1/runlogs/strike-pair-live-20260914/` pending a small durable extract.
The custom emulator is `fix/nv0039-destiny-gather-cfg-validation`, SHA256
`1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`.
Game patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No game binary changes or memory writes were used for these trials.

- Run 1: stage OCR rejected a correct guest launch screen. Manual intervention
  put the second selection 61.4 seconds after the first, missing the 60-second
  queue deadline. Both launched solo; this is not a protocol failure.
- Run 2: staged both confirmations, then pressed Launch concurrently (19 ms
  between selections). Native search reached 2/3. On `307b1b7`, host C0c now
  elicited S0b and guest C03 followed. This dynamically verifies the reservation
  fix. The baseline still initialized the guest as a separate solo world.
- Run 3: added an explicit reservation/cohort binding for guest C03, shared
  membership and allocation, live player-scene projection using strike content
  keys, and guest publication. Both screens showed 2/3. The guest joined private
  world 1 at 18:58:26 UTC and public world 2 at 18:58:48 UTC, then immediately
  closed the public connection with cockatoo. The synthesized initial guest S05
  lacked the optional topology count: host initial maps have 0x80000016;
  subsequent ownership deltas omit it. Added count retention and included it
  in guest initial maps; focused tests cover both worlds.

The driver now reads the confirmation title and thresholded Launch button in
separate crops. Whole-frame OCR could lose the green button/difficulty text.
This avoids the run-1 launch staggering without silently accepting a map screen.
- Run 4: retaining the sensor topology count did not change the public-world
  cockatoo. S04's echoed 234-byte prefix matched each live request exactly.
  Decoding 80800a58 exposed a separate mismatch in membership construction:
  public guest C03 identity field 3 names the existing private activity, but
  the Tower-derived join helper forced that field to zero. The helper now
  decodes 80800b1f directly from live C03 and preserves its fields. A complete
  join-response test checks preservation of that private-activity reference.
- Run 5: the preserved identity also did not resolve the immediate public
  disconnect. The next experiment delays full scene delivery until guest C15,
  matching the working Tower initialization order. Earlier trials sent the
  21 KB public scene immediately after the initial C03 response batch. No
  claim yet that this ordering change is the root cause.

A read-only headless Ghidra search for the two final C0e words (1706238c and
0aafa01d) found no literal materializations. They should not be labeled native
error enums based merely on their position in that packet.
- Run 6: no full S05 scene was sent on the failed public socket; the guest still
  closed it approximately 360 ms after C03. This rules out the immediate full
  scene as the cause. Public host/guest full scenes from run 4 differed only in
  the intended second player record, not in other content/stream references.
- Run 7 repeats run 6 with passive emulator trace PCs prearmed through
  `RPCS3_D1_TRACE=00535ee4,0035fa7c,00270e4c,0027149c,002715dc,00271608,00355d54`.
  No breakpoints or game-memory writes are installed. Reading trace output
  through RSP occurs after the failure, because debugger attach pauses RPCS3.

Useful Ghidra workaround: when the register-save helper truncates the entry
function, decompiling the instruction immediately after that call works in the
read-only project. `270e54` and `535eec` yielded the complete join-result and
error-latch continuations; the original entries are `270e4c` and `535ee4`.
Original instructions still check correlation/status in the join handler.
- Run 7's trace counts were all zero: `ppu_breakpoint` explicitly rejects the
  LLVM PPU decoder. No native-path conclusion can be drawn from that trace.
- Run 8 stopped at orbit because the pretrace was empty. The intended
  `Interpreter (fast)` setting is not a valid enum in this custom version;
  RPCS3 logged a fallback to LLVM. The supported setting is
  `Interpreter (static)`, verified in source and the effective startup log.
- Run 9 uses that supported interpreter with a common task-submit PC 1268d4
  added to the pretrace gate. Both startup logs now show all eight PCs actually
  prearmed, rather than merely requested. Original LLVM configs remain backed
  up as `/run/config.pre-strike-trace.yml` in each client container.

- Run 9's interpreter pair timed out before public admission (45 seconds after
  private join). Guest membership lookup `2715dc` returned slot 1; controller
  error was `0x43`, a different failure from the LLVM pair. Do not use this
  timeout to classify the immediate public-world failure.
- Run 10 kept client 2 (host) on LLVM and client 1 (guest) on the supported
  static interpreter. Both reached native 2/3. Guest private join occurred at
  19:45:59.867 UTC, public join at 19:46:22.154; public closed at 19:46:22.509.
  The valid guest trace reached both join handlers, resolved slot 1 in both
  memberships, and recorded `35fa7c` with error `0xbc`, predicate ordinal
  `r26=0x24`. The error-latch PC `535ee4` was not involved.

Headless RE follows predicate 36 through `350648` (outer controller phase at
`+0x89`). Jump table `12f9a90[16] = 35f850` translates phase 16 to error `0xbc`.
The phase-16 store is `351014` in `350cd8`, after comparing the nonzero 64-bit
identity at the resolved peer's `+0xd0` against the target reference's `+0x98`.
`1da944` is inequality, not equality. Run 11 traces that exact comparison.

A related concrete server bug was exposed by decoding the live membership:
private snapshot host Current.Peer.Owner retained captured public service ID
`0000f13707098e8d`, while the live public service ID was
`0000f1376a2dc72a`. Public cached membership also retained the captured private
identity in slot-0 Identity[3]. Cross-stream rewriting used byte-only matching
on bit-packed membership fields, and shared snapshots were cached before the
cross-stream rewrite. The candidate fix rewrites the complete 64-bit references
at bit boundaries and caches only afterward. A fixture-based regression checks
both cached private Current.Peer.Owner and public Identity[3]; it failed with
byte-only rewriting and passes with the candidate. Live verification pending.
- Run 11 confirms the exact causal comparison: passive `350fec` returned
  inequality for target `0000f1376a2dc72a` versus replicated resolved peer
  `0000f13707098e8d`; `351010` then reached the phase-16 store. Both pointed to
  the same 78-byte live host network record, so this is specifically the stale
  service identity, not an endpoint/key mismatch. Guest public join at
  19:55:36.993 UTC closed at 19:55:37.335. Run 12 restores both PPUs to LLVM
  and removes tracing to test the corrected server at normal speed.
- Run 12, both PPUs LLVM and no tracing: native 2/3, shared private join at
  20:00:55.267 UTC and public join at 20:01:17.645. Cockatoo no longer occurs.
  Guest continues C15/C24/C16/keepalive traffic for ~21 seconds, then displays
  olive; host follows ~7 seconds later. Both were still in flight, so this is
  not yet mutual in-world visibility. Failed video files were deleted.
- Full `go test ./...` initially hit ENOSPC in two Darwin linker jobs. Clearing
  generated Go cache reclaimed ~11 GB (one older protected entry remained),
  then `go test -p 2 ./...` passed. Staticcheck v0.8.1 and focused Strike/Tower
  race tests passed for the cross-reference candidate.
- Run 13 restores a traced interpreter guest with LLVM host to classify olive.
  A non-pausing PINE replication-view snapshot is scheduled five seconds after
  public join. Run 12 sends guest C11 after the initial scene and again after
  its destination slice announcement; the guest handler incorrectly answered
  each with an empty S05. A separate candidate now resends the full cached
  scene on C11 with a fresh sequence. Its regression test passes, but this
  refresh candidate is not yet running in run 13.

The reduced, key-free run-11 comparison is durable in
`progress_logs/evidence/20260914-strike-pair-live/identity-mismatch.json`.
- Run 13 confirms the old `351010` identity-failure branch has zero hits after
  the cross-stream rewrite. The later error is `0x43`, predicate ordinal
  `0x15`, through `35cdec` returning 5. Non-pausing PINE snapshots five seconds
  after public join show both peers' private/public replication views at phase
  5, ready/high-ready, signatures equal between peers, entity sending enabled.
- Headless continuation `35cdf4` checks a load manager at `1ad6174` through
  `4885c8`. Its continuation `4885d0` returns false for nonzero entries in its
  twenty-element array at +150 whose state byte is 3, or its +330 check is 0.
  This is a separate failed-data-load predicate, not the old peer-owner error.
- The live run-13 identity exchange exposes a concrete cause: asking for the
  other player's name returns the caller's own account key. All three public
  peer helpers were gated on SharedTower, which is false for the isolated
  experimental strike server. A candidate enables identity lookup and public
  page caching/serving for ExperimentalStrikePeers too. A regression resolves
  a distinct account and retrieves its public snapshot without reprojecting it
  to the caller; page 4 (private inventory) stays excluded. Run 14 is testing
  the full-scene refresh alone; the peer-data candidate is built for run 15.
- Run 14 still produced olive with C11 full refresh alone. Run 15 enabled the
  public lookup path: native 2/3 and correct cross-account S18 replies, then
  private join 20:21:45.792/public join 20:22:07.841 UTC. It still failed with
  olive. Repeated peer C0c page0/2 requests had no matching public snapshots.
  The reason is cache eviction: map[pageType] was overwritten by unrelated
  captured-account full snapshots in the larger strike bootstrap. The live
  account's later deltas were then ignored because its key differed. Run 16
  uses a (pageType, accountKey) cache and serves only the owning authenticated
  session's account. Regression inserts an unrelated full snapshot between
  caching and fetching the real peer and still retrieves the correct data.
  Failed run-15 recordings were stopped and deleted.

## Passing admission trial and remaining emulator stall

Run 16 (peer-cache correction, both PPUs LLVM, no tracing) selected within 6 ms:
20:27:40.735/.741 UTC, with the shared deadline at 20:28:40.735. Host is client 2
(.12), guest client 1 (.11). Peer C0c now receives public account/character pages:
frames 1222/1225 and 1230/1233, with correct opposite-account keys. Both ships
render in fly-in. Guest private join is 20:28:46.214, public 20:29:08.498. Both
spawned in Rocketyard, both displayed the other named avatar, and backward
movement, camera turns, jumps and firing were driven by controller. No new ELF
patches, memory pokes or forced native-state transitions were used.

Durable evidence: `captures/rpcs3/20260914-strike-pair/verification.json`, paired
2/3 and mutual-visibility screenshots, controller inputs and native replication
views. The executable and patch-manifest provenance are in that verification.
The local video `.d1/runlogs/strike-pair-live-20260914/strike-2-of-3-demo.mp4`
combines a three-second matchmaking still and both simultaneous 180-second
fly-in/world recordings. It is edited and silent; screenshots remain tracked,
video/full packet traces remain ignored. Source videos are on A7950X under
`/dev/shm/d1-tower-pair-20260913/client{1,2}/run16-world.mp4`.

**Later limitation:** client 1 froze its rendered frame and stopped BAP traffic
near 20:33:04 UTC (over three minutes after world insertion). Client 2 continued
rendering, input and BAP keepalives. RPCS3 client 1 logged a burst of RSX illegal
fragment-opcode rejections at elapsed 7:53; a reduced excerpt is
`progress_logs/evidence/20260914-strike-pair-live/late-rsx-stall.txt`.
This is not a diagnosed/fixed root cause. A late read-only RSP PC snapshot is
local `run16-stall-threads.txt`; it introduced no breakpoints or memory writes,
and detached before cleanup. The additional 45-second recording contained a
frozen guest view and was deleted; it is excluded from the demo. Do not claim
indefinite stability or full strike completion. This limit does not erase the
preceding native two-player search, insertion and mutual movement evidence.

Validation on the final functional code: `go test -p 2 ./...`, staticcheck
v0.8.1, and focused Strike/Tower/PublicPeer race tests passed. The temporary
trace-decoder test was removed. Both test RPCS3 processes and only the isolated
strike server were stopped; original `config.pre-strike-pair-live.yml` configs
were restored. The pre-existing Tower server was not stopped or changed.
