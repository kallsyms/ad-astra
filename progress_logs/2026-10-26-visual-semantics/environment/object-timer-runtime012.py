"""Shared environment and pre-input checks for the existing Timer entry."""
import json
import os
from pathlib import Path
import sys


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"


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
    for name in (".", "setup", "client", "server", "native011", "display"):
        directory = root / name
        if not directory.is_dir():
            raise SetupPrerequisiteMissing("missing output directory: " + str(directory))
        canary = directory / ".timer-runtime011-write-canary"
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
    return (result.get("status") == "classified pre-input setup refusal"
            and result.get("preserve_healthy_owned_native") is True
            and result.get("controller_actions") == 0
            and result.get("field_block_started") is False
            and isinstance(result.get("owned_native", {}).get("process"), list))


if __name__ == "__main__":
    configure()
    result = json.loads(Path(sys.argv[1]).read_text())
    if not preservation_candidate(result):
        raise RuntimeError("only the classified pre-input prerequisite refusal may preserve native")
    print(json.dumps(owned_native(result["owned_native"])))
