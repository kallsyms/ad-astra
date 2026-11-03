#!/usr/bin/env python3
"""Read the exact owned Skolas F40 command, task status and AI acknowledgement."""

import argparse
import contextlib
import io
import json
from pathlib import Path
import runpy
import sys
import time

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
F40_HEADER = [0x80FE77B3, 376, 0x80800386]
F2_HEADER = [0x80FE779A, 2660, 0x80800904]
CHILD_HEADER = [0x816E2479, 1140, 0x808027E5]
TASK18_HEADER = [0x816E2479, 0x6A0, 0x80802315]


class ComponentResolutionRefusal(RuntimeError):
    """Keep the exact failed lookup reads without accepting that observation."""

    def __init__(self, message, diagnostic):
        super().__init__(message)
        self.diagnostic = diagnostic


class ComponentReadLog:
    """Record only the reads the existing component resolver actually performs."""

    def __init__(self, client):
        self.client = client
        self.calls = []

    def read(self, operation, address):
        call = dict(requests=[dict(operation=operation, address=address)])
        self.calls.append(call)
        try:
            value = self.client.read(operation, address)
        except RuntimeError as error:
            call.update(status="failed", error=str(error))
            raise
        call.update(status="completed", values=[value])
        return value

    def read_many(self, requests):
        requests = list(requests)
        call = dict(requests=[dict(operation=operation, address=address)
                              for operation, address in requests])
        self.calls.append(call)
        try:
            values = self.client.read_many(requests)
        except RuntimeError as error:
            call.update(status="failed", error=str(error))
            raise
        call.update(status="completed", values=list(values))
        return values


def resolution_diagnostic(handle, calls):
    # These are derived from retained reads, never additional memory queries.
    values = {request["address"]: value
              for call in calls if call.get("status") == "completed"
              for request, value in zip(call["requests"], call["values"])
              if request["operation"] == "read32"}
    diagnostic = dict(handle=handle, calls=calls,
                      pool_group=(handle >> 13) & 0x3ff, slot_index=handle & 0x1fff,
                      limit="sequential PINE observations; no atomic allocator snapshot")
    root = values.get(0x01896D50)
    tables = values.get(root)
    if root is not None:
        diagnostic["root"] = root
    if tables is None:
        return diagnostic
    table = tables + diagnostic["pool_group"] * 64
    diagnostic.update(tables=tables, table=table)
    data, stride, mask = (values.get(table + offset) for offset in (0x10, 0x30, 0x34))
    if any(value is None for value in (data, stride, mask)):
        return diagnostic
    slot = data + diagnostic["slot_index"] * stride
    diagnostic.update(data=data, stride=stride, mask=mask, slot=slot,
                      slot_back_offset_address=slot + 8)
    slot_word = values.get(slot + 8)
    if slot_word is not None:
        component = (slot - (slot_word & mask)) & 0xffffffff
        diagnostic.update(slot_word=slot_word, computed_component=component,
                          within_observed_arena=0x60000000 <= component < 0x68000000 - 0x20,
                          aligned_16=component % 16 == 0)
    return diagnostic


def resolve_child_component(client, handle, resolve):
    logged = ComponentReadLog(client)
    try:
        return resolve(logged, handle)
    except RuntimeError as error:
        raise ComponentResolutionRefusal(str(error), resolution_diagnostic(handle, logged.calls)) from error


def words(client, address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


def child_status(client, component, requested_state):
    count, relative = words(client, component + 0x24, 2)
    if count != 24 or not 0 < relative < 1 << 20:
        raise RuntimeError("selected child does not retain its authored24-entry layout")
    base = component + relative
    if not 0x60000000 <= base < base + count * 40 + 0x38 < 0x68000000:
        raise RuntimeError("child task entries lie outside the guarded arena")
    active = [bool(client.read("read8", base + task * 40 + 0x5C) & 1) for task in range(count)]
    selected = base + 18 * 40
    header = words(client, selected + 0x38, 3)
    if header != TASK18_HEADER:
        raise RuntimeError("selected task does not retain the exact authored d5b8056c row")
    size = client.read("read32", selected + 0x48)
    if not 0 <= size <= 4:
        raise RuntimeError("child status count exceeds the four supplied hash slots")
    hashes = words(client, selected + 0x4C, size)
    return dict(task_ordinal=18, task_hash="d5b8056c", definition_row_header=header,
                active_entries=[i for i, value in enumerate(active) if value],
                selected_active=active[18], status_hashes=[f"{value:08x}" for value in hashes],
                would_match_concrete_child=active[18] and requested_state in hashes)


def target_idle(status):
    # 00cac0d0 indexes the requested task, not an aggregate of all AI tasks.
    return (status["task_ordinal"] == 18 and status["task_hash"] == "d5b8056c" and
            status["definition_row_header"] == TASK18_HEADER and not status["selected_active"] and
            18 not in status["active_entries"] and not status["status_hashes"] and
            not status["would_match_concrete_child"])


def same_target_status(before, after):
    # Background activity is recorded, but the requested task is the predicate.
    keys = ("task_ordinal", "task_hash", "definition_row_header", "selected_active",
            "status_hashes", "would_match_concrete_child")
    return all(before[key] == after[key] for key in keys)


def allocation_fence(client, expected, resolve):
    actors, stride = words(client, 0x01A1E168, 2)
    resource, actor = expected["actor_resource"], expected["actor_address"]
    child = resolve(expected["child_handle"])
    snapshot = dict(actor_table=actors, actor_stride=stride,
                    actor_header=words(client, resource, 3),
                    generation=client.read("read32", resource + 0x108),
                    bound_actor=client.read("read32", resource + 0x174),
                    retirement=client.read("read8", resource + 0x14C),
                    actor_identity=words(client, actor + 0x2C, 2), child=child)
    if (stride != 0x28E0 or actors + (expected["actor_handle"] & 8191) * stride != actor or
            snapshot["actor_header"] != F2_HEADER or snapshot["generation"] != expected["generation"] or
            snapshot["bound_actor"] != expected["actor_handle"] or snapshot["retirement"] != 0 or
            snapshot["actor_identity"] != [expected["actor_handle"], expected["owner"]] or child != expected["child"]):
        raise RuntimeError("F2 allocation, generation, retirement or child allocation changed")
    snapshot.update(child_header=words(client, child, 3),
                    child_handle=client.read("read32", child + 0x14),
                    child_owner=client.read("read32", child + 0x1C))
    if (snapshot["child_header"] != CHILD_HEADER or snapshot["child_handle"] != expected["child_handle"] or
            snapshot["child_owner"] != expected["owner"]):
        raise RuntimeError("child resource generation or entity owner changed")
    return snapshot


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--fixed-actor-reader", type=Path, required=True)
    parser.add_argument("--tools-dir", type=Path, default=Path("/run/tools"))
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=0)
    parser.add_argument("--baseline", action="store_true")
    args = parser.parse_args()
    if args.output.exists() or not 0 <= args.seconds <= 20 or args.baseline and args.seconds != 0:
        raise RuntimeError("new output and bounded observation window required")
    sys.path.insert(0, str(args.tools_dir))
    from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
    from rpcs3_mission_target import current_target
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    from rpcs3_vitality_assist import discover_owned_component
    from rpcs3ctl import PineClient

    client = PineClient(28012)
    identity = args.pid, args.start_ticks

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != identity or client.status()["status"] != "running" or
                client.query_string("uuid") != UUID or client.query_string("id") != "NPUB31202" or
                client.query_string("game-version") != "01.24"):
            raise RuntimeError("owned executable/process lifetime changed")
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 192:
            raise RuntimeError("actual loaded Current192 required")
        player, guardian = player_snapshot(client, args.guardian)
        return dict(pid=args.pid, start_ticks=args.start_ticks, guardian=guardian, player=player, current=192)

    context()
    binding_path = args.output.with_suffix(".binding.json")
    if binding_path.exists():
        raise RuntimeError("fixed-actor binding output already exists")
    previous = sys.argv
    try:
        sys.argv = [str(args.fixed_actor_reader), "--registry", "8a595800", "--index", "21", "--output", str(binding_path)]
        with contextlib.redirect_stdout(io.StringIO()):
            binding = runpy.run_path(str(args.fixed_actor_reader), run_name="__main__")["result"]
    finally:
        sys.argv = previous
    if (binding["resource_header_words"] != F2_HEADER or not binding["bound"] or
            binding["sensor"]["initial_pending"] or binding["sensor"]["update_pending"] or
            binding["raw_controller_byte_14c"] != 0):
        raise RuntimeError("exact warm living Skolas controller required")
    owner = int(binding["entity_owner"], 16)
    actor_handle = int(binding["bound_actor_handle"], 16)
    actor_address = binding["actor_address"]
    current_target(client, owner, 0x80FE78DC)
    found_pid, child = discover_owned_component(client, owner, 0x816E2479, 0x808027E5)
    if found_pid != args.pid or words(client, child, 3) != CHILD_HEADER:
        raise RuntimeError("exact authored task child differs")
    child_handle = client.read("read32", child + 0x14)
    native_generation = client.read("read32", binding["sensor"]["resource_address"] + 0x108)
    if native_generation <= 0:
        raise RuntimeError("positive received native Skolas generation required")
    initial_f40 = [row for row in catalog(client)["sensors"]
                   if row["key"] == "8a595800" and row["variant"] == 40 and row["index"] == 91]
    if len(initial_f40) != 1:
        raise RuntimeError("one exact F40 controller is required")
    registry_keys = ("resource_handle", "resource_address", "sensor_address", "sense_schema", "auth_schema", "activity")
    expected_allocation = dict(actor_resource=binding["sensor"]["resource_address"],
                               actor_handle=actor_handle, actor_address=actor_address, owner=owner,
                               generation=native_generation, child=child, child_handle=child_handle)

    def resolve_child(handle):
        return resolve_child_component(client, handle, resolve_component)

    def registry_rows():
        rows = catalog(client)["sensors"]
        f2 = [row for row in rows if row["key"] == "8a595800" and row["variant"] == 2 and row["index"] == 21]
        f40 = [row for row in rows if row["key"] == "8a595800" and row["variant"] == 40 and row["index"] == 91]
        if len(f2) != 1 or len(f40) != 1 or any(row["initial_pending"] or row["update_pending"] for row in f2 + f40):
            raise RuntimeError("exact actor/F40 registry rows are unavailable or pending")
        if (any(f2[0][key] != binding["sensor"][key] for key in registry_keys) or
                any(f40[0][key] != initial_f40[0][key] for key in registry_keys) or
                f2[0]["activity"] != 24 or f40[0]["activity"] != 24 or
                words(client, f2[0]["sensor_address"], 4) != [0x8A595800, 0x02000015, 0x808005D9, 0x80800868] or
                words(client, f40[0]["sensor_address"], 4) != [0x8A595800, 0x2800005B, 0xFFFFFFFF, 0x80800556]):
            raise RuntimeError("actor/F40 full registry identity or map association changed")
        return f2[0], f40[0]

    def observe():
        observed = context()
        target = current_target(client, owner, 0x80FE78DC)
        first_registry = registry_rows()
        first_allocation = allocation_fence(client, expected_allocation, resolve_child)
        f2, f40 = first_registry
        actor_resource = f2["resource_address"]
        if (actor_resource != binding["sensor"]["resource_address"] or words(client, actor_resource, 3) != F2_HEADER or
                client.read("read32", actor_resource + 0x174) != actor_handle or
                client.read("read32", actor_resource + 0x108) != native_generation or
                client.read("read8", actor_resource + 0x14C) != 0):
            raise RuntimeError("Skolas controller binding or retirement changed")
        resource = f40["resource_address"]
        if words(client, resource, 3) != F40_HEADER or f40["auth_schema"] != "80800556":
            raise RuntimeError("F40 resource header/schema differs")
        raw = words(client, resource + 0x108, 12)
        if raw[3] > 4:
            raise RuntimeError("F40 argument count exceeds native capacity")
        resolved_child = resolve_child(child_handle)
        if resolved_child != child or words(client, child, 3) != CHILD_HEADER or client.read("read32", child + 0x1C) != owner:
            raise RuntimeError("task child allocation or owner changed")
        status = child_status(client, child, 0x9A5F60C9)
        observed.update(unix_milli=int(time.time() * 1000), owner=f"{owner:08x}", target=target,
                        actor_handle=f"{actor_handle:08x}", actor_address=actor_address,
                        native_actor_generation=client.read("read32", actor_resource + 0x108),
                        F40=f40, raw_command_words=[f"{value:08x}" for value in raw],
                        ai_acknowledged_generation=client.read("read32", actor_address + 0x978),
                        child_component=child, child_handle=f"{child_handle:08x}", child_status=status)
        if (raw != words(client, resource + 0x108, 12) or current_target(client, owner, 0x80FE78DC) != target or
                not same_target_status(status, child_status(client, child, 0x9A5F60C9))):
            raise RuntimeError("actor/F40 observation crossed a change")
        if (registry_rows() != first_registry or
                allocation_fence(client, expected_allocation, resolve_child) != first_allocation):
            raise RuntimeError("actor/child allocation or full registry identity changed across observation")
        if args.baseline and (raw[0] != 0x811C9DC5 or raw[1] != 0x811C9DC5 or raw[3] != 0 or not target_idle(status)):
            raise RuntimeError("F40 or exact target18 task/status baseline is not idle")
        context()
        return observed

    deadline = time.monotonic() + args.seconds
    with args.output.open("x") as output:
        while True:
            try:
                record = dict(status="observed", result=observe())
            except RuntimeError as error:
                refusal = dict(status="refused", error=str(error), no_write=True,
                               expected_allocation=expected_allocation)
                if isinstance(error, ComponentResolutionRefusal):
                    refusal["component_resolution"] = error.diagnostic
                output.write(json.dumps(refusal) + "\n")
                output.flush()
                raise
            output.write(json.dumps(record) + "\n")
            output.flush()
            if time.monotonic() >= deadline:
                break
            time.sleep(0.1)


if __name__ == "__main__":
    main()
