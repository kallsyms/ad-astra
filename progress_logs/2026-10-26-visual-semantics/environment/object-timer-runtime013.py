"""Shared environment and pre-input checks for the existing Timer entry."""
import importlib.util
import json
import math
import os
from pathlib import Path
import sys
import time


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
BINARY = "c66129725c2072a41885626e6e7912f3f17795429596dfecbc32602a9e0a1595"
SOURCE = "f513b2c43986c16375f2d2cae6f7b5f257fb0746d944f8bdfcd8e9bcacb71009"
RESTORED_INSPECT = "rejected_initial_inspection_after_restored_setup"


class SetupPrerequisiteMissing(RuntimeError):
    """An absent local prerequisite detected before controller or field actions."""


def environment():
    path = Path(__file__).with_name("object-timer-runtime-environment011.json")
    values = json.loads(path.read_text())
    expected = {"XDG_CONFIG_HOME", "DISPLAY", "RPCS3_RUNTIME_LOG", "QT_QPA_PLATFORM_PLUGIN_PATH"}
    if set(values) != expected or not all(isinstance(v, str) for v in values.values()):
        raise RuntimeError("exact reviewed client environment required")
    result = os.environ.copy()
    result.update(values)
    return result


def configure():
    values = environment()
    os.environ.update(values)
    return values


def docker_environment():
    values = json.loads(Path(__file__).with_name("object-timer-runtime-environment011.json").read_text())
    environment()
    result = []
    for key, value in values.items():
        result.extend(["-e", key + "=" + value])
    return result


def check_outputs(root, require_log):
    checked = []
    for name in (".", "setup", "client", "server", "native014", "display"):
        directory = root / name
        if not directory.is_dir():
            raise SetupPrerequisiteMissing("missing output directory: " + str(directory))
        canary = directory / ".timer-runtime013-write-canary"
        created = False
        try:
            with canary.open("x") as output:
                created = True
                output.write("owned Timer output preflight\n")
            with canary.open("a") as output:
                output.write("append-open passed\n")
        except OSError as error:
            raise SetupPrerequisiteMissing("output directory is not writable: " + str(directory)) from error
        finally:
            if created:
                canary.unlink()
        checked.append(str(directory))
    log = Path(environment()["RPCS3_RUNTIME_LOG"])
    if require_log:
        try:
            with log.open(errors="replace") as source:
                source.read(1)
        except OSError as error:
            raise SetupPrerequisiteMissing("runtime log is not readable: " + str(log)) from error
    return dict(effective_uid=os.geteuid(), output_directories=checked,
                runtime_log=str(log), runtime_log_required=require_log)


def owned_native(expected=None):
    sys.path.insert(0, "/run/tools")
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer
    process = process_identity()
    if expected is not None and list(process) != expected["process"]:
        raise RuntimeError("owned native process changed")
    verify_peer(28012, process[0])
    client = PineClient(28012)
    if (client.status()["status"] != "running" or client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24" or client.query_string("uuid") != UUID):
        raise RuntimeError("healthy owned native metadata is absent")
    if process_identity() != process:
        raise RuntimeError("owned native changed during metadata reads")
    return dict(process=list(process), uuid=UUID, id="NPUB31202", game_version="01.24", status="running")


def preservation_candidate(result):
    if not isinstance(result, dict):
        return False
    world = result.get("owned_native") or {}
    if not isinstance(world, dict):
        return False
    pre_input = (result.get("status") == "classified pre-input setup refusal"
            and result.get("preserve_healthy_owned_native") is True
            and result.get("controller_actions") == 0
            and result.get("field_block_started") is False
            and isinstance(world.get("process"), list))
    if pre_input:
        return True
    rejection = result.get("inspection_rejection") or {}
    if not isinstance(rejection, dict):
        return False
    receipt = rejection.get("receipt") or {}
    if not isinstance(receipt, dict):
        return False
    request = receipt.get("request") or {}
    hop = result.get("hop") or {}
    if not isinstance(request, dict) or not isinstance(hop, dict):
        return False
    digest = receipt.get("request_sha256", "")
    return (result.get("classification") == RESTORED_INSPECT
            and result.get("preserve_healthy_owned_native") is True
            and result.get("timer_mutations") == 0
            and result.get("issued_private_actions") == ["inspect"]
            and rejection.get("validated_identity") is True
            and receipt.get("case_id") == "ENV-OBJECT-TIMER006-inspect"
            and receipt.get("status") == "rejected" and receipt.get("result") is None
            and receipt.get("binary_sha256") == BINARY and receipt.get("source_digest") == SOURCE
            and isinstance(digest, str) and len(digest) == 64 and all(c in "0123456789abcdef" for c in digest)
            and request.get("case_id") == receipt["case_id"]
            and request.get("action") == "inspect" and request.get("domain") == "object_timer_enabled"
            and request.get("expected_session_id") == ""
            and hop.get("status") == "applied" and hop.get("write_call_returned") is True
            and result.get("vitality_restored") is True
            and result.get("assist_stopped") is True and result.get("recorder_stopped") is True
            and isinstance(world.get("process"), list)
            and isinstance(world.get("guardian"), int)
            and isinstance(world.get("player_identity"), dict)
            and isinstance(world.get("pose"), list) and isinstance(world.get("angles"), list))


def owned_world(expected):
    """Fresh read-only same-player/Current32 bracket with bounded tick progress."""
    spec = importlib.util.spec_from_file_location("timer_preservation_reader", Path(__file__).with_name("object-timer-reader010.py"))
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import player_snapshot
    from rpcs3_vitals import snapshot
    return reader.retained_call(_owned_world, expected, reader=reader, client=PineClient(28012),
                                player_snapshot=player_snapshot, cache_snapshot=snapshot)


def _owned_world(expected, *, reader, client, player_snapshot, cache_snapshot, raw):
    if (not isinstance(expected.get("process"), list) or len(expected["process"]) != 2
            or not isinstance(expected.get("guardian"), int)
            or set(expected.get("player_identity", {})) != set(reader.PLAYER_KEYS)
            or len(expected.get("pose", [])) != 3 or len(expected.get("angles", [])) != 2
            or not all(math.isfinite(v) for v in expected["pose"] + expected["angles"])):
        raise RuntimeError("exact prepared native-player preservation context required")
    if expected["player_identity"]["owner"] != expected["guardian"]:
        raise RuntimeError("preservation owner differs from prepared player identity")
    started = time.monotonic()
    first_clock = None
    raw["samples"] = []
    while True:
        owned_native(expected)
        controller = reader.pointer(client.read("read32", 0x01ABC8AC), 0x94)
        if client.read("read32", controller + 0x90) != 32:
            raise RuntimeError("preservation requires actual native Current32")
        clock = reader.clock(client)
        living = reader.living(client, expected["guardian"], player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)
        sample = dict(clock=clock, living=living)
        raw["samples"].append(sample)
        if (client.read("read32", 0x01ABC8AC) != controller
                or client.read("read32", controller + 0x90) != 32
                or client.read("read32", 0x01AB6710) != clock["address"]
                or reader.words(client, clock["address"] + 4, 2) != [clock["hz"], clock["conversion_word"]]):
            raise RuntimeError("final preservation Current/clock bracket changed")
        living_after = reader.living(client, expected["guardian"], player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)
        sample["living_after"] = living_after
        for who in (living, living_after):
            if {key: who[key] for key in reader.PLAYER_KEYS} != expected["player_identity"]:
                raise RuntimeError("prepared player/body/HID identity changed before preservation")
            if (math.dist(who["actor"]["position"], expected["pose"]) > .15
                    or math.dist(who["actor"]["angles"], expected["angles"]) > .01):
                raise RuntimeError("prepared held pose changed before preservation")
        native = owned_native(expected)
        if time.monotonic() - started >= 2:
            raise RuntimeError("preservation native clock did not advance within2s")
        if first_clock is None:
            first_clock = clock
        else:
            if any(clock[key] != first_clock[key] for key in ("address", "hz", "conversion_word")):
                raise RuntimeError("preservation native clock domain changed")
            ticks = (clock["tick"] - first_clock["tick"]) & 0xFFFFFFFF
            if ticks >= 0x80000000:
                raise RuntimeError("preservation native clock reset")
            if ticks > 0:
                return dict(native, guardian=expected["guardian"], player_identity=expected["player_identity"],
                            pose=expected["pose"], angles=expected["angles"], first_clock=first_clock,
                            last_clock=clock, native_tick_delta=ticks, living=living_after,
                            memory_writes=0, inputs_sent=0, non_atomic=True,
                            scope="Same owned restored world retained for read-only inspection; no fixed-case replay or field result.")
        time.sleep(.1)


if __name__ == "__main__":
    configure()
    result = json.loads(Path(sys.argv[1]).read_text())
    if not preservation_candidate(result):
        raise RuntimeError("only an exact zero-action setup or restored initial-inspect refusal may preserve native")
    if result.get("classification") == RESTORED_INSPECT:
        root = Path(sys.argv[1]).parent
        request = (root / "requests/inspect.json").read_bytes()
        import hashlib
        if hashlib.sha256(request).hexdigest() != result["inspection_rejection"]["receipt"]["request_sha256"]:
            raise RuntimeError("preserved initial inspection request digest changed")
        print(json.dumps(owned_world(result["owned_native"])))
    else:
        print(json.dumps(owned_native(result["owned_native"])))
