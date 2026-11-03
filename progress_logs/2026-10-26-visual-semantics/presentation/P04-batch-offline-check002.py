#!/usr/bin/env python3
"""One-off full-path stub execution; no Docker, PINE, server or native claim."""

import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from types import SimpleNamespace


def main():
    source = Path(__file__).with_name("P04-rewards-batch002.py")
    spec = importlib.util.spec_from_file_location("rewards_batch_check", source)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    original_replace, original_run, original_argv = Path.replace, subprocess.run, sys.argv
    current = {"Ordinal": 56, "Hash": 782826392, "Index": 56, "Kind": 1, "Mode": 0}
    context = {"current": current, "epoch": 0, "occurrence": 1, "character_key": "2000000011f35ec8"}
    requests = []
    clock = [1000.0]
    positions = iter([[47.2226, -738.7314, 10.2712], [48.0226, -738.7314, 10.2712], [47.2226, -738.7314, 10.2712]])
    session = "activity-offline-qualified"
    reject = [False]

    def tick():
        clock[0] += 0.01
        return clock[0]

    module.time = SimpleNamespace(time=tick, monotonic=tick, sleep=lambda seconds: clock.__setitem__(0, clock[0] + seconds))

    def replace(path, target):
        result = original_replace(path, target)
        if Path(target) == module.BASE / "request.json":
            body = json.loads(Path(target).read_text())
            assert body["expected_session_id"] == session and body["deadline_unix_milli"] > tick() * 1000
            if body["domain"] == "rewards":
                assert body["field"] == "/Players/0/Rewards" and body["family"] == 15
                assert not ({"value", "setup_state", "parameters"} & body.keys())
            requests.append(body)
            receipt = {"case_id": body["case_id"], "request": body, "binary_sha256": module.SERVER_SHA,
                       "status": "observed" if body["action"] in {"inspect", "capture"} else "written",
                       "started_unix_milli": int(tick() * 1000), "finished_unix_milli": int(tick() * 1000), "result": context}
            if reject[0]:
                receipt["status"] = "publication_error_state_may_be_uncertain"
            with (module.BASE / "receipts.jsonl").open("a") as stream:
                stream.write(json.dumps(receipt) + "\n")
        return result

    def run(command, **kwargs):
        assert command[:2] == ["docker", "exec"] and module.CLIENT in command
        if "screenshot" in command:
            destination = module.MEDIA / Path(command[command.index("screenshot") + 1]).name
            destination.write_bytes(b"offline capture stub; no pixels")
            output = ""
        elif "-c" in command:
            output = json.dumps({"position": next(positions), "owner": 12, "address": 34, "angles": [0, 0], "uuid": "offline"})
        else:
            assert "pad" in command
            output = ""
        return subprocess.CompletedProcess(command, 0, stdout=output, stderr="")

    try:
        Path.replace, subprocess.run = replace, run
        with tempfile.TemporaryDirectory(prefix="p04-offline-") as directory:
            root = Path(directory)
            module.BASE, module.MEDIA = root / "probe", root / "media"
            (module.BASE / "requests").mkdir(parents=True)
            module.MEDIA.mkdir()
            module.JOURNAL, module.QUALIFIED = module.BASE / "journal.jsonl", module.BASE / "qualified.json"
            (module.BASE / "native-admission.json").write_text(json.dumps({**context, "expected_session_id": session, "checks_passed": True}))
            for mode in ("setup", "measure", "cleanup"):
                sys.argv = [str(source), session, mode]
                module.main()
            operations = [(row["action"], row["case_id"].removeprefix(module.PREFIX + "-")) for row in requests]
            assert operations[-6:] == [("setup", "B-results"), ("restore", "A2-restore"),
                                       ("restore", "A2-playing"), ("setup", "A2-results"),
                                       ("publish", "cleanup-empty"), ("restore", "cleanup-playing")]
            assert len(list(module.MEDIA.glob("*.png"))) == 6
            rejected_before = len(requests)
            reject[0] = True
            try:
                module.request("offline-rejection", "publish", module.PREFIX + "-owned-baseline")
            except RuntimeError as error:
                assert "no blind retry" in str(error)
            else:
                raise AssertionError("Uncertain publication accepted")
            assert len(requests) == rejected_before + 1
            report = {"scope": "offline stubbed orchestration only; no native, pixel or network claim", "checks_passed": True,
                      "operations": operations, "original_capture_paths_exercised": 6,
                      "uncertain_publication_single_request_then_stop": True,
                      "native_reader_limit": "Existing remote pose/native guards are not executed by these I/O stubs."}
            destination = source.with_name("P04-batch-offline-check-receipt002.json")
            with destination.open("x") as stream:
                stream.write(json.dumps(report, indent=2) + "\n")
    finally:
        Path.replace, subprocess.run, sys.argv = original_replace, original_run, original_argv


if __name__ == "__main__":
    main()
