"""Read one owned Crota command iterator and qualified named input, without writes.

The selected-controller resolver is the qualified203/277 moving-storage guard
with only the explicit Crota catalog/header/entity constants substituted. Native
00257140 selects iterator=controller+180; acknowledged progress+114/revision+118 and iterator+8/+10
come from the retained StartingCursor contract. Advance00288048 writes the final
position/count through the controller+114 output pointer at00288120; it is not
the unchanged incoming StartingCursor after a completed command. No engine cUnit is inferred.
"""
import argparse
import json
import math
import signal
import struct
import sys
import time
from pathlib import Path

sys.path.insert(0, "/run/tools")
from rpcs3_mission_target import current_target
import read_toggle_words001 as toggle_words

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
ENTITY = 0x8108E476
HEADER = [0x8108E2D9, 0xA64, 0x80800904]
SENSOR = [0xCBF226C5, 0x0200000A, 0x808005D9, 0x80800868]
CODE_WORDS = {
    0x00257140: 0x33DA0180,  # this+180 command iterator
    0x002571E0: 0x807F00B4,  # received initial position
    0x002571E4: 0x907A0114,  # retained initial position
    0x002571EC: 0x907A0118,  # consumed command revision
    0x00287D1C: 0x807F0010,  # iterator active count
    0x00287D20: 0x90BF0008,  # iterator supplied position
    0x00288330: 0x80A30008,
    0x013E73D4: 0x01852798,  # exact Toggle completed predicate
    0x01852798: 0x000A6220,
    0x000A6220: 0x38600001,
    0x000A6224: 0x4E800020,
}


class IncoherentRead(RuntimeError):
    """Failed final entity/resource or short command-state coherence bracket."""


def current_content_target(client, owner, definition):
    try:
        return current_target(client, owner, definition)
    except RuntimeError as error:
        if str(error) == "target moved during observation":
            raise IncoherentRead(str(error)) from error
        raise


def words(client, address, count):
    return client.read_many([("read32", address + 4 * i) for i in range(count)])


def resolve_resource(client, handle):
    """0020f878..c4: signed pool selection and unsigned32 subtraction."""
    if not 0 <= handle < 0xFFFFFFFF:
        raise RuntimeError("invalid native resource handle")
    root = client.read("read32", 0x01896D50)
    if not 0x10000 <= root < 0x80000000 - 4:
        raise RuntimeError("invalid native resource root")
    tables = client.read("read32", root)
    if not 0x10000 <= tables < 0x80000000 - 0x100000:
        raise RuntimeError("invalid native resource root")
    # srawi precedes srwi/or/and. High-bit definition references therefore
    # select a wider table range than positive runtime resource handles.
    signed_handle = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed_handle >> 13) & 0xFFFFFFFF
    table_index = shifted & ((shifted >> 18) | 0x3FF)
    table = tables + table_index * 64
    data = client.read("read32", table + 0x10)
    size, mask = words(client, table + 0x30, 2)
    if not 0x10000 <= data < 0x80000000 or not 0 < size <= 1 << 20:
        raise RuntimeError("invalid native resource table")
    slot = data + (handle & 0x1FFF) * size
    if not 0x10000 <= slot < 0x80000000 - 12:
        raise RuntimeError("native resource slot outside address space")
    value = (slot - (client.read("read32", slot + 8) & mask)) & 0xFFFFFFFF
    if not 0x10000 <= value < 0x80000000 or value % 4:
        raise RuntimeError("native resource storage is invalid")
    return value


class SelectedController:
    """Keep exact handles/slot identities; resolve fresh storage per bracket."""

    def __init__(self, client, sensor=None, expected=None):
        self.client = client
        index = client.read("read16", 0x01A1DEC0)
        header = words(client, 0x01917100, 3)
        offset, _, stride = header
        if not 0 < index <= 1024 or not 0 < stride <= 4096:
            raise RuntimeError("invalid selected registry")
        pointer = 0x01917100 + offset + index * stride + 0x30
        registry = client.read("read32", pointer)
        if not 0x10000 <= registry < 0x80000000 - 0x80000:
            raise RuntimeError("invalid selected registry storage")
        count = client.read("read32", registry + 4)
        if not 0 < count <= 64:
            raise RuntimeError("invalid selected key count")
        if expected is None:
            matches = [(i, words(client, registry + 8 + i * 20, 3)) for i in range(count)]
            matches = [(i, row) for i, row in matches if row[2] == 0xCBF226C5]
            if len(matches) != 1 or sensor is None:
                raise RuntimeError("exact Crota registry is missing or ambiguous")
            key_index, key = matches[0]
            size, start, _ = key
            if not 10 < size <= 8192 or start + size > 16384:
                raise RuntimeError("invalid Crota controller span")
            slot = words(client, registry + 0x510 + 28 * (start + 10), 3)
            if slot[0] != sensor["resource_handle"]:
                raise RuntimeError("catalog and selected controller slot differ")
            expected = dict(index=index, header=header, count=count, key_index=key_index,
                            key=key, slot=slot)
        key, slot = expected["key"], expected["slot"]
        if (expected["index"] != index or expected["header"] != header or expected["count"] != count
                or not 0 <= expected["key_index"] < count or len(key) != 3 or len(slot) != 3
                or key[2] != 0xCBF226C5 or not 10 < key[0] <= 8192 or key[1] + key[0] > 16384
                or not 0 <= slot[1] < 1 << 20):
            raise RuntimeError("binding does not match the current bounded registry")
        self.expected = expected

    def read(self):
        client, saved = self.client, self.expected
        index = client.read("read16", 0x01A1DEC0)
        header = words(client, 0x01917100, 3)
        if index != saved["index"] or header != saved["header"]:
            raise RuntimeError("activity registry identity changed")
        pointer = 0x01917100 + header[0] + index * header[2] + 0x30
        registry = client.read("read32", pointer)
        if not 0x10000 <= registry < 0x80000000 - 0x80000:
            raise RuntimeError("invalid selected registry storage")
        key_address = registry + 8 + saved["key_index"] * 20
        if client.read("read32", registry + 4) != saved["count"] or words(client, key_address, 3) != saved["key"]:
            raise RuntimeError("selected controller key changed")
        slot_address = registry + 0x510 + 28 * (saved["key"][1] + 10)
        if words(client, slot_address, 3) != saved["slot"]:
            raise RuntimeError("selected controller resource handle changed")
        handle, offset, _ = saved["slot"]
        resource = resolve_resource(client, handle) + offset
        if not 0x30000000 <= resource < 0x68000000 - 0x9D4:
            raise RuntimeError("controller storage outside qualified heaps")
        sensor_handle = client.read("read32", resource + 0x104)
        sensor = resolve_resource(client, sensor_handle)
        if not 0x10000 <= sensor < 0x80000000 - 0x44:
            raise RuntimeError("sensor storage outside address space")
        prefix = words(client, resource, 3)
        if prefix != HEADER or words(client, sensor, 4) != SENSOR:
            raise RuntimeError("Crota controller source identity changed")
        generation = client.read("read32", resource + 0x108)
        actor_handle = client.read("read32", resource + 0x174)
        retired = client.read("read8", resource + 0x14C)
        initial = bool(client.read("read8", sensor + 0x15))
        dirty = bool(client.read("read8", sensor + 0x42))
        actors, stride = words(client, 0x01A1E168, 2)
        if (actor_handle in (0, 0xFFFFFFFF) or generation <= 0 or retired
                or stride != 0x28E0 or not 0x60000000 <= actors < 0x68000000):
            raise RuntimeError("actor allocation table changed")
        actor = actors + (actor_handle & 8191) * stride
        if not 0x60000000 <= actor < 0x68000000 - 0x34:
            raise RuntimeError("actor allocation outside qualified heap")
        actual, owner = words(client, actor + 0x2C, 2)
        if actual != actor_handle:
            raise RuntimeError("actor allocation generation changed")
        target = current_content_target(client, owner, ENTITY)
        body_word = client.read("read32", resource + 0x144)
        body = struct.unpack(">f", struct.pack(">I", body_word))[0]
        if not math.isfinite(body) or body <= 0:
            raise RuntimeError("bound actor no longer has a positive body operand")
        if (client.read("read32", pointer) != registry or words(client, slot_address, 3) != saved["slot"]
                or resolve_resource(client, handle) + offset != resource
                or client.read("read32", resource + 0x104) != sensor_handle
                or resolve_resource(client, sensor_handle) != sensor
                or words(client, resource, 3) != prefix or words(client, sensor, 4) != SENSOR
                or client.read("read32", resource + 0x108) != generation
                or client.read("read32", resource + 0x174) != actor_handle
                or words(client, actor + 0x2C, 2) != [actor_handle, owner]):
            raise RuntimeError("fixed actor changed during observation")
        return dict(owner=owner, unit_handle=target["unit_handle"], definition=ENTITY,
                    actor_handle=actor_handle, generation=generation, retired=retired,
                    initial_pending=initial, update_pending=dirty,
                    resource_handle=handle, sensor_handle=sensor_handle,
                    resource_address=resource, sensor_address=sensor,
                    resource_prefix=prefix, actor_address=actor, body_word=body_word)


class CursorReader:
    def __init__(self, client, guard, input_reader=toggle_words.sample):
        self.client = client
        self.guard = guard
        self.input_reader = input_reader

    @staticmethod
    def identity(actor):
        keys = ("owner", "unit_handle", "definition", "actor_handle", "generation",
                "resource_handle", "sensor_handle")
        if actor["retired"] or actor["initial_pending"] or actor["update_pending"]:
            raise RuntimeError("owned Crota is retired or pending")
        return tuple(actor[key] for key in keys)

    def cache(self, resource):
        cursor, revision, position, count = self.client.read_many([
            ("read32", resource + offset) for offset in (0x114, 0x118, 0x188, 0x190)])
        if cursor != 1 or not 0 < revision <= 0x7FFFFFFF or count != 1 or position != 1:
            raise RuntimeError("sole Toggle command iterator has not reached its bounded end")
        return dict(acknowledged_cursor=cursor, applied_revision=revision,
                    iterator_position=position, active_count=count, has_current=False)

    def read(self):
        begin = time.time()
        first = self.guard()
        identity = self.identity(first)
        state = self.cache(first["resource_address"])
        inputs = self.input_reader(self.client, first["actor_address"])
        last = self.guard()
        if self.identity(last) != identity:
            raise RuntimeError("Crota command owner/generation changed")
        if (first["resource_address"] != last["resource_address"] or
                first["actor_address"] != last["actor_address"]):
            raise IncoherentRead("command storage moved inside the observation")
        final = self.cache(last["resource_address"])
        if state != final:
            raise IncoherentRead("command cache changed inside the observation")
        if inputs["named_input_present"] != inputs["interface_row41_selected"]:
            raise IncoherentRead("named input and merged row41 are not coherent")
        return dict(read_start_unix=begin, read_end_unix=time.time(),
                    identity=identity, controller=last, command=state, toggle=inputs)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "sample"))
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("fresh native observation output required")
    def timed_out(_number, _frame):
        raise TimeoutError("bounded read-only cursor observation expired")

    signal.signal(signal.SIGALRM, timed_out)
    signal.setitimer(signal.ITIMER_REAL, 4)
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot
    from rpcs3_transition_state import verify_peer
    client = PineClient(28012)

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != (args.pid, args.start_ticks) or
                client.status()["status"] != "running" or
                client.query_string("uuid") != UUID or
                client.query_string("id") != "NPUB31202" or
                client.query_string("game-version") != "01.24"):
            raise RuntimeError("owned process/executable changed")
        actual = client.read_many([("read32", address) for address in CODE_WORDS])
        if actual != list(CODE_WORDS.values()):
            raise RuntimeError("qualified native cursor/Toggle code changed")
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 32:
            raise RuntimeError("native Current32 required")
        player, guardian = player_snapshot(client, args.guardian)
        if client.read("read32", 0x01ABC8AC) != outer:
            raise RuntimeError("world changed during player observation")
        return dict(pid=args.pid, start_ticks=args.start_ticks,
                    guardian=guardian, current=32, player=player)

    initial = context()
    context_key = {key: initial[key] for key in ("pid", "start_ticks", "guardian", "current")}
    if args.action == "prepare":
        if args.binding.exists():
            raise RuntimeError("fresh binding output required")
        from rpcs3_sensor_catalog import catalog
        rows = [row for row in catalog(client)["sensors"]
                if (row["key"], row["variant"], row["index"]) == ("cbf226c5", 2, 10)]
        if len(rows) != 1:
            raise RuntimeError("exact single Crota controller missing")
        controller = SelectedController(client, sensor=rows[0])
        actor = controller.read()
        binding = dict(context=context_key, registry=controller.expected, actor=actor)
    else:
        binding = json.loads(args.binding.read_text())
        if binding["context"] != context_key:
            raise RuntimeError("binding belongs to another process/player/world")
        controller = SelectedController(client, expected=binding["registry"])

    def guarded_actor():
        context()
        actor = controller.read()
        for key in ("owner", "unit_handle", "definition", "actor_handle", "generation",
                    "resource_handle", "sensor_handle", "resource_prefix"):
            if actor[key] != binding["actor"][key]:
                raise RuntimeError("bound Crota lifetime/source changed")
        return actor

    result = CursorReader(client, guarded_actor).read()
    result["status"] = "qualified_read_only"
    result["player_context"] = context()
    if args.action == "prepare":
        if result["command"]["acknowledged_cursor"] != 1 or not result["toggle"]["named_input_present"]:
            raise RuntimeError("authored active Toggle baseline is not ready")
        args.binding.write_text(json.dumps(binding, indent=2) + "\n")
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    try:
        main()
    except (IncoherentRead, toggle_words.ToggleReadRace) as error:
        # A failed final coherence bracket is discarded, never accepted as
        # an owner observation. The next invocation repeats all full guards.
        target = Path(sys.argv[sys.argv.index("--output") + 1])
        if target.exists():
            raise
        target.write_text(json.dumps(dict(status="unqualified_read", reason=str(error),
                                         read_only=True, guest_calls=0, data_writes=0)) + "\n")
        raise SystemExit(2)


