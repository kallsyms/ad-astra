"""Optional read-only requested-world acquisition samples; no player required.

The owning trial's existing container/account guard must surround this caller.
No guest calls, controller input, writes, pause or object/arena search occur.
This discovers a possible Ready-sensitive interval; it is not a Ready trial.
"""
import argparse
import json
from pathlib import Path
import sys
import time

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
GLOBALS = {"outer": 0x01ABC8AC, "controller": 0x01ABC8B0,
           "options": 0x01B28860, "options_tail": 0x01B28864,
           "config": 0x01A1D2E4}


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def signed(value):
    return value - 0x100000000 if value & 0x80000000 else value


def pointer(value, size):
    require(value % 4 == 0 and 0x10000 <= value <= 0x80000000 - size,
            "unqualified native pointer")
    return value


def snapshot(client):
    names = list(GLOBALS)
    roots = dict(zip(names, client.read_many([("read32", GLOBALS[name]) for name in names])))
    outer = pointer(roots["outer"], 0x568)
    controller = pointer(roots["controller"], 2 * 0x6368 + 0xAA)
    config = pointer(roots["config"], 0x2086) + 0x2080
    slot = controller + 2 * 0x6368
    fields = {
        "completion_latch": ("read8", outer + 0x80),
        "separate_gate": ("read8", outer + 0x81),
        "phase": ("read8", outer + 0x89),
        "scheduler_flags": ("read8", outer + 0x8A),
        "current_index": ("read32", outer + 0x98),
        "requested_index": ("read32", outer + 0x138),
        "requested_generation": ("read8", outer + 0x1D0),
        "group_selector": ("read32", outer + 0x3B4),
        "cached_index": ("read32", outer + 0x490),
        "cached_owner": ("read8", outer + 0x499),
        "cached_ready": ("read8", outer + 0x4A9),
        "controller_active": ("read8", controller + 0x80),
        "controller_kind": ("read32", slot + 0x88),
        "controller_a8": ("read8", slot + 0xA8),
        "controller_a9": ("read8", slot + 0xA9),
        "config_4": ("read8", config + 4),
        "config_5": ("read8", config + 5),
    }
    values = dict(zip(fields, client.read_many(list(fields.values()))))
    selector = values["group_selector"]
    require(0 <= selector < 20, "requested-member group selector not initialized")
    values["cached_group_generation"] = client.read("read8", outer + 0x4C8 + selector)
    options = roots["options"]
    global_predicate = False
    values["options_flags"] = None
    values["options_tail_word"] = None
    if options:
        pointer(options, 2)
        flags = client.read_many([("read8", options), ("read8", options + 1)])
        values["options_flags"] = flags
        if any(flags):
            tail = pointer(roots["options_tail"], 4)
            values["options_tail_word"] = client.read("read32", tail)
            global_predicate = values["options_tail_word"] != 0
    values["global_connection_predicate"] = global_predicate
    kind = signed(values["controller_kind"])
    status_prefix = (values["controller_active"] != 0 and kind != -1
                     and (kind != 0 or values["config_4"] != 0)
                     and (kind not in (1, 2) or values["config_5"] != 0))
    values["native_status1"] = bool(status_prefix and values["controller_a8"] & 7
                                    and values["controller_a9"] & 5)
    current_roots = dict(zip(names, client.read_many([("read32", GLOBALS[name]) for name in names])))
    require(current_roots == roots, "native acquisition roots changed during sample")
    flags = values["scheduler_flags"]
    values["possible_ready_interval"] = bool(
        not global_predicate and values["separate_gate"] == 0
        and values["completion_latch"] == 0 and values["phase"] < 7
        and flags & 8 and not flags & 0x60 and values["native_status1"]
        and values["cached_owner"] != 2 and signed(values["requested_index"]) >= 0
        and values["cached_index"] == values["requested_index"]
        and values["cached_group_generation"] == values["requested_generation"]
        and values["cached_ready"] in (0, 1)
    )
    return {"roots": {name: f"{value:08x}" for name, value in roots.items()}, "values": values}


def coherent_sample(client):
    first = snapshot(client)
    second = snapshot(client)
    require(first == second, "acquisition advanced during double sample")
    return {"qualified": True, **second}


def guard(client, expected_process, process_identity, verify_peer):
    require(process_identity() == expected_process, "leased process changed")
    verify_peer(28012, expected_process[0])
    require(client.query_string("uuid") == UUID
            and client.query_string("id") == "NPUB31202"
            and client.query_string("game-version") == "01.24"
            and client.status()["status"] == "running", "expected running native game")
    require(process_identity() == expected_process, "leased process changed during guard")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--source-sha256", required=True)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start", type=int, required=True)
    parser.add_argument("--seconds", type=float, default=30)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    require(0 < args.seconds <= 90, "bounded observation duration required")
    import hashlib
    source_bytes = args.source.read_bytes()
    require(hashlib.sha256(source_bytes).hexdigest() == args.source_sha256, "source proof differs")
    source = json.loads(source_bytes)
    sys.path.insert(0, str(args.tools))
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient

    expected = (args.pid, args.start)
    # A wrong process is refused before constructing or contacting PINE.
    require(process_identity() == expected, "leased process differs before PINE")
    client = PineClient(28012, timeout=0.3)
    words = [(int(row["address"], 16), int(row["word"], 16)) for row in source["guard_words"]]

    def verify_source():
        require(client.read_many([("read32", address) for address, _ in words])
                == [word for _, word in words], "native source words differ")

    with args.output.open("x") as stream:
        def emit(value):
            stream.write(json.dumps(value, separators=(",", ":")) + "\n")
            stream.flush()

        deadline = time.monotonic() + args.seconds
        try:
            guard(client, expected, process_identity, verify_peer)
            verify_source()
            while time.monotonic() < deadline:
                guard(client, expected, process_identity, verify_peer)
                try:
                    result = coherent_sample(client)
                except RuntimeError as exc:
                    result = {"qualified": False, "refusal": str(exc)}
                guard(client, expected, process_identity, verify_peer)
                emit({"unix": time.time(), "process": expected, "uuid": UUID,
                      "source_sha256": args.source_sha256, "writes": 0, "guest_calls": 0,
                      "observation": result})
                time.sleep(min(0.05, max(0, deadline - time.monotonic())))
            verify_source()
            guard(client, expected, process_identity, verify_peer)
            emit({"completed": True, "writes": 0, "guest_calls": 0})
        except (RuntimeError, OSError, ValueError) as exc:
            emit({"completed": False, "refusal": str(exc), "writes": 0, "guest_calls": 0})
            raise SystemExit(2) from exc


if __name__ == "__main__":
    main()
