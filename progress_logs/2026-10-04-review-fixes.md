# October 4 review repairs

Repair plan for `code-review-2026-10-04.md`. Existing research/name changes in the working tree are preserved. No commit or push requested. This log records completed steps by addendum; unchecked work is pending.

## Plan and acceptance checklist

- [x] Transport (WIRE-01..04): atomically reindex rekeyed sessions; parse public-key DER lengths without truncating coordinates; reject unknown security IDs before allocating handshake work; remove unconditional packet dumps. Verify routing before/after rekey, cleanup, malformed/valid keys and rejected identity admission.
- [x] Connection lifetime (BC-01, BC-05, ROOT-01/BC-04): bound login frames and concurrent unauthenticated work; cancel/close recipients before queue retirement; make queue/receipt waits observe recipient lifetime and bound writes; retire per-connection trace descriptors. Exercise cancellation and stalled subscriber behavior with real or bounded connections.
- [x] Durable mutation boundaries (API-01..08, PERSIST-01..04): drain HTTP shutdown, bound bodies, avoid sessions for stateless auth routes; return committed mutation outcomes separately from delivery status; update nested flags transactionally; preserve unknown JSON numbers; validate imported XP baseline; reconcile or reject item relocation; enforce scoped reward access. Test failures/retries and concurrent independent changes.
- [x] Live investment (BC-02, BC-06, ST-05): separate installation from live updates; don't reinitialize participation on progress; make weapon delivery retryable after idempotent grant; replace captured first-weapon key assumptions with owned item identity.
- [x] World retention (BC-03, W-01..02): retain bounded current state instead of update history; validate authored sensor ownership before mutation; retire obsolete peer descriptors and foreign subscription bookkeeping.
- [x] Common decoding and transitions (ST-01..03, W-03..04, CP-02): use shared structural C06 decoding; use actual activity population for checkpoint eligibility; reconcile Tower crossing membership/current/sensor publication; retain delivered door authority through refresh. Test legal optional fields, batching, stale/foreign identity, crossings and reset snapshots.
- [x] Qualified mission lifecycle (CP-01, ST-04..06): apply proven independent clock/reference semantics; examine death interruption and replacement-primary completion, implementing state-owned recovery with evidence rather than timing patches.
- [x] Cleanup: remove test-only alternative codecs/facades and tests which only preserve them, unread flags and captured diagnostic comparisons; share equipment/reference/sequence codecs where policy permits; mark stale implementation guidance historical and update current notes.
- [x] Static validation: formatting, focused behavioral tests, full Go suite, pinned staticcheck, race checks, PostgreSQL and affected browser/model checks; verify no serving capture dependencies introduced.
- [x] Dynamic validation: final source snapshot and isolated disposable trials using custom RPCS3, PPU/SPU LLVM, deterministic menu flows and the prescribed visual driver. Cover authentication/orbit/inventory, Tower travel (shared crossing where possible), story combat/interactions/results, and strike checkpoint/re-entry. Correlate screenshots with traces/state, preserve compact durable evidence, tear down owned processes/assists. Report exact achieved coverage, not an aggregate claim from a driver's completion message.

Research-only unknown endpoint consumers and unsupported general cooperative gameplay require evidence before changing policy; no arbitrary replacement values are planned.

## Implementation addendum — October 4

Transport now validates the DER envelope before discarding padding, atomically reindexes accepted tags, rejects unrecognized security IDs before admission work, and avoids unconditional packet dumps. Native crypto has one implementation; the test initiator constructor/retry pump lives in test source. Authentication frames/concurrency and connection writes are bounded. Recipient cancellation releases queue/receipt waits; connection trace files retire with their connections and tracing is opt-in by default. HTTP servers have finite timeouts and shutdown fallback.

API/persistence repairs cover committed mutation versus delivery outcomes, stateless route session behavior, transaction-owned flags, unknown JSON numeric preservation, import XP baselines, regrant equipment/reference reconciliation, reward account scoping, DSN parsing and metrics routing. Focused suites, race checks and pinned staticcheck passed in the delegated lane. Race validation additionally found initial SQLite WAL contention; a bounded initialization-only retry passed ten race repetitions.

Live investment projection no longer initializes participation. Peer resources retain merged current sparse state rather than update history. Equipment and selected-reference parsing share implementations. Removed unused byte-writer facades, capture-specific classifiers, unread generated flags, alternative crypto algorithms and synthetic non-retail SignOn construction; marked the old implementation plan historical.

Checkpoint operations retain reset and transition clocks independently and preserve the transition reference byte. Shared typed codecs replace those handwritten serializers. The checkpoint's typed hangar-door override now becomes retained scene authority; a reset/reinitialization regression verifies it survives delivery and repeated refresh. Existing identity, phase, release and purge guards remain.

Story adapters accept the complete structurally valid C06 header domain; Guardian object feedback is found through the common batched decoder. Guardian weapon identity uses owned item kind/hash rather than the captured Fatebringer key. Its admitted core retains publication work until inventory and the acquired effect succeed. A failure/retry test also exposed the fixed slot93 collision: the grant now uses normal membership allocation. Results deadlines derive from the durable award receipt and rearm for replacement owners of the same activity; timer generations prevent an old callback clearing the replacement's latch. Warmind infiltration observations now retain sequence watermarks through death while requiring fresh post-respawn witnesses for unfinished squads and preserving earned clears.

Focused behavior tests pass for these changes. Tower work, obsolete mission implementation cleanup, final full checks and native validation are still pending; no end-to-end success is claimed yet.


## World and validation preparation addendum — October 4

W-01..04 and ST-03 are implemented. Tower observations authorize and stage the
whole structural batch before mutation. Public descriptor history is bounded
by live streams' Current/Requested references. Shared crossings reconcile room
membership and each client's delivered scene, honor source release/purge, and
publish destination state only after a successful write. Tests cover host and
guest crossings, both purge orders, failure/retry, authorization and variable
player arrays. Actual solo strike eligibility no longer depends on the server's
shared-Tower option. Existing participant/owner checks remain.

Integrated BAP/STUN/SignOn tests pass. Broad BAP/STUN/stunwire race checks pass
(BAP199.607s), supplementing the API/persistence race checks. The final cleanup
lane is removing shadow mission builders and retargeting useful fixture tests;
exact-source full validation will follow those edits.

Prepared isolated remote PostgreSQL17 on loopback15440 and disposable Tower DB
from the previously accepted shared-Tower trial. The original DB and six
server/client binary/config/startup baselines are preserved. Both client profiles
specify PPU/SPU LLVM and the dedicated172.29.26 server network. No emulator or
game server has started for this repair trial yet.

## Final-suite and native trial addendum — October 4

The mission cleanup removed shadow Restoration/Guardian/Devils’ Lair builders,
shared scene/waypoint policy, and moved independent fixture-only decoders to
test source. Behavior fixtures now exercise live command generation rather
than obsolete alternatives. Final BAP/game race checks passed (198.969s/58.793s).

The first complete Go run found two API import fixtures missing the now-required
explicit character XP baseline. Their inputs were corrected without weakening
validation. The 1,316-file candidate manifest
`37e16b540932f42c4da9ea49af6718bf7cbbaf1a3b5370391fe3655d9c94115c`
then passed pinned staticcheck0.8.1, full SQLite and PostgreSQL17 Go suites,
Python tests, inventory model tests, disposable-auth/game browser flow, and
both Linux production builds. A final independent audit found small remaining
duplicate ownership/purge serializers; their cleanup and repeat applicable
validation are pending.

The dedicated Tower trial uses normal signed RPCN authentication, the existing
custom RPCS3 build and tracked 1.24 SignOn/manifest ELF patch provenance.
Client1 reached populated Orbit, playable Tower and the equipment screen.
Client2 setup and shared crossings are in progress. No gameplay pass is claimed
for combat/checkpoints/results yet. Full source/build/trial manifests and bulk
evidence remain under ignored review-fixes-20261004 run directories pending
compact durable packaging.

## Finished source snapshot — October 4

The independent repair audit found every serious review finding covered. It
removed the last duplicate S05 framing/ownership/purge paths and empty branch,
preserving opaque-filter versus initializer validation policy with a focused
regression. Full BAP, focused race (7.339s) and pinned staticcheck passed.

Final source manifest: `913125ba0b980be9fb96b8221e23f65e910c6395316a6159e8aa4b234e4001e5`
(1,316 files,789 Go files; every remote file and the exact Go source set verified).
Linux server: `6d82af2104201e3da5b3f0fbc3f32e51e02ab3e16587a78711d24a60a2e15e68`.
Linux auth: `eaf6acf177d0284edf109861076c3162c498d0cba2e609616a1f835651b75202`.
All final Go files are formatted. Full SQLite/PostgreSQL17 Go tests,
staticcheck0.8.1, Python tests, inventory model tests and the inventory browser
integration pass. The browser rerun initially refused an existing output
directory; a new output directory passed, with no code change. Both final
production binaries build.

Native Tower trial restarted on that final binary, preserving the disposable
DB and original baseline. The first guest setup had an OCR artifact read
interrupted by a concurrent supervisor screenshot; subsequent inspection uses
the active controller's saved images. Slow-emulator menu timing also missed the
host character card; inspection established the cursor location, one bounded
ordinary correction highlighted it, and Cross selected it. Neither issue
changed server policy or bypassed gameplay.


## Native shared-crossing corrections — October 4

The first complete two-client trial confirmed mutual visible avatars, but exposed
two additional defects. A guest could load Hangar while map2 simulation still
belonged to the host in Plaza; Amanda was absent at the verified inspection
position. The same host position rendered Amanda. On the subsequent host
crossing, the guest asserted in native `incorrect epoch sequence`: its first
received S18 was epoch2 after missing the private claimant’s epoch1.

Read-only Ghidra and independent disassembly recover the distinction: S17
consumer0x8e674c accepts current or next epoch; S18 consumer0x8e6c84 requires
exactly next. S2a dispatch0x92f034 invokes0x8e5738, advancing exactly one epoch
and clearing epoch flags without assigning or purging entities. Broadcasting
S17 claims would incorrectly assign entities to other clients.

The repair introduces one room-owned per-map simulator ledger, revokes prior
authority before granting a loaded resident, and keeps domain authority on the
world host. A room-owned entity epoch now advances nonclaiming peers with S2a
before a private S17; each shared S18 then uses the next epoch consistently.
Independent native-rule tests cover interleaved claims, fragments, purges and
byte wrap. Full BAP, focused race and pinned staticcheck pass. Candidate source
manifest2d2c0dba60c01c7ec5f10b032e0a42579cf5c7eeba4e80eb7873874fc5f1f2e9
produces Linux server74d83ecd2b3e8b7ea511c65d5e93332361197b4ef2eb131198557cb9190bf6df.
Native repair acceptance is pending; the failed trial remains preserved.


The pre-boot failure-path audit additionally found that initiating cancellation
could abort epoch fanout after reserving its room counter, and host promotion
could overwrite a survivor’s delivered epoch with the departing host’s value.
Epoch publication now completes with bounded receipt-owned delivery, retires
ambiguous recipients and continues other recipients; only successful receipts
advance peer state. The stale promotion assignment is removed. Tests cover
cancellation between recipients, write failure/promotion, subsequent exact-next
epoch and nonzero late joins/rejoins. Full BAP14.672s, focused race6.044s and
pinned staticcheck pass. Source8400d672a6704ad09451eecd962812edd06830ca3c964660d12979f03064bd22
and Linux server39383f48986fc952b6a437d1189fa0a7f226281af222a5559c47aea21f190fd2
are the new native candidate. Full SQLite/PostgreSQL Go suites and staticcheck
also pass for this exact exported source; unchanged Python/UI checks remain
covered by the immediately preceding candidate.


The repaired candidate admitted both clients and rendered the named host on
the guest. Before either crossing, the guest stopped transmitting while PINE
still reported running. The route harness rejected its stale traffic before
any guarded relocation. A read-only debugger snapshot found job thread1000008
at00616654, waiting on the word referenced by01add068:33e58004 retainedeeeeeeee.
This matches an earlier GPU-fence wait recorded in the September13 shared-Tower
log; root cause remains unproven. The immediate BAP history contained only
clock updates, with no scene/epoch publication. The native snapshot, clean
debugger detach and failed trial are preserved. Only the guest was restarted;
host/server remained active with ordinary owner-checked movement. No fence
write, new client patch or server workaround was introduced.

An independent room verifier uses typed wire decoders but separate native
epoch/resident-ownership rules. On the earlier failed candidate it detects
the missing Hangar simulator, skipped S18 epochs and source-generation drift.
The repaired pre-crossing baseline has no such violations. Shared crossing
acceptance remains pending; the existing solo oracle is deliberately unchanged.


## Early reservation release correction — October 4

The stalled guest’s rejoin exposed an ordering defect. Host C0d frame1016
(generation1/revision17) arrived while that guest’s BAP transport remained
connected. Old code ignored it; after TCP departure, membership retained the
reserved bit waiting for a release the host had already sent. The returning
client correctly failed strict C03 identity matching against the stale slot.

Native00274154, helpers0013db80/00012904 and read-only Ghidra confirm C0d’s
first words are membership generation/revision. The server now retains a
validated early release bound to its exact reservation/admission, without
evicting an active stream. After departure it publishes separate invalidation,
authority-reset query and reusable-slot release. Fresh admission/reservation
invalidates stale work. Duplicate and stale/future/generation-mismatched
releases cannot clear a replacement. Strict join matching is unchanged.

Focused tests, full BAP15.416s, Tower/shared/epoch race6.980s, pinned staticcheck
and diff checks pass. Source manifestd4bd58ac7ca3fcb90c7918d90cd19db1f9a699481c4045c45da62151229ce9e1
builds Linux server4da57a2d498976b5b59129f4dc8193fb7cb00294211a3b3dbaeb512af16db996;
final full Go validation and native Tower retry are pending.

During that isolated Tower repair, the independent Guardian trial runs on
source8400d672/server39383f48 against a normal BAP-created level1 character
with no primary weapon. This source differs only in subsequent shared-Tower
reservation handling. Its guarded travel and bounded player-only vitality
assistance are disclosed; interactions and combat must use actual controls.
No claim is made that this is a native test of the later reservation change.

## Exact-source checks and Guardian failure — October 4

The d4bd58ac reservation candidate passed the complete SQLite and PostgreSQL17
Go suites, staticcheck0.8.1 and both production builds. Every exported file hash,
Go source membership and formatting were verified. The unchanged Python/UI
checks retain their preceding successful provenance.

Guardian's fresh level1 character acquired, equipped and actually fired the
new owned Khvostov (6dc0510af45e9055); no captured Fatebringer identity was used.
Measured travel required ordinary extra walking at the Divide boundary and
central trigger, as the earlier trial P also did. Original assertions remained.
One unassisted Divide Vandal death and normal Square respawn retained the rifle.
Dock13's boss trigger and enemy population appeared. The continuous Luna
fast/low conversation performed actual rifle/melee inputs with bounded player
vitality assistance; no enemy/progression/sensor writes occurred.

This is a FAILED completion trial. Both actual deaths used a606 report with
terminal1662 and2185 instead of the classifier's required2184. The server
therefore missed the deaths; final-room death cleanup made all five groups
appear cleared after one credited kill. The playable-camera guard stopped the
driver and assistance. No natural departure retirement or mission completion
was accepted. Preserved frames2341/3557, typed native layout analysis and the
persisted false-clear state drive a structural victim-identity repair; adding
another unexplained tag exception is not the plan. The failed DB/trace remain
ignored pending minimal nonsecret evidence extraction. RPCS3 was stopped.

While that combat repair is researched, the isolated final reservation candidate
runs a new two-client Tower trial. Its source is pinned independently of the
subsequent combat changes.

## Structural combat attribution repair — October 4

The failed Guardian trial on source8400d672/server39383f48 supplied a concrete
counterexample to the old death predicate. Visually confirmed deaths at
frames2341 and3557 contain606/1484/1662/2185, not2184. Each uniquely decodes as
80803021 (1531 wire bits plus five zero padding bits): the victim's native+14
is character2000000010f35fc8 and the attacker's is zero. The actual melee kill3524
has the owned character in the attacker instead. The unrelated606/1165 report970
has neither actor matching the subject. Ignoring death3557 let subsequent Dock
teardown mark the remaining groups cleared; this trial is not a completion pass.

`combat_incident.go` now represents and parses the native shared context,
actor identities, contributor records and both candidate tails. Native offsets
name unresolved fields. Array bounds and final padding are validated. A report
matching both tails preserves both candidates; ownership uses their identical
shared prefix, so no ambiguous tail is selected or interpreted as policy.
Mission/Patrol classification shares this decoder. Terminal1662 requires an
owned victim;1484/1893 without1662 requires an owned attacker. Patrol retains its
additional3044 kill-category rule. Actual admitted character ownership remains
checked by the callers. The size gates and short-fall special case are gone.

Read-only Ghidra1.24 inspection reconfirmed the context-dependent type35 decoder
at00e45664..00e456cc using the existing `ReadWorkaroundEvidence.java` script and
project SHA256c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8.
No new producer/event registration names were recovered. The u64 interpretation
is restricted to this player-identity context. Attacker/victim semantics and
terminal1662 are grounded in the independent native-descriptor corpus plus the
visually observed deaths;2184/2185's distinction remains unresolved.

Validation:

- An independent Python ELF-descriptor audit and one-off Go comparison agree
  on all689 retail reports' compatible schemas and subject/actor identities,
  including the single ambiguous report. Temporary package tests were removed.
- Durable focused fixtures cover both layouts, ambiguity, both actual deaths,
  a real melee kill and an unrelated606 report; truncation, extra bytes, wrong
  subject and unsupported arguments do not earn credit.
- Two independent native Guardian lifecycle fixtures run through the serving
  input handler. Death followed by actual sensed cleanup retains dock_combat
  and interruption, with one kill/one death and no ship-ready publication.
  Existing runtime tests require fresh witnesses after respawn.
- Full BAP/game tests pass; pinned staticcheckv0.8.1 and diff checks pass.
  Two fabricated zero-filled bounty-test payloads were removed in favor of the
  independent actor fixtures and genuine misadventure fixture.

Minimal evidence is under `v2/internal/bap/testdata/combat-actor-reports.json`
and `guardian-death-20261004.json`; the latter preserves the source trace hash
and only the relevant active/kill/death/cleanup bodies, without service tokens.
Full live trace, scratch decodes and one-off tooling remain ignored. No emulator
or server was controlled by this repair subagent. The parent owns native retest.

The combat attribution candidate is frozen as source manifest
`e338af625be199e04e6c70f74e2e74c10126819423360cc0068f4566a1dc89bc`
(1325 files,796 formatted Go files), Linux server
`859858274ded4c2a7b70c351aad81621cf1d7e33d01aedfec3ad0e1af9d5c4f6`.
Every remote source hash/fileset verified; complete SQLite/PostgreSQL17 suites,
pinned staticcheck and both production builds pass. The first export preceded
two old bounty fixture corrections and failed those two tests; its failure is
preserved. The final export includes actual independent actor fixtures and
passes without weakening attribution. Native combat retesting is pending.

## October4 addendum: shared Tower crossing acceptance

The reservation candidate (source manifest `d4bd58ac7ca3fcb90c7918d90cd19db1f9a699481c4045c45da62151229ce9e1`, server `4da57a2d498976b5b59129f4dc8193fb7cb00294211a3b3dbaeb512af16db996`) completed both two-client Plaza24/Hangar16 roundtrips. Host connection1 and guest connection3 each crossed while the other stayed in Plaza. Every leg reached state2 and at least 60 seconds of loaded dwell; Amanda and Rahool models/names were directly visible. Both clients then rendered one another with names. Client patch provenance remains `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`; no new patch was introduced. Guarded player relocations assisted measured boundary/inspection travel, with ordinary controller input crossing the boundaries.

Durable receipts, exact candidate manifest/checks, six screenshots, driver summaries and independent offline verifier are under [shared crossing evidence](../captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/README.md), with [proof](../captures/rpcs3/analysis/20261004-review-repairs/shared-crossing/proof.json). The 141-row repaired extract passes seven loaded-scene checks, four private claims, and native epoch sequencing through epoch7 on both streams. The 131-row negative control retains two absent resident-simulator failures, two skipped-epoch failures, and one ownership-generation disagreement. Full and compact repaired reports agree except input/provenance. Extraction structurally removes routing service tokens and excludes authentication/main traffic; no permanent serving test was added for this offline oracle.

The original solo protocol oracle still reports unverified because its same-stream purge/source-reacquisition assumptions do not apply to shared rooms; those assertions were not weakened. Guest returned-Rahool OCR also remains false, while the retained screenshot directly establishes the model and Master Rahool/Cryptarch label. Existing RPCS3 rendering artifacts are visible; this is bounded gameplay/network acceptance, not graphics correctness. Later combat changes were not running in this Tower trial.

The crossing trace was frozen before a separate UDP-fault/departure/rejoin trial. Its outcome will be recorded separately; it does not alter the scope of the completed crossing proof.

## October4 addendum: deferred early C0d and rejoin acceptance

The same Tower candidate completed the repaired reservation lifecycle, documented in [early-release/rejoin proof](../captures/rpcs3/analysis/20261004-review-repairs/reservation-rejoin/proof.json) and its [reproducible wire chronology](../captures/rpcs3/analysis/20261004-review-repairs/reservation-rejoin/README.md). Host connection1 survived throughout; original guest3 was replaced by guest5 at entity epoch10, reached Plaza state2, and both clients visibly rendered the other's named avatar. This trial used the client patch manifest `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json` and the Tower source/binary pinned in the preceding addendum, not the later combat candidate.

The planned one-way guest-netns UDP3074 fault dropped one 1182-byte packet and immediately encountered RPCS3's `get_last_error(native_error=1): Unknown/illegal socket error`. The client paused; the bounded script aborted and removed its unique nft table, preserving the existing NAT table. The independent 75-second cleanup also confirmed the temporary table absent. Therefore the stronger planned requirement of fresh guest BAP after host C0d was not met, and the failed script result remains preserved. No broader fault or serving-code workaround was introduced.

After cleanup, host C0d2650 arrived with generation1/revision36 while the paused guest's main/activity TCP sockets remained established. Typed S0b2656/2659 still carried connected3/reserved3 and the exact admitted identity. Following standard guest stop, S0b2906 invalidated the guest with connected1/reserved3; S1b2910 queried authority; S0b2911 separately cleared the reservation to1/1 and zeroed the slot. No second C0d was needed. New C0c3315/S0b3316 reserved the same hardware with a new native session identity, and C033345/S043346 admitted it at epoch10. The complete 187-row transformed extract passes the independent shared-room wire checks; full-original and compact reports agree apart from input/provenance.

Guest-side visual confirmation passed. The first host-side automated camera search was blocked/incomplete, with the guest hidden behind the vault kiosk. Ordinary camera turns and movement around the kiosk then directly exposed the full named guest; both positive images and the original incomplete-search receipt are retained. No entity, sensor, epoch or admission state was modified to obtain visibility. The proof is bounded to the observed deferred-release/rejoin path, not graceful packet-loss handling or arbitrary party recovery.

## October 4 addendum: native Guardian death/recovery/completion

The final combat candidate, source manifest `e338af625be199e04e6c70f74e2e74c10126819423360cc0068f4566a1dc89bc`
and server `859858274ded4c2a7b70c351aad81621cf1d7e33d01aedfec3ad0e1af9d5c4f6`,
passed a continuous Guardian run on a3950x with the custom RPCS3 LLVM PPU/SPU
build and signed RPCN authentication. The existing client patch provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No serving source changed during this trial.

Actual enemy death2454 used606/1484/1662/2185 and independently decoded as
80803021,1499 bits plus five zero padding bits, with the owned character in the
victim. Persisted death preceded cleanup. Revision175 retained dock_combat,
interruption and zero cleared groups despite their state2 teardown. Ordinary
Square respawn2622 cleared interruption without crediting stale observations.
All five groups then supplied fresh active4 witnesses, followed by nine actual
controller kills and their real clears. Final kill5059/clear5062 legitimately
advanced to ship. Departure movie29 started5129 and retired5240; revision863
became postgame. Visible results and persisted state agree: nine kills, five
precision, one death, eight primary kills. Nine new kill receipts and one
mission-complete receipt exist, and the old Khvostov remains the same single
item with unchanged creation/update timestamps. The Arcadia ship was awarded.

Ordinary Continue led to City selection5289. Both City movies started and
retired, followed by automatic Tower selection5500 and Current24/frame5571.
The arrival helper observed an actor and60.44 seconds of fresh Tower traffic;
ordinary forward movement then changed the actor position and visible scene.
C15 reported Current24/state0, later requested0/state1. No unobserved C15state2
is claimed. Both emulator/server were stopped before the next isolated trial.

Travel used measured guarded relocation and ordinary boundary/trigger input.
Player-only100x vitality/refresh was bounded and restored before deliberate
death, with fresh owner guards after respawn. Luna fast/low used one combat
conversation but exhausted its306-second budget after one kill. The supervisor
completed combat using guarded camera aiming at observed enemies and real
fire/melee; target disappearance or a guard exit was never treated as a kill.
No enemy health, sensors, counters or progression was written. Player helpers
expired, were explicitly stopped, or stopped on the final cinematic ownership
guard. City skip/Continue inputs used normal controls. Existing RPCS3 rendering
artifacts remain outside this acceptance scope.

[Durable Guardian evidence](../captures/rpcs3/analysis/20261004-review-repairs/guardian-combat/README.md)
contains40 token-zeroed wire rows, independent native decode results, selected
read-only DB revisions/events/receipts, five images, and the arrival receipt.
Full and compact selected native decodes agree with zero failures; one-off
behavior checks verified death/cleanup, stale-respawn rejection, fresh witnesses,
credit/receipt counts and rifle identity. No permanent acceptance test was added.
The earlier false-clear run remains an explicit negative control; it is not
retroactively counted as a pass. This proves this character's Guardian lifecycle,
not all missions, cooperative combat, or generic checkpoint recovery.

## October 4 addendum: solo Lair checkpoint with shared Tower enabled

The unchanged final e338af62 source/85985827 server completed a native Refinery
checkpoint trial with `-shared-tower` explicitly enabled. Prepared historical
Titan fixture38deaaad was retained; only its current signed RPCN binding changed.
The custom LLVM PPU/SPU emulator used the existing patch manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Normal Director admission created instance4760db2ed4deda770f8195de76badc08.

Actual Ghost input advanced wave1a. An early Luna kill claim had no owned
combat report or DB credit and was rejected. Supervised guarded aiming and real
rifle fire then produced kill1354, one primary and one precision. Owned player
assistance stopped and exact65/65/85/85 limits were restored at1791133759.195.
Enemy death1439 followed at3773.165. Screenshots04/06/08 show0:03, The Darkness
Consumed You / Restarting From Last Checkpoint, and playable Refinery entry.
No respawn controller input or ordinary respawn incident occurred.

Independent ELF decoding consumes all C15 fields. Coalesced Extra2/Goal2 at1464
retains start ticks9163 and reference byte1; Goal3→0 completes before Extra3→4→0.
The equal tick values here do not replace separate unequal-clock static/retail
coverage. C20/C19 source19 and S18 accompany withdrawal/reacquisition; Current152
arrives1476. Persisted checkpoint retry252 changes epoch1→2, retains1kill/
1primary/1precision/1death, and leaves barrier with pending[]. Player owner
1945862856 becomes1727758410 with original limits. A second real Ghost at287
then creates ten fresh enemy owners, disjoint from the pre-death ten; an
intermediate read showed both groups empty, and the final screenshot shows
attacking enemies. No enemy, sensor, counter or progression state was written.

A second real death2236 occurred during final observation/teardown. Wire/DB show
another automatic reset and final epoch3 with two deaths. Only the first full
visual countdown/recovered-player cycle and subsequent fresh-enemy check are
claimed. The emulator/server were stopped for the next isolated trial.

[Durable Lair evidence](../captures/rpcs3/analysis/20261004-review-repairs/lair-checkpoint/README.md)
contains22 token-zeroed rows, independent complete native combat/C06/C15 results,
separately scoped authority/mask chronology, selected DB revisions/events,
owner/assist receipts, five images and the exact start/preflight. Full/compact
results agree with zero failures. This closes the shared-Tower gate regression
for solo Refinery; it does not repeat the full strike, Blast/Lair checkpoint
variants, or recover a multiplayer all-dead policy.

## October 4 addendum: native Warmind interruption and earned-door retention

Final source manifest `e338af625be199e04e6c70f74e2e74c10126819423360cc0068f4566a1dc89bc`
and server `859858274ded4c2a7b70c351aad81621cf1d7e33d01aedfec3ad0e1af9d5c4f6`
passed the bounded Warmind infiltration check on a3950x. Existing client patch:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The fresh normal-Restart instance was `warmind-7f0e0203b629df45fe895e39095f2d8c`;
the old fixture's pre-Restart launch snapshot was explicitly excluded.

Actual rifle kills 2845/3059/3179 produced 3 primary kills. Squad 11's witnessed 4→2
earned the door at sequence 34. With room02 unfinished, actual owned death 3418
made both groups inactive; cleanup 2 and subsequent stale 2 after normal
respawn 3569 did not count as clears or reinforcement. Fresh 4/3 witnesses on
return produced revision 166 active/uncleared groups. A second actual melee death
3759 occurred during observation, followed by another ordinary respawn 3920 and
fresh active witnesses. Final revision 219 retained the opened door, groups 13/15
active 4/3 at sequences 82/42, both uncleared, reinforcement false, stats 3 kills /
3 primary /0 precision /2 deaths, and pending effects empty. Final screenshot
independently shows a live Vandal attacking after recovery. Existing NPC owners
persisted across ordinary respawn, as expected; no checkpoint recreation claim.

Independent ELF-descriptor decoding had no failures on the frozen full trace.
Thirty token-zeroed native rows, selected read-only DB evidence, original-limit
restore receipts, and two screenshots are retained in the compact
[Warmind package](../captures/rpcs3/analysis/20261004-review-repairs/warmind-interruption/README.md).
One-off full/compact decode and progression/interruption assertions passed.
Guarded travel and bounded player-only vitality were used; original limits were
restored before real death and after the final protected visual recovery.
Actual controller attacks/respawns drove gameplay; no enemy health, mission
sensors, counters or progression edits. The independent watcher was stopped.
This is an interruption regression pass, not a full Warmind replay or a newly
recovered retail mission scheduling graph.


## October 4 closure: validation and environment restoration

The original serious review findings and identified obsolete implementations
are repaired. Native testing additionally exposed Tower sensor ownership,
entity-epoch delivery, reservation-release ordering and combat actor-attribution
defects; their general fixes and negative controls are recorded above.

The final serving source remains exactly manifest `e338af62…` / server
`85985827…`: all 1,325 manifest entries were rechecked after native acceptance,
and all 796 Go files pass formatting. Complete SQLite and PostgreSQL 17 Go
suites, pinned staticcheck and both production builds passed on that candidate.
Tools/UI checks passed on byte-identical tools, UI and dependency files; the
retained manifest comparison identifies only subsequent BAP implementation/test
and combat-fixture changes. Final diff and evidence-link/JSON checks pass.

[The evidence index](../captures/rpcs3/analysis/20261004-review-repairs/README.md)
collects scoped Tower crossing/rejoin, continuous Guardian completion/arrival,
Lair checkpoint retry and Warmind interruption/re-entry results. Tower's pinned
candidate predates the combat-only repair; later mission trials use the final
candidate. The UDP-fault emulator pause and other explicit coverage limits are
preserved, not represented as successful broader tests.

Owned trial RPCS3 processes and all three trial containers are stopped. The
original server binary, start script, both client configurations/launch scripts
and 533 tools were restored and hash-verified. The owned temporary PostgreSQL
container and its anonymous volume were removed. All owned drivers, assistance,
trace mirrors and independent observers have stopped; unrelated workloads were
left untouched. The cleanup receipt is linked from the evidence index. Existing
research edits remain preserved. No commit or push was requested or performed.
