# 2026-12-01 — Orbis native fireteam trial

The first acceptance boundary is two independently authenticated native clients
in one actual fireteam and admitted world. Require each client to render the
other's ordinary input-driven movement, then observe ordinary departure and a
fresh join with the correct participant and admission generations. The shared
Tower is the base-game social candidate; fresh characters first have to reach
orbit normally. Prior solo Tower runs timed out while loading their initial
slice. See [the previous multiplayer review](roi-multiclient-preflight.md) and
[the PS3 fireteam baseline](../../notes/friends-and-fireteams.md).

## Lab and renderer

The isolated working directory is `~/d1-ps4-party-20261201` on `a7950x`.
At preflight the host had 32 logical CPUs, 40 GiB available RAM, approximately
71 GiB available disk, an idle RTX 3060 Ti with 8 GiB dedicated VRAM, and an AMD
iGPU with 512 MiB dedicated VRAM. `a3950x` had 32 logical CPUs, 45 GiB available
RAM, approximately 70 GiB available disk, and an idle RTX 2060 SUPER with
8 GiB VRAM. The known-good AMD host `epyc2` still hosted the three existing
activity sessions and their independent providers. Their controllers and GPU
budgets were kept available throughout this trial. The game source remains at its
existing private location; one new 52.7 GB copy was scheduled to fit on
`a7950x`. Packages travel over a short-lived mutually authenticated connection
between the two lab hosts. The receiver runs the supplied full SHA-256
manifest verification before use. Game mounts are read-only.

The runtime images on `a7950x` have the same IDs as `epyc2`:

| Image | SHA-256 image ID |
| --- | --- |
| `d1-ps4-lab:build` | `8436a2b28c82781d4a5330d8bb51793384b33729be26e36d28c1e7e4c4bbc7a1` |
| `d1-ps4-lab:net` | `1d8cc44066a1bc888f34f3839a3c8f229f7faa7d7fb52d8cb74f13ac720a1c9c` |
| `d1-ps4-lab:gpu` | `88231404a2b59a4885ac25eda814ac8c59b8c14e3513bdc158f5ecc1a12b6434` |

The unchanged copy-buffer shadPS4 binary has SHA-256
`9a5b1f07f2e96e0749fc095ee83ac96106692b9746b6070b0f0130722edb7b79`.
Exact-image Vulkan selected the RTX 3060 Ti using driver 580.178.04.
The private Sway/pixman Wayland trial reached Vulkan device creation and
crashed in `Vulkan::Swapchain::FindPresentFormat` before guest startup. GDB
located the fault with the network disabled. Sway/GLES2 on the iGPU rendered
`vkcube-wayland` on RADV. With a private Xvfb display, the NVIDIA device
advertised usable XCB/Xlib formats and `vkcube` presented 30 frames. Xvfb is
the emulator trial's display backend and the NVIDIA GPU runs Vulkan. The exact
build image also rendered the 30-frame Xvfb control on the RTX 2060 SUPER with
driver 535.288.01. Its package storage and guest startup remain unqualified.

## Provider and game services

The single authorized disposable provider starts from an empty database on
the dedicated internal bridge `d1ps4-party-net-20261201`. It uses the ordinary
ShadNet register/login and AddFriend protocol. Two new distinct subjects logged
in and mutual friend requests succeeded. The profile generator stores these
credentials only in the two private profile files on the host. The provider
enables its scoped `CUSA00219:0` private multiplayer feature. Neither account
has a copied character, copied save, or expansion grant. No live provider,
controller, game database or existing account was modified.

The provider and game server share one namespace so the game server can verify
OAuth through loopback WebAPI. The clients have separate namespaces, expected
bridge IPs `.21` and `.22`, separate Xvfb displays, settings, cache, saves and
controllers. They point at the same provider and empty game server SQLite DB.
The HTTPS, BAP, catalog upstream and world endpoints are on `.10`, and primary
and alternate NAT addresses are `.11` and `.12`. Each client has its own
loopback signed-catalog verifier for the shared upstream. The private listener
inspection confirmed TCP 443/8080/10000/30001/31313/31315 and UDP world 3074
plus STUN 3074/3478. The private HTTPS root and manifest each returned 200.
The catalog verifier requires an HTTPS upstream when it is outside its
own loopback. The initial HTTP upstream produced Nightingale after a valid
SignOn. Using the shared private HTTPS endpoint and trial CA retained normal
TLS and signed-catalog verification. Both guests subsequently completed
separate OAuth, SignOn, package registration, BAP sign-in and opened the
first-run setup UI.

`NetUtilInternal::RetrieveIp` opens a TCP connection to the literal
`1.1.1.1:80`. On an internal bridge with no default route it returned
loopback. A trial-local TCP listener on the private backend and a scoped
output rule in each owned client namespace let the unmodified helper learn
the actual bridge IP. The matching connection remains on the internal
bridge and delivers no application bytes. The first route-only attempt
left `.22` stuck in SYN-SENT, and the listener and paired output redirection
resolved the issue. The listener observed actual connections from both `.21`
and `.22` before native sign-in. No host route or firewall rules were changed.

Private wrappers `start_server.sh`, `start_client.sh` and `provision.py` and
the captured Go source remain in the trial directory. The exact Go file
digests are in `source-manifest.sha256`. The server was built with Go 1.26.3
and has SHA-256 `a2309c0d64e0cd541730c6ddc08aea73bbfb78b79556e7b77073a67cb9778f1a`.
The exact private-feature provider binary matches SHA-256
`052670dd388fd45f65896db5014728139e183ff8b1ed3914532b10db0b08c31c`.
The controller and render evidence belong under the corresponding `runs/`
profile. Startup and transport logs can contain private service state and
remain on the lab host.

## Fresh character creation

The exact receiver verified all 2,105 package sizes and original SHA-256
digests. Both 720p clients rendered and accepted ordinary setup and creation
input. An independent read-only SQL check counted two characters, two owning
accounts and two distinct native character keys. The classes were level-one
Titan and Hunter. Both consoles entered the ordinary character prologue. No
game DB seed, commercial entitlement, progress snapshot or player assist was
used. The authority DB has two accounts, one mutual friendship and zero
entitlements. Aggregate GPU observations on the RTX 3060 Ti were about
1.3 GiB at first-run setup and 1.65 GiB at character creation. The two prologue
clients used about 1.80 and 1.68 GiB of cgroup memory and 1.97 and 1.96 CPU cores
at one concurrent sample. These figures characterize the initial screens and
movies. In-world capacity requires separate measurement.

## Public peer cache and native retest

Both original clients passed `setup:orbit` and then disconnected at automatic
activity session creation. Each authenticated main connection failed server
publication with `unknown public resource token 0444d2d9`. This occurs with
the shared public peer cache enabled. The compact activity row is native
schema `80801810`, descriptor anchor `0x133eb00` in the installed 56578
executable. It inserts an optional signed 16-bit scalar at class offset
`+0x0a` before the class byte. The compact and two public link graphs differ
from the PS3 baseline only at this compact root. The checked-in schema
override regenerates exactly with 233 reachable descriptors and 45 overrides.

The public cache now merges each row using the authenticated build's checksum
and full schema, including recursive native fields, and native compact deltas
use the same build-specific writer as initial snapshots. The legacy peer path
keeps its layout and wrong-build updates still follow the unknown-token
rejection. The completed focused Go cohort passed in 1.296 seconds. The first
test invocation lacked its retained native Tower fixture. Adding that exact
tracked fixture to the remote source snapshot resolved the test prerequisites.

The rebuilt server SHA-256 is
`063267145b03c3b8f0e452a5f906294fbc5483e3e1ad22897c12fd5ed7f55c70`.
Both existing test Guardians reappeared on their respective selectors and
passed the former disconnect. They independently formed activity streams,
loaded and synchronized the opening `PRV113.1` region. This step establishes
co-resident clients and two successful local starts. The two clients still
have independent activity instances at this point. The pre-fix evidence is
under `pre-compact-fix/` on the lab host and the retest trace is
`state/traces-compact/`.

Both clients then synchronized playable `PRV112.1`, rendered the highway and
accepted ordinary controller input with distinct local bodies. A read-only,
build-guarded position probe observed the Titan move from
`(376.950,-958.500,9.848)` to `(376.073,-959.414,10.027)` and the Hunter to
`(378.083,-957.462,9.966)` under opposite strafe inputs. Each native body
handle remained stable during its movement sample. Aggregate GPU memory was
4019 MiB of 8192 MiB. Container snapshots showed 2.263/2.141 GiB RAM and
1.670/1.720 CPU cores for the Titan/Hunter. The focused Go race run passed in
3.068 seconds. These were two separately admitted solo worlds and qualify lab
co-residency and local input liveness.

## Native friend presence boundary

Each Destiny roster displayed the other provider identity. Opening the native
friend card yielded View Profile and a disabled Invite to Fireteam, with no
Join action. View Profile opened successfully and the Destiny tooltip showed
the other player Online. An ordinary change to Public on the prospective
host produced the same card. The main streams emitted only their own initial
identity lookups, with no remote resource6 or resource7 subscription.

Both clients publish live gameData through their own authenticated platform
sessions. The provider delivers the corresponding presence pushes to the
other real friend. Destiny requests basic `primary` presence and separately
requests `friendList?presenceType=incontext&filter=incontext`. The provider
reported no known Matching2 communication ID for either client. Its existing
in-context list requires identical nonempty Matching2 communication IDs, so
the social request excludes both genuine online peers with this launch path.
Basic online presence remains available. No authenticated body or raw peer
record is included here.

A separate candidate provider source copy honors known communication IDs and
matches unknown-communication-ID sessions only for two visible online friends
on the same authorized private title who have each published their actual
live gameData. It uses the existing explicit private multiplayer scope. Its
source delta is `0003-private-title-friend-context.patch` under the isolated
`~/d1-ps4-lab/roi-raid-party-20261201` workspace on `epyc2`. The patch has
SHA-256 `ec5e1a1612bb2d68ccfa4fe39a5da0a780ef3cd9e0e3f745148f1a8d79dce651`.
The candidate built in the same private net image with SHA-256
`68fc278e9c0eeec7c7678fd1b7f75ee911032c6570bc0bb9dbbafe8961abe767`.
The original party containers were stopped
and their dedicated bridge removed. `a7950x` returned to 77 MiB and 0% GPU
use at teardown. The original private provider and shared game DB have
consistent backups. `start_network.sh`, `start_server.sh`, `start_client.sh`,
`press.sh`, `capture.sh`, and `stop_party.sh` are retained on `a7950x`.
The candidate provider is selected by `start_network.sh shadnet.party-context`
and uses a fresh namespace with the exact same two accounts and game DB. Its
native trace is under `state/traces-provider-context/`.

The exact candidate binary passed an isolated provider protocol matrix with
reciprocal same-title context, different-title exclusion, empty game data,
Appear Offline, bearer ownership, signout eviction and fresh-data-only rejoin.
Disabling the private scope kept the successful basic presence response and
excluded the context detail. The first fixture attempt had pending client
version admissions. The corrected loopback matrix disabled the version wait
only for its disposable test clients. The real game clients kept normal
version reporting and both authenticated with title `CUSA00219`.

In the real native comparison, the other Guardian's class and level appeared
on the friend card. The main stream emitted a remote C17 and a resource6
subscription for the first time. The Join action was present and its actual
hover text required **Return to Orbit** while the caller was in the tutorial.
A longer ordinary **Leave Game** input confirmed that the first-run tutorial
returns the caller to character selection, with native reason
`switching_character`. This verified the separate onboarding constraint.
The before/after card captures are `runs/peer-a/friend-actions.png`,
`runs/peer-a/friend-public-control.png`, `runs/peer-a/candidate-friend-card.png`
and `runs/peer-a/orbit-friend-ready.png` on the trial host.

For the orbit comparison, a stopped consistent copy of the isolated DB
supplied each existing owned character with the source-qualified Arcadia
Class Jumpship through `Store` grant/equip and set the normal post-onboarding
starting profile values. The fixture is explicitly supplied starting state.
It leaves both level-one characters and their actual authorities intact. An
independent SQL comparison verified the original account, activity instance,
activity award and platform offer rows were unchanged. The untouched genuine
first-run DB remains available alongside `state/prepared-orbit.sqlite` and
the private, reproducible `d1-party-orbit-fixture` source. The orbit trial uses
`state/traces-prepared-orbit/` and the same two existing provider logins.

## Native orbit join, leave and rejoin

Both prepared Guardians reached usable orbit. Ordinary Roster → Friends →
Join Fireteam caused the guest's native resource7 subscription and a real
direct secure connection to the leader's namespace. The leader accepted the
guest into slot 1 and received join-complete. The guest's native Roster
displayed both Guardians and the correct Fireteam Leader. The leader's orbit
displayed both Guardians as well. The guest chose **Leave Fireteam** and
**Proceed**. The leader's native Player Left notification and single-member
roster established actual departure. The guest repeated the ordinary join,
and the leader accepted slot 1 again with a fresh join-complete. The two
secure connection measurements were 234 ms and 200 ms. The same authenticated
character identities and host were used throughout.

Private screenshots `native-first-membership.png`, `paired-orbit.png`,
`after-native-leave.png` and `rejoined-orbit.png` are retained under the
respective trial profiles alongside the raw transport logs. Both real native
clients were involved. A count of the leader's retained native console has
two join-complete messages. During paired orbit and Director use, a GPU sample
showed 1642 of 8192 MiB in use at 35% utilization. Container samples showed
1.986/1.823 GiB RAM and 1.739/0.859 CPU cores for the guest/leader.

### Shared-world selection boundary

With both Guardians still on the same fireteam, the leader opened Set
Destination and selected the Tower icon through the native Director. The
card showed **Requirements Not Met**, and Cross left the group in the
Director. Earth opened its map, but the base activity markers were dormant.
Full native screenshots are under `runs/peer-b/` as `tower-node-hover.png`,
`tower-requirement.png` and `earth-map.png`. This run established no shared
destination admission, authoritative shared scene, or replicated movement.

The installed activity array `80a63a73` identifies the Tower as index 1 and
public hash 3743955707. The public world runtime index is 64. Its global
requirement group `c6cd9e47` in `80a5ffb0` lists the same two expressions
for leader and member. They are `419 OR 440` and `2668 OR 440`. The native
metadata `80a5ffcd` and reverse source table `80a5ffcc` resolve 2668 to
`full.sku` account offer 218, public `78e1f4b0`, mapped by installed offer
`E0000001`. Flags 419 (`0d276286`) and 440 (`f9f018c9`) have no persisted
source in that mapping. The same group is on Restoration, The Dark Within,
The Warmind, Cosmodrome Patrol and The Devil's Lair. The Reef uses a
separate direct `2668` predicate. These predicates identify base ownership
as an unresolved admission input and leave the computed values unknown.
The test subjects have no recorded entitlement claims. The native local
reported full-SKU key does not confer independent ownership authority.
The current provider purchase projector qualifies the independent Rise of
Iron and Taken King labels. It has no qualified `E0000001` label join. The
installed Wrath, Wretched Eye and Iron Temple descriptors use different
requirement groups, so an ordinary Rise of Iron destination remains a
candidate if each independent subject has source-qualified access.

The isolated clients, server, provider, route listener and bridge were
released at `20261202T030948Z` UTC. Teardown logs, both DBs, package assets
and screenshots remain in the private `a7950x` trial directory. The GPU
returned to 77 MiB at 0% utilization. The latest disk sample showed 17 GiB
free. Existing gameplay stacks on `epyc2` and the other NVIDIA host were
untouched during native validation.

## Scale gate

Measure each client's peak dedicated VRAM, private RSS, CPU and advancing
guest frame cadence in the same rendered scene. Start the second client only
when the first leaves enough room for a second comparable load plus display
and transition spikes. If one 8 GiB device cannot reliably host a pair,
qualify a second dedicated host and actual bidirectional private routing of
each advertised peer endpoint. The provider and gameplay DB remain shared.

After the two-client join, movement and leave/rejoin boundary, repeat with a
third new provider subject and independently created Guardian. Qualify the
exact normal raid build's private feature and entitlements for each subject
independently. Use actual authored mechanics that require distinct players.
Six follows only after the measured three-client capacity, genuine scoped
accounts, simultaneous gameplay and explicit GPU allocation support it. The
preflight figure of six clients at 16 CPUs each exceeds the 64 logical CPUs
on `epyc2` before counting any other work.

## 2026-12-01 local RoI/TTK subjects and Iron Temple launch

The approved local campaign configuration is reproducible per subject. An
isolated snapshot of the party provider retained the two independently
registered accounts and mutual friendship. A separate disposable operator
authenticated on loopback in a container without a network interface. The
normal private admin API issued and read back each subject's own unified,
active, nonconsumable Rise of Iron and Taken King grants for `CUSA00219:0`.
Each subject started with zero grants. Both stayed non-admin. The operator
logged out, the admin configuration was disabled and the container stopped
before game boot. The original provider and its zero-grant control remain
available.

The existing AppContent fixture generator used each subject's own exact title,
service, label and operator audit to generate a separate protected opt-in
file. The unchanged campaign-compatible emulator reported `E010000C` and
`E010002E` through normal enumeration. The ordinary authenticated `0x0015`
refresh independently approved both keys for each account through the
private provider. Each account's runtime persisted key set contained only
those two keys. No external commerce service or retail license was involved.
The native Maximum Trial Level prompt confirms the separate base SKU stayed
unqualified.

On the stopped game DB copy, the rank fixture initialized the two source XP
slots with 346000 XP per Guardian and synchronized the cached level to the
derived rank 40. The canonical offline campaign Store fixture then supplied
the thirteen ordered claims per Guardian, with native scalar159 at −1 and
no gameplay-completion receipt. The account rows, character identities,
platform-offer rows, activity-award rows and instance rows were independently
compared unchanged before live boot. Both Guardians retained Light 0. The
private fixture sources, receipts and logs are under the original trial root.

Both clients reached orbit and the normal friend card produced a new accepted
native join. The leader selected Iron Temple in the Earth Director and used
the green Launch action. Both clients advanced through matchmaking to
`setup:activity_host_setup`. The leader's normal selected-account peer
reservation reached the server and returned `activity does not support
cooperative mission admission`. The leader received Honeydew, the guest
received `error.fireteam_rescue`, and both returned to orbit. Screenshots and
raw private logs are under `runs/` and `state/traces-sandbox-orbit/`.

The matched installed world manifest has SHA-256
`3ce3f398ff6f5b209e7690565bdfd6859f7dbb1e1ea3754dcd70984a3a4ee262`.
Iron Temple hash2319702946 declares `maxParty=6`, `maxPlayers=16` (activity
row SHA-256 `e8b8a21e581253cc5e181e1ab31184fb4f020a77583c43f189f9c23a8eab891c`).
Wrath hash260765522 declares `maxParty=6`, `maxPlayers=6`, recorded in the
[raid identity extraction](roi-raid-identities.json). Tower uses its separate
shared destination path. The selected-account group change uses the explicit
`maxParty` capability for Iron Temple and the still-unregistered Wrath
candidate. Existing Story/Patrol defaults, unsupported categories and Reef
keep their current behavior. The ordinary verified host reservation and each
subject's independent live admission remain mandatory.

The first capacity retest used server SHA-256
`0764281f7907ac48b47db976e9be89ac0b7618988633c010e012b47c91883577`.
The same normal Iron Temple Launch produced an accepted leader C0c and an
independent guest C03. Both clients reached `activity:in_world` at
`PRV08.08`. With the Hunter's camera and input held fixed, an ordinary 650ms
Titan right strafe and 550ms forward movement moved the Titan nameplate and
visible model across the stairs in the Hunter's render. With the Titan held
fixed, the Hunter's 600ms left strafe and 475ms forward movement changed the
Hunter's visible location from the wolf pedestal toward the nearby chest.
The six private `sandbox-capacity-{a,b}-move-{before,after,forward}.png`
observer captures preserve both directions. Some avatar surfaces were
missing in both renders with the starter loadout. The solo position probe
refused a multi-player table and its guard was left unchanged.

A sampled in-world GPU load was 4118 of 8192 MiB at 69% utilization.
Container snapshots were 2.534/2.524 GiB RAM and 1.750/1.806 CPU cores for the
Titan/Hunter. This sample qualifies a two-client social scene rather than a
combat workload or a three-client GPU reservation.

The Titan used the native touchpad Nav menu, **Leave Fireteam** and
**Proceed**. The Hunter stayed in the scene, showed **Player Left** and the
Titan returned to orbit. The durable Titan participation became inactive.
The first direct rejoin reached another accepted C0c, then failed the exact
C03 reservation claim. In `state/traces-sandbox-capacity/` C0c connection2
frame1142 and C03 connection4 frame1170 match on all five 8-byte identity
components and the host token, just as at first launch (connection2 frame316
and connection3 frame332). About 40 ms after the second C0c, the guest's
same-selection Director callback replaced the pending aligned view with a
fresh independent instance. The original C03 validation correctly refused
the now-unreserved view. A late post-departure C15 also drew the existing
terminal-cleanup rejection after the Titan's departure; the Hunter's stream
and the return to orbit held. Both clients and bridge were stopped during
offline diagnosis and the card returned to 77 MiB at 0% utilization.

### Rejoining the original Iron Temple

The scoped same-selection handler retains only a current Orbis guest facade
with an exact active manager, reserved slot, current selected account and
character, and an outstanding reservation from the verified host. The original
full C03 identity/token/generation validation still owns admission. In the
role-reversed native retest, the host reservation arrived before the later
guest Director selection again. The callback now retained the reservation
through direct C03, exposing a second fault at primary recovery. A completed
C0e left its empty primary socket attached to the old facade, and the durable
participant row could remain active. The previous inactive Titan snapshot
was taken after the failed rejoin had already replaced the facade, so it did
not independently establish inactive state immediately after C0e.

The corrected leave path deactivates the exact durable guest participation
after its owned publication drains, retires the current primary and detaches
its service lease. Re-admission through the same live host is a fresh guest
admission. A delayed close only releases its own old transport resources.
It cannot clear a newer slot incumbent or turn that newer row inactive.
Regression controls cover the initial C03, reversed callback order, wrong
selection or character, expired manager, unrenewed departure, durable normal
leave, and delayed old cleanup after both normal rejoin and transport-loss
replacement.

On native server SHA-256
`0d8420da5dc321064a0283ff2023bfc4178513bdc4feadf1409a2ae1a9f59295`, the
two real Guardians joined Iron Temple normally. The guest's DB row was
active on the selected host instance. After the guest confirmed **Leave
Fireteam**, the host stayed in world and the guest reached orbit. A read-only
audit before any further selection found the same row inactive. The guest
selected **Join Fireteam** through the ordinary roster. The host stayed in
its first `activity:in_world`, while the guest reached its second one. The
same host instance, guest account and guest character row became active with
a later admission timestamp. The surviving host's native in-world roster
again showed both signed-in members. The guest moved its local view after
rejoin. The fixed-observer reciprocal movement evidence is from the earlier
shared-world interval before departure.

`state/traces-sandbox-departure/` holds that exact run. Initial accepted C0c
connection2/frame334 was followed by guest C03 connection3/frame349. Guest
C0e 3/616 was followed by host C0d 2/623. The final native rejoin sent the
guest Director callback at 0/757, host C0c at 2/760 and guest C03 at 4/783.
The final native arrival order puts the selection before the reservation.
The native run with the opposite arrival order is retained separately under
`state/traces-sandbox-rejoin/`, and the offline regression exercises the
host reservation before the late same-selection callback and full C03.
The two opaque identity records and service token were compared privately.

The final healthy old transport still logged a warning on its terminal
C15. Two role-reversed native captures independently produced the same
14-byte body with SHA-256
`272e7681ed77e30463d4396e6f221763b4e1c9dadef81954e9141ba6c753c12f`.
Its only identity field is profile discriminator 0 with value 4. The
Current is empty, flags are zero and no Requested, reset or entity authority
is present. The exact body can now drain silently after the completed,
authenticated Orbis guest leave. This offline retest preserves the normal
token, generation, source, build and retirement checks and never applies
its fields to any incarnation. The optional old-stream classifier is covered
by the captured-body regression, without another native restart.

The trial retained a practical UI limitation. A warm roster can display a
peer's stale **In Orbit** subtitle while the peer remains in Iron Temple.
The receipt and observed world states, rather than the subtitle, establish
live admission. Two cold simultaneous logins sometimes populated the full
friend card in only one direction during the measured startup window. The
ordinary join was repeated using the direction that actually exposed it.

The focused final BAP cohort, including the captured tail and stale token,
discriminator and generation controls, passed `-race -tags lockorder` in
10.288 seconds. The final native run ended at 20261202T040406Z UTC. The
isolated containers and bridge are gone, the GPU was at 77 MiB / 0%, and
15 GiB of disk remained. The original no-grant provider is still separate.
The two private opt-in files were archived under
`provider-sandbox/retained-profile-optins/` and removed from the stopped
active profiles. The independently verified sandbox database, screenshots,
the read-only audit `sandbox_departure_audit.py`, the separately authorized
provider snapshot and raw traces remain under the same private trial root.
