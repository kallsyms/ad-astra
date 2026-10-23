# Checkpoint population review supplement

This resolves the coordinator's partial-wave retry concern without a production change. The existing controller resets attempt-local authority after the successful new-scene write, before it dispatches the script retry. `ResumeAllocation` therefore sees a cold allocation, rather than the previous consumed quota or retired actor. Native generation1 can legitimately recur in a **new sensor epoch**.

Two new actual-writer cases pass in `checkpoint-supplement-v8.jsonl.gz`:

- The earned first defense wave has one mandatory cohort consumed and retired, with the other still alive. Cancellable wipe/cancellation retains both allocations. Observer recovery uses the production `resumeMissionScene` API and a fresh current-player report: the dead cohort keeps zero demand and the living cohort retains generation, seed and counts. Explicit retirement may advance a dead cohort's generation; that is not replenishment.
- A committed new-load delivery is withheld at the real writer. Old population survives the failed write. Retrying the frozen scene writes it successfully, then the production `checkpointSession.flush` calls `definition.Reset`→`clearCheckpointScene`; old quota/actor authority and sensed consumption are gone before retry projection. Current-epoch admission and the normal retry allocate fresh required cohorts. An old-epoch consumed report cannot clear them. All six required defense cohorts subsequently clear through current published-generation probes; the unchanged original return C12 reaches mission completion and the actual main-service award receipt.
- A retired station ground actor follows the same delivery/reset boundary. A fresh owned guard-monitor report allocates it again with its typed initial command at revision1. No old disabled actor lifetime or completed command cursor is borrowed.

The two tests share the failed-write/reset helper; the first bullet's cancellation/observer checks are part of the defense case. No optional population reset policy, completion gate, timer, transport or audio producer changed.

This is a bounded controller-stage test. It supplies declared scene/retry plans using the actual mission generator and typed checkpoint membership builder, sends real selected S05s and invokes the production delivery/commit code. Existing shared tests independently cover the preceding native unload/availability handshake. New-load C11/F12 readiness and quota/monitor reports are explicit canonical native-schema probes; they are not modified retail capture claims. The terminal fixed-actor kill is an explicitly declared adapter-boundary report corroborated by native-shaped vitality, as in the base controls.

The first fixtures incorrectly required typed cold authority when the constructor may instead carry a reset-only annotation, omitted the membership load/epoch stage, or used a raw observer event without its supported restore demand. Those attempts are retained as fixture history, not product failures. The base direct music retry test remains a synthetic script-boundary check; these new cases establish the missing production reset ordering.

```sh
cd /tmp/d1-story-av-20261022/last-array/source
GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/last-array/go-tmp \
go test -json ./v2/internal/bap \
  -run 'TestLastArrayAVActualCheckpoint' -count=1 -v -timeout=120s
```

The original82-artifact manifest and full source archive remain unchanged. This directory adds the new test, exact dependency pins, logs and a small verified source-overlay archive. The base87 passing cases and this supplementary two-case cohort are separate runs. Parent coherent integration remains separate. No RPCS3, commit or push occurred.
