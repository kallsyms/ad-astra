#!/usr/bin/env python3
"""Execute the exact revision batch with actual generic-writer result shapes."""
import copy
import importlib.util
import json
from pathlib import Path
import sys
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parents[2] / "tools")]
# The live observer imports PINE helpers but performs no reads at import time.
import run_saber_ghost_restart as batch


def rehearse(written, fail=None):
    clock = [0.0]
    state = dict(RestartRevision=1, Enabled=True)
    context = {k: v for k, v in written[0]["result"].items() if k in batch.IDENTITY}
    calls, pictures, cleanups, scan_polls = [], [], [], {}
    original = {"Channels": [dict(Target=0, Revision=0, Immediate=False) for _ in range(3)]}
    baseline = {}

    def request(action, label, **extra):
        calls.append((action, label, copy.deepcopy(extra)))
        if label == fail:
            raise RuntimeError("offline known request failure/uncertainty")
        if action == "inspect":
            return dict(context, states={batch.KEY: copy.deepcopy(state), batch.HATCH: original})
        if action == "capture":
            baseline[extra["baseline_id"]] = copy.deepcopy(state)
            return dict(context, baseline=copy.deepcopy(state))
        # Preserve the real generic-writer result's casing, full metadata and
        # framing evidence. Only this synthetic scenario's before/value vary.
        index = 1 if label == "equal-R1" else 2 if label == "newer-R2" else 3
        result = copy.deepcopy(written[index]["result"])
        result["before"] = copy.deepcopy(state)
        state[extra["field"][1:]] = extra["value"]
        result["committed"] = copy.deepcopy(state)
        return result

    def observe(label, revision, phase, measured):
        value = dict(player={"position": [1, 2, 3]}, physical={"scanning": 0})
        if phase == "complete" and "progress" in label:
            count = scan_polls.get(label, 0)
            scan_polls[label] = count + 1
            value["physical"]["scanning"] = int(count == 0)
            return value, count > 0
        return value, True

    def image(label, revision, phase, measured):
        pictures.append((label, revision, phase, measured))
        # Model a delayed valid application: the same helper polls prior state,
        # then accepts only the expected coherent state. No resend is issued.
        if label == "B-newer-R2-rearmed":
            clock[0] += .25

    def pause(seconds):
        clock[0] += seconds

    with patch.object(batch.time, "monotonic", lambda: clock[0]):
        try:
            result = batch.execute(request, observe, image, lambda label: calls.append(("square", label)), pause, cleanups.append)
        except RuntimeError:
            if fail is None:
                raise
            result = None
    assert len(cleanups) == 1
    if fail:
        assert cleanups[0]["publication_uncertain"] and not cleanups[0]["wrote"]
        assert not any(label == "cleanup-disabled" for _, label, *_ in calls)
    else:
        assert result["first_scan"]["observed_scanning"] and result["second_scan"]["observed_scanning"]
        assert state == dict(RestartRevision=2, Enabled=False)
        assert cleanups[0]["wrote"] and not cleanups[0]["publication_uncertain"]
        assert [x[1] for x in calls if x[0] == "publish"] == ["equal-R1", "newer-R2", "cleanup-disabled"]
    return dict(calls=calls, pictures=pictures, cleanup=cleanups[0])


def main():
    writer = Path(sys.argv[1])
    rows = json.loads(writer.read_text())
    success = rehearse(rows)
    uncertainty = rehearse(rows, "newer-R2")
    sample = dict(coherent=True, logical=dict(revision=1, sensed_revision=1, enabled=1, scanning=0, progress=1.01),
                  physical=dict(revision=1, enabled=0, scanning=0, progress=3.03, duration=3))
    assert batch.ready(sample, 1, "complete")
    assert not batch.ready(sample, 1, "armed")
    sample["coherent"] = False
    assert not batch.ready(sample, 1, "complete")
    sample["coherent"] = True
    sample["logical"]["sensed_revision"] = 0
    assert not batch.ready(sample, 1, "complete")
    receipt = dict(status="offline exact batch passed", actual_writer_input=str(writer), success=success,
                   uncertain_write=uncertainty, native_phase_checks=["complete", "not armed", "incoherent unready", "prior acknowledgement unready"],
                   limits="No PINE, controller, live prompt or scan is qualified by this offline rehearsal.")
    (HERE / "ghost-link-restart-batch-preflight001.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(dict(pass_=True, success_requests=len(success["calls"]), uncertain_no_retry=True)))


if __name__ == "__main__":
    main()
