# Remaining review cleanup — September 27, 2026

Starting revision: `a0a5019`. User authorized the remaining work identified by
the reconciliation of `2026-09-26-server-review-remaining-issues.md`.
The original review and earlier progress logs remain historical records.

## Ordered work checklist

- [x] Correct small defects: schema absent-count handling, talent zero-count
  guard, accurately named legacy FNV, postmaster action contract, and dead HTTP
  truncation logging. Preserve demonstrated wire behavior.
- [x] Enforce account scope at Store boundaries, review all Sandbox-reachable
  reads/writes, and remove read-time account creation/profile mutation.
- [x] Replace live bdDTLS research guessing with the proven strict decoder;
  validate independent captured packets and negative authentication cases.
- [x] Resolve handshake constants and timing from protocol evidence, replace
  synthetic open replies, and distinguish implemented transport from unsupported
  application replication. Investigate before assigning unknown field meanings.
- [x] Replace release debounce/checkpoint timing with demonstrated lifecycle
  conditions; investigate reconstructed mission gates without inventing retail
  policy or expanding acceptance claims.
- [x] Introduce versioned, transactional database migrations and shared
  persistence mechanics where appropriate; cover legacy SQLite/PostgreSQL,
  repeat/concurrent startup, rollback, and timestamp compatibility.
- [x] Consolidate duplicate routing, URL validation, random tokens, immutable
  catalog loading, bucket layout and configuration defaults.
- [x] Centralize investment capacities/progression/history encodings and named
  starter-loadout selection; investigate limited quest/bounty mappings and
  Warmind constants against authored definitions.
- [x] Clean up remaining SignOn constants/defaults/diagnostics and duplicated
  token material; keep offline compatibility decoding distinct from serving.
- [x] Retire obsolete flags/tools/dead code, fix changelog checkout support,
  and add the general tooling tests to CI. Re-run reachability instead of using
  the old unreachable-function count.
- [x] Update current notes and evidence, run applicable full exact-source
  checks and bounded native-client acceptance for the changed transport/release
  behavior, inspect final diff and leave owned runtimes/helpers stopped.

Root coordinates and reviews. At most one repository delegate works at once.
Each assignment is bounded; dependent stages use the previous stage's exact
checked source. Tests should exercise behavior, independent fixtures and failure
boundaries rather than restate implementations. Retain no bulk golden payload
tests. Use tracked captures and read-only Ghidra when protocol meaning needs RE.
Do not turn unknown retail behavior into unexplained timing/constants or claim
full gameplay equivalence from static checks.

Local disk has approximately 182 MiB free. Builds, databases and bulk evidence
belong on owned remote workspaces; do not remove unrelated artifacts or alter
host binfmt registrations. Runtime tests, when justified by changed behavior,
use the custom RPCS3 via tools/rpcs3ctl.py and its skill; no new client force
patches, enemy-health writes or artificial completion. No commit/push is
requested for this stage.

## First implementation lane

The sole active delegate is offline_admission_parity, assigned the small-defect
and account-boundary groups. Initial schema inspection found all 39 exported
counted-array descriptors have an immediately preceding required scalar. The
absent-count hazard is latent for this catalog; stateless encoding should reject
an unavailable immediate count without changing valid optional-array omission
or pretending to know retained client memory.

The Store audit also identified unscoped Account/APIItemTracked reads and nested
GrantItem.SelectedRef identities that can disagree with the granted item. Debug
events lack owner metadata. Root authorized the narrowly required nullable
owner_account_id column and legacy SQLite/PostgreSQL upgrade within this lane;
the later versioned-migration stage must incorporate it. Scoped access to legacy
ownerless events must fail closed; operator access remains explicitly unscoped.
Behavioral checks must establish cross-account rejection and complete rollback.

## Later-stage review constraints

The PostgreSQL transaction lock currently protects dependent reward/identity
reads and writes across processes. Removing it is not a cosmetic deduplication:
replacement locking must establish equivalent mutation/idempotency guarantees
under concurrent stores. Versioned migrations must adopt existing unversioned
SQLite/PostgreSQL schemas, including the first lane's event-owner column, rather
than merely stamp the present schema as current. Failed and concurrent startup,
legacy account repair, durable identity watermarks and offline copies need
explicit coverage. Keep account/game domain models separate when sharing
connection, binding and migration mechanics.

Native transport evidence already identifies the proven Tiger/Murmur/sequence-IV
derivation in notes/network-observations.md. The current typed peer initiator
implements control request/refusal handling, not full application replication.
Historical visible Venus HUD/refusals are not a successful replication oracle.
Use independent captures/local authenticated traces and native consumers to
replace guessed crypto and synthetic replies; do not call typed framing alone
proof of semantic correctness or replace captured timers with arbitrary new ones.

Existing transport validation to reuse: v2/internal/stun/p2p_capture.go contains
the strict DecodeCapturedP2P implementation. The September 11 hardware capture
authenticated 13,659/13,659 packets across four directions using its private
session key log (notes/ps3-p2p-keylog.md). Durable non-secret continuity evidence
is captures/ps3/analysis/20260913-continuity/. The key logs remain ignored and
must never enter tracked fixtures. This corpus should test strict live decoding
before any new gameplay run; an old note's claim that key logging is still
pending is superseded by its September 13 result.

## First-lane completion and transport handoff

Root reviewed the completed production diff, revised behavioral tests and
2026-09-27-correctness-account-scope.md. All 23 Sandbox-reached Store entry
points were surveyed. Complete SQLite/PostgreSQL17 tests, staticcheck0.8.1,
six focused race packages, formatting and diff checking passed on the exact
1143-file source manifest
e8809129e8d4c2697aface580259030965814e5cc392a9ff672391e681663c97.
Checkout: a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-correctness-account.
The task-owned PostgreSQL container was removed; existing runtime containers
were untouched. Postmaster pull remains deliberately unsupported; the false
code implication and dead branch were removed, not a new transfer feature added.

The first delegate is idle. The next sole delegate owns strict transport crypto
and handshake reconstruction, beginning with the existing offline corpus and
native evidence. No new emulator run is justified until static behavior is
understood and independent packet checks pass.

## Transport audit addendum

The shared outbound CBC encoder also uses zero padding, whereas the native
consumer and independently authenticated corpus require byte-1 padding. The
transport lane will correct both directions together and verify opaque valid
plaintext without shape scoring.

Correction to the private-corpus assumption above: the September 11 key log
was found tracked at captures/ps3/traffic/20260911-214510/d1-p2p-keys.bin.
Preserve it under ignored local storage, verify the move, remove it from the
tracked tree and explicitly ignore its original path. Do not reproduce its
contents or rewrite Git history. Existing history still contains the artifact.

## Remaining-stage acceptance boundaries

Protocol timing changes need a demonstrated state transition or native deadline;
removing a timer merely because it is a constant is insufficient. A compact
captured event sequence should establish release completion and cancellation,
including partial/duplicate release messages and subsequent bubble generations.
Checkpoint retry/backoff is operational policy distinct from a guessed gameplay
delay. If authored client data cannot supply a retail server predicate, state
that limit and preserve only explicitly documented reconstructed policy.

The migration stage must retain first-lane account isolation and key-allocation
atomicity, exercise two Store instances, and cover interruption/rollback and
existing unversioned databases. Domain repair passes should acquire durable
migration versions rather than run unconditionally at startup. Shared mechanics
must not collapse the authentication and game domain models.

Consolidation should include the Sandbox/debug handler boundary: retain shared
operation behavior without relying on path rewriting or JSON key spelling for
authorization. Unsupported cutscene/postmaster features are not promises to
implement new gameplay. Remove misleading metadata or dead dispatch where
appropriate and keep the current API error contract explicit.

Catalog caching must return independent mutable values where callers currently
receive them. Configuration consolidation must preserve intentional zero/empty
values. Historical fixed identities that now exist only in explicit seed data
are distinct from runtime identity reuse. Native two-bit history values and
legacy presence/value flags are separate encodings and require an explicit
conversion, not a single renamed magic integer.

## Strict-codec completion checkpoint

Focused tests and independent live-entry audit passed: all 13,659 hardware
packets decode identically and re-encode byte exactly, including 3,738 complete
block payloads. Source checkpoint ea5c7c39074981ad9d638ba00218f2af159945d261ba1a610729f15ef43ea66f;
details in 2026-09-27-strict-transport-handshake.md. Native MAC excludes the tag,
so live endpoint/tag session routing remains part of validation. Handshake work
is still active; final complete-suite/staticcheck/race checks follow its final
source. The captured 56-byte messages are typed ConnectResponse candidates,
with full field/transaction interpretation still being checked.

Correction during handshake review: the MAC input includes the routing tag at
bytes 2:4. The ambiguously named HMACInputWithoutTag helper excludes the MAC
field itself (bytes 8:16), concatenating packet[:8] and packet[16:]. The earlier
statement about an unauthenticated routing tag was incorrect; the corpus checks
already exercise the correct implementation. Rename the helper and correct
current comments. Endpoint/session ownership tests remain independently useful.

## Handshake implementation review checkpoint

Recovered native fields/state now replace fixed cookies/tags/private scalars,
the seven-byte address tail, capture-spaced dial delays and synthetic
ACK/Open/Ready replies. InitAck +0x08 is the issuer timestamp; the post-cookie
fields contain five tags. CookieEcho embeds the exact InitAck, a 31-byte common
address, security ID and public key. The same common-address bytes appear in
the sender's typed ConnectRequest, confirmed across three hardware echoes.

The stateful server uses a fresh opaque challenge, exact issued-field binding
and native 60-second expiry. Native clients echo the cookie opaquely; this does
not claim to clone the native responder's stateless cookie MAC. Native one-second
Init/Echo retries and bounded counters replace the captured schedule. Epoch
ownership prevents stale initiator loops from sending or closing a restarted
association. Typed ConnectResponse matches both request pairs and sender
address; all four hardware 56-byte examples parse and re-encode exactly.

Compact data-plane/reliable application replication remains unimplemented.
Removing invented ACKs does not claim that feature works. Passive QoS responses
remain supported. Focused real-UDP/control, cancellation, duplicates, crossed
handshake and virtual-time retry tests pass; final complete checks follow the
last timer-edge correction. No gameplay acceptance is claimed for this lane.

## Transport handoff complete

Final source manifest 057b9f6b3469b9810d4cc9ff3d1e6beb8434f3cc952c5e597f48bb1af6cfc79a
(1,147 files) passed full Go, staticcheck0.8.1, focused protocol race, formatting
and diff checks. The final live-entry audit again authenticated/re-encoded all
13,659 hardware packets exactly. Checkout:
a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-strict-transport.
Owned helpers are stopped and temporary tests removed. Native-client dynamic
acceptance has not been performed; this does not block the independent static
and UDP contract checks, and remains explicit rather than implied complete.
Reliable data-plane/world replication is a separate unimplemented feature.

Next sole delegate: authority-release lifecycle/checkpoint timing and review of
reconstructed mission policy. Preserve staged sensor publication and prior
enemy-spawn acceptance; do not replace a timer without establishing its actual
protocol or gameplay role.

## Release/countdown initial findings

Only Tower and the shared private-bubble path retain the duplicate 100ms
debounce. The 0x19 suffix is a biased enum, not a terminator flag; an independent
June16 return transition has 0x20 without 0x19. Therefore waiting for both
messages would deadlock valid travel. Actual abdicate/abandon ownership and
request boundaries are under review before replacing this timer.

The checkpoint four-second deadline matches emitted family34 remaining=40 at
the 100ms sensor clock. It is explicit solo countdown policy, not a discovered
transport readiness delay. Keep that policy separate from retry/backoff; derive
consistent clock/duration values rather than remove a legitimate countdown.

## Release design approved from native evidence

S17 consumer 008e674c processes only set bits and accepts current/current+1
epochs; only a changed epoch rebuilds replication epoch flags. An intervening
S18 purge can advance that live epoch, so later fragments must not reuse a
frozen older epoch. Native 0091f914 sends 0x20 even for an empty mask, then
independently calls 008e8278 for removed resource-map slots; the latter sends
0x19 only when matching entities exist. There is no shared terminator/count.

Approved replacement publishes per-source new claim bits immediately, tracks
accumulated/published deltas for duplicate suppression, and separates membership
withdrawal from entity claims. Only abdication of the explicitly owned current
source withdraws membership, including zero-mask abdication. Standalone/early
abandonment may claim entities without borrowing current membership; subsequent
abdication still withdraws once. Admission fallback without a matching owned
source does not withdraw it. Source entry after leaving, plus account/wire
replacement, establishes the release lifetime; immediate owner reacquisition
during departure does not. Requests lack a generation, so the ordered-stream
boundary is documented rather than claiming arbitrary prior-visit replay can
be distinguished. Implementation/behavioral validation remain in progress.

First focused snapshot e57b129a4663c4a4bf134bf176fd0f98c36ccd47668ab0f0e0439fb30ad39dad
passes both handlers' reordered/duplicate/empty/revisit/write-failure and late
fragment checks. Captured Tower two-lap validation compares the union of
incremental claims against retail's coalesced claim. Publication reserves wire
counters but commits detached release state only after a successful write;
partial write errors close the stream rather than retry an uncertain prefix.

Follow-up review: a purge must not clear pending evidence for every source.
Retain each source's first-claim mask and match purge participation by entity
intersection, with the current handoff naming its source. This is not an
all-bits-complete assertion; native consumption can be local, and readiness also
requires committed Current. Late additional masks do not reopen an acknowledged
scene barrier. Multi-source disjoint/partial purge and epoch-wrap checks are
being added before final validation.

### Corrected empty-abdication interpretation

The preceding provisional statement that an empty abdication withdraws
membership was too broad. Independent Moon neighborhoods show S05 source-map
authority withdrawal with no accompanying S0b membership withdrawal: June16
16:19 connection23 frames86040/86043, and 17:22 frames360/365. Both already
owned map1, including the request that precedes the first client Current.
Membership changes appear later with explicit Current/Requested reports.

Corrected approved model: source-map authority and membership are separate
actions with separate once-only bookkeeping. An owned map may abdicate even
before a matching Current. Empty abdication withdraws that map, preserves
Current, and does not require an entity purge. The existing independently
captured nonempty matching-current handoff retains its membership publication.
Later scene publication reacquires map ownership normally. An empty request
followed by further nonempty contributions must not falsely mark membership
already withdrawn or lose proof of the source's original ownership. Tests and
final source are being corrected against these two independent captures.

## Release/countdown lane complete

Final manifest 3d715faf63d984b434bb3004049ac43ff27f7c2666e9528972959bd1401ab014
(1,148 files) passed full Go, staticcheck0.8.1, formatting/diff and focused
BAP/game races. Checkout: a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-release-lifecycle.
Current source matches the checked snapshot. Final handoff/evidence:
2026-09-27-release-lifecycle-policy.md and
captures/ps3/analysis/20260927-release-lifecycle/.

Low Current.Index bits select authored slices; changing slices within a map
preserves release lifetime. Explicit checkpoint scene rebuild clears it.
Actual strike-control paused-writer tests establish both reset/release orders.
The final route acquires bubbleMu before activity.mu and preserves existing
bubbleMu → resourcePublishMu → activity.mu ordering; no post-write guard is
used as a substitute for queue serialization.

No new gameplay run occurred. Final validation should use short native-client
checks of changed behavior, including Tower out-and-back and Moon initial load,
rather than repeat mission completion or the prior enemy-spawn acceptance.
Transport acceptance must remain distinct from unsupported reliable world
replication. These bounded checks remain in the final-validation group.

Next sole delegate owns versioned migrations/shared persistence. The preceding
source, account isolation, generated protocol behavior and release lifecycle
must remain intact.

## Queued assignment map

After persistence, consolidate the remaining common implementations:
observability/routes.go versus httpcommon; URL validation via fake identity
client credentials in app/accountservice; random/oauthRandom; investment demo
and CustomizationHash JSON parsing; import_references bucket/layout selection;
CLI/app defaults; and the Sandbox/debug dispatch boundary. Preserve independent
mutable catalog return values, intentional empty config, route behavior and
Store-level ownership. Unsupported cutscene/postmaster features remain explicit.

Investment follow-up: progression slots in db/activity_awards.go,
db/mission_quests.go, bap/mission_xp.go and investment/bounties.go should use
known definitions; distinguish current 320 capacity from legacy 112-frame
capacity rather than globally replacing integers. Investigate the three quest
bindings/two bounty history mappings and Warmind history indices against
authored catalogs. Replace starter-loadout numeric template positions with named
selection and centralize native/legacy history conversion without conflating
their two-bit versus presence/value representations. Fixed identities remaining
only in explicit demo seeds are not runtime identity reuse.

SignOn follow-up: remove captured clock/expiry defaults; decode/name remaining
small nested field9/10 and content-config fields where native evidence permits;
share duplicated BAP token material; isolate/remove experimental
AccountDetailMatrix field-type probing. Keep legitimate typed unknowns and
offline full-key/first16 capture compatibility distinct from live serving.

Housekeeping follow-up: reassess current experiment flags, rerun reachability
rooted at every remaining main, retain useful independent fixture/RE codecs,
retire obsolete v1/Stage20 tooling with honest documentation, and add general
Python tests to CI. Fix changelog opening of this worktree: go-git rejects
extensions.worktreeconfig; do not mutate repository configuration or silently
ignore unknown storage extensions. Runtime images do not contain the git CLI,
so preserve commit-only bare history operation without adding an accidental
external executable dependency. Final checks must include whichever inventory
model/browser and Python jobs are affected by these later changes.

## Persistence design approved

Shared v2/internal/persistence will own configured connection/dialect/binding,
explicit domain-lock transactions and a contiguous named migration engine.
Game/auth keep separate models, schema histories and advisory locks1144083249 /
1144083250. SQLite retains immediate transactions, one connection and connection
PRAGMAs. Ordinary BIGINT columns may share SQL; SQLite identity keys must retain
INTEGER rowid semantics. DDL uses explicit identity/default/trigger fragments,
not broad string replacement.

One transaction adopts metadata, applies ordered pending steps and records
versions. Future, gapped, mismatched-name and ambiguous nonempty legacy histories
fail clearly. Only the known empty unnamed legacy history is adopted. Proposed
game steps cover baseline/known columns, durable key recovery, account identity,
legacy buckets, imported history, legacy demo materialization and missing
game-created history. Transaction helpers must not perform separate Store reads
or nested transactions. Fresh seed/import/character initialization remains at
its explicit creation boundary and needs regression coverage after migration.

Timestamp audit found game text timestamps are output/audit values rather than
expiry predicates; auth expiry is integral. Retain historic text and Go UTC
RFC3339Nano, and replace the PG game_instances text default with an explicit UTC
RFC3339 microsecond format. Verify actual default-created rows; do not rewrite
historical instants. Copy keeps its current durable scope and destination-owned
migration metadata. A retired-key watermark still makes a destination nonempty.

## Persistence complete; common implementation handoff

Root approved the final migration/connection and behavioral-test diff. Full Go
on SQLite/PostgreSQL17, staticcheck0.8.1, affected persistence/DB/auth/API races,
formatting and diff checks passed. Exact source: 1,153 files, manifest
e28f354fbf82166d14c57ce5c5c9f8a66d2c0f65002df602964624bfa5376672,
in a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-versioned-persistence.
Details: 2026-09-27-versioned-persistence.md. The owned PG container was removed;
existing containers were preserved. No native-client run or commit/push.

The next sole delegate owns the common route/URL/token/catalog/layout/config
implementations and Sandbox dispatch boundary. Preserve the completed Store
scope and recorded migrations, mutable catalog isolation and explicit unsupported
operations. Review implementation boundaries before changing API dispatch.

Validation refinement: retain passing broad checks as evidence and rerun only
checks justified by subsequent source changes. A final lowercase error-sentinel
fix needs staticcheck and the affected error-contract tests, not another browser,
PostgreSQL or full race run. Record checked manifests and later small deltas
honestly; the final cleanup stage performs the complete applicable checks on the
final tree. This avoids repeating unrelated validation after each minor edit.

## Common implementations complete

Root reviewed the helpers, configuration, typed Sandbox dispatch and behavioral
tests. Final source: 1,161 files, manifest
1f8522909c31b78e39bce2549925e33d2e35316b7590fb8201258bdb2cc923de,
a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-common-implementations.
Full SQLite/PostgreSQL17 Go, affected races, inventory model11 and browser passed
on review manifest9dbbff54; the sole later sentinel-wording delta passed focused
Sandbox tests and pinned staticcheck. Final formatting/hash/diff checks pass.
Details and exact manifests: 2026-09-28-common-implementations.md. Owned PG and
browser services are stopped; no gameplay/commit/push.

Next sole delegate owns investment capacities/progression/history/starter
selection and evidence-based review of limited quest/bounty/Warmind mappings.
Keep explicit local policies when retail server predicates are not recoverable;
do not invent catalog coverage or conflate distinct wire encodings.

## Investment interruption and continuation

The investment delegate stopped at a tool-reported usage limit before completing
native evidence or behavioral validation. The user explicitly requested
continuation. All partial edits remain preserved; this checklist item is still
open. Sole replacement delegate: remote_bootstrap_validation, first auditing
owned pending jobs and partial source against check-common-implementations.

Ordering changes remain provisional: the serializer labels the legacy
SelectedCount field a next ordering index, distinct from 320 reference slots,
but the native header consumer still needs confirmation. Proposed higher-order
allocation and hole-reuse changes must not be accepted on naming alone. Review
also identified possible lost ordering watermarks after deleting an explicit
newest reference, and unresolved behavior when no references remain.

Authored objective names support the existing three mission bindings; broader
bounty claim-history coverage remains unproven. Warmind chronology was refined:
530 changes in frame55863, while 613/617/708 accompany the item in frame55865.
613 is vehicle discovery; 530 participates in a Director gate; the other two
intents remain unresolved. July26 vehicle linking is Venus, not independent
Warmind confirmation. Keep these distinctions in the final evidence and policy.

### Ordering interpretation withdrawn

Recovery confirmed the final allocator outputs concern item stack/capacity,
not the selected header. Native schema80804a18 at0115a5b4 establishes a biased
signed32 header at selected+0x30 and an independent 320-entry array at+0x38.
The targeted consumer pass did not establish header increment/reset semantics;
candidate +0x30/+0x38 functions were package-handle relocation instead. Therefore
the earlier apparent header/metadata mismatch is not a confirmed defect. Root
approved removing this lane's speculative watermark allocation and assumption
tests, preserving the archived partial snapshot342131 for provenance. Retain
112/320 as named, documented compatibility header defaults distinct from array
capacity; preserve the existing public/DB SelectedCount name. No new cursor
schema or claim about all-reference deletion is justified by this evidence.

## Investment cleanup complete

Final 1,165-file source manifest:
3ec75b9949d0c55b025d314f7b7361bdb1a3a340a38640679cf40b6d7fb241e3,
in a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-investment-cleanup.
Focused investment/DB/BAP SQLite, PostgreSQL17 DB, scoped staticcheck and races
passed. The final lowercase-error wording delta is recorded in the stage log;
full final-tree checks remain deferred. A temporary 32-case full/delta/removal
packet audit matched the common baseline byte for byte; audit tests were removed.
Owned PG/Ghidra jobs are stopped. Details: 2026-09-28-investment-cleanup.md and
notes/investment-policy.md. Header semantics and unsupported policy mappings
remain explicitly unresolved rather than represented as completed RE.

Next sole delegate owns SignOn defaults/constants/diagnostics and shared token
material. Housekeeping and bounded native-client/final validation remain open.

## SignOn review checkpoint

Shared normalization will own clock/expiry/refresh defaults, with HTTP using
the normalized expiry for both issuance and serialization. The redundant v2
wrapper and unused multi-wiretype matrix probe are being removed. Success field
9 is three fixed32 fields copied to native session state; root field10 is an
ordered repeated integer field. Typed unknowns replace the small base64 blobs.

Root found a cross-lane clue requiring further investigation before accepting
stable metadata: root field14 is 0x6b82630a (107.130.99.10), the same captured
public peer address removed from the old bdDTLS handshake. Identical values in
six hardware runs may reflect the same household rather than a protocol constant.
Delegate is checking the native consumer and observed request address before
choosing a state-derived replacement. Root5 includes 0x01f4, also matching the
500 label in ProdRetail:500, but that bit decomposition remains unproven.

## SignOn cleanup complete

Native root14 consumer confirmed the observed IPv4 address, now derived from
the direct socket peer in network byte order. It has no captured fallback and
does not trust forwarded headers. Retail-forwarded capture provenance was
checked; same-household address stability is not called a protocol invariant.
Shared clocks/expiry, token material and typed metadata now replace duplicate
defaults/base64 payloads; the redundant facade and matrix probe are removed.

Final source: 1,167 files, manifest
9d4dec9d8e3ac0030e9355765c8173ebdcf669017e6621096d18240c7a5683c1,
a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-signon-cleanup.
Focused Go, pinned staticcheck, shared/HTTP and authenticated/local BAP races,
formatting/hash/diff checks pass. Temporary 17-reply parity audit matched the
investment baseline with explicit equal inputs and was removed. Owned RE jobs
are stopped; no native-client run or console acquisition. See notes/signon.md,
2026-09-28-signon-cleanup.md and captures/ps3/analysis/20260928-signon-cleanup/.
Other typed metadata semantics and diagnostic account-detail blob remain honest
limits. Next sole delegate owns housekeeping/changelog/tooling CI; final broad
checks and bounded native-client acceptance remain open.

## Housekeeping review checkpoint

Approved a changelog-local read-only repository opener: preserve individual
worktree HEAD/config and common objects/refs, inspect raw repository format and
extensions before acknowledging worktreeConfig, and reject unsupported storage
formats even when a worktree override tries to hide the common setting. Pinned
go-git both rejects worktreeConfig and leaves typed format fields unset when
reading configuration. No repository configuration changes or runtime Git CLI
dependency are permitted. Normal, linked and commit-only bare histories need
behavioral coverage.

Reachability was rerun against all seven main packages, including fnv-recover,
and checked with test roots. Approved removal of the dead v1 bootflow launcher,
unreachable override/registry/preparation helpers and orphaned brute-force
crypto research layer; retain authenticated offline decoding, used algorithms,
independent fixtures and still-functional RE tools. Historical-only references
do not alone justify deleting a tool. Peer diagnostic entrypoints remain for
bounded native transport acceptance. Two missed top-level Python test modules
will join the CI discovery suite. Current notes also need their obsolete v1
launch examples corrected; historical progress logs remain unchanged.

## Housekeeping complete; final validation handoff

Root reviewed changelog storage validation, bounded deletions, the shared typed
resource subscription request and the corrected documentation diff. Final source
contains 1,186 files, manifest
243fa032132480bf5692337d14faa3de5d94d03494de9e4ca0b41ed7db16a7d6,
in a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-housekeeping.
Build-source scope now also includes CI, Docker and deployment files. Affected
Go suites, offlineaudit compilation, Python283 (six private-ELF skips), pinned
staticcheck, formatting, CI dependency checks and diff review pass; the final
unused-test-constant delta is recorded in 2026-09-28-housekeeping.md.

The housekeeping delegate is idle. The sole final-validation delegate is
remote_bootstrap_validation, assigned complete applicable CI on the delivered
source and bounded native Tower out/back, Moon initial load, and transport/control
acceptance. Normal login should also verify the state-derived SignOn address.
Prior enemy-spawn acceptance is retained; full mission completion and unsupported
reliable peer replication are not new targets. Native acceptance and final owned
runtime teardown remain open. No commit or push is requested.

## Final software checks passed

The final-validation delegate reports complete SQLite and PostgreSQL17 Go,
pinned staticcheck0.8.1, Python283 (six expected private-ELF skips), inventory
model and pinned browser integration passing. Local 1,186 build-source hashes
match manifest243fa032132480bf5692337d14faa3de5d94d03494de9e4ca0b41ed7db16a7d6.
Owned checkout: check-final-acceptance under the existing a3950x acceptance
workspace. Server binary SHA-256:
be5158016fc15eaff7da4066a1a76616cb61fa330ed7490ce38b47dcc91febb4.

Native setup uses an unchanged disposable copy of the prior provisioned/imported
level40 test profile, not naturally earned progression. No new unlock grants
are part of this validation. Native acceptance and final teardown remain open.

## Final acceptance and closure — September 28, 2026

The implementation checklist and bounded validation are complete. Current notes
record the demonstrated behavior and remaining limits. Full SQLite/PostgreSQL17
Go suites, staticcheck v0.8.1, Go formatting and inventory model/browser checks
passed. The only subsequent source changes corrected the Python release
verifier and added independent behavioral cases; full Python discovery then
passed 289 tests with six expected private-ELF skips. No Go, module or embedded
inputs changed after their full checks.

Final 1,187-file source manifest:
`739c9c47f8a9677fce2d4e9f7a69c110fc323098d083837ef1d4e1f4c4899131`,
in `a3950x:/home/nickgregory/d1-generated-acceptance-20260926/check-final-acceptance`.
Native SignOn accepted the observed peer IPv4 and current lease. The solo Tower
out-and-back rendered Amanda and Rahool and confirmed correlated source masks
and epochs. Moon initial load confirmed map withdrawal, independent client
membership clearing, settled sensors and ordinary movement. These trials used
the unchanged provisioned profile, no new client patches and no combat assists;
they do not establish full mission completion.

Server-originated bdDTLS authenticated native control refusals with matching
transaction identities. JoinRefuse reason 21 remains unexplained. The bounded
client-originated diagnostic exchanged PeerIntro/QoS but sent no Init, leaving
native responder acceptance unverified at a pre-initiation/admission boundary.
Completing the validation checklist does not mark that path successful.
Reliable peer/world replication remains unsupported. Neither limitation was
expanded into an unbounded gameplay or reverse-engineering task.

Owned emulator/server, capture, browser, mirrors and menu/route helpers are
stopped; owned PostgreSQL resources were removed. Baseline binary, startup,
client configuration and runtime tools were restored. Root verified all twelve
compact evidence artifact hashes, JSON and provenance paths; final diff checking
passed. Changes remain uncommitted and unpushed.

Details: [final acceptance log](2026-09-28-final-review-acceptance.md) and
[durable evidence](../captures/rpcs3/analysis/20260928-remaining-review/README.md).
