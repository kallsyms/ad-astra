# Steppes monitor ambushes — 2026-10-22

This bounded follow-up adds the two source-qualified public ambush producers
identified during Restoration review. It uses the existing public-world scene,
selected-account input admission and serialized S05 writer. It does not add a
Restoration mission hook or timer action. This is an offline reconstruction;
native gameplay has not been run.

## Evidence and policy

The independent hardware capture is
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
[capture-source-constraints.json](capture-source-constraints.json) pins its hash,
original input bodies, demand changes, source volumes and competing timer
observations. The original auxiliary source is Restoration scenario 80cb802b,
scene ae426d94/object 80cc2fbf. The serving public world is patrol_world
scenario 80cca6a0, scene 15adf7d2/object 80ccaeca. These are distinct objects.
[runtime-source-join-v2.json](runtime-source-join-v2.json) verifies that both place
the same scoped squad/objective/monitor configurations and monitor→F58 volume
resources, including the shared 80ccaa4d volume container. Activation is allowed
only in that exact runtime scene, map 7/state 0, slice 56.

| Prefab | Squad / objective | Entry monitor → source volume | Authored increment |
| --- | --- | --- | --- |
| amb_ambush_comms01 | d7f68da0:1:30 / 3:31 | 28:63 → 58:188 | [1,2] |
| amb_ambush_cablehive01 | d7f68da0:1:46 / 3:47 | 28:61 → 58:141 | [1,2] |

Original comms entry→demand brackets are frames 2407→2410, 3082→3084 and 3402→3408;
cable is 3234→3237. Comms re-entry 3120 does not add demand while quota remains
outstanding. The last comms increase is cumulative [1,2]→[2,4] with the same
generation. Its consumed vector reaches [1,2] at 3213, before entry 3402. Consumed
quota includes failed/retired allocations; it is not a kill count. F1 field 3 is
ReferenceMatchedMemberCount, not total living population.

The implemented best-effort rule is a new empty→nonempty monitor entry plus a
fully consumed, acknowledged existing demand. It adds one whole [1,2] cohort,
retaining the generation and seed. This rule is consistent with the positive
and suppressed original brackets; the exact original server callback is not
recovered. Player count changes, staying inside, quota exhaustion alone and a
capacity change do not create an entry. Entry is consumed even when budget or
the recipient's native generation proof is unavailable.

The routing field remains source/capture-qualified: authored policy row 0 uses
selector 2 for comms and 1 for cable, matching typed Unknown68 values 2/1. The
generic raw scanner reports 3/2 because that field has a +1 wire bias. No new enum
meaning is assigned. Candidate set 0 and objective attachment 0 follow those
same source/capture rows; alternative candidate arrays are not population
counts.

The normal scene constructor reserves the sum of these validated increments
before ordinary Steppes allocation. With the default budget 16, ordinary demand
can reserve 10 and both triggered cohorts can reserve 6. Smaller budgets admit
whole cohorts only. This priority partition is server scheduling policy, not a
claim of a recovered retail census. The existing reviewed public ambient
allowlist and legacy ambientSquadName fallback retain their existing scope;
this addition has its own exact source binding.

## Publication and recovery boundary

Input must pass existing whole-packet authored scope, actual simulator, load
epoch and per-key sequence admission. The monitor's null-filter authority and
the full current F1 generation/vector must have been actually serialized and
whole-written to that recipient. The current F1 native generation must also be
acknowledged. A prepared snapshot, partial/failed write, foreign key, stale
simulator, wrong echo or old load cannot earn demand.

The world retains entry and monotonic consumed-quota progress. The successful
publication baseline is scoped to the exact session/core/resource join/load
epoch. A replacement simulator receives a full publication and establishes its
own native generation proof. Reconnect does not reset an already consumed
inside latch. Signed-short quota overflow and an unexpected producer generation
fail closed; this policy never rolls a generation or restarts a cohort to evade
those limits.

The approved common helper in sensor_publication_snapshot.go clones only
caller-selected keys from actual encoded S05s. It checks token/epoch, keeps the
last row for a key including an absent/reset authority, and compares complete
typed F1/F28 authority prefixes. Owner/scene/join validity and whole-write commit
remain consumer responsibilities. Exclusion's independently owned passenger
consumer uses the same helper; its pre-admission hook is separate from this
post-admission observer.

## Timer limit

[timer-native-contract.json](timer-native-contract.json) pins read-only original
ELF proofs and the patch manifest. Running advances sampled elapsed/remaining
from SampleTick and Rate; a stopped state retains those samples. Expiry tests
computed remaining milliseconds <1. F17 definition 8080075c has no additional
duration/callback field and no sensed schema. A captured initial 300 ticks is not
a recovered spawn deadline.

The capture also falsifies an exit cooldown: comms exits 3103 and re-enters 3120
before its stop 3158; cable exits 3345 but its refresh 3631 still retains Running.
Comms stop updates follow changed AlertState, which remains a correlation with
unrecovered producer wiring. No F17 start/stop, arbitrary cooldown or automatic
timer refill is emitted. Native timer cleanup/respawn policy remains unresolved.

## Verification and reproduction

The final merged cohort passed **85 cases (42 top-level tests)**. Removing only
the post-admission observer in the isolated source makes the first earned entry
fail with retained quota [0,0] instead of [1,2]. The exact source file was restored
byte-for-byte and the final cohort passed afterward. Final validation and exact
source/dependency hashes are recorded separately in validation.json and
source-hashes.json. Tests exercise generated admission,
Current, real C06 ingress, projection, encoded S05s and whole writer receipts.
They include the normal Restoration auxiliary→patrol_world path, the actual
default scene budget, multiple players/rapid repeats, full versus partial
consumption, packet ordering, withheld/failed publication and frozen retry,
simulator replacement, preseed/no-budget reconnect latches, wrong epochs/echoes,
foreign whole packets and quota/generation limits. Independent original input
bodies are decoded by the production typed codec; they are not constructed
from the new policy.

Use the owned remote source scratch from the immutable story seed with the
exact source/dependency overlay in source-hashes.json. Bulk logs and extracts
are under
`a3950x:/mnt/nas/srv/tmp/d1-story-av-20261022/assets/steppes-monitor-ambushes/`.

```sh
cd /tmp/d1-story-av-20261022/steppes-monitor-ambushes/source
GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/steppes-monitor-ambushes/go-tmp \
GOMAXPROCS=4 go test -json ./v2/internal/bap \
  -run 'TestPublicMonitorAmbush|TestSensorPublicationSnapshot|TestSensorIdle|TestPublicWorld|TestPublicMissionAuthority|TestPublicScene|TestPublicEntry|TestPublicTarget|TestPublicAmbient|TestDestinationsPublish|TestDestinationServiceLeases|TestAuxiliaryScenes' \
  -count=1 -v
```

Earlier exploratory failures are retained: a scanner lacked an unrelated
AIObjective authority schema; the initial test used the original source scene
instead of the distinct runtime scene; a synthetic refresh had an invalid empty
body; and the first merged compile omitted the released ResumeAllocation
definition. These are not passing behavioral checks. No emulator, commit or
push occurred.

The final source scratch is also archived and independently reread: see
[source-final-archive.json](source-final-archive.json) and the compressed per-file
inventory. All 3,993 files/symlink targets matched before and after archiving.
The live scratch is retained until coordinator acceptance.
