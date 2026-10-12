#!/usr/bin/env python3
"""Opt-in, bounded diagnostic extension of one native inactivity duration.

This changes a process-shared configuration word, not an input clock. It sends
no controller inputs and does not modify mission, authentication or server state.
Only the observed 900000ms gameplay duration can become 43200000ms (12 hours).
"""
import argparse
import fcntl
import json
import math
import os
from pathlib import Path
import signal
import time

import rpcs3_inactivity_probe as probe


ORIGINAL_MS = 900000
EXTENDED_MS = 43200000
CONFIG_OFFSET = 0x30E0
TIMER_OFFSETS = (0x7C, 0x94, 0x98, 0x9C, 0xA0)
SELECTED_OFFSETS = (0x94, 0x98, 0x9C)
# lwz -> extsw -> unsigned 64-bit comparison, independently retained in the
# native-input-watchdog-contract. Values below 2**31 preserve their positive value.
TIMER_OPCODES = {
    0x0035EBF8: 0x83430094, 0x0035EBFC: 0x7F5A07B4,
    0x0035EC08: 0x83430098, 0x0035EC0C: 0x7F5A07B4,
    0x0035EC18: 0x8343009C, 0x0035EC1C: 0x7F5A07B4,
    0x0035EC38: 0x2C3A0000, 0x0035EC40: 0x7C3DD040,
}


def configuration(client, process_identity, *, allow_paused=False):
    """Same-instance configuration check also usable after leaving stage 36."""
    process = list(process_identity())
    supported_statuses = {"running", "paused"} if allow_paused else {"running"}
    if (client.status()["status"] not in supported_statuses
            or client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != probe.UUID):
        raise RuntimeError("running supported Destiny executable required")
    opcodes = {**probe.OPCODE_GUARDS, **TIMER_OPCODES}
    if client.read_many([("read32", address) for address in opcodes]) != list(opcodes.values()):
        raise RuntimeError("native inactivity opcode guards do not match")
    addresses = (0x01897C48, 0x01ABC89C, 0x01A1D2E4)
    roots = client.read_many([("read32", address) for address in addresses])
    for name, root in zip(("selected-user", "world-controller", "configuration"), roots):
        probe.pointer(root, name)
    config = probe.pointer(roots[2] + CONFIG_OFFSET, "controller configuration")
    timers = client.read_many([("read32", config + offset) for offset in TIMER_OFFSETS])
    if any(value >= 0x80000000 for value in timers):
        raise RuntimeError("negative native timer configuration is unsupported")
    if (client.read_many([("read32", address) for address in addresses]) != roots
            or list(process_identity()) != process
            or client.query_string("uuid") != probe.UUID):
        raise RuntimeError("configuration lifetime changed during observation")
    return dict(process=process, uuid=probe.UUID, user_root=roots[0], controller=roots[1],
                config_root=roots[2], config=config, timers=timers)


def same_configuration(current, original, offset, expected):
    for key in ("process", "uuid", "user_root", "controller", "config_root", "config"):
        if current[key] != original[key]:
            raise RuntimeError(f"configuration lifetime changed: {key}")
    timers = list(original["timers"])
    timers[TIMER_OFFSETS.index(offset)] = expected
    if current["timers"] != timers:
        raise RuntimeError("configuration values changed; refusing to overwrite")


def maintain(client, process_identity, receipt):
    """Check configuration ownership without sampling volatile clock readiness."""
    # Decision pausing preserves the owned configuration. Maintenance reads it
    # without writing; install and restoration still require a running game.
    before = configuration(client, process_identity, allow_paused=True)
    same_configuration(before, receipt["configuration"], receipt["offset"], EXTENDED_MS)
    addresses = (before["user_root"] + 0x33C, before["controller"] + 0x118,
                 0x01ABF3E4, 0x01ABF3EC)
    policy = client.read_many([("read32", address) for address in addresses])
    expected = [receipt["selected_user"], probe.GAMEPLAY_STAGE, 2,
                receipt["effective_substate"]]
    if policy != expected:
        raise RuntimeError("active user, gameplay stage or duration substate changed; assist ends")
    active = 0x01B6AF80 + receipt["selected_user"] * 0x20
    if client.read("read8", active) & 1 == 0:
        raise RuntimeError("selected user is absent from native input monitor")
    if (client.read_many([("read32", address) for address in addresses]) != policy
            or client.read("read8", active) & 1 == 0):
        raise RuntimeError("active duration policy changed during observation")
    same_configuration(configuration(client, process_identity, allow_paused=True), receipt["configuration"],
                       receipt["offset"], EXTENDED_MS)


def validate_receipt(receipt):
    if (receipt.get("format_version") != 1 or receipt.get("kind") != "inactivity_duration"
            or receipt.get("offset") not in SELECTED_OFFSETS
            or receipt.get("original_ms") != ORIGINAL_MS
            or receipt.get("extended_ms") != EXTENDED_MS):
        raise RuntimeError("invalid inactivity-duration receipt")
    before = receipt["configuration"]
    if (before["uuid"] != probe.UUID or len(before["process"]) != 2
            or any(type(value) is not int or value <= 0 for value in before["process"])
            or len(before["timers"]) != len(TIMER_OFFSETS)
            or before["config"] != before["config_root"] + CONFIG_OFFSET
            or receipt["address"] != before["config"] + receipt["offset"]
            or before["timers"][TIMER_OFFSETS.index(receipt["offset"])] != ORIGINAL_MS):
        raise RuntimeError("receipt configuration does not match its duration field")
    for key in ("user_root", "controller", "config_root", "config"):
        probe.pointer(before[key], key)


def install(client, process_identity, record, *, selected_user):
    observation = probe.inspect(client, process_identity, input_clocks_only=True)
    if observation["selected_user"] != selected_user:
        raise RuntimeError("selected local user differs from requested user")
    if observation["inactivity_threshold_ms"] != ORIGINAL_MS:
        raise RuntimeError("only an observed 900000ms duration can be extended")
    before = configuration(client, process_identity)
    for key in ("process", "user_root", "controller", "config_root"):
        if before[key] != observation[key]:
            raise RuntimeError("configuration changed after gameplay observation")
    offset = SELECTED_OFFSETS[observation["effective_substate"]]
    same_configuration(before, before, offset, ORIGINAL_MS)
    receipt = dict(format_version=1, kind="inactivity_duration", configuration=before,
                   selected_user=selected_user, effective_substate=observation["effective_substate"],
                   offset=offset, address=before["config"] + offset,
                   original_ms=ORIGINAL_MS, extended_ms=EXTENDED_MS)
    # The caller durably flushes this plan before any possible write. A failed
    # PINE call can already have applied: its receipt remains usable for restore.
    record("planned", receipt=receipt, observation=observation)
    recheck = probe.inspect(client, process_identity, input_clocks_only=True)
    if any(recheck[key] != observation[key] for key in
           ("process", "selected_user", "user_root", "controller", "config_root",
            "stage", "effective_substate", "stage_minimum_ms", "inactivity_threshold_ms")):
        raise RuntimeError("gameplay admission changed before duration write")
    same_configuration(configuration(client, process_identity), before, offset, ORIGINAL_MS)
    try:
        client.write("write32", receipt["address"], EXTENDED_MS)
    except Exception as exc:
        record("write_failed", error=str(exc), application_unknown=True)
        raise
    record("write_call_returned")
    same_configuration(configuration(client, process_identity), before, offset, EXTENDED_MS)
    record("applied", receipt=receipt)
    return receipt


def restore(client, process_identity, receipt, record):
    """Never refresh/retry an install; restore only our unchanged same-instance word."""
    validate_receipt(receipt)
    before, offset = receipt["configuration"], receipt["offset"]
    current = configuration(client, process_identity)
    actual = current["timers"][TIMER_OFFSETS.index(offset)]
    if actual == ORIGINAL_MS:
        same_configuration(current, before, offset, ORIGINAL_MS)
        record("already_original")
        return
    same_configuration(current, before, offset, EXTENDED_MS)
    record("restore_planned", address=receipt["address"], original_ms=ORIGINAL_MS,
           expected_ms=EXTENDED_MS)
    same_configuration(configuration(client, process_identity), before, offset, EXTENDED_MS)
    try:
        client.write("write32", receipt["address"], ORIGINAL_MS)
    except Exception as exc:
        record("restore_write_failed", error=str(exc), application_unknown=True)
        raise
    same_configuration(configuration(client, process_identity), before, offset, ORIGINAL_MS)
    record("restored")


def locked_duration(process, *, directory=Path("/tmp")):
    """A configuration assist lock, independent of the sole-controller lock."""
    lock = (directory / f"d1-inactivity-duration-{process[0]}-{process[1]}.lock").open("a+")
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        lock.close()
        raise RuntimeError("another duration assist holds this emulator process") from None
    return lock


def read_receipt(path):
    with path.open() as journal:
        for line in journal:
            entry = json.loads(line)
            if entry.get("event") == "planned":
                validate_receipt(entry["receipt"])
                return entry["receipt"]
    raise RuntimeError("journal has no durable duration plan")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--user", type=int, default=0)
    parser.add_argument("--ipc-port", type=int, default=28012)
    modes = parser.add_mutually_exclusive_group(required=True)
    modes.add_argument("--seconds", type=float, help="assist lifetime, 1..43200s; then conditional restore")
    modes.add_argument("--restore", type=Path, help="original JSONL journal, including an uncertain write")
    parser.add_argument("--output", type=Path, required=True, help="new durable JSONL write journal")
    args = parser.parse_args()
    if (args.pid <= 0 or not 0 <= args.user <= 6 or not 1 <= args.ipc_port <= 65535
            or (args.seconds is not None and
                (not math.isfinite(args.seconds) or not 1 <= args.seconds <= 43200))):
        parser.error("require exact PID/user, valid PINE port and duration 1..43200s")
    from rpcs3_assist_probe import process_identity
    from rpcs3ctl import PineClient
    from rpcs3_transition_state import verify_peer
    client = PineClient(args.ipc_port)

    def identity():
        verify_peer(args.ipc_port, args.pid)
        process = process_identity()
        if process[0] != args.pid:
            raise RuntimeError("tracked emulator PID differs from requested PID")
        return process

    args.output.parent.mkdir(parents=True, exist_ok=True)
    with locked_duration(identity()), args.output.open("x") as journal:
        def record(event, **values):
            entry = dict(time=time.time(), event=event, **values)
            journal.write(json.dumps(entry) + "\n")
            journal.flush()
            os.fsync(journal.fileno())
            print(json.dumps(entry), flush=True)

        if args.restore:
            restore(client, identity, read_receipt(args.restore), record)
            return 0
        receipt = None

        def terminate(_signal, _frame):
            raise SystemExit("termination requested; conditional restore follows")

        signal.signal(signal.SIGINT, terminate)
        signal.signal(signal.SIGTERM, terminate)
        deadline = time.monotonic() + args.seconds
        record("assist_started", seconds=args.seconds, threshold_ms=EXTENDED_MS,
               process=list(identity()), inputs_sent=0, shared_process_configuration=True)
        try:
            receipt = install(client, identity, record, selected_user=args.user)
            while time.monotonic() < deadline:
                time.sleep(min(2, max(0, deadline - time.monotonic())))
                maintain(client, identity, receipt)
            record("duration_finished")
        finally:
            # Also inspect a planned-but-uncertain application. No install is
            # repeated; restore still requires a successful same-instance read.
            if receipt is None:
                try:
                    receipt = read_receipt(args.output)
                except (RuntimeError, ValueError):
                    receipt = None
            if receipt is not None:
                try:
                    restore(client, identity, receipt, record)
                except Exception as exc:
                    record("restore_refused", error=str(exc), retry_install=False)
                    raise
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
