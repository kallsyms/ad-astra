#!/usr/bin/env python3
"""One owned Lair token control/removal/restoration; no console activation."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import time


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "probe/player-tokens001"
CLIENT = "d1-visual-semantics-actors-20261026-client"
TOKEN = 0x1C450A3D


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--session", required=True)
    parser.add_argument("--binary-sha", required=True)
    args = parser.parse_args()
    if not re.fullmatch(r"[0-9a-f]{64}", args.binary_sha):
        raise RuntimeError("explicit built binary SHA required")
    console = json.loads((OUT / "qualified-console.json").read_text())
    tokens = json.loads((OUT / "qualified-tokens.json").read_text())
    oracle = json.loads((OUT / "positive-oracle.json").read_text())
    image = ROOT / oracle["image"]
    if (not console["qualified"] or not tokens["qualified"] or oracle["prompt"] != "Deploy Ghost"
            or oracle["session"] != args.session or hashlib.sha256(image.read_bytes()).hexdigest() != oracle["sha256"]
            or any(console[key] != tokens[key] for key in ("pid", "start_ticks", "guardian", "current"))):
        raise RuntimeError("actual same-life console/provider and readable positive oracle required")
    case = OUT / "case001"
    case.mkdir(exist_ok=False)
    common = dict(scope="activity", domain="player_tokens", expected_session_id=args.session,
                  catalog="devils-lair", registry=0x4786C0E0, family=12, sensor_name="players[0]")
    identity = None
    baseline_native = None

    def request(phase, action, baseline, payload=None):
        nonlocal identity
        item = dict(common, case_id="TOKEN001-" + phase + "-" + action,
                    action=action, baseline_id="TOKEN001-" + baseline)
        if payload:
            item.update(payload)
        path = case / (item["case_id"] + ".json")
        with path.open("x") as output:
            executed = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
                                      input=json.dumps(item), text=True, stdout=output, stderr=subprocess.PIPE, timeout=28)
        if executed.returncode:
            raise RuntimeError("publication refused or uncertain; inspect original wire before recovery: " + executed.stderr)
        receipt = json.loads(path.read_text())
        if receipt["binary_sha256"] != args.binary_sha or receipt["status"] not in ("observed", "written"):
            raise RuntimeError("wrong binary or unsuccessful typed receipt")
        result = receipt["result"]
        actual = {key: result[key] for key in ("session_id", "catalog", "activity", "generation", "occurrence", "epoch", "current", "character_key")}
        if identity is None:
            identity = actual
        if actual != identity or actual["current"]["Index"] != 152:
            raise RuntimeError("actual admission/current/player changed")
        return result

    def measure(phase, expected, measured):
        nonlocal baseline_native
        directory = case / phase
        directory.mkdir(exist_ok=False)
        guest = "/run/evidence/" + str(directory.relative_to(ROOT))
        brackets = []
        for boundary in ("before", "after"):
            observations = {}
            for domain, script, binding in (
                    ("console", "read_lair_filter_reference.py", "qualified-console.json"),
                    ("tokens", "read_lair_player_tokens.py", "qualified-tokens.json")):
                name = boundary + "-" + domain + ".json"
                command = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client", "-e",
                           "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT, "python3",
                           "/run/evidence/tools/" + script, "--pid", str(console["pid"]),
                           "--start-ticks", str(console["start_ticks"]), "--guardian", str(console["guardian"]),
                           "--binding", "/run/evidence/probe/player-tokens001/" + binding,
                           "--output", guest + "/" + name]
                if domain == "console":
                    command += ["--expected-owner", "0x" + console["target"]["entity_handle"],
                                "--component-handle", str(console["component_handle"]), "--reference", "authored", "--required", "1"]
                else:
                    command += ["--character", "0x" + identity["character_key"], "--tokens", json.dumps(expected)]
                subprocess.run(command, check=True, stdout=subprocess.DEVNULL, timeout=12)
                value = json.loads((directory / name).read_text())
                if not value["qualified"] or value["guardian"] != console["guardian"]:
                    raise RuntimeError("native ownership qualification failed")
                for field in ("position", "angles", "quaternion"):
                    if (value["player"][field] != console["player"][field]
                            or value["player_after"][field] != console["player"][field]):
                        raise RuntimeError("fixed player/camera pose changed")
                observations[domain] = value
            held = dict(console_component=observations["console"]["component_handle"],
                        controller=observations["console"]["controller"],
                        filter=observations["console"]["native_filter"],
                        provider={key: observations["tokens"]["native"][key] for key in (
                            "player_resource_handle", "provider_handle", "provider_offset", "character_key", "sensor_handle", "sensor_header", "selector")},
                        received_other_fields=observations["tokens"]["native"]["non_token_authority_words"])
            if measured:
                if baseline_native is None:
                    baseline_native = copy.deepcopy(held)
                elif held != baseline_native:
                    raise RuntimeError("a native non-token field, consumer or provider changed")
            brackets.append(observations)
            if boundary == "before":
                subprocess.run(["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client", "-e",
                                "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT,
                                "python3", "/run/tools/rpcs3ctl.py", "screenshot", guest + "/original.png", "--full-screen"],
                               check=True, stdout=subprocess.DEVNULL, timeout=12)
        (directory / "brackets.json").write_text(json.dumps(brackets, indent=2) + "\n")

    try:
        qualified = request("Q", "capture", "Q")["baseline"]
        original = qualified["effective"]["ObjectTokens"]
        if original.count(TOKEN) != 1:
            raise RuntimeError("qualified player lacks exactly one target token")
        if original != tokens["native"]["tokens"]:
            raise RuntimeError("server/native token list differs before control")
        measure("Q-positive", original, False)
        control = request("N-same-token", "publish", "Q", dict(field="/ObjectTokens", value=True))
        if control["before"] != qualified or control["committed"] != qualified["effective"]:
            raise RuntimeError("same-token control changed more than the disclosed ordinary merge")
        time.sleep(1.2)
        baseline = request("A", "capture", "A")["baseline"]
        if (baseline["retained"] != baseline["effective"] or baseline["effective"] != control["committed"]
                or any(baseline[key] != qualified[key] for key in ("console", "filter"))):
            raise RuntimeError("ordinary player merge or consumer did not settle")
        measure("A-controlled", original, True)
        removed = [token for token in original if token != TOKEN]
        written = request("B-remove", "publish", "A", dict(field="/ObjectTokens", value=False))
        expected = copy.deepcopy(baseline["effective"])
        expected["ObjectTokens"] = removed or None
        if written["before"] != baseline or written["committed"] != expected:
            raise RuntimeError("removal changed another received player field")
        time.sleep(1.2)
        measure("B-removed", removed, True)
        restored = request("C-restore", "restore", "A")
        if restored["before"]["retained"] != expected or restored["committed"] != baseline["effective"]:
            raise RuntimeError("full original token list or player state was not restored")
        time.sleep(1.2)
        measure("C-restored", original, True)
        (case / "completed.json").write_text(json.dumps(dict(identity=identity, baseline=baseline,
            final=restored["committed"], scope="Await original S05/native/image review; no automatic visual acceptance."), indent=2) + "\n")
    except BaseException as error:
        (case / "failure.json").write_text(json.dumps(dict(error=repr(error), time=time.time()), indent=2) + "\n")
        raise


if __name__ == "__main__":
    main()
