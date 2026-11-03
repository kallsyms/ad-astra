#!/usr/bin/env python3
"""One read-only Crota Source120 prerequisite; no polling, input or writes.

The owner supplies a freshly qualified solo Guardian/character and brackets this
read with its ordinary traffic, pose and controller guards. A valid outside
membership can qualify a request predicate, never a rendered effect by itself.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys
import time
from types import SimpleNamespace

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
SOURCE_SHA256 = "d4aa40d87acf19d27fa80afe16ad75d8ce4a9886455ac5086b4186ed0413877d"
NULL = {"Registry": 0x811C9DC5, "Family": -1, "Index": -1}
VOLUME = {"Registry": 0x446CBBEE, "Family": 58, "Index": 7}
MAX_CALLS = 1800
MAX_VALUES = 6000
MAX_SECONDS = 5


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def signed(value, bits=32):
    return value - (1 << bits) if value & (1 << (bits - 1)) else value


def pointer(value, size=4):
    require(isinstance(value, int) and value % 4 == 0
            and 0x10000 <= value <= 0x70000000 - size,
            "pointer outside this reader's qualified domain")
    return value


def words(client, address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


class Budget:
    """No request starts after a deadline/call/value limit; no retry."""
    def __init__(self, client, clock=time.monotonic):
        self.client, self.clock = client, clock
        self.deadline = clock() + MAX_SECONDS
        self.calls = self.values = 0

    def call(self, method, *args, values=1):
        require(self.clock() < self.deadline, "one-read wall deadline expired")
        require(self.calls < MAX_CALLS and self.values + values <= MAX_VALUES,
                "one-read request budget exhausted")
        self.calls += 1
        self.values += values
        result = getattr(self.client, method)(*args)
        require(self.clock() < self.deadline, "one-read wall deadline expired after request")
        return result

    def read(self, operation, address):
        require(operation in ("read8", "read16", "read32", "read64"), "read-only operation required")
        return self.call("read", operation, address)

    def read_many(self, requests):
        require(all(op in ("read8", "read16", "read32", "read64") for op, _ in requests),
                "read-only operations required")
        return self.call("read_many", requests, values=len(requests))

    def query_string(self, name):
        return self.call("query_string", name)

    def status(self):
        return self.call("status")


def registry_context(client):
    index = client.read("read16", 0x01A1DEC0)
    offset, reserved, stride = words(client, 0x01917100, 3)
    require(0 < index <= 1024 and 0 < stride <= 4096,
            "current native context is outside the supported table domain")
    row = pointer((0x01917100 + offset + index * stride) & 0xFFFFFFFF, 0x34)
    registry = pointer(client.read("read32", row + 0x30), 0x16D60)
    return dict(index=index, offset=offset, reserved=reserved, stride=stride,
                row=row, registry=registry)


def common_lifetime(client, registry, source):
    """c07de0→155cb4→e2364c, kind16/slot0; not a registry sweep."""
    base = signed(client.read("read16", registry + 0x16D10 + 16 * 4), 16)
    count = signed(client.read("read16", registry + 0x16D12 + 16 * 4), 16)
    require(0 < count <= 8192 and 0 <= base < 16384,
            "common F16 kind/slot table is not initialized")
    compiled = client.read("read16", registry + 0x15510 + 2 * base)
    require(compiled < 16384 and compiled != 0xFFFF, "common F16 node is absent")
    triplet_address = registry + 0x510 + 28 * compiled
    triplet = words(client, triplet_address, 3)
    allocation = source.resource(client, triplet[0])
    receiver = pointer((allocation["address"] + triplet[1]) & 0xFFFFFFFF, 0x60C)
    header = words(client, receiver, 3)
    require(0x60C <= header[1] <= 1 << 20, "F16 extent does not bound its authority cache")
    sensor_handle = client.read("read32", receiver + 0x104)
    sensor = source.resource(client, sensor_handle)["address"]
    require(words(client, sensor, 4) == [0x24C67333, 0x10000003, 0xFFFFFFFF, 0x808008A3],
            "common F16 is outside the exact Crota key/schema scope")
    require([client.read("read8", sensor + offset) for offset in (0x15, 0x42)] == [0, 0],
            "common F16 authority dispatch is pending")
    fields = words(client, receiver + 0x108, 4)
    configured_map = signed(client.read("read32", receiver + 0x5E0))
    reference = dict(Registry=client.read("read32", receiver + 0x5E4),
                     Family=signed(client.read("read8", receiver + 0x5E8), 8),
                     Index=signed(client.read("read16", receiver + 0x5EA), 16))
    requested_hash = client.read("read32", receiver + 0x5EC)
    return dict(base=base, count=count, compiled=compiled, triplet_address=triplet_address,
                triplet=triplet, allocation=allocation, receiver=receiver, header=header,
                sensor_handle=sensor_handle, sensor=sensor, phase=fields[0],
                phase_index=fields[1], phase_hash=fields[2], map_bubble=fields[3],
                configured_map=configured_map, source=reference, requested_hash=requested_hash)


def selected_unit(client, guardian, character, player):
    """13809c's actual local-user selector must choose the owned Player row."""
    selection = player.read_player_candidates(client, guardian, character)
    require(client.read("read32", 0x01897C44) == 0x01AB9D7C
            and client.read("read32", 0x01AB9D7C) == 0x013E7CF0
            and client.read("read32", 0x013E7D88) == 0x01853EC8
            and client.read("read32", 0x01853EC8) == 0x002FBA10,
            "local-user selector singleton/vtable/OPD differs")
    users = pointer(client.read("read32", 0x01B294F0), 0xD0)
    user_word = client.read("read32", users + 0xCC)
    local_index = user_word & 0xFFFF
    require(local_index != 0xFFFF and local_index == selection["player_index"],
            "native selected local-user index is not the owned player")
    # read_player_candidates independently requires the allocated bitmap,
    # selected character, row+54 Guardian and scoped single-player candidate set.
    return dict(users=users, user_word=user_word, selected_index=local_index,
                selected_unit=guardian, player=selection)


def request_context(client):
    state = pointer(client.read("read32", 0x01A1DC80), 0x1110)
    packed = client.read("read32", state + 0x110C)
    require(packed != 0xFFFFFFFF, "native current-map reference is absent")
    native_map = (packed >> 3) & 0x3F  # 158dbc, not assumed BAP Index arithmetic.
    outer = pointer(client.read("read32", 0x01ABC8AC), 0x3B0)
    current = words(client, outer + 0x90, 3)
    controller = pointer(client.read("read32", 0x01ABC8C4), 12)
    flags = [client.read("read8", controller + offset) for offset in (0, 1)]
    gate8 = client.read("read32", controller + 8)
    options = client.read("read32", 0x01B28860)
    options_flags, tail, predicate = None, None, False
    if options:
        pointer(options, 2)
        options_flags = [client.read("read8", options + index) for index in (0, 1)]
        if any(options_flags):
            tail_pointer = pointer(client.read("read32", 0x01B28864))
            tail = client.read("read32", tail_pointer)  # native word, not byte.
            predicate = tail != 0
    return dict(state=state, packed_current_map=packed, native_map=native_map,
                outer=outer, current=dict(Ordinal=current[0], Hash=current[1], Index=current[2]),
                queue_target=signed(client.read("read32", outer + 0x3A4)),
                queue_hash=client.read("read32", outer + 0x3A8),
                queue_enabled=client.read("read32", outer + 0x88) != 0,
                controller=controller, controller_flags=flags, controller8=gate8,
                request_gates=gate8 != 0xFFFFFFFF and signed(flags[0], 8) != 0 and flags[1] != 6,
                options=options, options_flags=options_flags, options_tail_word=tail,
                global_predicate=predicate)


def filter_anchor(client, registry, source):
    regular = source.source_pair(client, registry, 0xF72ADF7F, 94, False)
    receiver = regular["receiver"]
    require(0x2A0 <= client.read("read32", receiver + 4) <= 0x10000,
            "F33 anchor extent is unsupported")
    sensor_handle = client.read("read32", receiver + 0x104)
    sensor = source.resource(client, sensor_handle)["address"]
    require(words(client, sensor, 4) == [0xF72ADF7F, 0x2100005E, 0xFFFFFFFF, 0x80800750],
            "wrong fixed Crota F33 context anchor")
    entry = dict(key="f72adf7f", variant=33, index=94, auth_schema="80800750",
                 sense_schema=None, resource_handle=regular["pair"][0],
                 resource_address=receiver, sensor_address=sensor)
    return dict(registry_address=registry, sensors=[entry])


def pending_source(client):
    address = pointer(client.read("read32", 0x01ACC0A0), 0x18)
    active = client.read("read8", address)
    require(active in (0, 1), "pending Source active byte is unqualified")
    return dict(address=address, active=active, words=words(client, address + 4, 5))


def observe(client, guardian, character, deps):
    partial = {}
    try:
        def context():
            registry = registry_context(client)
            return dict(registry=registry,
                        selected=selected_unit(client, guardian, character, deps.player),
                        lifetime=common_lifetime(client, registry["registry"], deps.source),
                        request=request_context(client), pending=pending_source(client))

        before = context()
        partial["context_before"] = before
        catalog = filter_anchor(client, before["registry"]["registry"], deps.source)
        volume = deps.source.observe(client, catalog)
        partial["volume"] = volume
        membership = {}
        partial["membership"] = membership
        deps.member.inspect(client, guardian, volume["after"], context, membership)
        after = context()
        partial["context_after"] = after
        require(before == after, "native context, selected owner or cached authority changed")
        require(filter_anchor(client, after["registry"]["registry"], deps.source) == catalog,
                "fixed F33 context anchor changed during membership read")
        require(membership["qualified"], "membership comparison did not qualify")
        request, lifetime = after["request"], after["lifetime"]
        current = request["current"]
        pending_active = after["pending"]["active"]
        reasons = []
        if membership["member"]:
            reasons.append("member true: this Source and null both skip the membership request")
        if not (current["Ordinal"] == current["Index"] == request["native_map"]
                and request["packed_current_map"] == request["native_map"] << 3):
            reasons.append("scoped same-map normalized Current tuple is not qualified")
        if lifetime["source"] != NULL or pending_active or request["queue_target"] != -1:
            reasons.append("baseline Source/null or empty pending request is not qualified")
        if not request["request_gates"] or not request["queue_enabled"] or request["global_predicate"]:
            reasons.append("later native request gates are not currently enabled")
        partial.update(qualified=True, member=membership["member"],
                       source_predicate_sensitive=not membership["member"],
                       diagnostic_ready=not reasons, not_ready_reasons=reasons,
                       request_timing_qualified=False,
                       proposed_fixed_setup=dict(Unknown4D8=request["native_map"],
                                                 Unknown4E4=current["Hash"], Source=NULL),
                       proposed_treatment=dict(Source=VOLUME),
                       limit="One read-only prerequisite. diagnostic_ready means the tuple, membership predicate and direct request gates only. Native delay/named-clock timing, publication, request execution and visible effect have not been measured.")
        return partial
    except Exception as error:
        partial.update(qualified=False, refusal=type(error).__name__ + ": " + str(error))
        return partial


def dependencies(tools, actors, pid_file):
    sys.path[:0] = [str(tools), str(actors)]
    import read_crota_volume_source as source
    import read_crota_volume_membership as member
    import read_lair_player_reference as player
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer
    import rpcs3ctl
    # This copied module has its own default relative .d1 location. Bind only
    # its read_pid() to the existing owned controller's state; never write it.
    rpcs3ctl.PID_FILE = pid_file
    return SimpleNamespace(source=source, member=member, player=player,
                           process_identity=process_identity, verify_peer=verify_peer,
                           PineClient=rpcs3ctl.PineClient)


def run(args, deps):
    expected = (args.pid, args.start)
    require(int(args.pid_file.read_text().strip()) == args.pid,
            "owned controller PID file differs")
    require(deps.process_identity() == expected, "leased process differs before PINE")
    deps.verify_peer(28012, args.pid)
    client = Budget(deps.PineClient(28012, timeout=0.3))
    proof = json.loads(args.source.read_bytes())
    source_words = [(int(row["address"], 16), int(row["word"], 16)) for row in proof["guard_words"]]

    def guard():
        require(deps.process_identity() == expected, "leased process changed")
        deps.verify_peer(28012, args.pid)
        require(client.query_string("uuid") == UUID and client.query_string("id") == "NPUB31202"
                and client.query_string("game-version") == "01.24"
                and client.status()["status"] == "running", "expected running native game")
        require(client.read_many([("read32", address) for address, _ in source_words])
                == [word for _, word in source_words], "native source words differ")
        require(deps.process_identity() == expected, "leased process changed during source guard")

    value = dict(process=expected, uuid=UUID, source_sha256=args.source_sha256,
                 writes=0, guest_calls=0, unix_before=time.time())
    try:
        guard()
        value["observation"] = observe(client, args.guardian, args.character, deps)
        guard()
        value["completed"] = True
    except Exception as error:
        value.update(completed=False, refusal=type(error).__name__ + ": " + str(error))
        if "observation" in value:
            value["observation"]["qualified"] = False
    value.update(unix_after=time.time(), calls=client.calls, values=client.values)
    return value


def opaque_hex(value, bits):
    text = value[2:] if value.lower().startswith("0x") else value
    if not text or len(text) > bits // 4 or any(character not in "0123456789abcdefABCDEF" for character in text):
        raise argparse.ArgumentTypeError(f"expected an opaque hexadecimal ID of at most {bits // 4} digits")
    return int(text, 16)


def argument_parser():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("tools", "actors", "source", "output", "pid-file"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--source-sha256", required=True)
    for name in ("pid", "start"):
        parser.add_argument("--" + name, type=lambda value: int(value, 0), required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True,
                        help="full Guardian integer: decimal or 0x-prefixed hexadecimal")
    parser.add_argument("--character", type=lambda value: opaque_hex(value, 64), required=True,
                        help="opaque selected character ID: hexadecimal, with optional 0x")
    return parser


def command_for_owner(input_root, pid_file, process, owned, character, output):
    """Build argv from the owner's fresh existing guard, without PINE or input.

    process is the fresh process_identity() tuple, owned is the caller's
    existing own-player inspection, and character is its selected opaque ID.
    This never invents a PID file or substitutes a historical lifetime.
    """
    pid, start = process
    require(owned["pid"] == pid and pid > 0 and start > 0,
            "fresh owned inspection/process tuple differs")
    guardian = owned["owner"]
    require(isinstance(guardian, int) and 0 < guardian < 0xFFFFFFFF,
            "fresh full Guardian integer required")
    character_id = opaque_hex(character, 64)
    root = Path(input_root)
    return ["python3", str(root / "read_source106.py"), "--tools", str(root / "tools"),
            "--actors", str(root / "actors"), "--source", str(root / "source106.json"),
            "--source-sha256", SOURCE_SHA256, "--pid-file", str(pid_file),
            "--pid", str(pid), "--start", str(start), "--guardian", f"0x{guardian:08x}",
            "--character", f"0x{character_id:016x}", "--output", str(output)]


def main(argv=None, dependency_factory=dependencies):
    args = argument_parser().parse_args(argv)
    require(0 < args.guardian < 0xFFFFFFFF and 0 < args.character < 1 << 64,
            "fresh owned Guardian and selected character required")
    require(hashlib.sha256(args.source.read_bytes()).hexdigest() == args.source_sha256,
            "source proof differs")
    proof = json.loads(args.source.read_bytes())
    for group, root in (("tools", args.tools), ("actors", args.actors)):
        for name, digest in proof["dependencies"][group].items():
            require(hashlib.sha256((root / name).read_bytes()).hexdigest() == digest,
                    "frozen dependency differs: " + name)
    # Claim the output exclusively before contacting PINE; never overwrite proof.
    with args.output.open("x") as stream:
        try:
            value = run(args, dependency_factory(args.tools, args.actors, args.pid_file))
        except Exception as error:
            value = dict(completed=False, refusal=type(error).__name__ + ": " + str(error),
                         writes=0, guest_calls=0)
        json.dump(value, stream, indent=2)
        stream.write("\n")
    return 0 if value.get("completed") and value.get("observation", {}).get("qualified") else 2


if __name__ == "__main__":
    raise SystemExit(main())
