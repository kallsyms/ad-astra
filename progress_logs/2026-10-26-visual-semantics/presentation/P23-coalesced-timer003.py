#!/usr/bin/env python3
"""Run the retained Timer guards against prequalified ordered bounded PINE packets.

This private adapter sends only memory reads and metadata queries. It retains
duplicate sentinel reads and refuses a changed command/address sequence.
"""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import time


BASE_SHA = "baf3230a942a3ce23febca865bc71e506f46ec65f8f09897dc8b9b05a84841d6"
MAX_REQUEST_BYTES = 60_000
MAX_RESPONSE_BYTES = 60_000
MAX_TOTAL_COMMANDS = 500_000
WIDTHS = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}


def write_new(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def digest(value):
    return hashlib.sha256(json.dumps(value, separators=(",", ":")).encode()).hexdigest()


def load_base(path):
    assert hashlib.sha256(path.read_bytes()).hexdigest() == BASE_SHA
    spec = importlib.util.spec_from_file_location("retained_timer_guard_base", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class RecordingReads:
    def __init__(self, client):
        self.client, self.commands = client, []

    def read(self, operation, address):
        result = self.client.read(operation, address)
        self.commands.append((operation, address))
        return result

    def read_many(self, commands):
        commands = list(commands)
        result = self.client.read_many(commands)
        self.commands.extend(commands)
        return result

    def query_string(self, label):
        return self.client.query_string(label)

    def status(self):
        return self.client.status()


class SnapshotReads:
    def __init__(self, client, commands, values):
        assert len(commands) == len(values)
        self.client, self.commands, self.values = client, commands, values
        self.position = 0

    def read(self, operation, address):
        if self.position >= len(self.commands) or list(self.commands[self.position]) != [operation, address]:
            raise RuntimeError("prequalified read sequence changed; refuse new address or shape")
        result = self.values[self.position]
        self.position += 1
        return result

    def read_many(self, commands):
        return [self.read(operation, address) for operation, address in commands]

    def query_string(self, label):
        # These remain actual metadata queries, outside the memory batch.
        return self.client.query_string(label)

    def status(self):
        return self.client.status()


def check_plan(plan, binding):
    assert plan["base_sha256"] == BASE_SHA
    assert plan["binding_sha256"] == digest(binding)
    commands = plan["commands"]
    assert commands and all(operation in WIDTHS and 0x10000 <= address < 0xFFFFFFFF
                            for operation, address in commands)
    assert len(commands) <= MAX_TOTAL_COMMANDS
    packet_batches(commands)
    assert digest(commands) == plan["commands_sha256"]


def packet_batches(commands):
    """Partition, without deduplication or reordering, within native packet bounds."""
    batches, current = [], []
    request_bytes, response_bytes = 4, 5
    for command in commands:
        width = WIDTHS[command[0]]
        if request_bytes + 5 > MAX_REQUEST_BYTES or response_bytes + width > MAX_RESPONSE_BYTES:
            assert current
            batches.append(current)
            current, request_bytes, response_bytes = [], 4, 5
        current.append(tuple(command))
        request_bytes += 5
        response_bytes += width
    if current:
        batches.append(current)
    return batches


def sample(base, client, binding, plan, deps):
    cycle_started = time.time()
    check_plan(plan, binding)
    commands = [tuple(command) for command in plan["commands"]]
    base.require(list(deps["identity"]()) == binding["process"], "emulator PID/start changed before batch")
    deps["verify_peer"](28012, binding["process"][0])
    base.require(client.query_string("uuid") == base.UUID and client.query_string("id") == "NPUB31202"
                 and client.query_string("game-version") == "01.24"
                 and client.status()["status"] == "running", "runtime executable changed before batch")
    started = time.time()
    values, packet_intervals = [], []
    for batch in packet_batches(commands):
        packet_started = time.time()
        returned = client.read_many(batch)
        assert len(returned) == len(batch)
        values.extend(returned)
        packet_intervals.append(dict(started_unix=packet_started, finished_unix=time.time(), commands=len(batch)))
    memory_finished = time.time()
    snapshot = SnapshotReads(client, commands, values)
    try:
        result = base.capture(snapshot, binding, "u", **deps)
        label = "A-unexpired"
    except base.TimerAuthorityPending:
        # Re-evaluate the same complete memory vector against the sole expected
        # B state. This makes no additional guest reads and admits no third core.
        snapshot = SnapshotReads(client, commands, values)
        result = base.capture(snapshot, binding, "b", **deps)
        label = "B-completed"
    assert snapshot.position == len(commands), "guard did not consume the complete prequalified vector"
    return {"qualified": True, "label": label, "cycle_started_unix": cycle_started,
            "memory_started_unix": started,
            "memory_finished_unix": memory_finished, "guard_finished_unix": time.time(),
            "commands_sha256": plan["commands_sha256"], "values": values, "packet_intervals": packet_intervals,
            "observation": result, "memory_writes": 0, "controller_inputs": 0,
            "coherence": "Retained complete guards replayed over all ordered packet values; repeated sentinels preserved; non-atomic"}


def prepare(base, client, generation, sample_tick, discover, deps):
    binding, original = base.prepare(client, generation, sample_tick,
                                     discover_owned_component=discover, **deps)
    recorder = RecordingReads(client)
    checked = base.capture(recorder, binding, "u", **deps)
    assert checked["timer"]["fraction"] == 0
    plan = {"base_sha256": BASE_SHA, "binding_sha256": digest(binding),
            "commands": recorder.commands, "commands_sha256": digest(recorder.commands),
            "original_preparation": original, "recorded_positive_A": checked}
    check_plan(plan, binding)
    positive = [sample(base, client, binding, plan, deps) for _ in range(3)]
    assert all(row["label"] == "A-unexpired" and row["observation"]["timer"]["fraction"] == 0
               for row in positive), "real coalesced A must qualify before any B"
    return binding, plan, positive


def dependencies():
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot, resolve_component
    from rpcs3_transition_state import verify_peer
    from rpcs3_sensor_catalog import catalog
    from rpcs3_interaction_target import read_target
    from rpcs3_vitality_assist import discover_owned_component
    from rpcs3_vitals import snapshot as cache_snapshot
    deps = dict(identity=process_identity, verify_peer=verify_peer, player_snapshot=player_snapshot,
                cache_snapshot=cache_snapshot, catalog=catalog, read_target=read_target, resolve=resolve_component)
    return PineClient(28012), discover_owned_component, deps


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("prepare", "sample", "watch"))
    parser.add_argument("--base", type=Path, required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--plan", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--generation", type=int)
    parser.add_argument("--sample-tick", type=int)
    parser.add_argument("--seconds", type=float, default=5)
    args = parser.parse_args()
    assert not args.output.exists()
    assert 0 < args.seconds <= 15
    base = load_base(args.base)
    client, discover, deps = dependencies()
    if args.mode == "prepare":
        assert args.generation is not None and args.sample_tick is not None
        assert not args.binding.exists() and not args.plan.exists()
        binding, plan, positive = prepare(base, client, args.generation, args.sample_tick, discover, deps)
        write_new(args.binding, binding)
        write_new(args.plan, plan)
        write_new(args.output, {"qualified": True, "binding_sha256": digest(binding),
                               "commands_sha256": plan["commands_sha256"],
                               "positive_coalesced_A": positive, "no_B_published": True})
        print(json.dumps({"qualified": True, "commands": len(plan["commands"]), "positive_A": 3}))
        return
    binding, plan = json.loads(args.binding.read_text()), json.loads(args.plan.read_text())
    check_plan(plan, binding)
    if args.mode == "sample":
        result = sample(base, client, binding, plan, deps)
        write_new(args.output, result)
        print(json.dumps({"qualified": True, "label": result["label"]}))
        return
    deadline = time.monotonic() + args.seconds
    with args.output.open("x") as stream:
        while time.monotonic() < deadline:
            try:
                row = sample(base, client, binding, plan, deps)
            except Exception as error:
                row = {"qualified": False, "error": str(error), "error_type": type(error).__name__,
                       "partial": getattr(error, "partial", None), "time_unix": time.time(),
                       "memory_writes": 0, "controller_inputs": 0,
                       "policy": "Stop on refusal; no publication retry or stale source adoption"}
                stream.write(json.dumps(row) + "\n")
                stream.flush()
                raise
            stream.write(json.dumps(row) + "\n")
            stream.flush()
            time.sleep(0.005)


if __name__ == "__main__":
    main()
