#!/usr/bin/env python3
"""Replay the actual Hash writer JSON through the reused continuous helper."""
import copy
import hashlib
import json
from pathlib import Path
import sys

import run_lair_player_reference as batch


def main():
    source = Path(sys.argv[1])
    rows = json.loads(source.read_text())["rows"]
    assert len(rows) == 4
    metadata = {key: rows[0]["result"][key] for key in batch.IDENTITY}
    captured = copy.deepcopy(rows[0]["result"]["before"])
    outcomes = []

    def run(name, failure=None):
        writes, cleanups, waits = [], [], []
        state = "original"
        native = "original"
        ticks = [0.0]
        stage_after_write = "original"

        def request(label, action, value=None):
            nonlocal state, stage_after_write
            if action == "capture":
                assert label == "capture-original" and value is None
                return dict(copy.deepcopy(metadata), baseline=copy.deepcopy(captured))
            writes.append((label, action, value))
            if failure == "uncertain-B" and label == "B-zero-hash":
                raise RuntimeError("offline uncertain B write")
            if failure == "uncertain-cleanup" and action == "restore":
                raise RuntimeError("offline uncertain cleanup write")
            if action == "publish":
                index = {"A-authored-control": 0, "B-zero-hash": 1, "C-authored-restored": 2}[label]
                assert value is (index != 1)
            else:
                assert action == "restore" and value is None
                index = 2 if state == "zero" else 3
            result = copy.deepcopy(rows[index]["result"])
            expected_hash = 0 if state == "zero" else batch.TOKEN
            assert result["before"]["hash"] == expected_hash
            state = "zero" if result["committed"]["Predicates"][0]["Hash"] == 0 else "original"
            stage_after_write = state
            return result

        def guard(stage, measured):
            if failure == "owner-after-B" and state == "zero":
                raise RuntimeError("offline actual owner change")
            assert stage is None or native == stage
            return dict(native=native)

        def measure(label, stage, measured):
            if failure == "pose-after-B" and label == "B-zero-hash":
                raise RuntimeError("offline retained rejected measured pose")
            guard(stage, measured)

        def await_native(label, stage, measured):
            nonlocal native
            polls = [0]
            def observe(_, expected, is_measured):
                nonlocal native
                polls[0] += 1
                if not (failure == "permanent-B-pending" and label == "B-zero-hash") and polls[0] >= 3:
                    native = stage_after_write
                return dict(native=native), native == expected and polls[0] >= 3
            try:
                return batch.await_ready(observe, lambda: ticks[0], lambda seconds: ticks.__setitem__(0, ticks[0] + seconds), label, stage, measured)
            finally:
                waits.append(dict(label=label, polls=polls[0]))

        error = None
        try:
            batch.execute(metadata["session_id"], request, guard, measure, await_native,
                          lambda: None, cleanups.append, hash_trial=True)
        except RuntimeError as caught:
            error = str(caught)
        assert bool(error) == bool(failure), (name, error)
        assert len(cleanups) == 1
        cleanup = cleanups[0]
        if failure in ("uncertain-B", "owner-after-B"):
            assert not cleanup["wrote"] and not any(action == "restore" for _, action, _ in writes)
        elif failure == "uncertain-cleanup":
            assert cleanup["publication_uncertain"] and not cleanup["wrote"]
        else:
            assert cleanup["wrote"] and cleanup["native_original_ready"] and state == native == "original"
        assert sum(label == "B-zero-hash" for label, _, _ in writes) == 1
        assert not any(action == "setup" for _, action, _ in writes)
        outcomes.append(dict(case=name, error=error, writes=writes, waits=waits,
                             cleanup_wrote=cleanup["wrote"], cleanup_uncertain=cleanup["publication_uncertain"]))

    run("actual-json-delayed-native-success")
    for failure in ("pose-after-B", "owner-after-B", "permanent-B-pending", "uncertain-B", "uncertain-cleanup"):
        run(failure, failure)
    output = Path(sys.argv[2])
    result = dict(status="passed", cases=outcomes, actual_api_json_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),
                  batch_sha256=hashlib.sha256(Path(batch.__file__).read_bytes()).hexdigest(),
                  limit="Offline replay of actual writer shapes through the real continuous/finally helper; no runtime or visual result.")
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(cases=len(outcomes), output=str(output))))


if __name__ == "__main__":
    main()
