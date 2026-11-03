#!/usr/bin/env python3
"""One acknowledged hot-S01 setup probe, with immediate original restoration on a miss."""

import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime002")
BASE = EVIDENCE / "probe"
CLIENT = "d1-presentation-results-team002-client"
PREFIX = "P15-RESULTS-TEAM002"
ENV = {"DISPLAY": ":99", "XDG_CONFIG_HOME": "/run/client", "RPCS3_RUNTIME_LOG": "/run/client/rpcs3/RPCS3.log",
       "QT_QPA_PLATFORM_PLUGIN_PATH": "/usr/plugins/platforms", "PYTHONPATH": "/run/tools:/run/local-tools"}


def docker(*arguments):
    command = ["docker", "exec"]
    for key, value in ENV.items():
        command.extend(["-e", key + "=" + value])
    return subprocess.run([*command, CLIENT, *arguments], check=True, capture_output=True, text=True).stdout


def helper():
    path = ROOT / "P04-rewards-batch003.py"
    assert hashlib.sha256(path.read_bytes()).hexdigest() == "977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758"
    spec = importlib.util.spec_from_file_location("retained_helper", path)
    value = importlib.util.module_from_spec(spec); spec.loader.exec_module(value)
    value.BASE, value.MEDIA, value.CLIENT = BASE, EVIDENCE / "client", CLIENT
    value.PREFIX, value.JOURNAL = PREFIX, BASE / "host-batch.jsonl"
    value.SERVER_SHA = "ccbaee997c037c2b8e31be7db38bac158104efe54868b56d4521733eb4c0c3ea"
    value.docker = docker
    value.SESSION = json.loads((BASE / "initial-context.json").read_text())["session_id"] if (BASE / "initial-context.json").exists() else ""
    return value


def snapshot(binding, label, require_actor=False):
    output = EVIDENCE / "native" / (label + ".json")
    args = ["python3", "/run/local-tools/P15-read-config-prequalification003.py", "--pid", str(binding["pid"]),
            "--start-ticks", str(binding["start_ticks"]), "--character", "2000000021f35ec8",
            "--output", "/run/evidence/native/" + output.name]
    if require_actor:
        args.append("--require-actor")
    docker(*args)
    return json.loads(output.read_text())


def config_request(h, suffix, action):
    return h.request(suffix, action, PREFIX + "-config-original", domain="results_config",
                     field="", registry=0, family=0, sensor_name="")


def main():
    h = helper()
    binding = json.loads((BASE / "subject-ui002.json").read_text())
    original = snapshot(binding, "config-original003", require_actor=True)
    assert original["configuration"]["indices"] == [163, -1, -1, 163]
    assert original["configuration"]["scoreboard_asset"] == original["F15_asset"] == "80aa3d87"
    assert original["player_metadata"]["eligible"]
    h.record("normal_playable_metadata_qualified", output="native/config-original003.json")
    # Ordinary bounded looking is sufficient here; no relocation or actor writes.
    for x in ("0.4", "-0.4"):
        started = time.time()
        result = docker("python3", "/run/tools/rpcs3ctl.py", "pad", "stick", "right", "--x", x, "--y", "0", "--duration", "0.2")
        with (EVIDENCE / "control/controller-actions001.jsonl").open("a") as stream:
            stream.write(json.dumps({"started_unix": started, "finished_unix": time.time(), "right_x": x,
                                     "duration": .2, "result": result}) + "\n")
    config_request(h, "config-capture", "capture")
    config_request(h, "config-setup95", "setup95")
    stop = time.monotonic() + 5
    samples = []
    qualified = False
    for index in range(1, 12):
        row = snapshot(binding, f"config-after-setup003-{index:02d}")
        samples.append(row)
        cfg = row["configuration"]
        if cfg["indices"] == [163, 95, 0, 163] and cfg["scoreboard_asset"] == row["F15_asset"] == "80aa3d8b" and row["player_metadata"]["eligible"]:
            qualified = True
            break
        # Only the exact original and requested selector tuple may be pending.
        assert cfg["indices"] in [[163, -1, -1, 163], [163, 95, 0, 163]]
        if time.monotonic() >= stop:
            break
        time.sleep(.2)
    if qualified:
        h.record("hot_config_recipient_qualified", output="native/" + f"config-after-setup003-{len(samples):02d}.json",
                 policy="Current registered Team definitions/UI sensitivity still gate any Team treatment")
        result = {"outcome": "hot_config_recipient_qualified", "samples": len(samples), "Team_treatment_sent": False,
                  "stage": "Source-only setup held under its120s guard; caller must finish/restore promptly."}
    else:
        # Native apply lag gets only read-only polling. The known acknowledged
        # setup is restored once; no model roundtrip or setup replay intervenes.
        config_request(h, "config-restore-after-miss", "restore")
        restored = None
        stop = time.monotonic() + 4
        for index in range(1, 10):
            row = snapshot(binding, f"config-restored003-{index:02d}")
            if row["configuration"]["indices"] == [163, -1, -1, 163]:
                restored = row
                break
            assert row["configuration"]["indices"] == [163, 95, 0, 163]
            if time.monotonic() >= stop:
                break
        assert restored is not None, "original selector application remained unqualified; no write retry"
        assert restored["configuration"]["row_hex"] == original["configuration"]["row_hex"]
        assert restored["F15_asset"] == original["F15_asset"] and restored["player_metadata"]["eligible"]
        result = {"outcome": "hot_config_did_not_qualify_Team_recipient", "samples": len(samples),
                  "original_restored_native": True, "Team_treatment_sent": False,
                  "limit": "One bounded prequalification; no global no-hot-update proof or visible field acceptance."}
        h.record("hot_config_miss_original_restored", **result)
    with (BASE / "config-prequalification003-result.json").open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    try:
        main()
    finally:
        # A caller/import/prewrite failure does not justify discarding the warm
        # healthy native process. Clear only this owned controller.
        docker("python3", "/run/tools/rpcs3ctl.py", "pad", "clear", "--all")
