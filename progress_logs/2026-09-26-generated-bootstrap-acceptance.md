# Generated bootstrap and destination acceptance

September 26, 2026. Work in progress; no gameplay pass implied by setup.

This sequential validation stage follows
`progress_logs/2026-09-26-diagnostic-generation-audit.md`. The source snapshot
includes all current tracked and untracked implementation files under
`internal/`, `v2/`, `tools/`, plus `go.mod` and `go.sum`: 1,105 files,
36,362,262 bytes. Its JSON manifest SHA-256 is
`8865e749cf3ea5157544ffae0d8a23310e28c5b6db4254148ce1c21d091f2f37`.
HEAD alone does not identify this dirty implementation. Bulk evidence and the
manifest are under the ignored per-run directory; compact final evidence will
be retained below.

Owned remote workspace: `/home/nickgregory/d1-generated-acceptance-20260926`
on a3950x. New network `d1-generated-acceptance-20260926`, isolated server
container `d1-generated-server-20260926`, and client
`d1-generated-client1-20260926`; no existing container/process is controlled.
The server mounts only its binary, private local certificate directory and
writable trial state. It has no source/capture mount or manifest override.
The selected seed is the explicit `tower-solo-gold` demo.

Custom RPCS3 cycle-l SHA-256:
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`.
Client patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The game install is mounted read-only with a private configuration overlay;
RPCN credentials remain private. Both PPU/SPU use LLVM, the private renderer is
Vulkan, and the established eager-descriptor-update workaround is enabled.
No new client force patch is used. Initial copied config selected OpenGL and
failed before game startup; the owned instance was stopped and its private
config corrected to Vulkan. This was harness setup, not protocol evidence.

Read-only capacity review: a3950x had about 215 GiB disk and 46 GiB available
RAM. a7950x had about 20 GiB disk and 14 GiB available RAM, without swap.
The latter needs bounded single-client trials; unrelated Ghidra containers
remain untouched.

### Isolated provisioning and harness corrections

Server binary SHA-256:
`eb0d29e177c053d46d69265252b2cb6cc5d7692df1860aad7b31049d065b7a5a`.
The runtime image provides NVIDIA libraries but omitted the Vulkan ICD JSON;
copying the host's `nvidia_icd.json` into the owned container enables Vulkan.
Editing RPCS3 config must preserve scalar strings (`yaml.BaseLoader`): ordinary
YAML 1.1 loading coerces the aspect ratio `16:9` and hexadecimal PSID, producing
invalid emulator settings. The fresh private config was rebuilt from its
untouched input. No private PSID or credentials are recorded here.

The original template RPCN endpoint was a retired local service. The private
trial profiles now use the existing two public RPCN configurations, copied
without printing credentials. Both are distinct; neither preexisting emulator
container is controlled. The first cold PPU/SPU compilation also scans the
read-only install's diagnostic ELF files; compilation metadata can therefore
show a different PPU hash temporarily. The explicitly booted signedmanifest
ELF's SHA-256 matches its tracked patch manifest.

Nondefault demo clones use parent keys `4000000008bad13f` and
`4000000009bad13f`; selected characters are `200000000ff35ec8` and
`2000000010f35ec8`. The existing offline clone helper omits account-level
policy tables. The disposable DB explicitly copies `account_currencies`,
`account_preferences`, `account_history` and `account_offers` from the selected
seed to each clone, while preserving each clone's distinct owner/key identity.
This is test provisioning, not production fallback behavior.

An isolated real `ad-astra-auth` service handles API introspection. A temporary
offline provisioning helper creates synthetic linked test identities and
expiring private tokens through `accountservice.Store`; the game DB maps those
identities to the two trial accounts. Token storage and service configuration
remain private. `/Sandbox/characters` authenticated and returned the actual
nondefault owner. Rahool's inner handler is not exposed by the Sandbox allowlist;
this lane will not expose it or reopen `/debug/` merely to perform a live test.

### First live checkpoints and authentication boundary

The canonical-only private game view hides diagnostic EBOOT copies without
changing the shared lower install. The effective ELF SHA-256 is
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`;
PINE reports `PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`.
Cold LLVM compilation completed; subsequent game restarts reused those caches.

Explicit endpoint setup matters: wildcard BAP listeners advertise loopback,
which is wrong for these isolated remote clients. The owned server now binds
main/activity/world to `172.29.26.10` (10000/30001/3074), STUN to
`172.29.26.11` (3478/3074), alternate STUN to `172.29.26.12`, and serves
content from `http://172.29.26.10:8080/retail/v1`. Both STUN aliases are assigned
inside the owned network namespace on each server-container start. This is
explicit trial configuration, not a production protocol change.

The generated signed manifest, bootstrap, roster, character selection and
rendered orbit/character preview passed with the nondefault level2/light8
Titan. Normal first-login screen bounds, brightness and subtitles were completed
with controller input; the generated-host preferences row persisted. The
Armsday and Eververse announcement overlays were dismissed normally.

The first `/Sandbox/item_received` mutation persisted three Spinmetal at
`60000019d657b32f`, but delivered to zero sessions: the initial explicitly
insecure/IP-bound game connection is intentionally excluded by authenticated
account dispatch. This is not a live-delivery pass. Auth policy was preserved.
The trusted existing public RPCN key was used to verify the host ticket at its
logged issuance time solely for explicit offline fixture identity mapping.
A fresh emulator process then obtained a fresh signed ticket; strict SignOn
and authenticated BAP succeeded with IP binding/insecure flags removed.
Reconnect showed the three-material stack through generated login inventory.
A separate two-material grant at `60000019d657b330` delivered to one
session and appeared immediately as a second stack in the open inventory.

The first solo Tower attempt reached generated activity admission, an S05
stream initialization with120 sensor records, and committed Plaza24, but
remained in flight/camera9 through the180-second world timeout. No C06 sensed
player records arrived. This is a failed spawn checkpoint, preserved separately
for investigation; committed scene identity and keepalives do not count as a
Tower pass. Its C03 character key was the correct `200000000ff35ec8`.

### Strict authentication, sparse inventory updates and Tower initialization

Strict signed authentication reproduced the original Tower flight/no-C06
failure. Authentication and selected-character ownership were therefore
controlled before changing the generated scene lifecycle.

Live scoped quest operations on the authenticated nondefault owner added
`98b9` at key `60000019d657b331`, advanced it to `98ba` at
`60000019d657b332`, and deleted the replacement. The open quest UI showed
“Nothing Left but the Fall / Talk to Ikora”, then “The Last Array”, then its
original two quests. Stale deleted keys returned400 and a guest-owned quest
returned403. Dry runs preserved the complete disposable DB state hash. Wire
inspection confirmed child resources under the actual parent
`4000000008bad13f`, both tombstones, and the retained material grants.
These were actual API publication and UI checks, not just successful HTTP
responses. Rahool remains outside the exposed Sandbox allowlist.

The Tower failure was a missing post-construction initialization. Hardware
June16 frame840 initializes the120-record sensor stream before loading, but
frame917 initializes it again immediately after C15 committed Plaza24 at
frame916. Generated admission emitted the first initialization only. Native
`001de590` constructs a sensor stream with its `+614` gate clear;
`001df644` ignores non-start updates until that gate is set by stream-start.
The native inspection used the existing CA-patched Ghidra image documented by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No client executable changes were made.

The generated handler now initializes the first committed Tower scene once,
independently of its earlier admission snapshot. Ordinary active refresh still
preserves observed player state and does not restart the stream. Focused tests
cover separate/coalesced C15 commit fields, duplicate commits, fresh admissions
with repeated/different selected characters, and retained player refresh.
`go test ./v2/internal/bap -run 'Tower|SelectedAccountCore|GeneratedTower'
-count=1` passed. The optional scoreboard reference at `+4460` remains omitted;
its64-bit value correlates with service identity in a hardware example but its
native intent has not been established.

The exact candidate source manifest SHA-256 is
`d81c560920bfeba885cecd53d25857e2c14d6a64ccd4db53e1a8821d697bbb48`;
all1105 source files were reverified on a3950x. The tested Linux binary SHA-256
is `01325714d117f1cf480eb8811bfe1f86d3615e230ad23940adfb58598a51b171`.
The first strict-auth candidate launch reached the rendered Tower Plaza and
C06 player observations. Route/NPC/re-entry acceptance is being checked
separately; first arrival alone does not prove those behaviors.

### Transition ordering regression

The first post-commit build spawned the player and crossed into Hangar, but
Amanda remained absent after60 seconds. A complete repeated route also left
Rahool absent after returning. Native read-only registry inspection found all
73 Plaza-local sensors still `initial_pending`, while34 player and2 cinematic
sensors were initialized. This was not evidence to change actor defaults.

The live trace establishes the race: C20/C19 at frames401/402 began release;
C15 at406 committed Hangar; the delayed release flush at412 then withdrew
Hangar slot2 instead of source Plaza slot3. Because `handoff` became true only
after the current reference, no local initialization was queued for purge416/
ack417. The existing100ms mask-aggregation timer was mistakenly also ordering
semantic state transitions.

The release batch now captures its source reference when C20 starts. A committed
destination closes an outstanding source batch before updating Current, while
retaining its local snapshot until purge acknowledgement. The normal timer
path uses the same release implementation. Timer identity guards still reject
stale callbacks. Tests exercise both commit-before-timer and timer-before-commit,
correct source ownership withdrawal, destination publication only after purge,
no second initialization on duplicate purge, and exclusion of activity-wide
player/cinematic state. Existing repeated Tower round-trip tests also pass.

The next exact source manifest contains1106 files, SHA-256
`265e488bd2f7aa12f2bfbd8ea09025f75eb38bf4fa35d5117300cd90016b1dd2`;
all hashes were verified remotely. Linux binary SHA-256:
`98d04528dade85f6da04d947a1f33e5c24c59516d974a5f521ad62ddc4a3ef43`.
The live retry is separate from the prior failed route evidence.

Route assistance was limited to the checked-in measured poses with physics/
identity guards and ordinary controller movement across each boundary. No
health, enemy, completion or sensor writes were used. One local route process
failed after its first dwell because Pillow was absent; subsequent invocations
use `uv run --with Pillow`. A recovery position command without the required
physics-component option was rejected before writing; readback confirmed the
unchanged actor before the correctly guarded helper was used. Neither harness
failure is counted as a gameplay pass.

The corrected live roundtrip passed every protocol gate and both60-second
dwells. Amanda and Rahool models and labels rendered; native Hangar115 and
Plaza109 sensors had zero initial/update-pending entries. Compact evidence and
NPC screenshots are under
`captures/rpcs3/analysis/20260926-generated-bootstrap/`.

While still in the same Tower, an explicit four-Spinmetal grant appeared beside
the previous three/two stacks. A new98b9→98ba quest transition displayed The
Last Array; deleting it restored the original two quests. Both main and activity
streams received each scoped mutation. Original item rows, account history,
offers and reward progression compared identical before/after. Ordinary
movement still changed the owned actor position afterward. A second complete
roundtrip is checking repeated scene entry after these sparse mutations.

Separate preexisting identity-lifetime finding (orchestrator queued follow-up):
`v2/internal/db/store.go:nextItemRuntimeKeyTx` derives the next key from current
items and bounty/quest reward claims; it does not retain a high-water mark for
ordinary deleted rows. After transient quest keys `60000019d657b331` and
`60000019d657b332` were deleted in orbit, the later Tower Spinmetal grant reused
`b331` and the next temporary quest reused `b332`. The new quest advanced to
`b333` and was deleted. Reuse does not require a restart. The character allocator
`nextCharacterRuntimeKeyTx` likewise scans current rows only. These observations
are independent of scene generation; no allocator migration was mixed into this
trial. The orchestrator will address transaction/reopen/concurrency behavior
before subsequent mission/reward acceptance.

The repeated Plaza/Hangar/Plaza route after live API mutations also passed all
protocol gates, both NPC label/model checks and both60-second dwells. Its compact
checks are included in `solo-tower.json`. The guest's separate public RPCN
identity is now explicitly mapped to its disposable account after signature/
expiry verification. Read-only process inspection found only zombie RPCS3
entries in both unrelated original Tower containers before the owned guest
boot. Guest cold compilation completed with effective PPU/SPU LLVM and Vulkan;
no game input was sent during compilation.

The isolated server was restarted with `-shared-tower` for the next trial.
Its mounted binary hash remains the tested `98d04528…ef43`; the only server
mounts are `/run/certs`, `/run/server` and `/run/d1-v2-server`, with no captures
or manifest argument. Original containers and lower game installations remain
untouched.

For later destination startup checks a separate offline fixture is prepared,
leaving the proven level2 Tower accounts unchanged. `generated-destination`
clones `local-account` with runtime offset`0x3000000`, copies account currencies,
preferences/history/offers, and retains owned equipment. Its native level
progression slot5 is explicitly346000 (rank40), with stored level40. Known
Director source slots62/70 are7 for Venus/Mars. The existing scoped structured
quest generator adds98c1 at selected slot280 for Moon; dispatch is disabled
because this is offline provisioning. No activity-catalog override or client
force patch is used. The normal mission preflight confirms coherent level and
an equipped primary. a7950x holds this disposable fixture and trusted RPCN public
key but remains stopped until its tested binary is updated; no game startup on
that host has yet been claimed.

### Shared admission informational-report routing

The first shared guest was reserved and admitted in slot1, and its S0b snapshot
contained the host's current identity revision`0x80000002`. At trace frame851,
C2d (45-byte native body) fell through shared dispatch into the solo core and
closed the activity stream with `activity request before admission or after
departure`. Shared admission owns `towerInstance.streams` and intentionally has
no solo `selectedCore`; no actual lease expiry or departure preceded the error.
Empty native peer views sampled afterward therefore do not establish an initial
P2P negotiation failure.

The native message-name table at`01898168` identifies C2d as
`connection_quality_report` (see `notes/selected-account-activity-messages.md`).
Its metrics are informational and currently unused. The shared owner now
consumes this known report without inventing metric semantics, changing state,
or falling into solo admission. Comparing the explicit solo informational
handlers found C30`refresh_inspirations` missing from shared dispatch too; it
now enforces the same four-byte body and empty inspiration policy. Unknown
request kinds are not broadly swallowed. The routing behavior test exercises
both tags through the full selected-account dispatcher, requires no solo state
or membership publication, rejects malformed C30, and rejects the same requests
after the shared admission is removed.

The next live binary is`fec5b6c3270dec098815f5c6127efb6b976ba20ab4d859151e6495d41d086ad3`,
built from1107-file manifest`f637b56532293044a3b879285e0639cd07b7a8a8fed183107d65e6c14e285db3`.
Malformed-C30 test coverage was added afterward without changing production
code. Shared visibility and continuity remain unverified until the fresh pair
trial completes.

Post-fix static validation: full`go test ./...`, pinned`staticcheck@v0.8.1`,
focused race coverage of shared informational routing and both scene-lifecycle
regressions all pass. Formatting checked619 present tracked/untracked Go files;
`git diff --check` passes. The direct CI tracked-file command sees intentional
unstaged deletions from earlier conversion stages, so the equivalent local
check filters nonexistent paths and includes new Go files. PostgreSQL/UI/image
checks remain assigned to final CI after subsequent gameplay stages.

The first corrected-binary host stalled before activity transport: it selected
Tower/created a Director room, but never attempted activity BAP and its last
main keepalive/poll was02:37:25UTC. Screenshots more than two minutes apart were
byte-identical, including the FPS overlay; the guest remained responsive in
orbit with regular BAP/NAT traffic. There was no server rejection. Ignored
remote evidence retains the native log, a brief debugger stack sample, screen
and pre-admission trace. A bounded host-only emulator restart keeps the same
server, binary, DB and guest to separate this client stall from the fixed C2d
routing defect. No emulator source or protocol change was made for the stall.

The bounded host restart reached Plaza camera0 and live C06 on the unchanged
server. The next guest passed C2d and reached committed Plaza; C2c then exposed
the same nil-solo-core routing error at frame879. The broader audit now includes
the admitted solo default path and independent successful traffic: September13
final continuity contains98 C2c,23 C2d and4 C30 requests; the September11 hardware
corpus also contains9 C23`connectivity_failure` requests. These native-named
reports retain existing solo advisory behavior; transport/departure owns peer
lifetime and client quality reports do not change authority. Their complete
telemetry layouts/semantics have not been recovered. C19/C20 remain authority
operations, not telemetry, and no new shared crossing support is implied.

That guest trace independently confirms the stream-lifetime defect in shared
admission: start=true at frame748 precedes scene construction, Current=Plaza
commits at frame861, and later S05 updates never start the new local manager.
The same native001de590/001df644 +614 gate applies per guest scene, independently
of the loaded shared host. Shared guest C15 handling now initializes its first
committed scene once and records its current reference; identity-only updates
and duplicate commits do not mark/restart it. A fresh stream after departure
starts independently. Behavioral coverage checks two guest lifetimes, duplicate
and identity-only updates, correct shared player keys, retained host observations,
and absence of host stream resets. All four advisory/inspiration tags are
covered through full dispatcher admission/departure checks.

The consolidated shared trial uses binary
`3a2098ad6f2950ad4a6e301edd0c3f822483ba51b77f7e768c62d6e3d0f6f47f`
and1108-file source manifest
`9284ef54d2638e8a29324e34a9ba85ccd5815974c496734e6bee15108a6402d9`.
The remote source and binary hashes were checked. Focused race coverage passes
for advisory routing, fresh shared guest scene lifetimes, active shared refresh,
initial solo scene commit and Tower transition ordering.

The consolidated host reached playable Plaza; the guest now boots only after
that checkpoint. Latest full`go test ./...` and pinned staticcheck pass. The same
1108-file snapshot/binary is staged and hash-verified on a7950x, whose server
remains stopped until its separate destination trial. Local free disk fell to
about1GiB; only this lane's four superseded71MiB binaries were moved to the owned
a3950x `prior-validation-binaries` directory and hashes verified before removing
the local copies. Latest binary, manifests and compact evidence remain local.

### Initial shared Tower visual acceptance

On the consolidated3a2098ad build, both clients reached camera0 with guest C06
and continued through repeated C2c/C2d. Both native replication views reached
phase5/high_ready with entity sending enabled. Distinct rendered avatars and
public names were independently inspected in both directions; durable screenshots
and native view summaries are beside the solo evidence under
`captures/rpcs3/analysis/20260926-generated-bootstrap/`.

The guest menu script initially missed the roster card while the preview/network
remained live. Its controller was stopped, the hover was checked visually, and a
normal Cross selected the character before resuming the standard orbit launch.
The restricted Luna fast/low host driver explored only Plaza. It initially
approached an NPC and oscillated around planter/camera occlusion; resuming the
same conversation with a continuous camera-sweep instruction found the guest.
No memory, physics, peer, or sensor writes were used in this shared trial. Host
ordinary wave input while the guest's menu helper was in passive arrival polling
prevented an AFK confound. The mutual screenshots establish visibility, separately
from the driver's completion status and the native ready flags.

Guest departure/rejoin and survivor host migration are next on this same server.

Guest departure/rejoin passed on the same server. The original host retained
activity connection1/camera0 and regular keepalives for more than280seconds while
the guest restarted. S2a advanced epoch1; C1f reported351 surviving entities;
S17 claimed351 abandoned entities at epoch2; native purge acknowledgement then
advanced to3. The host sent C0d reservation release at frame2935. Rejoined guest
activity connection5 received S04 epoch3 and reached camera0/C06, with both native
views phase5/high_ready/entity-send. Paired durable rejoin screenshots show both
named avatars again without additional position/view assistance. The original
host is now stopped to test loaded slot1 survivor migration.

Loaded-survivor migration and original-host rejoin passed on the same binary and
server. Slot1 generated-guest became host generation2 while activity connection5
remained live/camera0. Ordinary forward input changed the native position, without
peer or scene writes. S2a advanced4, C1f retained351, S17 claimed702 at5, S18 purge
advanced6; native reservation release arrived at frame3895. The original host
restarted, reached orbit, then joined through connection7 with S04 epoch6 at
frame4628. Both peers reached native phase5/high_ready/entity-send and camera0.
Separate restricted Luna fast/low conversations for these game sessions used
only short camera turns; durable screenshots show both named rendered avatars.

A one-off structural decode of the complete trial trace verified every S00 grant
across connections1/3/5/7 is pairwise disjoint (100+251 each), and each S17 claim
is disjoint from the corresponding C1f survivors. The temporary check was removed.
S18 frame2756 explains why the first rejoin uses3 after claim2; S18 frame3834
likewise explains epoch6 after migration claim5. Compact evidence is in
`captures/rpcs3/analysis/20260926-generated-bootstrap/shared-tower.json`.

### Fresh creation and a7950x startup boundary

After stopping both Tower clients, the guest public RPCN mapping was backed up
and removed only in the disposable DB. Strict SignOn naturally created empty
account `rpcn-32d26521a513290b9925b9056f0c6c08`, parent `4b8a96f857f17b77`.
Normal display/subtitle setup and UI creation produced female Awoken Titan
`2000000010f35fc8`, Striker, level1 with no first weapon. The opening movie was
visible. A consistent post-create snapshot was saved remotely before intro
progression. After emulator restart the generated roster retained the correct
identity; selecting it again played the opening movie. The blank unarmed 3D
preview matches the documented pre-first-weapon limitation. No assists were used.
Compact identity/appearance evidence and roster screenshot are in
`captures/rpcs3/analysis/20260926-generated-bootstrap/created-titan.json`.

The a7950x isolated runtime uses the same3a2098ad binary and cycle-l executable,
PPU/SPU LLVM, Vulkan RTX3060Ti, separate rank40 fixture and no capture mounts.
Generated manifest/strict login/roster/equipment preview/orbit passed. Fresh
screen bounds, brightness, subtitles and destination announcements required
normal controller setup. A bounded cursor helper oscillated on brightness and
was stopped; short measured stick inputs selected the value. Director navigation
first selected The World's Grave, which was not launched; the corrected native
The Dark Beyond card was checked before launch.

Moon admitted and committed map9 at frame520 but remained in flight. Native
sensor catalog showed cinematic, common controller and player records all with
`initial_pending=true`. One-off structural trace decoding found the only
stream-start at frame479, before that commit, and no C06. This reproduced the
native001de590/001df644 fresh-manager gate already established for Tower.
The emulator was stopped; the failure is not a Moon startup pass.

The common core had marked the authored scene visited during pre-load publication
and then suppressed post-commit initialization. The fix separates the first
committed client scene from authored visitation/publication, opens its stream
once, and includes required common authority records without repeating mission
entry commands. Active refreshes and already initialized per-record sensed
buffers retain their existing lifecycle. Coverage spans Tower and all ten
mission/destination/public catalogs, coalesced/duplicate commits, fresh lifetimes,
retained observed player metadata, statistics and committed rewards. The retained
scoreboard check also exposed City defaults overwriting current mission authority;
City now prefers the current scoreboard while keeping its own movie/lifetime
policy. It does not copy old client observation serials into a reconnected stream.

Full local BAP tests and pinned staticcheck passed. The subsequent complete suite
hit linker ENOSPC in app/destinyapi; this is an environment failure, not a full-suite
pass. Remaining exact-tree checks/builds moved to the owned a3950x check directory.
Offline reference captures are copied only there for tests, never into the serving
runtime. The pending common-scene snapshot has1108files, manifest SHA256
`7d302eb84ada948ec33cea03b514f632fbbb71e9b81ac7f9d296ec897ff0ffc2`.

The complete remote suite initially lacked historical `progress_logs` test
fixtures; after copying all present tracked/task-added prerequisites, all2241
capture/evidence files were SHA256-verified independently from production source
(manifest `a8f5fa4005fbdb96cc52762a0fe8f3d7774bb3a2185cba9d680862baa98ecd2e`).
The exact common-scene source passed `go test ./...`, pinned staticcheckv0.8.1,
focused BAP race tests, all Go formatting and `git diff --check`. The CGO-disabled
Linux binary SHA256 is
`6ae46e103776f8b46669d191e1f388c3a63da17303781886eed07873d7b7abce`.
It was hash-verified and installed in both owned capture-free runtime containers.
The old failed Moon trace and successful shared/creation trace were archived
before restarting servers. The a7950x Moon retry uses that new binary and the
same separate rank40 account, executable and LLVM configuration.

The6ae46e10 Moon retry passed login/orbit/native Director selection but remained
in flight. Its structurally decoded trace has Current9 at frame181 and a full
22-record stream-start at183, followed by explicit Current=-1/Requested9 with
load phase3 at189, phase0 at200, then Current9 again207. The latter commit had
no new stream-start. More decisively, every record at183 had authority-reset
false: pre-load publication had marked authored sensors visited. Native sensors
remained initial-pending. Both initializations used epoch0; this was not a missing
record count or a different scene catalog.

Read-only Ghidra instruction review independently confirms two gates in001df644:
stream-start opens manager+614 at001df684, and001df82c diverts nonreset authority
for an initial-pending sensor to temporary storage. Sensed-state reset is separate
at001df8ac/001df8e8; omitting the sensed half preserves its buffer, whereas
including it without reset while initial-pending also diverts it at001df8fc.
A bounded live GDB probe could not insert an LLVM software breakpoint (E03);
it detached cleanly without an installed breakpoint or state writes. Manager
pointer recreation itself was not sampled. The explicit clear/recommit sequence,
emitted reset flags and native gates are the established evidence. The owned
client was stopped, and this retry trace was archived separately.

The follow-up separates explicit new-client initialization from ordinary scene
snapshots. New committed client scenes receive current full authority with native
authority reset; existing observed player/NUX buffers are omitted, not reset.
Retained mission authority and player metadata overlay constructors, preserving
statistics/rewards and completed encounter state. Explicit Current=-1 retires only
the client scene latch; omission in a sparse C15 does not. Ordinary crossings and
active refresh retain their prior per-record lifecycle. Behavioral coverage now
includes the observed clear→same-scene recommit, sparse/duplicate reports, all
applicable authority records, and independent NUX authority/sensed reset flags.
Exact source1109-file manifest for this follow-up:
`01af38f13b57ab800e5ac776ddf64f85a5405d382adc6fe00a00e4abb68c921e`.

The follow-up passed full `go test ./...`, pinned staticcheckv0.8.1, focused
race tests (Tower, destination, Guardian reentry, NUX and strike guest), all Go
formatting and diff checks on the SHA-verified remote source. Linux binary
`f1386f0e4d9943949c1e7e7be2d54d6f65b280c97fc16c08d404e4a322234fae`
was installed/hash-verified on both isolated servers. The existing strike guest
path already snapshots retained host authority and clears only the copied
publication/visited bookkeeping for its fresh guest stream; its lifecycle tests
remain passing. No guest admission rewrite was needed there.

The f138 Moon retry emitted full22-record authority initialization at frame153
(all22reset flags set), but remained in flight. C20frame156 had SourceGroup1
and an entirely empty entity set. The generic release timer nevertheless withdrew
the sensor owner, sent an empty S17 claim at165 and awaited a purge request that
never arrived. C15 explicitly cleared Current at159, then recommitted9 at177;
the final scene was held behind that artificial entity handoff.

Independent successful retail Moon traffic at
`captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl` separates these
cases: empty C20frame360 is followed by clear/recommit, full S05frame391 and
native player Ready415/Started434, with no entity claim/purge exchange. Later
nonempty C20frame503 and C19frame505 do produce S17frame508, client C1aframe512
and server S18frame519 before playable scene8. Native message names clarify the
roles: C1a is `request_purge_entity_slots`, followed by server S18
`purge_abandoned_entity_slots`; C1a is not an acknowledgement of S18.

The correction evaluates the coalesced entity set, preserves typed C20/C19
parsing, outer-header checks and per-source-group claims, and skips only the
empty entity claim/purge branch. C15 load/scene processing remains independent.
The common scene owner now closes a pending source release before advancing
Current, using the same frozen-source ordering as Tower. A dedicated
ClientSceneInitialized latch retires only client-manager initialization on an
explicit clear; admitted entity ownership remains active. Behavioral tests cover
empty C20→clear→same-scene recommit, retained observations, empty C20 plus nonempty
C19 with Current arriving before the delayed flush, malformed input and stale
callbacks. Focused remote tests pass; full checks and another exact-build live
retry follow. This failed trial is retained separately; it is not a Moon pass.

Dispatch-level coverage exposed that generated destinations select the private
bubble owner, not the Tower entry point. The private flush still duplicated the
old claim/withdrawal logic. Both flush entry points now use the same frozen-source,
aggregate-empty implementation; private C15 handling also closes a source batch
before changing Current. Existing Guardian per-source-group policy is retained.
The common tests now send actual selected-account ownership requests both before
and after Current-clear. The earlier full-check attempt was stopped and superseded
before any new runtime installation. Its old transition test had also modeled a
nonempty handoff with an entirely empty mask; that fixture now contains a real
entity so its purge-order assertion tests the intended behavior.

Corrected dispatched source manifest
`5c30d911c471ef97384b49064f06f358de3edc25d98b9400b0f8728e9e9b715b`
passed full `go test ./...`, pinned staticcheckv0.8.1, focused race coverage and
formatting/diff checks. Binary
`4d33d739ba6e3859dcebb95ee7b2cd42cbd94135ba6fab8905b4ad87c8646cb0`
was hash-verified on both capture-free servers. a7950x begins a fresh natural Moon
retry with the same destination account and client provenance.

The4d33 retry reached login, character select and native Moon launch, then closed
at frame139 with `unsupported destination authority mask request`: this time
empty C20 preceded the first explicit Current. The private handler required a
source even for an empty report. The follow-up accepts admitted empty batches
without a source, while rejecting nonempty release/abandonment without a valid
frozen source. A later contribution cannot bind that source-less batch to a newly
committed destination. Dispatch tests now cover pre-first-commit, explicit-clear,
late nonempty C20/C19 rejection and a completed empty flush. The failed trace is
separate from the earlier empty-S17 failure. No cinematic pass was obtained.

Source manifest
`d0352c721c0ae4638f014f9569a5133b9ffae7ae7e0883fb4fcdfafdac5cee96`
passed the complete suite, staticcheckv0.8.1, focused race coverage, formatting
and diff checks. Binary
`51920aafd95ac30314b7465fc0f691778b6e5a7e29c3e173a0f979776184085f`
was installed and hash-verified on both owned capture-free runtimes for the next
Moon trial.

The5192 a7950x natural Moon trial passes native readiness, rendered cinematic,
natural retirement, playable scene8 and ordinary movement. Current9frame149,
start151, empty release154, explicit clear157, recommit172/start174 led to
Ready178/Started194 and cinematic-start incident2120frame200. With no further
controller input, retirement734frame240 requested playable8; Current265 and
full152-record start267 initialized151 native sensors with zero pending.
The observed transition did not emit a nonempty entity release, so no purge
exchange was required or fabricated. Restricted Luna ordinary walking moved
(-437.12,-449.15,-20.78)→(-438.09,-444.00,-20.81), with the weapon visible.
No assists, combat or bubble crossing were used.

The initial objective has no observed HUD text/diamond. NavMode's “No Tracked
Items” is not proof of a mission-objective failure. Independent retail frame535
contains a3160-bit full Phase0 objective, then572 the same21-bit Phase1 delta as
generated274. A one-off check confirms the shared typed
`initialPlayerObjectiveState` serializes byte-identically to that retail record;
no golden test was retained. Ghidra001de520 resolves the native authority buffer
from sensor+28/+2c and the schema buffer pool. Read-only inspection confirms
accepted phase1 and all serialized defaults match: null references, inactive
timer, zero counters/trailing fields, ten empty waypoints/map=-1. No evidence
justifies inventing Phase3 or geometry. HUD presentation remains unproven;
startup/movement pass independently. Compact proof and screenshots:
`captures/rpcs3/analysis/20260926-generated-bootstrap/moon-startup.json`.

a7950x RPCS3 was stopped before moving the same public RPCN identity to a3950x
for the skip variant. A consistent SQLite backup of its explicitly provisioned
high-level account is now the separate owned3950server `destination.sqlite`.
The original `server.sqlite` (Tower/created-character fixtures) is untouched;
`start-before-destinations.sh` preserves the prior owned startup configuration.
Both servers still use5192. The3950client is compiling from preserved caches.

a3950x5192 independently reached native Ready/Started and playable Moon8.
Its first Circle input revealed the Skip prompt, but confirmation came after
natural retirement; this is not a skip pass. One bounded replay watched native
cinematic-camera entry and sent prompt/confirmation inputs. The first tap preceded
the enabled prompt, the next revealed it, and the follow-up again arrived late.
Started2120frame782 at1790487267.352 and retirement734frame825 at1790487297.909
show normal30.56s completion, then Current8frame848/start850 and Phase1frame857.
No further Moon UI retry was attempted. Skip remains unproven; this is an input
validation limit, not evidence of a server skip failure. This replay also live-
confirms empty C20 before first Current (736→739), followed by successful native
readiness and reentry. Durable Moon evidence now includes both hosts.

### Mars native startup on the same5192 runtime

Native Director Exclusion Zone (`53ad8484`, selector
`088489b69d0510f4b3a6a406`) admitted the separately provisioned high-level
character on a3950x. Current145→clear→145 received full22-record initialization
on each committed client lifetime. Ready1270/Started1294 preceded cinematic
incident2120 at1790487780.609; natural retirement734 at1790487809.274 required
no controller input. Current144/hash4398aad3 at1362 received106 initialized
records at1364; native105 sensors had0 initial-pending, with first-person camera4.
Restricted Luna ordinary movement changed738.54,-390.64,24.19 to
736.73,-392.50,24.03. World and weapon render correctly; no assists/combat or
bubble crossing. Objectivec1799e02/32/1 is accepted nativePhase1, but no HUD
objective/diamond appeared during the bounded observation; a Level Up tutorial
remains visible. This presentation limit is distinct from startup/movement.
No speculative phase or waypoint change was made. Durable proof:
`captures/rpcs3/analysis/20260926-generated-bootstrap/mars-startup.json` and
`mars-first-person.png`. A single subsequent skip trial is gated by the actual
new2120 incident, with timing/screenshots retained, before proceeding to Venus.

The first Mars skip helper held an obsolete file descriptor while rsync replaced
the mirrored trace inode. It sent no input and the movie completed naturally;
this is a harness failure, not a skip result. Reopening the mirror by frame_order
made the single input trial decisive:2120 at1790488223.392, visible Circle Skip
prompt, confirmation8231.216, actual skip incident1393 at8232.145 and retirement
734 at8233.060. The9.67s duration is materially earlier than28.7s natural, then
Current1442094/full106 initialization2096 and first-person camera4. Mars skip
passes; Moon-specific skip remains unproven. No server changes were needed.

After the successful Mars skip spawn screenshot, return-to-orbit stalled at a
black loading screen. Current was explicitly cleared at2197; C25/resource leave
followed at2201/2202; main-session request2203 received resource updates2204/2205
and response2206, then no more keepalives. PINE still reported running and no
explicit server frame rejection was present. This is **unresolved**, not proven
emulator-only and not a Mars return-to-orbit pass. The full ignored RPCS3 log and
server trace are retained remotely; compact final frame metadata is in
`mars-exit-final-frames.json`. The client-only restart was already complete before
a native stack sample could be taken. Same server/binary/DB remain, so Venus
continues from a fresh client process; no code workaround was introduced.

### Venus default and explicit peer-option boundary

Native Director navigation first highlighted The Archive; it was never launched.
Screenshot-confirmed Ishtar Collective (Level11, activitycaa57e4b, selector
08cbfc95d50c10f4b3a6a406) was then selected naturally. On the default peer-option
configuration, primary and auxiliary streams admitted, but no committed Current,
C06 or native sensor registry appeared during the bounded flight observation.
The client stayed animated with BAP keepalives and C0f/S05 heartbeats; native
replication views were empty. A20-second UDP sample contained only client STUN
keepalives and RPCN traffic, no world3074 peer handshake.

The default `-venus-peer-reservation-sequence=false` gates the generated headless
reservation advertisement and outbound STUN PeerAdmission queue. This is still
an existing experimental option. The default selectable-but-loading boundary
remains unresolved behavior, not dismissed as a mere setup error. No default
or catalog override was changed. The next bounded trial enables this option on
the same5192 binary and disposable DB. Historical Aug10 evidence only claimed a
short transient world followed by baboon, not complete Venus gameplay.

Default-mode raw trace archived on a3950x at owned workspace
`server/venus-no-peer-option.jsonl`, SHA256
7745e56ff1ff45d587daf962ad4ad099d3143ac797c256d788dab33578b17bb4.
The owned server startup before this option is saved as
`server/start-before-venus-peer.sh`; capture-free mounts remain unchanged.

The explicitly enabled generated-peer trial reached real transport exchange:
current destination credential registration, server intro and five probes, then
bdDTLS/application control decoding. The client rejected the current connect
attempt with reason2 and join attempt with reason21. The control handler logs
these only after matching the current connection/transaction/session identifiers;
registration and intro used the same freshly published destination security ID.
Three automatic client re-registrations within this one launch used distinct IDs
and received the same refusals. Numeric21 is retained without an invented meaning.
No committed Current/C06/native replication view/playable scene appeared. This
is no Venus startup pass; deeper application peer replication remains unfinished.
No captured control response or client force patch was restored.

`captures/rpcs3/analysis/20260926-generated-bootstrap/venus-startup.json` retains
compact correlation, exact raw trace/UDP paths and SHA256s. Full private logs and
182-packet UDP sample stay ignored on a3950x. All owned emulators, servers,
headless client containers, helpers and trace mirrors are now stopped. The3950
owned `start.sh` is restored to the original `server.sqlite`/shared-Tower setup;
`start-before-venus-peer.sh` preserves destination DB without the option and
`start-venus-peer-validation.sh` preserves the explicit Venus variant. No
production deployment file changed. Temporary remote one-off Go probe removed.

## Sequential handoff: stopped infrastructure and exact source

Latest implementation is unchanged5192; re-hashing all1109 production files at
handoff found no mismatch. All620 tracked/task-added Go files remain formatted,
and `git diff --check` passes. Full Go suite, pinned staticcheckv0.8.1 and focused
race already passed this exact implementation remotely. PostgreSQL, inventory
UI/browser and Docker/build checks remain for the later final-validation stage;
this lane does not claim them. No commit/push/deployment change occurred.

Both hosts retain the owned workspace
`/home/nickgregory/d1-generated-acceptance-20260926`.
All named containers below are **exited**, and PINE reported no RPCS3 process
before client containers stopped. No assists/controller/visual-driver/trace mirror
remain running. Unrelated containers and shared game installs are untouched.

| Host | Owned server | Owned clients |
| --- | --- | --- |
| a3950x | d1-generated-server-20260926 | d1-generated-client1-20260926, d1-generated-client2-20260926 |
| a7950x | d1-generated-server-20260926 | d1-generated-client-20260926 |

Network172.29.26.0/24 remains isolated under
`d1-generated-acceptance-20260926`. Server.10;3950clients.21/.22 and7950client.21.
Server mounts only executable, certs and writable state. Existing client
containers preserve private overlay/cache/ICD configuration and mount the game
lower read-only. Start these existing containers; **do not rerun the early
prepare-remote.py/prepare-7950.py**, whose original provisioning predates the
canonical-only ELF view, public RPCN and strict-auth corrections.

On each server start, assign its two owned STUN aliases immediately (startup has
a short delay). Run these commands on the chosen remote host:

```sh
docker start d1-generated-server-20260926
sudo -n nsenter -t $(docker inspect --format '{{.State.Pid}}' d1-generated-server-20260926) -n ip addr add 172.29.26.11/24 dev eth0
sudo -n nsenter -t $(docker inspect --format '{{.State.Pid}}' d1-generated-server-20260926) -n ip addr add 172.29.26.12/24 dev eth0
docker start d1-generated-client1-20260926
docker exec -e DISPLAY=:99 -e QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms d1-generated-client1-20260926 python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/rpcs3 --boot-path /root/.config/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 1
```

Substitute client2 for the fresh-created Guardian fixture, or the unnumbered
client on7950. Client startup itself only establishes overlay/Xvfb/window
manager; the explicit rpcs3ctl start boots the game. Both CPUs remain LLVM and
Vulkan effective configuration is preserved. Use DISPLAY=:99 and full-screen
screenshots. Client1 on3950 and the7950 client share public identity
RPCS3_7KCJ0UIUcU: **never boot them concurrently**. Client2 uses
RPCS3_zW1vui6EYA. The same-game Mars visual conversation
01a0e164-4a93-7f71-b6d4-4121560aa885 is retired because its game process ended;
start a new Luna fast/low conversation after any new in-world launch.

### DB fixtures and current startup state

- 3950`server/start.sh` is restored to original`server.sqlite`, strict RPCN auth,
shared Tower and Sandbox/auth-service flags. The auxiliary auth service starts
inside the server container and stops with it. Existing expiring API tokens stay
private under`server/auth`; refresh synthetic test tokens explicitly if needed.
- 3950`server/start-before-venus-peer.sh` selects`destination.sqlite` with no peer
option. `start-venus-peer-validation.sh` selects that DB and the existing
experimental Venus peer option. These are owned trial scripts, not deployment.
- 7950`server/start.sh` selects its destination`server.sqlite`, strict auth and
no shared-Tower/Sandbox/peer option. Its server remains stopped.
- Original3950`server/server.sqlite` retains Tower/API and actual-created account
state. Guest public identity currently maps to the newly created account;
`server/creation-original-rpcn-mapping.json` is the private prior mapping if a
later disposable Tower clone needs it. Do not silently overwrite production data.
- **Untouched Guardian starting backup:**3950
`server/fresh-created-before-intro.sqlite`, SHA256
`0e9dc0af1c3217b29733c22a2d2847d93dcefda956c38d13ec8596fd915dd99d`.
Copy to a new trial DB while server is stopped, update only owned startup-db path,
and use client2. Account`rpcn-32d26521a513290b9925b9056f0c6c08`,
parent`4b8a96f857f17b77`, actual-created character`2000000010f35fc8`,
female Awoken Titan/Striker, level1/light0, guardian_intro=true,
first_run_cinematics_played=false, starterversion1. Appearance/progression proof
is in`created-titan.json`. No combat assistance was used during creation.
- Destination DB has separate account`generated-destination`, parent400000000abad13f,
character2000000011f35ec8, rank40XP346000/light8/Marshal-A, explicit history flags
and owned Moon quest provisioning. Local ignored`provision-destination.py` and
`destination-preflight.json` record the exact test provisioning. Reuse DB backup
rather than turning those values into production fallback defaults.

### Exact remote checkout and rebuild procedure

On3950 the retained **offline check checkout** is
`/home/nickgregory/d1-generated-acceptance-20260926/check-common-scene`.
It contains exact current production source and independently verified test
prerequisites. The temporary`zz_validation_startup_test.go` is removed. Do not
mount this checkout into the serving containers.

Workspace artifacts on3950 (also manifests locally under ignored run directory):

- `source-empty-before-current.tar.gz` and
`source-empty-before-current-manifest.json` (1109files, SHA256
`d0352c721c0ae4638f014f9569a5133b9ffae7ae7e0883fb4fcdfafdac5cee96`).
- `test-prerequisite-manifest.json` (2241exact capture/progress evidence files,
SHA256`a8f5fa4005fbdb96cc52762a0fe8f3d7774bb3a2185cba9d680862baa98ecd2e`).
- `d1-v2-server-empty-before-current` and serving`d1-v2-server` (bothSHA256
`51920aafd95ac30314b7465fc0f691778b6e5a7e29c3e173a0f979776184085f`).
- `empty-before-current-go-test.log`, `empty-before-current-staticcheck.log`,
`empty-before-current-race.log`, `empty-before-current-focused.log`.

For a new source snapshot, the local ignored helper is
`.d1/runlogs/generated-acceptance-20260926/snapshot.py LABEL`. It uses
`git ls-files -co --exclude-standard` over internal/v2/tools/go.mod/go.sum,
includes untracked implementations and hashes each actual file. Copy the resulting
source-LABEL archive/manifest to a new owned checkout or carefully sync removals
against the prior manifest; HEAD alone is insufficient. Reuse only hash-verified
capture/progress prerequisites from the offline checkout, adding any new test
prerequisites. Run full`go test ./...`,
`go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...`, applicable race/CI
checks and formatting. Build on3950 with
`CGO_ENABLED=0 go build -o ../d1-v2-server-LABEL ./v2/cmd/d1-v2-server`;
record its SHA256 and stop the owning server before replacing the bind-mounted
executable. Re-read current CI for PostgreSQL/UI/image checks before final push.
Archive trace files before restarting a server, because startup truncates them.

### Remaining acceptance and diagnosis

Passed: generated signed manifest/strict login/nondefault roster+inventory,
actual UI character creation and reconnect, live supported Sandbox mutations,
solo Tower NPC roundtrips, shared mutual visibility/rejoin/loaded-survivor host
migration, Moon natural startup on bothhosts and movement, Mars natural and
actual early skip startup/movement. Tower/creation evidence is on3a2098ad;
latest common lifecycle5192 has complete static regression coverage and live
Moon/Mars acceptance. Do not silently relabel older live runs as5192.

Still unproven: Moon-specific skip; initial Moon/Mars objective HUD text/marker
(nativePhase1 accepted and retail defaults matched); Venus initial world/objective
(default flight, enabled native refusals2/21); Mars skip-run return-to-orbit stall.
The Venus application replication limitation predates this conversion; default
selectability and the new refusal21 require separate diagnosis. The Mars exit
stall is unclassified, with raw trace/hash retained, not attributed to emulator
or server without further evidence. Full Guardian/City/story/public/Lair gameplay
and reward/API-in-mission sparsity remain the next gameplay lane after the queued
runtime-key allocator correctness fix. Docker capture removal follows acceptance;
no packaging change was made here.

### Configuration provenance correction found during the next Guardian lane

Restarting the stopped3950 client2 container recopied its persisted `config.yml`,
which still selected PPU static/SPU dynamic interpreters. The next lane caught
this in the effective RPCS3 log before login and corrected both persisted and
effective settings to LLVM. Client1's persisted input file had the same stale
values and was corrected while stopped. Thus the handoff statement that LLVM
configuration was preserved across container restart was incorrect. Existing
effective client1 logs `host-pre-admission-stall-rpcs3.log` and
`mars-exit-stall-rpcs3.log` independently confirm both LLVM decoders for those
historical runs. No retained effective client2 log establishing the exact shared
or creation run decoder modes was found; their visual/protocol observations
remain evidence, but their LLVM configuration claim lacks durable independent
confirmation. This does not retroactively classify those sessions as interpreter
runs. The fresh Guardian trial restarts under verified effective LLVM settings.
