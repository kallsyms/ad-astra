# Cayde Echo / Dreadnaught Goliath recovery supplement

This supplements the accepted ordinary Cayde’s Stash238 and The Dreadnaught272
passes. Their frozen AV/media/source receipts remain unchanged. Both actual
writer repros show the same defect: a current live F2 life reports retired zero
without the independent C12 death terminal; an observer reset discards its
observation proof, but ResumeAllocation retains the unavailable generation.
Neither mandatory boss gate can then finish from that exhausted life.

The patch remembers only a matching positive current generation with explicit
retired=true/bodyVitality=0 before proof loss. It schedules a distinct durable
`echo-recover` or `goliath-recover` command on earned restoration and consumes
its scheduling flag. The command restarts only that exact F2, preserving the
zero-demand F1 parent, optional supports, current live actors and earned deaths.
A frozen failed write retains the old published life and no receipt; exact retry
delivers one new generation. No new getter means no second recovery. Death
eligibility and native admission guards are unchanged.

Six mission-owned production files changed: two scripts, two definitions,
Cayde population projection and Dreadnaught population projection. Two owned
test files share the scoped supplement fixture; they must be copied together.
There are no shared production edits, new AV cues, masks, timers, waves, quest
rules, or source actor identities. Elevator/paired lift ACKs, gantry scan, core
and beacon prerequisites, native dustoff, cache and completion are preserved.

## Evidence and checks

The source/schema fixtures and native F2/C12 interpretation come from the prior
accepted mission reports and shared native helpers. The new fixtures use an
explicit earned route cutoff; they do not claim replay of earlier physical
combat or a new C03 launch. Subsequent getters, Current/Started, collector,
projector and encrypted selected writer are actual production paths. The native
F2 schema has a31-bit generation and4-bit vitality;8 is a synthetic valid live
value, not an observed retail health value. C12 uses an independent ordinary
Crota terminal layout, with only its unique source victim/member words and
serial rebound. The fixture character identity matches that original subject;
it is not a weakened production owner guard or a direct script death event.

- Intake v1 build failed on missing coupled helper files and an unused test
  import; v2 exposed a mismatched fixture owner. Neither is behavioral evidence.
- Intake v3 passes both live controls and fails both unpaired-retired observer
  cases. That is the valid before-change reproduction.
- Candidate v4 passes those same cases and admits a fresh current native
  terminal after the new life; old-life terminal/getters remain insufficient.
- v5's departure fixture changed only script state without a real Current
  transition and correctly could not re-admit the same resident. v6 replaces
  that with actual Current/Started departure-return and adds failed publication.
- The full owned cohort also retains the existing AV, checkpoint, cache/core,
  cinematic and completion tests. Final exact command/counts are pinned in
  `test-receipt.json`; controls use final fixed test sources and restore exact
  production bytes, then the final cohort is rerun.

The controls distinguish live/retired, current/stale generation, repeated reset
before admission, no new getter, departure-return, legacy respawn, cancelled
proposal, earned death and invalid projection phase. The cancellation fixture
asserts that interruption was actually earned and then settled. Projection
isolation asserts a single F2 restart and rejects wrong scene/phase, completed
or earned boss state. Failed selected writes assert no false population receipt,
no published generation change and durable outbox ownership before exact retry.
`UNIQUE_ACTOR_WRITER` log rows decode the successful wire’s F2 generation with
the independent authority reader.

The final exact tree passes **181 cases /82 top-level tests** across BAP and
game packages, after all three removal controls restore byte-identical production
source. The unchanged fresh Cayde/Dread AV runtime outputs are semantically
equal to their accepted `after-runtime-final.json` artifacts; no audio scorer or
ledger needs changing. See `prior-av-comparison.json`.

```sh
cd /tmp/d1-story-av-20261022/cayde-dread-unique-actor/source
GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/cayde-dread-unique-actor/go-tmp \
go test -json ./v2/internal/bap ./v2/internal/game \
  -run 'CaydeStash|Dreadnaught' -count=1
```

`control-receipt.json` pins three expected failures with final fixed tests:
removing the six-file patch retains the unavailable life; restarting on every
restore replaces a live survivor; retaining consumed intent restarts again
without a new getter. Original fixture/build failures and all valid runs are
retained individually. `supplement.patch` compares only the six new production
changes against the accepted intake, excluding the earlier uncommitted AV work.

## Dependencies and limits

Owned scratch is `/tmp/d1-story-av-20261022/cayde-dread-unique-actor/source`.
NAS artifacts are under
`/mnt/nas/srv/tmp/d1-story-av-20261022/assets/unique-actor-recovery/cayde-dreadnaught/`.
The generic supplement scratch/report belongs to another worker and was not
modified. The base is integration25 plus eleven root-reviewed released shared
production files from the thirteen-file shared-cohort receipt, accepted role/
resume/publication helpers and c120 writer. The two unrelated shared test files
are explicitly omitted, as agreed with root. Four accepted Rising/Wolves
production helpers are needed for those coupled released files to compile;
the overlay receipt pins them. The shared TTK69/F11 metadata16 predecessor
comes from the accepted Last Rites archive; later Regicide appends are root
integration work. No active unrelated WIP is imported or tested as accepted.

No source evidence, audio ledger or score was changed. No new recording, native
RPCS3 trial, commit or push occurred. This is offline recoverability of an
explicit unavailable life; it does not equate retirement with a kill, prove
retail restart policy, or establish audible/native physical acceptance. Existing
native and AV acceptance remains separately qualified. Root owns coherent full
integration; these focused receipts pin the tested predecessor dependencies.
