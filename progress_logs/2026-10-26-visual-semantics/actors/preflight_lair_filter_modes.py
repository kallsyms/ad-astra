#!/usr/bin/env python3
"""Execute the actual one-off mode batch against offline command stubs."""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from unittest.mock import patch

import run_lair_filter_modes as runner


HERE = Path(__file__).resolve().parent


def exercise(failure):
    with tempfile.TemporaryDirectory(prefix="lair-filter-modes-offline-") as temporary:
        root = Path(temporary)
        out = root / "probe/filter-modes001"
        out.mkdir(parents=True)
        context = dict(qualified=True, pid=3, start_ticks=5, guardian=7,
                       component_handle=11, target=dict(entity_handle="03fb802e"),
                       controller=dict(generation=1, enabled=1, sensed=[1, 0]),
                       player=dict(position=[32, -136, 6.8], angles=[2.5, 0], quaternion=[0, 0, 1, 0]))
        (out / "qualified-native.json").write_text(json.dumps(context))
        (root / "oracle.png").write_bytes(b"offline image stub")
        (out / "positive-oracle.json").write_text(json.dumps(dict(prompt="Deploy Ghost", session="offline-session",
            image="oracle.png", sha256=hashlib.sha256((root / "oracle.png").read_bytes()).hexdigest())))
        initial = dict(generation=1, enabled=True, arguments=[dict(filter=dict(
            field0=1, reference=runner.AUTHORED, field2=0, field3=False)),
            dict(fields=dict(field0=0, field1=0, field2=1, field3=0))])
        state = copy.deepcopy(initial)
        baselines, requests, images, reads = {}, [], [], []
        expected_required = {"A-null-mode1": 1, "B-clear-mode2": 0, "C-require-mode1": 1,
                             "D-keep-required-mode0": 1, "E-clear-mode2": 0,
                             "F-keep-clear-mode0": 0, "G-require-mode1": 1, "H-authored-restored": 1}

        def stub(command, **kwargs):
            nonlocal state
            if command[0] == sys.executable:
                item = json.loads(kwargs["input"])
                requests.append(copy.deepcopy(item))
                assert item["expected_session_id"] == "offline-session"
                assert item["registry"] == 0x4C63792C and item["family"] == 4
                result = dict(session_id="offline-session", catalog="devils-lair", activity="offline-activity",
                              generation=1, occurrence=2, epoch=0, current=dict(Index=152), character_key="200000000ef35ec8")
                if item["action"] == "capture":
                    assert item["baseline_id"] not in baselines
                    baselines[item["baseline_id"]] = copy.deepcopy(state)
                    result["baseline"] = copy.deepcopy(state)
                    status = "observed"
                else:
                    if failure == "uncertain" and "B-clear-mode2" in item["case_id"]:
                        return subprocess.CompletedProcess(command, 2, stderr="offline refusal")
                    result["before"] = copy.deepcopy(state)
                    if item["action"] == "restore":
                        state = copy.deepcopy(baselines[item["baseline_id"]])
                    elif item["field"] == "/arguments/0/filter/reference":
                        assert item["value"] is None
                        state["arguments"][0]["filter"].pop("reference")
                    else:
                        assert item["field"] == "/arguments/0/filter/field0"
                        state["arguments"][0]["filter"]["field0"] = item["value"]
                    if failure == "unrelated" and "B-clear-mode2" in item["case_id"]:
                        state["enabled"] = False
                    result["committed"] = copy.deepcopy(state)
                    status = "written"
                json.dump(dict(status=status, binary_sha256=runner.BINARY, result=result), kwargs["stdout"])
                return subprocess.CompletedProcess(command, 0, stderr="")
            assert command[0] == "docker"
            if "/run/evidence/tools/read_lair_filter_reference.py" in command:
                path = root / command[command.index("--output") + 1].removeprefix("/run/evidence/")
                phase = path.parent.name
                assert int(command[command.index("--required") + 1]) == expected_required[phase]
                assert command[command.index("--reference") + 1] == ("authored" if phase == "H-authored-restored" else "null")
                value = copy.deepcopy(context)
                if failure == "pose" and phase == "B-clear-mode2":
                    value["player"]["position"][0] += 1
                path.write_text(json.dumps(value))
                reads.append(str(path))
            else:
                assert "screenshot" in command and "square" not in command
                path = root / command[command.index("screenshot") + 1].removeprefix("/run/evidence/")
                path.write_bytes(b"offline screenshot stub")
                images.append(str(path))
            return subprocess.CompletedProcess(command, 0)

        failed = False
        with patch.object(runner, "ROOT", root), patch.object(runner, "OUT", out), \
             patch.object(runner.subprocess, "run", side_effect=stub), \
             patch.object(runner.time, "sleep"), patch.object(sys, "argv", ["batch", "--session", "offline-session"]):
            try:
                runner.main()
            except RuntimeError:
                failed = True
        assert failed == (failure is not None)
        if failed:
            assert (out / "case001/failure.json").exists()
            assert not any("H-authored-restored" in item["case_id"] for item in requests)
        else:
            assert state == initial and len(requests) == 15 and len(images) == 8 and len(reads) == 16
            assert (out / "case001/completed.json").exists()
        return dict(failure=failure, rejected=failed, requests=len(requests), images=len(images), native_reads=len(reads))


if __name__ == "__main__":
    result = dict(scope="Offline stubs only; no native/server/memory actions", cases=[
        exercise(failure) for failure in (None, "uncertain", "unrelated", "pose")])
    with (HERE / "filter-modes-batch-offline-preflight001.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(result))
