#!/usr/bin/env python3
"""One-off full Target orchestration rehearsal with ordinary file transport."""
import copy
import importlib.util
import json
from pathlib import Path
import tempfile
import threading
import time
from types import SimpleNamespace

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-target-001")


def main():
    spec = importlib.util.spec_from_file_location("target_batch", BASE / "P01-target-batch001.py")
    batch = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(batch)
    fixture = json.loads((BASE / "P01-target-offline-fixture001.json").read_text())["captured_state"]
    session = "activity-offline-target-rehearsal"
    context = {"session_id": session, "catalog": "restoration", "character_key": "2000000011f35ec8",
               "current": {"Ordinal":56,"Index":56,"Hash":782826392,"Kind":1,"Mode":0}, "epoch":0}
    pose = {"owner":123,"address":456,"uuid":"owned-offline","angles":[1.0,0.0],"position":[47.22,-738.73,10.27]}
    results = []
    for scenario in ["normal", "B-screenshot-fails", "B-receipt-uncertain", "restore-receipt-uncertain"]:
        with tempfile.TemporaryDirectory(prefix="target-rehearsal-") as temporary:
            root = Path(temporary)
            (root / "requests").mkdir()
            batch.QUALIFIED = root / "qualified.json"
            batch.BASE = root
            batch.time = SimpleNamespace(sleep=lambda _: None)
            helper = batch.load_helper(session)
            helper.BASE = root
            helper.JOURNAL = root / "host-batch.jsonl"
            helper.pose = lambda: copy.deepcopy(pose)
            helper.movement_checkpoint = lambda: None
            helper.pad = lambda *args: None
            screenshots = []
            def screenshot(label):
                screenshots.append(label)
                if scenario == "B-screenshot-fails" and label == "B-native-null":
                    raise RuntimeError("offline injected capture failure")
            helper.screenshot = screenshot
            operations = []
            stop = threading.Event()
            error = []
            def receiver():
                seen = set()
                try:
                    while not stop.is_set():
                        request_path = root / "request.json"
                        if not request_path.exists():
                            time.sleep(.005)
                            continue
                        request = json.loads(request_path.read_text())
                        if request["case_id"] in seen:
                            time.sleep(.005)
                            continue
                        seen.add(request["case_id"])
                        assert request["domain"] == "objective" and request["family"] == 32
                        assert request["registry"] == 0x1200A031 and request["expected_session_id"] == session
                        assert request["field"] == "/Waypoints/0/Target"
                        assert request["sensor_name"] == "cosmo_m0_5_phase00_delta_s.obj_m0_5_o1._player_objective"
                        operations.append(copy.deepcopy(request))
                        action = request["action"]
                        status = "observed" if action in {"inspect","capture"} else "written"
                        result = copy.deepcopy(context)
                        if action == "capture":
                            result["baseline"] = copy.deepcopy(fixture)
                        if action in {"publish","restore"}:
                            result["committed"] = copy.deepcopy(fixture)
                            if action == "publish":
                                assert request["value"] == batch.TARGET_NULL
                                result["committed"]["Waypoints"][0]["Target"] = batch.TARGET_NULL.copy()
                            else:
                                assert request["baseline_id"] == batch.BASELINE and "value" not in request
                            if ((scenario == "B-receipt-uncertain" and action == "publish") or
                                (scenario == "restore-receipt-uncertain" and action == "restore")):
                                status = "publication_error_state_may_be_uncertain"
                        receipt = {"case_id":request["case_id"],"status":status,"binary_sha256":helper.SERVER_SHA,
                                   "started_unix_milli":1,"finished_unix_milli":2,"result":result}
                        with (root / "receipts.jsonl").open("a") as stream:
                            stream.write(json.dumps(receipt)+"\n")
                except Exception as failure:
                    error.append(repr(failure))
            thread = threading.Thread(target=receiver)
            thread.start()
            measured_error = None
            try:
                batch.setup(helper)
                batch.measure(helper)
            except RuntimeError as failure:
                measured_error = str(failure)
            finally:
                stop.set()
                thread.join(1)
            assert not error and not thread.is_alive(), error
            actions = [r["action"] for r in operations]
            if scenario == "normal":
                assert actions == ["inspect","capture","publish","restore"] and measured_error is None
                assert screenshots == ["A-original","B-native-null","A2-captured-restore"]
            elif scenario == "B-screenshot-fails":
                assert actions == ["inspect","capture","publish","restore"]
                assert operations[-1]["case_id"].endswith("safety-captured-restore") and measured_error
            elif scenario == "B-receipt-uncertain":
                assert actions == ["inspect","capture","publish"] and measured_error
            else:
                assert actions == ["inspect","capture","publish","restore"] and measured_error
            results.append({"scenario":scenario,"passed":True,"actions":actions,"screenshots":screenshots})
    output = BASE / "batch-offline001.json"
    assert not output.exists()
    output.write_text(json.dumps({"status":"passed","cases":results,"actual_helper_file_transport":True,
                                 "no_game_process_or_native_writes":True},indent=2)+"\n")
    print(json.dumps({"output":str(output),"cases":results}))


if __name__ == "__main__":
    main()
