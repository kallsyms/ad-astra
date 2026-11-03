"""One Taniks named-input contrast and exact vector restoration, no resend."""

import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import time


PREFIX = "TANIKS-UI042-R051-"
FIELD = "/Commands/Entries/0/Key/Values"


def require(value, message):
    if not value:
        raise RuntimeError(message)


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def context(result, config):
    require(result["catalog"] == "shadow-thief" and result["current"]["Index"] == 64
            and result["selection"]["ActivityHash"] == 0xB89B6528
            and result["character_key"] == config["character_key_hex"] and result["session_id"],
            "exact current first-Warrens selected context required")
    return result


def actor_baseline(actor):
    require(actor["Enabled"] and actor["Generation"] > 0 and actor["Route"] is None
            and actor["Passengers"] is None and actor["Commands"] is None,
            "initial allocated actor must have no authored command vector")
    return actor


def contrast(bits):
    wanted = list(bits)
    wanted[0] = 0x3F000000 if bits[0] in (0, 0x80000000) else 0
    return wanted


def native_context(ui, controller, binding, config, now, expected_revision, ui_required):
    require(controller["qualified"] and controller["expected_revision"] == expected_revision
            and controller["target"]["owner"] == binding["target_owner"]
            and controller["target"]["definition"] == 0x80D54778
            and controller["player"]["body_owner"] == binding["player_owner"]
            and binding["player"]["character_key_hex"] == config["character_key_hex"]
            and binding["current_index"] == 64 and binding["process"] == config["process"],
            "fresh exact owned F2/target/player binding required")
    require(controller["completed_unix"] <= now <= controller["completed_unix"] + 2,
            "controller observation is not immediate")
    if ui_required:
        require(ui["qualified"] and ui["target"] == controller["target"]
                and ui["player"]["body_owner"] == binding["player_owner"]
                and ui["completed_unix"] <= now <= ui["completed_unix"] + 2,
                "fresh source-bound expression/unit UI instance required")


def build(action, config, inspection=None, capture=None, written=None, ui=None,
          controller=None, binding=None, ui_sha=None, now=None):
    now = time.time() if now is None else now
    request = dict(case_id=PREFIX + action, action=action, scope="activity", domain="taniks_argument",
                   catalog="shadow-thief", registry=0xB4046FF3, family=2, sensor_name="sq_boss__boss",
                   baseline_id=PREFIX + "A", deadline_unix_milli=int((now + 2.8) * 1000))
    if action == "inspect":
        return request
    inspected = context(inspection["result"], config)
    require(inspection["status"] == "observed", "no observed inspection")
    request["expected_session_id"] = inspected["session_id"]
    expected_revision = 1 if action == "restore" else 0
    native_context(ui, controller, binding, config, now, expected_revision, action != "restore")
    require(controller["generation"] == inspected["actor"]["Generation"], "native/server F2 generation differs")
    if action == "capture":
        actor_baseline(inspected["actor"])
        request["parameters"] = dict(original_bits=ui["expression"]["retained_words"],
                                     native_proof_sha256=ui_sha)
        return request
    require(action in ("publish", "restore") and capture["status"] == "observed",
            "ordered capture/publication/restoration required")
    captured = context(capture["result"], config)
    for field in ("session_id", "activity", "generation", "occurrence", "epoch", "current", "character_key"):
        require(captured[field] == inspected[field], "capture changed the inspected admission")
    bits = captured["captured_native"]["original_bits"]
    if action == "publish":
        require(ui["expression"]["retained_words"] == bits, "captured original input changed before publication")
        request.update(field=FIELD, value=contrast(bits))
    else:
        require(written is not None and written["status"] == "written" and written["result"]["step"] == 1,
                "restore requires the actual distinct written B receipt")
        for field in ("session_id", "activity", "generation", "occurrence", "epoch", "current", "character_key"):
            require(written["result"][field] == captured[field], "written B changed admission")
    return request


def full_echo(request):
    echoed = dict(case_id="", action="", scope="", domain="", expected_session_id="", catalog="",
                  registry=0, family=0, sensor_name="", baseline_id="", field="", value=None,
                  setup_state=None, parameters=None, deadline_unix_milli=0)
    echoed.update(request)
    return echoed


def expected_actor(baseline, bits, step):
    import struct
    actor = copy.deepcopy(baseline)
    actor["Commands"] = dict(Revision=step, StartingCursor=0, Entries=[dict(
        Key=dict(Name=0xDDB0F48B, Values=[struct.unpack(">f", struct.pack(">I", word))[0] for word in bits]),
        Value=dict(Schema=0x808007B3))])
    return actor


def validate_terminal(row, request, digest, config, captured=None):
    require(row.get("request") == full_echo(request) and row.get("request_sha256") == digest
            and row.get("source_digest") == config["source_digest"]
            and row.get("binary_sha256") == config["binary_sha256"],
            "actual Go request/source/binary echo differs; preserve and do not resend")
    expected = "observed" if request["action"] in ("inspect", "capture") else "written"
    require(row.get("status") == expected, "refused or uncertain publication; never resend")
    result = context(row["result"], config)
    if request.get("expected_session_id"):
        require(result["session_id"] == request["expected_session_id"], "session changed")
    if request["action"] in ("publish", "restore"):
        baseline = captured["result"]
        original = baseline["captured_native"]["original_bits"]
        changed = expected_actor(baseline["actor"], contrast(original), 1)
        restored = expected_actor(baseline["actor"], original, 2)
        step = 1 if request["action"] == "publish" else 2
        before = baseline["actor"] if step == 1 else changed
        desired = changed if step == 1 else restored
        require(result.get("step") == step and result.get("before") == before
                and result.get("requested") == desired and result.get("committed") == desired
                and result.get("captured_native") == baseline["captured_native"],
                "actual typed before/requested/whole-write authority differs; no resend")
    return row


def send(args):
    config = json.loads(args.config.read_text())
    evidence = Path(config["evidence"])
    archive = evidence / "probe/requests"
    archive.mkdir(parents=True, exist_ok=True)

    def prior(action):
        row = json.loads((archive / (action + ".receipt.json")).read_text())
        require(row["source_digest"] == config["source_digest"] and row["binary_sha256"] == config["binary_sha256"],
                "prior receipt belongs to another serving package")
        return row

    inspected = None if args.action == "inspect" else prior("inspect")
    captured = prior("capture") if args.action in ("publish", "restore") else None
    written = prior("publish") if args.action == "restore" else None
    binding, ui, controller, ui_digest = None, None, None, None
    if args.action != "inspect":
        binding = json.loads(args.binding.read_text())
        controller = json.loads(args.controller.read_text())
        require(controller["binding_sha256"] == sha(args.binding), "controller observed another binding file")
        if args.ui:
            ui = json.loads(args.ui.read_text())
            require(ui["binding_sha256"] == sha(args.binding), "UI observed another binding file")
            ui_digest = sha(args.ui)
    request = build(args.action, config, inspected, captured, written, ui, controller, binding, ui_digest)
    blob = (json.dumps(request, indent=2) + "\n").encode()
    digest = hashlib.sha256(blob).hexdigest()
    # Exclusive archives persist the once boundary even if a write is uncertain.
    with (archive / (args.action + ".json")).open("xb") as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    active = evidence / "probe/request.json"
    if active.exists():
        require(any(active.read_bytes() == path.read_bytes() for path in archive.glob("*.json")
                    if not path.name.endswith(".receipt.json")), "foreign active request")
    temporary = active.with_name(args.action + ".pending")
    with temporary.open("xb") as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    os.replace(temporary, active)
    journal = evidence / "probe/receipts.jsonl"
    while time.time() < request["deadline_unix_milli"] / 1000 + 2:
        for line in journal.read_text().splitlines() if journal.exists() else []:
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if row.get("request_sha256") != digest or row.get("status") == "planned":
                continue
            with (archive / (args.action + ".receipt.json")).open("x") as output:
                output.write(json.dumps(row, indent=2) + "\n")
            validate_terminal(row, request, digest, config, captured)
            print(json.dumps(dict(status=row["status"], case_id=request["case_id"], request_sha256=digest)), flush=True)
            return
        time.sleep(0.05)
    raise RuntimeError("terminal receipt absent; preserve native/recording and never resend")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("inspect", "capture", "publish", "restore"))
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--binding", type=Path)
    parser.add_argument("--controller", type=Path)
    parser.add_argument("--ui", type=Path)
    send(parser.parse_args())
