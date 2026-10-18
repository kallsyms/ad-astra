# Ordinary public population repair — October 16, 2026

Starting revision: `170db094`. Scope: shared ambient generation and a reviewed
ordinary subset across destinations. Nexus/Pits private encounter changes have
separate owners/logs. The October16 population audit and the coordinator's
uncommitted notes were preserved.

## Offline implementation

The old `ambientSquadName` filter excluded every Moon/Mars squad and all Venus
map15 squads. It also admitted only sibling0. Dreadnaught's normalized encounter
catalog existed but had neither public-world registration nor AI-objective
metadata used by the generator.

Added a separate source-bound eligibility manifest for 53 ordinary group1
controllers: Moon13, Mars14, Venus5 and Dreadnaught21. Raw scene states are public;
exact squad/objective placements belong to group1. Every newly eligible objective
has one authored policy. Multi-policy route choices remain excluded rather than
being assigned the first row. Dread metadata was joined from the same independent
raw extraction, only for reviewed controllers. CandidateSet0 is explicit; all
reviewed category template alternatives agree across the three authored arrays.
Demand remains one actor/category inside the retained scene budget, with the
existing stable seed ordering. No mission-label seed, replay, diagnostic flag,
transport helper or blanket family activation was introduced.

The eligibility loader eagerly resolves every manifest entry, checks unique
scene/controller/objective identity, group1 ownership, source hashes, sole policy
and nonempty set0. This prevents a stale manifest entry from silently disappearing.
Adding Dread population registration exposed a separate collectible-loader
coupling; collectible coverage now retains its existing four-world list instead
of assuming every population catalog has reconstructed harvest controllers.

Evidence: `captures/ps3/analysis/20261016-public-ambient-policy/source-contract.json`
and its README/extractor. It preserves raw descriptor bytes/offsets and normalized
candidate/initializer/objective metadata. The inherited audit's raw full rosters
remain ignored; these scoped source witnesses are durable.

Meaningful tests cover independent raw descriptors/categories/candidates,
ordinary default-budget population in Moon/Mars/Venus/Dread, siblings sharing
objectives, explicit candidate selection, empty-set0/multi-policy/source-change
rejection, actual event/quest/Taken/transport/power negative controls, and single
shared generation/owner/clear behavior. Existing admission/reconnect/clear tests
were expanded to new Moon/Mars/Venus scenes and ordinary Sunless's Dread world.
Dread Patrol's Quest adapter has no separate WorldCatalog, so the Dread world
lifetime regression uses the ordinary Sunless selection that actually admits it.

## Native acceptance plan

Assigned approved host: a3950x. Reserved identity: RPCS3_vuslX8mYcR. New isolated
trial/profile/database/container only; shared runtime mounts remain read-only.
Use ordinary Cerberus and Sunless starting areas to inspect newly eligible Mars
and Dread squads, require native allocations/visible enemies/real attacks, and
check retained clear/reentry. Nexus/Pits workers validate their Venus/Moon starts.
No full strike replay is needed for the population boundary; shared ownership has
focused behavior coverage and existing native acceptance. Results and native
limits will be appended after the frozen integrated build is available.

## Native preflight correction

Candidate1 source archive SHA256
`efeeb542328a1225e67c1b2fa65207cbf1726aa4fb0688fa21c5ca2947b244cf`,
server `a280f242ec6370d150eb951c6ac34fced216008c699c3d1468e1068c09610af4`.
Reserved vusl credentials derived from the root account list hit an external
RPCN reset after valid handshake/protocol negotiation. The coordinator released
vusl and reserved the unchanged preserved RPCS3_3c8hMRy3CA sleeper profile, whose
source client was independently idle. The preserved profile logged in normally.

An initial standard insecure-auth/IP-bound harness then returned SignOn503:
existing IssueLocalLogin uses the unscoped store, while the copied snapshot has
six accounts; IP bindings apply to BAP. Restored the original source launcher's
complete signed-auth configuration and matching issuer/account identity, in the
new own server only. No production auth code or fixture mutation. Preserved
initial traces/logs, used a fresh traces-signed directory and restarted only the
owned emulator. PID3489 reached actual SignOn200 at03:59:22.989Z October17UTC.
These were pre-game harness boundaries, not ambient allocation failures.

## Native acceptance and teardown

The final owned trial used preserved RPCS3_3c8hMRy3CA on a3950x, custom emulator
SHA256`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`,
LLVM PPU/SPU, and signed-manifest ELF SHA256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Private upper/license/config were isolated, shared runtime read-only. Emulator
PID7832 was the sole owned controller. The coordinator ran the full Go suite and
pinned staticcheck on the clean integrated candidate1; both passed, with no source
drift. Our focused public-world and collectible/mission-group checks had passed.

Sunless was initially absent because the unlocked starting fixture lacked its
owned quest. With client/server stopped, the existing helper39066 prepared only
the incomplete owned objective0xc78202db on the disposable DB. The pre-change DB
backup and helper receipt were retained. The restarted client selected ordinary
Level36/Easy Sunless2450352219, not its alternate quest-strike mode.

At native Current152/map19/state0, all ten reviewed Dread controllers allocated
one member each. Every actor/entity handle resolved. A second independent census
resolved the same owners at changed positions for all ten. The source spawn
sightline was obstructed; no owned attack or kill was claimed there. The bounded
followup ended and normal Ghost→Orbit controls returned the client to Orbit.

Ordinary Level20/Easy Cerberus51311973 admitted next in the same main session.
At settled Current112/map14/state0, garage controllers77e0c26a/F1:36 and38
allocated3+2 members. All five exact owners resolved and moved2.0–10.6m between
censuses. The tool's native `definition` field initially appeared different from
the candidate definition. Independent raw descriptors resolved the distinction:
native80d12d62/63 are descriptor/config tags, which reference nested candidate
definitions80d12d29/2a. No source guard was relaxed and no output schema changed.

The existing supported garage floor270.38/-71.89/31.40 was reused with unchanged
selector/current/loaded-current/player/physics/settling guards, then recorded as
`tools/input_examples/routes/cerberus_garage_ambient.json`. Visible native Level16
Legionaries approached and attacked. One bounded L1+R1 rifle burst consumed
72→61 ammunition, and the screenshot shows a partly depleted targeted Legionary
bar plus incoming damage. No owned kill, full clear, native world reentry,
results or reward proof is claimed. Those clear/reconnect/ownership boundaries
retain focused offline behavioral coverage; no extra multiplayer trial was run.

Assistance was explicit and bounded: Dread's combined player vitality helper
scaled maxima100x/refreshed damage and stopped safely when the player lifetime
retired at Orbit. Inactivity assistance restored its original900000ms setting.
Mars combat had no active vitality/super helper. No enemy health, sensor or
completion counter was written. The supported-floor route affects only the
owned player.

Sunless's auxiliary teardown logged `entity withdrawal lost its source lifetime`
at04:25:58.734Z October17UTC; source activity closed at04:25:58.893Z. The coordinator
traced this to the existing commit guard rejecting an obsolete prepared withdrawal
after source retirement. The same main session admitted Cerberus at04:28:01.228Z
and played successfully. This warning is retained with a frame-order window;
it is not reported as a clean native teardown/reentry pass or an active ambient
failure. No protocol rewrite was added.

Durable compact native evidence, exact identities, C06 observations, fixture and
teardown receipts are in `captures/rpcs3/analysis/20261016-public-ambient-native/`.
Bulk media, private config and credentials remain isolated/ignored. Only owned
helpers and RPCS3 PID7832 were stopped; status then reported processes[]/no PINE,
and both own trial containers were stopped. Shared runtimes and other workers'
processes/profiles were preserved.

The bounded scope is complete:53 source-reviewed ordinary controllers, explicit
candidate set0 and sibling objective binding, offline negative/lifetime tests,
and scoped native allocation/movement/use. Unreviewed/multi-policy controllers,
retail scheduling/respawn parity and native clear/reentry remain outside this
acceptance. Pregame identity/auth harness errors were superseded by successful
signed admission; the teardown warning remains disclosed.

## Retrospective

The static failure was naming-based eligibility: ordinary Moon/Mars families
use different authored prefixes, and sibling1 remains a real controller even
when its objective is shared. Dread registration also exposed an unrelated
collectible-loader assumption, fixed by retaining the independently supported
collectible catalog list. Exact group1 descriptor/objective joins and a separate
manifest resolved eligibility without broadening generic catalog metadata.

Source evidence did not recover every route choice or retail scheduler. Requiring
one authored policy and explicit nonempty candidate set0 kept those uncertainties
out of the new normal population path. Native motion and rifle damage then
confirmed allocation/use separately from alive/terminal/clear claims. Native
resource headers must be compared with raw descriptor/config identities, not
the nested candidate-definition field; the Mars check caught that distinction.

The next trial should reuse the coherent working signed RPCN/profile/account
configuration from the outset and inspect required owned quest admission before
boot. Scope native checks around exact controllers and qualified floors early;
the bounded garage reuse supplied better evidence than prolonged sightline
hunting. Leave obsolete teardown publication diagnostics visible and distinguish
them from active gameplay failures rather than broadening this population task
into a protocol rewrite.
