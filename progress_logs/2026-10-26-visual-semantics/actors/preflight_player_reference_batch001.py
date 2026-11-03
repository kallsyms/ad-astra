#!/usr/bin/env python3
"""Exercise the actual batch with real writer JSON and delayed-read callbacks."""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path


HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("player_reference_batch", HERE / "run_lair_player_reference.py")
batch = importlib.util.module_from_spec(spec)
spec.loader.exec_module(batch)
api = json.loads((HERE / "player-reference-actual-api-json001.json").read_text())["rows"]
metadata = {key: api[0]["result"][key] for key in batch.IDENTITY}
snapshots = {
    "original": api[0]["result"]["captured_original"],
    "null": api[1]["result"]["before"],
    "owned": api[3]["result"]["before"],
}
states = {"original": api[4]["result"]["committed"],
          "null": api[1]["result"]["committed"], "owned": api[2]["result"]["committed"]}


def run(name, failure=None):
    state, requests, samples, measured, cleanups = ["original"], [], [], [], []
    clock, waiting = [0.0], {}

    def request(label, action, value=None):
        requests.append(dict(label=label, action=action, value=value))
        if action == "capture":
            return dict(metadata, baseline=copy.deepcopy(snapshots["original"]))
        desired = "null" if action == "setup" else "original" if action == "restore" else "owned" if value else "null"
        if failure == "uncertain-B" and label.startswith("B-"):
            state[0] = "owned"
            raise RuntimeError("actual terminal receipt unavailable")
        if failure == "uncertain-cleanup" and action == "restore":
            raise RuntimeError("cleanup transport uncertain")
        template = api[0 if action == "setup" else 4 if action == "restore" else 2 if value else 1]["result"]
        result = copy.deepcopy(template)
        result["before"] = copy.deepcopy(snapshots[state[0]])
        result["requested_filter"] = copy.deepcopy(states[desired])
        result["committed"] = copy.deepcopy(states[desired])
        state[0] = desired
        return result

    def guard(stage, experimental):
        if failure == "owner-after-B" and state[0] == "owned":
            raise RuntimeError("real ownership change")
        samples.append(dict(kind="guard", stage=stage, measured=experimental))

    def measure(label, stage, experimental):
        measured.append(label)
        if failure == "pose-after-B" and label.startswith("B-"):
            raise RuntimeError("rejected pose tuple retained")

    def observe(label, stage, experimental):
        guard(stage, experimental)
        waiting[label] = waiting.get(label, 0) + 1
        ready = waiting[label] >= 3
        if failure == "permanent-B-pending" and "B-" in label:
            ready = False
        clock[0] += .01
        samples.append(dict(kind="native", phase=label, stage=stage, ready=ready))
        return dict(source="offline delayed observer"), ready

    def await_native(label, stage, experimental):
        return batch.await_ready(observe, lambda: clock[0],
                                 lambda seconds: clock.__setitem__(0, clock[0] + seconds),
                                 label, stage, experimental)

    error = None
    try:
        batch.execute(metadata["session_id"], request, guard, measure, await_native,
                      lambda: samples.append(dict(kind="direct-positive-setup")), cleanups.append)
    except RuntimeError as observed:
        error = str(observed)
    assert len(cleanups) == 1, (name, cleanups)
    cleanup = cleanups[0]
    restores = [row for row in requests if row["action"] == "restore"]
    if failure is None:
        assert error is None and state[0] == "original" and len(requests) == 6
        assert cleanup["wrote"] and cleanup["native_original_ready"]
    elif failure in ("pose-after-B", "permanent-B-pending"):
        assert error and len(restores) == 1 and state[0] == "original"
        assert cleanup["wrote"] and cleanup["native_original_ready"]
        assert not any(row["label"].startswith("C-") for row in requests)
    elif failure == "owner-after-B":
        assert error and not restores and not cleanup["wrote"] and "error" in cleanup
    elif failure == "uncertain-B":
        assert error and not restores and cleanup["publication_uncertain"]
    elif failure == "uncertain-cleanup":
        assert error and len(restores) == 1 and cleanup["publication_uncertain"]
    else:
        raise AssertionError("unknown case")
    assert len([row for row in requests if row["label"].startswith("B-")]) == 1
    return dict(case=name, failure=failure, error=error, requests=requests,
                measured=measured, cleanup=cleanup, samples=samples)


def main():
    cases = [run("actual-json-delayed-success")]
    for failure in ("pose-after-B", "owner-after-B", "permanent-B-pending",
                    "uncertain-B", "uncertain-cleanup"):
        cases.append(run(failure, failure))
    result = dict(status="passed", cases=cases,
                  actual_json_sha256=hashlib.sha256((HERE / "player-reference-actual-api-json001.json").read_bytes()).hexdigest(),
                  batch_sha256=hashlib.sha256((HERE / "run_lair_player_reference.py").read_bytes()).hexdigest(),
                  limit="Offline host control flow using actual serialized Go adapter values; no runtime or visual result.")
    output = HERE / "player-reference-batch-preflight001.json"
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(cases=len(cases), output=str(output))))


if __name__ == "__main__":
    main()
