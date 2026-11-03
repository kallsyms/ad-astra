#!/usr/bin/env python3
"""Exercise the exact batch file/request paths offline before its live window."""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from unittest.mock import patch

import run_lair_filter_reference as runner


HERE = Path(__file__).resolve().parent
player = json.loads((HERE / "council-revision-preflight-input.json").read_text())["sample"]["player"]


def exercise(failure=None):
    state = dict(generation=1, enabled=True, arguments=[dict(filter=dict(field0=1,
                 reference=copy.deepcopy(runner.AUTHORED), field2=0, field3=False)), dict(fields={"field2": 1})])
    initial = copy.deepcopy(state)
    calls, images, native_reads = [], [], []
    with tempfile.TemporaryDirectory(prefix="lair-filter-reference-offline-") as temporary:
        root = Path(temporary)
        out = root / "probe/filter-reference001"
        out.mkdir(parents=True)
        context = dict(qualified=True, pid=1, start_ticks=2, guardian=3, component_handle=4,
                       target=dict(entity_handle="5af58001"), controller=dict(generation=1, enabled=1),
                       player=player)
        (out / "qualified-native-success001.json").write_text(json.dumps(context))
        (root / "positive.png").write_bytes(b"offline image stub; not native evidence")
        (out / "positive-oracle.json").write_text(json.dumps(dict(prompt="Deploy Ghost", session="activity-offline",
                 image="positive.png", sha256=hashlib.sha256((root / "positive.png").read_bytes()).hexdigest())))

        def stub(command, **kwargs):
            nonlocal state
            if command[0] == sys.executable:
                item = json.loads(kwargs["input"])
                assert item["expected_session_id"] == "activity-offline"
                assert item["catalog"] == "devils-lair" and item["registry"] == 0x4C63792C
                assert item["sensor_name"] == "sp_placement_array._object" and item["family"] == 4
                calls.append(copy.deepcopy(item))
                result = dict(session_id="activity-offline", catalog="devils-lair", activity="devils-lair-offline",
                              generation=1, occurrence=2, epoch=0, current=dict(Index=152), character_key="200000000ef35ec8")
                if item["action"] == "capture":
                    result["baseline"] = copy.deepcopy(state)
                    status = "observed"
                else:
                    assert item["field"] == "/arguments/0/filter/reference"
                    if failure == "uncertain" and "B-null" in item["case_id"]:
                        return subprocess.CompletedProcess(command, 2, stderr="offline publication refusal")
                    result["before"] = copy.deepcopy(state)
                    if item["value"] is None:
                        state["arguments"][0]["filter"].pop("reference", None)
                    else:
                        state["arguments"][0]["filter"]["reference"] = copy.deepcopy(item["value"])
                    if failure == "unrelated" and "B-null" in item["case_id"]:
                        state["enabled"] = False
                    result["committed"] = copy.deepcopy(state)
                    status = "written"
                json.dump(dict(status=status, binary_sha256=runner.BINARY, result=result), kwargs["stdout"])
                return subprocess.CompletedProcess(command, 0, stderr="")
            assert command[0] == "docker"
            if "/run/evidence/tools/read_lair_filter_reference.py" in command:
                assert command[command.index("--expected-owner") + 1] == "0x5af58001"
                assert command[command.index("--component-handle") + 1] == "4"
                path = root / command[command.index("--output") + 1].removeprefix("/run/evidence/")
                value = copy.deepcopy(context)
                if failure == "pose" and "B-null" in str(path):
                    value["player"]["position"][0] += 1
                path.write_text(json.dumps(value))
                native_reads.append(str(path.relative_to(root)))
            else:
                assert "screenshot" in command and "square" not in command
                path = root / command[command.index("screenshot") + 1].removeprefix("/run/evidence/")
                path.write_bytes(b"offline screenshot stub")
                images.append(str(path.relative_to(root)))
            return subprocess.CompletedProcess(command, 0)

        failed = False
        with patch.object(runner, "ROOT", root), patch.object(runner, "OUT", out), \
             patch.object(runner.subprocess, "run", side_effect=stub), \
             patch.object(runner.time, "sleep"), patch.object(sys, "argv", ["batch", "--session", "activity-offline"]):
            try:
                runner.main()
            except RuntimeError:
                failed = True
        assert failed == (failure is not None)
        if failed:
            assert not (out / "case001/completed.json").exists()
            assert not any("C-restored" in item["case_id"] for item in calls)
        else:
            assert state == initial and len(images) == 12 and len(native_reads) == 24
            assert len(calls) == 7 and (out / "case001/completed.json").exists()
        return dict(failure=failure, rejected=failed, requests=len(calls), images=len(images), native_reads=len(native_reads))


if __name__ == "__main__":
    result = dict(scope="Offline stubs only; no server, PINE or native imagery", cases=[exercise(failure) for failure in (None, "uncertain", "unrelated", "pose")])
    with (HERE / "filter-reference-batch-offline-preflight002.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(result))
