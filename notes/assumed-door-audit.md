# Assumed door barriers and current script progression

The offline `v2/internal/missiondoors` checker models a reviewed placed door as a
progression barrier under an explicit **assumed successful endpoint**. It is
separate from `missionconstraints` evidence tiers. Command intent, source render
bounds and opening targets do not establish native publication, settled collision,
walking support or a complete physical route.

The reusable checker and reviewed contracts originated on script-verification
revision `9385bce9` (October 16). The current selective port keeps its 118 gate
groups and 69 event contracts, adds constructor-only First Firewall doors and
Shadow Call gantry support, and accounts for all 53 current gameplay activities.
Six film rows are counted separately. Broad derived geometry/media and the old
Warmind fixture changes were not restored wholesale. The small historical route
selection is retained in
`captures/ps3/analysis/20261016-assumed-door-audit/story-route-evidence.json`.

Current source receipts and semantic dispositions are in
`v2/internal/missiondoors/testdata/current-source-review.json`. The review compares
listed controller identities, cold initialization, actual command projectors,
current event schemas and reset ownership; changing a source digest alone is not
a semantic review. Installed catalog identities and source-route assumptions
remain distinct. Absent contracts and unexercised paths remain unresolved.

## Current projector and lifetime rules

The tracker reads the current desired state in command order. A later close
replaces an earlier open. Ordinary scene reentry and VM replacement retain
serving authority. An effective checkpoint reset uses only its reviewed scene
and phase conditions; an accepted reset outside those conditions becomes
unknown until a reviewed mapped restoration, and retains the coverage gap.

A VM accepting a checkpoint callback does not prove that ordinary death can
produce it. The independent 48-case diagnostic review found 44 phase/scene
policies eligible under their receiver-Current fixture, three ordinary
unrestricted Dread Patrol/Cores injections and one wrong Crota retry callback.
The fixture resolves the shared scene label through actual adapter tables; all
48 still lack actual primary Current and successful native restriction
publication in the collected VM trace. The unrestricted injections establish
neither viable ordinary recovery nor a playability failure.

Current story contracts list actual gameplay command opportunities. Music,
presentation and actor-only recovery can return before the BAP door projector;
an earned state flag plus such a command cannot open a modeled door. The
historical wildcard false pass is reproduced by
`TestCurrentBlackGardenMappingRejectsMusicAndActorRecovery`. Regicide's shared
`strike.retire-cleared` is intercepted for F1 demand retirement before the
activity effects, so it cannot stand in for Regicide's actual `restore` command.
Sword of Crota uses current practice, sequential Prince and restore command names.

Baseline replay must match state, emitted commands, complete snapshots, recorded
Drain/Reload operations and expected errors. Optional bounded release search
cannot reorder a suffix containing runtime operations without an operation
placement contract; it reports that boundary as unknown.

City Arrival's canonical registered VM script is inert with no command
capabilities. Its two cinematics and completion/successor live in the City BAP
adapter. The CLI reports that exact film separately as having no VM baseline;
changed scripts, script-owned policies and missing gameplay seeds do not receive
that exception. Adapter tests remain separate acceptance evidence.

## Reproduction

Generate a fresh format-2 collection and current inventory using the commands in
`notes/offline-mission-regression.md`, then run:

```sh
GOMAXPROCS=2 go test -p=2 ./v2/internal/missiondoors ./v2/cmd/mission-door-audit -count=1
GOMAXPROCS=2 go run -p=2 ./v2/cmd/mission-door-audit \
  -seed-dir <fresh-seed-directory> \
  -inventory <fresh-mission-inventory.json> \
  -repo-root . -output <audit.json> -summary <audit.md>
```

The inventory's historical `primary_roster` field describes the original 50.
The CLI also audits currently registered `special_story`, `quest_patrol`,
`cinematic` and `quest_cinematic` rows, yielding 53 gameplay activities plus six
films at this revision. A verified baseline remains synthetic domain execution.
The per-activity result must be read together with unexercised gates, unknown
controller/reset scopes and source-route assumptions.

## Discriminating controls and reviewed candidates

The actual Shadow Thief mutation withholds `chase-retreat` while retaining its
earned flag. The checker then detects the circular final-room-to-final-release
order; the unmodified script releases the depot upstream. The source-independent
prerequisite does not trust the script's own progress flag.

The first current corpus audit found two selected Warmind completion histories
with a terminal input but no upstream pipe-room clear. All seven complete
histories from that helper omitted it. Existing production code already decodes
admitted role-1 F1 `85639451:1:11`, observes active4 then a newer clear2, and emits
`warmind_pipe_room_door`; the actual projector opens basement F4
`85639451:4:0` through channel2. The completion helper was repaired with those
two independently grounded inputs, without changing mission policy. The original
findings and the actual-script omitted-clear negative remain preserved.

The first Shrine of Oryx pass left two Wisdom-door checks unknown: its helper
jumped directly from Gatehouse to Shrine, while `shrineOryxEarnedDoors` only
projects the current scene's registry. The repaired helper now admits the known
Circle of Bones (`route-14`) and Wisdom scenes before Shrine. Both own-scene
release opportunities precede their contracted onward events. The original
missing-publication case remains an actual-script negative, with no claim that
an unknown door was closed or that a synthetic Ready proves physical crossing.

A separate observer diagnostic found a Dreadnaught core recovery failure: after
a live witness was invalidated, Enabled-only restoration retained the same dead
F4 lifetime. Cores is unrestricted, so an injected checkpoint retry did not
establish viable recovery. The approved fix keeps prior live generation as
noncrediting replacement permission, then requires a current admitted bound-dead
getter and exact published lifetime before one guarded Restart. Earned siblings
remain earned; fresh live/dead evidence still supplies destruction credit.
Failed writes retry immutable plans, and departure cancels obsolete scoped plans
while retaining noncrediting generation permission for a later Cores revisit.
Only opted-in primary F4 getters carry authenticated participant/join identity.
That source owns replacement qualification; another receiver's room/readiness
cannot hold its outbox or authorize its restart. A qualified source change clears
transient sequence/death witnesses, while earned cores and noncrediting prior
generation permission remain. Other authored bindings retain their previous
behavior.
The source-reviewed contract retains the unresolved precore traversal boundary.
See `notes/the-dreadnaught.md` for the serving controls and native limits.

The final v6 format-2 collection passed untruncated with 1,354 opens and
42,090 events, including 111 Drain and 26 Reload operations. Its audit covers
59 rows: 53 gameplay activities and six films.
It verifies 116 original histories across 58 script rows, with the inert City
film separately adapter-owned. There are 121 gate groups, 178 controller keys
and 69 event contracts. The selected histories exercise 106 assumed-open checks
across 31 activities, with zero ordering candidates or unknown event checks.
Coverage remains partial: 65 gates have no exercised prerequisite, 60 have no
event contract, all 121 lack a closed/open geometry partition in this run, and
25 retain a checkpoint-scope gap. These are separate from the absence of a
reported ordering candidate.

The current compact result and candidate dispositions live under
`progress_logs/2026-10-23-solvability-regression/doors/`. No RPCS3 or native
physical validation was performed in this pass.
