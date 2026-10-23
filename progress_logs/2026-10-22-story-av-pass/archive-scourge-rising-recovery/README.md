# Required unique-actor recovery supplements — 2026-10-22

Archive, Scourge and Rising Tide now recover an unavailable required fixed actor
when its current matching positive-generation retired-zero getter has no earned
independent terminal and an observation/scene/legacy-respawn boundary discards
that proof. Retaining this unearned retired lifetime previously blocked progress.
The correction schedules one durable mission-owned F2 restart. It invents no kill,
terminal, quota, reward or progression and may require refighting that actor.

| Mission | Scoped unique actors | Retained behavior |
| --- | --- | --- |
| Archive186 | Hall Captain, two Vault Vandals, final Servitor | F1 parent routing/demand, live survivors, earned groups/actors and defense milestones |
| Scourge188 | three Kell's Guards, Draksis | F1 parents, surviving supports, earned Guards and earlier route clears |
| Rising199 | Cyclops | independent F1 parent, north/support clears, earned Cyclops death; five-gate policy remains separate |

The source declaration/catalogue joins are in [actor-bindings.json](actor-bindings.json).
The [supplement-only patch](owned-recovery.patch) compares the accepted intake,
rather than Git HEAD's much older implementation. Nine production files and
three new mission tests changed; no local shared file changed. Current notes
explain the narrower recovery guarantee.

## Recovery and publication

Each mission records only an explicit current-generation retired zero before
invalidating proof. An old retained `retired` boolean alone cannot request a
second refight after renewal: generation and vitality were discarded by that
reset. Live survivors retain their full state. An earned terminal remains a
durable death and cannot be revived. Source phase/scene/earned-allocation checks
bound the projected F2 command. The independent F1 parent retains its generation,
routing and dynamic demand; these unique fixed members own their F2 lifetime.

The intent is consumed into a named durable outbox command, so projection does
not depend on a temporary flag already deleted by script dispatch. Failed writes
retain the old published authority and pending command. The immutable retry
publishes the new lifetime; duplicate restore cannot renew it again.

Classified cancellable wipe proposals and cancellation preserve the current
attempt. Accepted retries retain their existing fresh-cohort policy. Archive's
actual cold `Checkpoints.Reset` constructor has a native reset bit and omits its
optional generation; counters across that reset namespace are not ordered. The
control requires the new positive enabled allocation and a fresh actual native
paired death, rather than asserting an unsupported old-to-new numeric increase.
The shared interruption/input policy was not broadened by this supplement.

## Independent inputs and actual execution

The tests run registered definitions, source-bound adapters, the real projector,
selected writer and publication receipts. Earned prerequisites use the previously
accepted offline contract helpers; they are not newly captured mission packets.
F2 getter bodies use the existing independently typed schema. Archive's ordinary
terminal layout comes from the retained Crota frame2698; Scourge uses the complete
native Darkblade terminal fixture; Rising uses the native Undying Cyclops special
terminal fixture. Only declared victim/map/serial identity changes are made where
required, with normal decoding and source ownership checks. These are explicit
schema counterfactuals, not original186/188/199 retail kill recordings.

All nine actors have positive native getter/terminal continuation after recovery,
old-life terminal/getter rejection, live and earned-death controls, repeat-reset
controls, departure/legacy/cancel/frozen-write checks and real C03 replacement.
C03 uses authenticated service leases and original serving handlers: Ready-only
retains the old allocation; Playing admits the recovery. Existing full-route,
VO/music, source, checkpoint and completion tests run alongside them. This is
**offline publication/behavior validation**, not console, emulator, audible or
physical gameplay acceptance. No audio observation, trust, timing or scoring
oracle was changed or rescored.

## Clean validation

[Validation receipt](validation.json): **301 cases/subcases, 96 top-level**, game
and BAP packages pass; 92 cases/subcases are the 13 new recovery tests. Plain
server build passes. The [complete tested manifest](clean-final-source-manifest.json.gz)
pins 2,508 files; hashes remain unchanged across the full run, each control and
server build. [Owned source hashes](owned-source-hashes.json) match the exact
compiled tree; notes are separately identified as noncompiled files.

```sh
GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/archive-scourge-rising-recovery/go-tmp \
go test -json ./v2/internal/game ./v2/internal/bap \
  -run 'TheArchive|Scourge|RisingTide' -count=1

go build -o /tmp/d1-story-av-20261022/archive-scourge-rising-recovery/d1-v2-server \
  ./v2/cmd/d1-v2-server
```

The [three hook-removal controls](mutation-controls.json) reproduce all nine
unavailable-life failures while all nine corresponding live controls still pass.
Every production mutation was restored byte-for-byte, with all 2,508 source
files checked afterward. The exact logs are retained beside the receipt.
Formatting and scoped diff checks pass. No RPCS3, commit or push occurred.

The clean base is released `integration-25/source`, plus the pinned owned intake,
released shared13 cohort and explicit accepted helper dependencies. The old
integration25 Rising exit-tunnel test lacked the accepted north-volume
prerequisites: its first clean run passed300 and failed only that stale premise.
Root approved overlaying **only** the previously accepted Rising function into
the isolated test copy. [Fragment provenance](shared-test-fragment-dependency.json)
verifies equality with the original accepted lease except trailing whitespace;
all other base functions remain unchanged. The exact tested shared file is
archived, without editing the local shared file or weakening an assertion.

## Discarded mixed scratch and limits

Three workers independently chose the generic `unique-actor-recovery` name.
Those earlier results are **invalidated for acceptance**, including an apparent
301-case pass. [Collision receipt](collision-receipt.json) and14 original logs
preserve that history. The first mixed mutation runner also used the wrong
failure-substring check, exited and restored only its owned Archive script.
No build from that runner is credited. No mixed directory or peer artifact was
cleaned, renamed or treated as an immutable baseline.

All credited results above were rerun under the exclusively reserved
`/tmp/d1-story-av-20261022/archive-scourge-rising-recovery/source`, rebuilt from
the released seed and pinned inputs. Source remained byte-identical throughout.
Future workers must reserve an activity/lane-specific scratch before any copy.

Refighting an unearned retired actor deliberately gives up ambiguous partial
attempt damage; it preserves earned kills and surviving live actors. It cannot
recover the missing historical terminal or establish retail reset parity. The
unchanged shared modern interruption policy has its prior input-admission limits.
No generic inference of death, no migration of other missions and no population,
VO/music anchor or reward-policy change is part of this supplement.
