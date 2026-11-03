#!/usr/bin/env python3
"""One-off complete host-path check; all native/control I/O is stubbed."""

import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
import threading
import time


HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("primary_batch", HERE / "P05-primary-summary-batch002.py")
batch = importlib.util.module_from_spec(spec)
spec.loader.exec_module(batch)
frozen = json.loads((HERE / "P05-frozen003-preflight-input.json").read_text())
session = frozen["gate"]["expected_session_id"]
requests = []
actions = []
errors = []
stopping = threading.Event()


with tempfile.TemporaryDirectory(prefix="d1-p05-offline002-") as temporary:
    base = Path(temporary)
    (base / "requests").mkdir()
    (base / "native-admission.json").write_text(json.dumps(frozen["gate"]))
    batch.BASE = base
    (base / "P05-read-summary-definition002.py").write_bytes((HERE / "P05-read-summary-definition002.py").read_bytes())
    synthetic = {"character_key_hex": "2000000011f35ec8",
                 "admission": frozen["gate"], "seed_signed": 0, "seed_raw_hex": "00000000",
                 "board_resource_address": "00300000", "lifetime_resource_address": "00310000",
                 "definition_handle": "00000003", "definition_address": "00403000",
                 "descriptor_start": "00403100", "descriptor_count": 23, "registry": 5,
                 "rows": [{"index": i, "group_raw": 1 if i in (4, 10) else 2 if i in (17, 21) else 0}
                          for i in range(23)]}
    (base / "definition-playing.json").write_text(json.dumps(synthetic))
    batch.HELPER = HERE / "P04-rewards-batch003.py"
    original_loader = batch.load_helper

    def load_stubbed_helper():
        helper = original_loader()
        helper.SESSION = session
        helper.pad = lambda *args: actions.append(["pad", *args])
        helper.movement_checkpoint = lambda: actions.append(["qualified_walk_stub"])

        def screenshot(label):
            path = base / (batch.PREFIX + "-" + label + ".png")
            with path.open("xb") as out:
                out.write(b"OFFLINE STUB FRAME " + label.encode())
            helper.record("capture_stub", label=label, path=str(path),
                          sha256=hashlib.sha256(path.read_bytes()).hexdigest())

        helper.screenshot = screenshot

        def definition_docker(*arguments):
            assert "--expected-phase" in arguments and arguments[-1] == "7"
            state = json.loads((base / "offline-state.json").read_text())
            return json.dumps({**synthetic, "statistics": state["Players"][0]["Statistics"]})

        helper.docker = definition_docker
        return helper

    batch.load_helper = load_stubbed_helper

    class StubClock:
        @staticmethod
        def sleep(seconds):
            actions.append(["settlement_stub", seconds])

    batch.time = StubClock()

    def reply_to_requests():
        seen = set()
        baselines = {}
        state = copy.deepcopy(frozen["context"]["baseline"])
        lifetime = {"Phase": 3}
        while not stopping.is_set():
            path = base / "request.json"
            if not path.exists():
                time.sleep(.002)
                continue
            body = json.loads(path.read_text())
            case = body["case_id"]
            if case in seen:
                time.sleep(.002)
                continue
            seen.add(case)
            try:
                assert body["expected_session_id"] == session
                assert body["scope"] == "activity" and body["catalog"] == "restoration"
                assert body["registry"] == 0x4786C0E0
                assert body["domain"] in {"scoreboard", "lifetime"}
                requests.append(copy.deepcopy(body))
                domain = body["domain"]
                baseline = body["baseline_id"]
                action = body["action"]
                current = state if domain == "scoreboard" else lifetime
                result = copy.deepcopy(frozen["context"])
                result.pop("baseline")
                if action == "capture":
                    assert baseline not in baselines
                    baselines[baseline] = copy.deepcopy(current)
                    result["baseline"] = copy.deepcopy(current)
                elif action == "setup":
                    assert baseline in baselines
                    if domain == "scoreboard":
                        state = copy.deepcopy(body["setup_state"])
                    else:
                        lifetime = copy.deepcopy(body["setup_state"])
                elif action == "publish":
                    assert case.startswith(batch.STAT_PREFIX)
                    assert body["field"] == batch.STAT_FIELD and body["value"] in {3, 6}
                    expected = copy.deepcopy(baselines[baseline])
                    expected["Players"][0]["Statistics"][10] = state["Players"][0]["Statistics"][10]
                    assert state == expected, "Uncontrolled field in stub path"
                    state["Players"][0]["Statistics"][10] = body["value"]
                elif action == "restore":
                    if domain == "scoreboard":
                        state = copy.deepcopy(baselines[baseline])
                    else:
                        lifetime = copy.deepcopy(baselines[baseline])
                else:
                    assert action == "inspect"
                (base / "offline-state.json").write_text(json.dumps(state))
                receipt = {"case_id": case, "status": "observed" if action in {"inspect", "capture"} else "written",
                           "binary_sha256": "125a7850d9f784f1d51c857be6950e83d2ef0aac3795a4ab4ec621e4c7982928",
                           "started_unix_milli": 1000, "finished_unix_milli": 1001, "result": result}
            except Exception as error:
                errors.append(repr(error))
                receipt = {"case_id": case, "status": "error", "error": repr(error)}
            with (base / "receipts.jsonl").open("a") as out:
                out.write(json.dumps(receipt) + "\n")

    writer = threading.Thread(target=reply_to_requests, daemon=True)
    writer.start()
    helper = batch.load_helper()
    try:
        batch.setup(helper)
        image = base / (batch.PREFIX + "-A-MissionSummary.png")
        (base / "label-gate.json").write_text(json.dumps({
            "session": session, "visible_heading": "MISSION SUMMARY", "visible_label": "PRIMARY WEAPON KILLS",
            "visible_value": 6, "original": str(image), "original_sha256": hashlib.sha256(image.read_bytes()).hexdigest()}))
        batch.measure(helper)
        batch.cleanup(helper)
        helper.pad("clear", "--all")
        assert not errors, errors
        published = [r for r in requests if r["action"] == "publish"]
        assert [r["value"] for r in published] == [3, 6]
        assert len({r["case_id"] for r in requests}) == len(requests)
        assert any(r["case_id"] == "P04-REWARDS-003-results-setup" for r in requests)
        assert len([a for a in actions if a[:3] == ["pad", "press", "r1"]]) == 3
        assert len(list(base.glob("*.png"))) == 3
        assert requests[-2]["action"] == "restore" and requests[-2]["domain"] == "scoreboard"
        assert requests[-1]["action"] == "restore" and requests[-1]["domain"] == "lifetime"
        output = {"status": "passed", "input_sha256": hashlib.sha256((HERE / "P05-frozen003-preflight-input.json").read_bytes()).hexdigest(),
                  "adapter_sha256": hashlib.sha256((HERE / "P05-primary-summary-batch002.py").read_bytes()).hexdigest(),
                  "request_count": len(requests), "requests": requests, "stub_actions": actions,
                  "limit": "Host Python, exact serialized requests, synthetic definition/seed/native reads and all setup/B/A2/cleanup branches only; no actual descriptor membership/publication or visual pass."}
        print(json.dumps(output, indent=2))
    finally:
        stopping.set()
        writer.join(timeout=2)
