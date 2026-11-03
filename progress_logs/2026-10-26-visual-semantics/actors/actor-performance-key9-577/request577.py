"""Exactly-once requests for one source-qualified pilot task6 publication."""
import argparse
import copy
import fcntl
import hashlib
import json
import os
from pathlib import Path
import time

BINARY = "9161ee2bec6afa1e0ce0fb25386b032d859856ef097eba006261b2d3a7968ebf"
SOURCE = "5e2af88e841fbbea0ddc0303f2c9e2676ddd956a4cc8f8db1ed28563d08878a4"
NATIVE_SOURCE = "e57a6c2757659cce38fbae6752753fe8b7ff315ff21cbb758307d51d3a3dd1b5"
LABELS = ("inspect", "capture", "setup", "task6", "stop")
CONTEXT = ("session_id", "catalog", "activity", "selection", "generation",
           "occurrence", "epoch", "current", "character_key")
NATIVE_FIELDS = ("qualified", "source_sha256", "finished_unix_milli", "character_key",
                 "generation", "actor_handle", "owner", "task_owner", "effective_graph",
                 "task_index", "current_task", "process")


def require(value, message):
    if not value:
        raise RuntimeError(message)


def echo(request):
    result = dict(case_id="", action="", scope="", domain="", expected_session_id="",
                  catalog="", registry=0, family=0, sensor_name="", baseline_id="", field="",
                  value=None, setup_state=None, parameters=None, deadline_unix_milli=0)
    result.update(request)
    return result


def validate(row, request, digest, config, previous=None):
    require(row.get("request") == echo(request) and row.get("request_sha256") == digest
            and row.get("binary_sha256") == BINARY and row.get("source_digest") == SOURCE,
            "full echo/source/binary differs; never resend")
    observed = request["action"] in ("inspect", "capture")
    require(row.get("status") == ("observed" if observed else "written"),
            "terminal refused/uncertain; never resend")
    result = row["result"]
    require(result["catalog"] == "exclusion-zone" and result["current"]["Index"] == 144
            and result["character_key"] == config["character"], "owned source/Current differs")
    if previous is not None:
        require(all(result[key] == previous[key] for key in CONTEXT),
                "admission/lifetime changed")
    if observed:
        return result
    require(result["requested"] == result["committed"], "whole committed snapshot differs")
    before, after = result["before"], result["committed"]
    require(all(before[key] == after[key] for key in ("player", "effective", "lifetime", "mission")),
            "unrelated player/lifetime/mission mutation")
    if previous is not None and "committed" in previous:
        require(before == previous["committed"], "retained authority drifted")
    actor = after["actor"]
    require(actor["Passengers"] is None and actor["Route"] == dict(
        Unknown00=0, Unknown04=0, Unknown05=0, Unknown08=None,
        Reference=dict(Registry=0x420903E4, Family=56, Index=67), Operation=0, Arguments=None),
        "exact command-free route/empty passenger source differs")
    if request["action"] == "setup":
        require(actor["Enabled"] and actor["Generation"] > 0 and actor["Commands"] is None,
                "typed fresh setup differs")
    else:
        require(after["parent"] == before["parent"] == result["parent_after_setup"],
                "prepared parent changed")
        expected = copy.deepcopy(before)
        if request["action"] == "publish":
            require(before["actor"]["Commands"] is None, "pilot already has executable commands")
            commands = actor["Commands"]
            require(commands["StartingCursor"] == 0 and commands["Revision"] > 0
                    and commands["Entries"] == [dict(Key=dict(
                        Unknown00=0x07EBF354, Unknown04=0x5783B29A, Unknown08=0x811C9DC5,
                        Reference=dict(Registry=0x811C9DC5, Family=-1, Index=-1), Unknown14=-1, Unknown15=0),
                        Value=dict(Schema=0x808007B3))], "not exactly the legal installed task6")
            expected["actor"]["Commands"] = commands
        elif request["action"] == "restore":
            expected["actor"]["Generation"] += 1
            expected["actor"]["Enabled"] = False
        else:
            raise RuntimeError("unknown write action")
        require(expected == after, "write exceeds exact task/retirement scope")
    return result


def terminal(config, label):
    row = json.loads((Path(config["probe_dir"]) / "requests" / (label + ".receipt.json")).read_text())
    require(row.get("status") in ("observed", "written") and row.get("binary_sha256") == BINARY
            and row.get("source_digest") == SOURCE, "prior terminal is unqualified")
    return row["result"]


def publish_native(config, native, previous):
    require(native is not None and native.get("qualified")
            and native.get("source_sha256") == NATIVE_SOURCE
            and native.get("process") == config["process"]
            and native.get("character") == config["character"]
            and native.get("character_key") == int(config["character"], 16)
            and native.get("generation") == previous["committed"]["actor"]["Generation"]
            and native.get("current_task") == -1 and native.get("task_index") == 6
            and native.get("effective_graph") == 0xCBFDCA32,
            "fresh exact idle native recipient is required")
    now = int(time.time() * 1000)
    require(0 <= now - native["finished_unix_milli"] <= 250,
            "native observation is stale; do not publish")
    require(native["owner"] not in (0, 0xFFFFFFFF) and native["task_owner"] == native["owner"]
            and native["actor_handle"] not in (0, 0xFFFFFFFF), "native full owner differs")
    return {key: native[key] for key in NATIVE_FIELDS}


def send(config, label, native=None):
    require(label in LABELS and len(BINARY) == 64 and len(SOURCE) == 64,
            "frozen build/source and supported finite step required")
    probe = Path(config["probe_dir"])
    require(probe.is_dir(), "prepared owned probe directory required")
    archive = probe / "requests"
    archive.mkdir(exist_ok=True)
    with (archive / ".lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        require(not (archive / (label + ".json")).exists(), "step already attempted; never resend")
        request = dict(case_id=config["trial_id"] + "-" + label, action="inspect", scope="activity",
                       domain="exclusion_performance577", catalog="exclusion-zone", registry=0x420903E4,
                       family=2, sensor_name="sq_dropship_base__pilot",
                       baseline_id=config["trial_id"] + "-baseline")
        previous = None
        if label != "inspect":
            predecessor = {"capture": "inspect", "setup": "capture", "task6": "setup"}.get(label)
            if label == "stop":
                predecessor = "task6" if (archive / "task6.receipt.json").exists() else "setup"
            previous = terminal(config, predecessor)
            request["expected_session_id"] = terminal(config, "inspect")["session_id"]
            request["action"] = {"capture": "capture", "setup": "setup", "task6": "publish", "stop": "restore"}[label]
        deadline = int(time.time() * 1000) + 3000
        if label == "task6":
            request.update(field="/Commands", value="task6", parameters=publish_native(config, native, previous))
            deadline = min(deadline, native["finished_unix_milli"] + 950)
        request["deadline_unix_milli"] = deadline
        active = probe / "request.json"
        if active.exists():
            old = hashlib.sha256(active.read_bytes()).hexdigest()
            require(any(json.loads(path.read_text()).get("request_sha256") == old
                        and json.loads(path.read_text()).get("status") in ("observed", "written")
                        for path in archive.glob("*.receipt.json")),
                    "foreign/unterminated active request; never overwrite or resend")
        blob = (json.dumps(request, indent=2) + "\n").encode()
        digest = hashlib.sha256(blob).hexdigest()
        pending = probe / (label + ".pending")
        for path in (archive / (label + ".json"), pending):
            with path.open("xb") as stream:
                stream.write(blob)
                stream.flush()
                os.fsync(stream.fileno())
        os.replace(pending, active)
        journal = probe / "receipt.jsonl"
        while int(time.time() * 1000) <= deadline + 2000:
            for line in journal.read_text().splitlines() if journal.exists() else ():
                try:
                    row = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if row.get("request_sha256") == digest and row.get("status") != "planned":
                    with (archive / (label + ".receipt.json")).open("x") as stream:
                        json.dump(row, stream, indent=2)
                        stream.write("\n")
                    return validate(row, request, digest, config, previous)
            time.sleep(.01)
        raise RuntimeError("terminal absent; preserve all evidence and never resend")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("label", choices=LABELS)
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--native", type=Path)
    args = parser.parse_args()
    config = json.loads(args.config.read_text())
    result = send(config, args.label, json.loads(args.native.read_text()) if args.native else None)
    print(json.dumps(dict(completed=True, label=args.label, session_id=result["session_id"])))


if __name__ == "__main__":
    main()
