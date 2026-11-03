"""Read one qualified Refinery squad's alert timeline; no writes or inputs."""

import argparse
import importlib.util
import json
from pathlib import Path
import struct
import sys
import time

KEY = "4c63792c"
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
SOURCE = Path(__file__).parents[1] / "objective-attachment001/read_attachment001.py"
spec = importlib.util.spec_from_file_location("retained_attachment_source", SOURCE)
retained = importlib.util.module_from_spec(spec)
spec.loader.exec_module(retained)


def require(value, message):
    if not value:
        raise RuntimeError(message)


class BoundedClient:
    def __init__(self, client):
        self.client, self.bytes = client, 0

    def read_many(self, operations):
        operations = list(operations)
        sizes = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}
        self.bytes += sum(sizes[op] for op, _ in operations)
        require(self.bytes <= 16384, "selected read budget exceeded")
        return self.client.read_many(operations)

    def read(self, operation, address):
        return self.read_many([(operation, address)])[0]

    def __getattr__(self, name):
        return getattr(self.client, name)


def mapped_alert(flags):
    return 3 if flags & 4 else 2 if flags & 8 else 1 if flags & 2 else 0


def sample(client, binding, *, process_identity, verify_peer, player_snapshot,
           read_squad):
    c = BoundedClient(client)
    result = dict(start_unix=time.time(), start_monotonic=time.monotonic(),
                  writes=0, inputs=0)
    expected_process = tuple(binding["process"])
    require(expected_process[0] == binding["pid"], "binding PID differs")

    def words(address, count):
        return c.read_many([("read32", address + 4 * i) for i in range(count)])

    def context():
        require(process_identity() == expected_process, "process lifetime changed")
        verify_peer(28012, binding["pid"])
        require(c.query_string("uuid") == UUID and c.status()["status"] == "running",
                "native executable/status changed")
        outer = c.read("read32", 0x01ABC8AC)
        require(0x10000 <= outer < 0x70000000 and outer % 4 == 0,
                "Current root unsupported")
        require(c.read("read32", outer + 0x90) == 152, "Current152 required")
        actor, owner = player_snapshot(c, binding.get("guardian"))
        require(c.read("read16", 0x01A1DEC0) == binding["activity_registry"],
                "activity registry changed")
        return outer, owner, actor

    outer, guardian, player = context()
    entry = dict(binding["entry"])
    require((entry["key"], entry["variant"], entry["index"],
             entry["sense_schema"], entry["auth_schema"]) ==
            (KEY, 1, 24, "80800357", "8080071e"), "wrong source/schema")
    base = retained.resolve_handle(c, entry["resource_handle"])
    offset = entry["component_offset"]
    require(0 <= offset <= 0x10000, "component offset unsupported")
    resource = retained.arena(base + offset, 0x3E4)
    header = words(resource, 3)
    require(header[1:] == [0x3E4, 0x808005A7], "F1 runtime class differs")
    compact = c.read("read32", resource + 0x10)
    metadata, stride = words(0x01A1D588, 2)
    require(0 < stride <= 1 << 20, "component metadata stride unsupported")
    metadata_row = retained.arena(metadata + (compact & 8191) * stride, 0x18)
    require(c.read("read32", metadata_row + 0x14) == entry["resource_handle"],
            "F1 full resource generation changed")
    sensor_handle = c.read("read32", resource + 0x104)
    require(sensor_handle == entry["sensor_handle"], "sensor generation changed")
    sensor = retained.resolve_handle(c, sensor_handle)
    identity = [int(KEY, 16), 0x01000018, 0x80800357, 0x8080071E]
    require(words(sensor, 4) == identity, "sensor identity changed")
    require(c.read("read32", sensor + 0x3C) == entry["activity"],
            "sensor activity changed")
    require(c.read("read8", sensor + 0x15) == 0, "authority is pending")
    entry.update(resource_address=resource, sensor_address=sensor)

    def authority():
        root = words(0x01917100, 3)
        relative = c.read("read32", sensor + 0x28)
        bank = c.read("read16", sensor + 0x2C)
        require(0 <= bank <= 1024 and 0 < root[2] <= 4096,
                "authority bank/stride unsupported")
        bank_address = (0x01917100 + root[0] + bank * root[2]) & 0xFFFFFFFF
        require(0x10000 <= bank_address < 0x70000000 - 0x34,
                "authority bank pointer unsupported")
        pointer = c.read("read32", bank_address + 0x30)
        address = retained.arena((pointer + relative) & 0xFFFFFFFF, 0x7C)
        raw = b"".join(word.to_bytes(4, "big") for word in words(address, 31))
        return (root, relative, bank, pointer, address), raw, retained.authority(raw)

    authority_guard, raw, state = authority()
    require(state["DesiredMemberCounts"] == [5, 0] and
            state["AIObjective"] == dict(Registry=int(KEY, 16), Family=3, Index=22)
            and state["Unknown68"] == 6 and state["ObjectiveAttachment"] == 4,
            "qualified original squad authority differs")
    if "authority" in binding:
        require(state == binding["authority"], "squad authority changed")
    members = read_squad(c, entry)
    require(members["member_count"] == 5 and not members["unresolved"]
            and len(members["targets"]) == 5, "five resolved members required")
    cohort = sorted((row["actor_handle"], row["owner"]) for row in members["targets"])
    if "members" in binding:
        require(cohort == [tuple(row) for row in binding["members"]],
                "cohort lifetime changed")

    def alert():
        # 00245640 stores one byte with stb; the neighboring three bytes are
        # outside this flag field. The executed005 word read is preserved.
        return dict(unix=time.time(), flags=c.read("read8", resource + 0x1BC),
                    native_enum=c.read("read8", resource + 0x121))

    before = alert()
    member_inputs = []
    for target in members["targets"]:
        address = target["actor_address"]
        value = c.read("read8", address + 0x21D2)
        member_inputs.append(dict(actor_handle=target["actor_handle"],
                                  owner=target["owner"], raw_alert_byte=value,
                                  signed_alert=value if value < 128 else value - 256))
    clock = c.read("read32", 0x01AB6710)
    require(0x10000 <= clock < 0x70000000 - 0x20 and clock % 4 == 0,
            "native clock pointer unsupported")
    tick = c.read("read32", clock + 12)
    after = alert()
    require(0 <= before["native_enum"] <= 3 and 0 <= after["native_enum"] <= 3,
            "unsupported cached alert enum")
    after_outer, after_guardian, after_player = context()
    require((after_outer, after_guardian) == (outer, guardian), "player/Current changed")
    final_members = read_squad(c, entry)
    require(sorted((row["actor_handle"], row["owner"]) for row in final_members["targets"]) == cohort,
            "late member lifetime changed")
    final_guard, final_raw, _ = authority()
    require(final_guard == authority_guard and final_raw == raw, "authority/bank changed")
    require(retained.resolve_handle(c, entry["resource_handle"]) == base
            and retained.resolve_handle(c, sensor_handle) == sensor
            and words(resource, 3) == header and words(sensor, 4) == identity
            and c.read("read32", resource + 0x104) == sensor_handle
            and c.read("read32", sensor + 0x3C) == entry["activity"],
            "registered resource changed during sample")
    require(process_identity() == expected_process, "final process lifetime changed")
    verify_peer(28012, binding["pid"])
    steady = before["flags"] == after["flags"] and before["native_enum"] == after["native_enum"]
    result.update(end_unix=time.time(), end_monotonic=time.monotonic(),
                  process=list(expected_process), guardian=guardian, entry=entry,
                  player=player, player_after=after_player, authority=state,
                  authority_raw_hex=raw.hex(), members=cohort,
                  member_positions=members, member_alert_inputs=member_inputs,
                  alert_before=before, alert_after=after, steady=steady,
                  flags_enum_consistent=steady and mapped_alert(after["flags"]) == after["native_enum"],
                  tick=tick, selected_read_bytes=c.bytes,
                  member_life_proven=False,
                  limit="Membership is not life; per-actor inputs have native eligibility gates. Visible active members require a separate contemporaneous source/position join.")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--prepare", action="store_true")
    parser.add_argument("--seconds", type=float, default=0)
    args = parser.parse_args()
    require(0 <= args.seconds <= 45, "duration exceeds planned window")
    require(not args.output.exists(), "preserve existing output")
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3_sensor_catalog import catalog
    from rpcs3_squad_targets import read_squad
    from rpcs3_transition_state import verify_peer
    client = PineClient(28012)
    process = [args.pid, args.start_ticks]
    require(list(process_identity()) == process, "owned process differs")
    if args.prepare:
        require(not args.binding.exists(), "preserve existing binding")
        loaded = catalog(client)
        matches = [entry for entry in loaded["sensors"] if
                   (entry["key"], entry["variant"], entry["index"]) == (KEY, 1, 24)]
        require(len(matches) == 1, "unique initialized squad24 required")
        entry = matches[0]
        base = retained.resolve_handle(client, entry["resource_handle"])
        entry["component_offset"] = entry["resource_address"] - base
        entry["sensor_handle"] = client.read("read32", entry["resource_address"] + 0x104)
        binding = dict(pid=args.pid, process=process, entry=entry,
                       activity_registry=loaded["activity_registry"])
    else:
        binding = json.loads(args.binding.read_text())
        require(binding["process"] == process, "binding process differs")
    deadline = time.monotonic() + args.seconds
    count = 0
    with args.output.open("x") as stream:
        while True:
            start = time.monotonic()
            try:
                row = sample(client, binding, process_identity=process_identity,
                             verify_peer=verify_peer, player_snapshot=player_snapshot,
                             read_squad=read_squad)
            except Exception as error:
                stream.write(json.dumps(dict(qualified=False, unix=time.time(), error=str(error))) + "\n")
                raise
            stream.write(json.dumps(dict(qualified=True, **row)) + "\n")
            stream.flush()
            count += 1
            if args.prepare:
                binding.update(guardian=row["guardian"], entry=row["entry"],
                               authority=row["authority"], members=row["members"])
                args.binding.write_text(json.dumps(binding, indent=2) + "\n")
                break
            if time.monotonic() >= deadline:
                break
            time.sleep(max(0, min(start + .5, deadline) - time.monotonic()))
    print(json.dumps(dict(status="qualified", samples=count, output=str(args.output), writes=0)))


if __name__ == "__main__":
    main()
