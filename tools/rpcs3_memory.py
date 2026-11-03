"""Bulk guest-memory snapshots for the owned Linux RPCS3 process.

Invoked by rpcs3ctl memory. /proc reads avoid millions of small PINE calls;
PINE identifies the game and verifies the guest mapping before any read.
Snapshots are local debugging state and must not be committed.
"""

from __future__ import annotations
import json
import math
import os
from pathlib import Path
import re
import struct
import sys
import time


class PhysicsOwnerMismatch(RuntimeError):
    """An inspected component no longer maps to the selected actor slot."""


class ActorRootMismatch(RuntimeError):
    """Actor snapshot disagrees with the independently referenced local root."""


class PlayerReferenceDisagreement(RuntimeError):
    """Valid entity-table metadata, but two full player handles disagree."""

    def __init__(self, first, second):
        super().__init__("player entity references do not agree")
        self.first, self.second = first, second


def pose_snapshot(client):
    """Read the camera subsystem's per-player pose cache (not a write target)."""
    director, players = client.read_many(
        [("read32", 0x01B27FE8), ("read32", 0x01B28210)]
    )
    if not director or not players:
        raise RuntimeError("no active director/player pose")
    index, mode = client.read_many(
        [("read32", director + 0x348), ("read32", director + 0x3D8)]
    )
    if index >= 4:
        raise RuntimeError("no local player index")
    address = players + index * 0xA4C + 0x460
    words = client.read_many([("read32", address + i) for i in range(0, 0x40, 4)])
    values = [struct.unpack(">f", struct.pack(">I", x))[0] for x in words]
    return {
        "address": address,
        "director": director,
        "player_index": index,
        "camera_mode": mode,
        "position": values[:3],
        "velocity": values[4:7],
        "forward": values[10:13],
        "up": values[13:16],
    }


def pose(args):
    from rpcs3ctl import PineClient

    client = PineClient(args.ipc_port)
    if (
        client.query_string("id") != "NPUB31202"
        or client.query_string("game-version") != "01.24"
    ):
        raise RuntimeError("expected Destiny NPUB31202 01.24")
    print(json.dumps(pose_snapshot(client)))
    return 0


def floats(client, address, count):
    return [
        struct.unpack(">f", struct.pack(">I", word))[0]
        for word in client.read_many(
            [("read32", address + 4 * i) for i in range(count)]
        )
    ]


def referenced_player_transform(client, player, *, social=False):
    """Resolve agreeing player-owner caches through the live generation table.

    Observed at player+DC/+440 in 1.24. Unlike head position, these handles
    remain stable during damage flinch. Both caches and table generation must
    agree; a stale respawn handle is not accepted.
    """
    table, stride, first, second = client.read_many([
        ("read32", 0x01A1D9E8), ("read32", 0x01A1D9EC),
        ("read32", player + 0xDC), ("read32", player + 0x440)])
    # Tower travel clears +DC while +440 remains the following-camera's
    # live owner. Accept that specific empty primary cache only for a social
    # camera; the generation table and nearby camera are checked separately.
    if social and first == 0:
        first = second
    if stride != 0xC0 or not 0x60000000 <= table < 0x68000000:
        raise RuntimeError("player entity references do not agree")
    if first != second:
        raise PlayerReferenceDisagreement(first, second)
    if first == 0xFFFFFFFF:
        raise RuntimeError("player entity references do not agree")
    row = table + (first & 0x1FFF) * stride
    if client.read("read32", row + 0xC) != first:
        raise RuntimeError("player entity generation changed")
    return row + 0x90


def actor_snapshot(client, address):
    """Identify the player transform; this is not authoritative physics state."""
    if (
        client.query_string("id") != "NPUB31202"
        or client.query_string("game-version") != "01.24"
        or client.status()["status"] not in ("running", "paused")
    ):
        raise RuntimeError("expected running or paused Destiny NPUB31202 01.24")
    if address % 16 or not 0x60000010 <= address < 0x70000000:
        raise ValueError("actor transform must be aligned in the observed actor arena")
    camera = pose_snapshot(client)
    if camera["camera_mode"] not in (0, 4):
        raise RuntimeError("playable following or first-person camera required")
    player = client.read("read32", 0x01B28210) + camera["player_index"] * 0xA4C
    head = floats(client, player + 0xC, 3)
    transform = floats(client, address - 0x10, 8)
    quaternion, position = transform[:4], transform[4:7]
    if not all(math.isfinite(v) and abs(v) < 10000 for v in transform + head):
        raise RuntimeError("invalid actor values")
    if abs(sum(v * v for v in quaternion) - 1) > 0.01 or abs(transform[7] - 1) > 0.001:
        raise RuntimeError("actor transform signature mismatch")
    expected_root = [head[0], head[1], head[2] - 1.65]
    if camera['camera_mode'] == 0:
        if (math.dist(position, camera['position']) > 4
                or referenced_player_transform(client, player, social=True) != address):
            raise ActorRootMismatch('transform does not match the following camera owner')
    elif max(abs(a - b) for a, b in zip(position, expected_root)) > 0.05:
        if (max(abs(a - b) for a, b in zip(position, expected_root)) > 3
                or referenced_player_transform(client, player) != address):
            raise ActorRootMismatch("transform does not match the local player's root")
    if camera["player_index"] != 0:
        raise RuntimeError("only local player slot zero has been validated")
    inputs = client.read("read32", 0x01B294C4)
    if not 0x30000000 <= inputs < 0x40000000:
        raise RuntimeError("camera-input pointer outside observed arena")
    angles = floats(client, inputs + 0x38, 2)
    if not all(math.isfinite(v) for v in angles) or abs(angles[1]) > math.pi / 2:
        raise RuntimeError("invalid camera-input angles")
    return {
        "address": address,
        "position": position,
        "head_position": head,
        "quaternion": quaternion,
        "camera": camera,
        "angles_address": inputs + 0x38,
        "angles": angles,
        "uuid": client.query_string("uuid"),
    }


def discover_actor_address(client):
    """Find the local player's transform in the live entity table, read-only."""
    from rpcs3ctl import read_pid, rpcs3_runtime_log_path

    if sys.platform != "linux":
        raise RuntimeError("automatic actor discovery requires Linux /proc")
    camera = pose_snapshot(client)
    if camera["camera_mode"] not in (0, 4):
        raise RuntimeError("playable camera required for actor discovery")
    table, stride, players = client.read_many([
        ("read32", 0x01A1D9E8), ("read32", 0x01A1D9EC),
        ("read32", 0x01B28210)])
    if camera['camera_mode'] == 0:
        address = referenced_player_transform(client, players, social=True)
        actor_snapshot(client, address)
        return address
    if stride != 0xC0 or not 0x60000000 <= table < 0x68000000:
        raise RuntimeError("unexpected entity transform table")
    head = floats(client, players + camera["player_index"] * 0xA4C + 0xC, 3)
    root = [head[0], head[1], head[2] - 1.65]
    pid = read_pid()
    if not pid or Path(f"/proc/{pid}/comm").read_text().strip() != "rpcs3":
        raise RuntimeError("no owned RPCS3 process")
    with rpcs3_runtime_log_path().open(errors="replace") as log:
        match = re.search(r"vm::g_base_addr = ([0-9a-fA-F]+)", log.read(1024 * 1024))
    if not match:
        raise RuntimeError("guest mapping not found")
    base = int(match[1], 16)
    fd = os.open(f"/proc/{pid}/mem", os.O_RDONLY)
    try:
        if os.pread(fd, 4, base + 0x10000) != struct.pack(">I", client.read("read32", 0x10000)):
            raise RuntimeError("guest mapping does not match PINE")
        data = os.pread(fd, stride * 0x2000, base + table)
    finally:
        os.close(fd)
    candidates = []
    for offset in range(0, len(data) - stride + 1, stride):
        # The arena scan also covers stale/adjacent copies of transforms.
        # A live table row's generation handle must identify its own slot,
        # just as physics-component discovery requires before any write.
        owner = struct.unpack_from(">I", data, offset + 0xC)[0]
        if owner == 0xFFFFFFFF or owner & 0x1FFF != offset // stride:
            continue
        values = struct.unpack_from(">8f", data, offset + 0x80)
        if (all(math.isfinite(v) for v in values)
                and abs(sum(v*v for v in values[:4]) - 1) < 0.01
                and abs(values[7] - 1) < 0.001
                and max(abs(a-b) for a,b in zip(values[4:7], root)) < 0.05):
            candidates.append(table + offset + 0x90)
    address = referenced_player_transform(client, players + camera["player_index"] * 0xA4C)
    if candidates and address not in candidates:
        raise RuntimeError("nearby transforms do not include the referenced player")
    # Even one positional match can be a teammate near a stale camera/head
    # position after relocation. Always require the independently referenced
    # player, then validate its transform and the existing nearby-head limits.
    actor_snapshot(client, address)
    return address


def discover_physics_component(client, observed):
    """Find the live component after bubble loading compacts its allocation pool."""
    from rpcs3ctl import read_pid, rpcs3_runtime_log_path

    if sys.platform != "linux":
        raise RuntimeError("automatic physics discovery currently requires Linux /proc")
    table, stride = client.read_many(
        [
            ("read32", 0x01A1D9E8),
            ("read32", 0x01A1D9EC),
        ]
    )
    offset = observed["address"] - table - 0x90
    if stride != 0xC0 or offset < 0 or offset % stride:
        raise RuntimeError("unexpected entity table")
    index = offset // stride
    if index >= 0x2000 or not 0x60000000 <= table < 0x68000000:
        raise RuntimeError("invalid entity table")
    owner = client.read("read32", table + index * stride + 0xC)
    if owner == 0xFFFFFFFF or owner & 0x1FFF != index:
        raise RuntimeError("invalid local-player owner handle")
    pid = read_pid()
    if not pid or Path(f"/proc/{pid}/comm").read_text().strip() != "rpcs3":
        raise RuntimeError("no owned RPCS3 process")
    with rpcs3_runtime_log_path().open(errors="replace") as log:
        match = re.search(r"vm::g_base_addr = ([0-9a-fA-F]+)", log.read(1024 * 1024))
    if not match:
        raise RuntimeError("guest mapping not found in RPCS3 log")
    base = int(match[1], 16)
    pattern = struct.pack(">I", owner)
    matches = {}
    fd = os.open(f"/proc/{pid}/mem", os.O_RDONLY)
    try:
        if os.pread(fd, 4, base + 0x10000) != struct.pack(
            ">I", client.read("read32", 0x10000)
        ):
            raise RuntimeError("guest mapping does not match PINE")
        for line in Path(f"/proc/{pid}/maps").read_text().splitlines():
            address, permissions, *_ = line.split()
            low, high = (int(v, 16) for v in address.split("-"))
            low, high = max(low, base + 0x60000000), min(high, base + 0x68000000)
            if "r" not in permissions:
                continue
            for start in range(low, high, 4 * 1024 * 1024):
                data = os.pread(fd, min(4 * 1024 * 1024, high - start), start)
                pos = data.find(pattern)
                while pos >= 0:
                    component = start - base + pos - 0x1C
                    if component % 16 == 0 and 0x60000000 <= component < 0x68000000:
                        try:
                            state = physics_snapshot(client, observed, component)
                            if state["owner"] == owner:
                                matches[component] = state["body"]
                        except (RuntimeError, ValueError):
                            pass
                    pos = data.find(pattern, pos + 4)
    finally:
        os.close(fd)
    if not matches or len(set(matches.values())) != 1:
        raise RuntimeError(
            f"expected one live player physics body, found component targets: "
            + repr({hex(component): hex(body) for component, body in matches.items()})
        )
    # Compaction can leave component copies pointing into the same body table.
    # Writes target the body, so identical validated targets are unambiguous.
    return min(matches)


def physics_snapshot(client, observed, component):
    """Resolve the observed player's rigid body through its physics component."""
    if component % 16 or not 0x60000000 <= component < 0x70000000:
        raise ValueError("physics component must be aligned in the entity arena")
    table, stride, owner, bodies, index = client.read_many(
        [
            ("read32", 0x01A1D9E8),
            ("read32", 0x01A1D9EC),
            ("read32", component + 0x1C),
            ("read32", component + 0xF8),
            ("read32", component + 0x14C),
        ]
    )
    if (
        stride != 0xC0
        or table + (owner & 0x1FFF) * stride + 0x90 != observed["address"]
    ):
        error = PhysicsOwnerMismatch if stride == 0xC0 else RuntimeError
        raise error("physics component belongs to another entity")
    if index >= 256 or not 0x30000000 <= bodies < 0x40000000:
        raise RuntimeError("invalid rigid-body table")
    body = client.read("read32", bodies + index * 0x40 + 0x20)
    if body % 16 or not 0x30000000 <= body < 0x40000000:
        raise RuntimeError("invalid rigid-body pointer")
    vectors = [floats(client, body + offset, 4) for offset in (0x120, 0x130, 0x140)]
    quat = floats(client, body + 0x160, 4)
    if not all(math.isfinite(v) for row in vectors + [quat] for v in row):
        raise RuntimeError("non-finite physics state")
    if math.dist(vectors[0][:3], observed["position"]) > 0.05:
        raise RuntimeError("physics position does not match the local player")
    # Crouching replaces the body and lowers its center. The intro fan doorway
    # measured a1m eye height /0.75m center, versus1.65m /1.11m standing.
    # First-person posture must agree with the independent eye-height reading.
    # Social cameras follow behind the actor and need the validated owner path.
    eye_height = observed['camera']['position'][2] - observed['position'][2]
    if observed['camera'].get('camera_mode') == 0:
        # Its head cache can also stop updating after travel. The owner has
        # already been validated against the live generation table and the
        # nearby following camera. Both body history vectors must agree on
        # one of the two measured capsule heights below.
        centers = [row[2] - vectors[0][2] for row in vectors[1:]]
        heights = [h for h in (1.11, .75) if all(abs(c-h) <= .05 for c in centers)]
        if len(heights) != 1:
            raise RuntimeError('unknown social player capsule height')
        center_height = heights[0]
    elif abs(eye_height - 1.65) <= 0.05:
        center_height = 1.11
    elif abs(eye_height - 1.0) <= 0.05:
        center_height = 0.75
    else:
        raise RuntimeError("player posture must settle before relocating")
    for row in vectors[1:]:
        expected = [vectors[0][0], vectors[0][1], vectors[0][2] + center_height]
        if math.dist(row[:3], expected) > 0.05:
            raise RuntimeError("player must be stationary before relocating")
    if abs(sum(v * v for v in quat) - 1) > 0.01:
        raise RuntimeError("invalid physics orientation")
    return {
        "component": component,
        "body": body,
        "owner": owner,
        "positions": vectors,
        "quaternion": quat,
    }


def observe_actor_motion(client, component, expected_owner):
    """Read an explicitly owned body without asserting relocation readiness.

    Discover the component once while stationary. Each observation then takes
    fresh actor poses around the body read and brackets its full ownership and
    pointer tuple. Moving history is diagnostic; the relocation helper above
    deliberately retains its stationary checks.
    """
    if component % 16 or not 0x60000000 <= component < 0x70000000:
        raise ValueError("physics component must be aligned in the entity arena")
    lifetime, address = relocation_lifetime(client)
    if lifetime["owner"] != expected_owner:
        raise PhysicsOwnerMismatch("observed player full generation changed")
    before = actor_snapshot(client, address)
    requests = [("read32", a) for a in (
        0x01A1D9E8, 0x01A1D9EC, component + 0x1C,
        component + 0xF8, component + 0x14C)]
    header = client.read_many(requests)
    table, stride, owner, bodies, index = header
    if (stride != 0xC0 or owner != expected_owner or
            table + (owner & 0x1FFF) * stride + 0x90 != address):
        raise PhysicsOwnerMismatch("physics component full owner differs")
    if index >= 256 or not 0x30000000 <= bodies < 0x40000000:
        raise RuntimeError("invalid rigid-body table")
    slot = bodies + index * 0x40 + 0x20
    if not 0x30000000 <= slot <= 0x40000000 - 4:
        raise RuntimeError("invalid rigid-body table slot")
    body = client.read("read32", slot)
    if body % 16 or not 0x30000000 <= body <= 0x40000000 - 0x170:
        raise RuntimeError("invalid rigid-body pointer")
    offsets = (0x120, 0x130, 0x140, 0x160)
    words = client.read_many([("read32", body + offset + i * 4)
                              for offset in offsets for i in range(4)])
    values = [struct.unpack(">f", struct.pack(">I", word))[0] for word in words]
    if not all(math.isfinite(value) for value in values):
        raise RuntimeError("non-finite physics state")
    vectors, quat = [values[i:i + 4] for i in (0, 4, 8)], values[12:]
    if abs(sum(v * v for v in quat) - 1) > 0.01:
        raise RuntimeError("invalid physics orientation")
    after = actor_snapshot(client, address)
    if client.read_many(requests) != header or client.read("read32", slot) != body:
        raise PhysicsOwnerMismatch("physics component or body changed during observation")
    _, final_address = relocation_lifetime(client, expected=lifetime)
    if final_address != address:
        raise ActorRootMismatch("player root relocated during observation")
    # The body sample must lie within the fresh actor-position bracket. A
    # curved/fast motion that escapes this small envelope is unavailable data,
    # rather than evidence that the player's body disappeared.
    coherent = all(min(a, b) - 0.05 <= value <= max(a, b) + 0.05
                   for a, b, value in zip(before["position"], after["position"], vectors[0][:3]))
    after["physics"] = {"component": component, "body": body, "owner": owner,
                        "positions": vectors, "quaternion": quat}
    after["motion_observation"] = {"coherent": coherent,
                                   "root_before": before["position"],
                                   "root_after": after["position"],
                                   "relocation_eligible": False}
    return after


def relocation_lifetime(client, *, observed=None, expected=None):
    """Read-only process and full owner-generation guard for auto verification."""
    from rpcs3_assist_probe import process_identity

    process = process_identity()
    uuid = client.query_string("uuid")
    if expected is not None and (process != expected["process"] or uuid != expected["uuid"]):
        raise RuntimeError("game process identity changed during relocation")
    if (client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.status()["status"] not in ("running", "paused")):
        raise RuntimeError("expected running or paused Destiny NPUB31202 01.24")
    camera = pose_snapshot(client)
    if camera["player_index"] != 0 or camera["camera_mode"] not in (0, 4):
        raise RuntimeError("playable local camera required during relocation")
    players = client.read("read32", 0x01B28210)
    address = referenced_player_transform(client, players, social=camera["camera_mode"] == 0)
    owner = client.read("read32", address - 0x90 + 0xC)
    if owner in (0, 0xffffffff):
        raise RuntimeError("invalid player generation during relocation")
    if expected is not None and owner != expected["owner"]:
        raise RuntimeError("player lifetime changed during relocation")
    if observed is not None:
        if observed["uuid"] != uuid or observed["address"] != address:
            raise RuntimeError("player identity changed before relocation")
        if "physics" in observed and observed["physics"]["owner"] != owner:
            raise RuntimeError("physics owner generation changed before relocation")
    if process_identity() != process or client.query_string("uuid") != uuid:
        raise RuntimeError("game process identity changed during relocation")
    return {"process": process, "uuid": uuid, "owner": owner}, address


def relocation_readback(client, address, component, *, auto_address,
                        auto_component, lifetime, evidence):
    """At most three read-only observations; this function never writes.

    Only auto-selected component ownership races or a proven same-owner root
    relocation qualify. Position/posture/camera failures are not retried.
    """
    for attempt in range(1, 4):
        _, root = relocation_lifetime(client, expected=lifetime)
        if not auto_address and root != address:
            raise RuntimeError("explicit actor address changed during relocation")
        after_address = discover_actor_address(client) if auto_address else address
        after_component = component
        try:
            after = actor_snapshot(client, after_address)
            evidence["after"] = after
            if component is not None:
                after_component = discover_physics_component(client, after) if auto_component else component
                after["physics"] = physics_snapshot(client, after, after_component)
                if after["physics"]["owner"] != lifetime["owner"]:
                    raise RuntimeError("physics owner generation changed during relocation")
            _, current_root = relocation_lifetime(client, expected=lifetime)
            if current_root != after_address:
                raise ActorRootMismatch("player root relocated during verification")
            if after["uuid"] != lifetime["uuid"]:
                raise RuntimeError("game identity changed during relocation")
            if component is not None:
                evidence["reacquired"] = {"actor_address": after_address,
                                           "physics_component": after_component}
            return after
        except (PhysicsOwnerMismatch, ActorRootMismatch) as exc:
            # Recheck the original lifetime even on a failed observation. A
            # respawn/new process is never adopted by the retry loop.
            _, current_root = relocation_lifetime(client, expected=lifetime)
            if isinstance(exc, PhysicsOwnerMismatch):
                eligible = auto_component
            else:
                eligible = auto_address and current_root != after_address
            if not eligible or attempt == 3:
                raise
            evidence.setdefault("verification_retries", []).append({
                "attempt": attempt, "error": str(exc),
                "actor_address": after_address, "physics_component": after_component,
                "referenced_actor": current_root,
            })
    raise AssertionError("unreachable readback loop")


def actor(args):
    from rpcs3ctl import PineClient

    if getattr(args, "observe_motion", False):
        component = getattr(args, "physics_component", None)
        owner = getattr(args, "expect_owner", None)
        if (args.position is not None or args.angles is not None or
                args.address != "auto" or not isinstance(component, int) or
                owner is None or not 0 < owner < 0xFFFFFFFF):
            raise ValueError("motion observation requires an explicit component/full owner and forbids writes")
        result = observe_actor_motion(PineClient(args.ipc_port), component, owner)
        print(json.dumps(result))
        return 0
    if getattr(args, "expect_owner", None) is not None:
        raise ValueError("--expect-owner is only supported with --observe-motion")
    client = PineClient(args.ipc_port)
    auto_address = args.address == "auto"
    component = getattr(args, "physics_component", None)
    auto_component = component == "auto"
    lifetime = None
    if (auto_address or auto_component) and (args.position is not None or args.angles is not None):
        lifetime, _ = relocation_lifetime(client)
    if auto_address:
        args.address = discover_actor_address(client)
    before = actor_snapshot(client, args.address)
    if auto_component:
        component = discover_physics_component(client, before)
    if component is not None:
        before["physics"] = physics_snapshot(client, before, component)
    if args.position is None and args.angles is None:
        print(json.dumps(before))
        return 0
    if client.status()["status"] != "running":
        raise RuntimeError("actor writes require running gameplay")
    if (
        args.position is not None
        and component is None
        and not getattr(args, "allow_unverified_position", False)
    ):
        raise RuntimeError(
            "position target is not authoritative: movement overwrites it; "
            "--allow-unverified-position is for isolated RE probes only"
        )
    if args.output is None:
        raise ValueError("writes require --output evidence.json")
    values = []
    if args.position is not None:
        if args.expect is None:
            raise ValueError("position writes require --expect X Y Z")
        if not all(
            math.isfinite(v) and abs(v) < 10000 for v in args.position + args.expect
        ):
            raise ValueError("coordinates must be finite and within the world range")
        if max(abs(a - b) for a, b in zip(before["position"], args.expect)) > 0.05:
            raise RuntimeError("actor moved since the expected position was recorded")
        if math.dist(before["position"], args.position) > 250:
            raise ValueError("single relocation is limited to 250 world units")
        values.extend((args.address + i * 4, v) for i, v in enumerate(args.position))
        if component is not None:
            delta = [new - old for new, old in zip(args.position, before["position"])]
            physics = before["physics"]
            for offset, row in zip((0x120, 0x130, 0x140), physics["positions"]):
                values.extend(
                    (physics["body"] + offset + i * 4, row[i] + delta[i])
                    for i in range(3)
                )
    if args.angles is not None:
        if args.expect_angles is None:
            raise ValueError("angle writes require --expect-angles YAW PITCH")
        if not all(math.isfinite(v) for v in args.angles + args.expect_angles):
            raise ValueError("angles must be finite")
        if abs(args.angles[0]) > 2 * math.pi or abs(args.angles[1]) > 1.4:
            raise ValueError("angles outside supported range in radians")
        if max(abs(a - b) for a, b in zip(before["angles"], args.expect_angles)) > 0.01:
            raise RuntimeError("camera turned since expected angles were recorded")
        values.extend(
            (before["angles_address"] + i * 4, v) for i, v in enumerate(args.angles)
        )
    writes = [
        (
            "write32",
            address,
            struct.unpack(">I", struct.pack(">f", value))[0],
        )
        for address, value in values
    ]
    if lifetime is not None:
        lifetime, _ = relocation_lifetime(client, observed=before, expected=lifetime)
    evidence = {
        "before": before,
        "requested": args.position,
        "requested_angles": args.angles,
        "writes": writes,
        "status": "planned",
        "write_call_returned": False,
        "time": time.time(),
    }
    if lifetime is not None:
        evidence["verification_lifetime"] = lifetime
    output = Path(args.output)
    with output.open("x") as f:
        json.dump(evidence, f, indent=2)
    print(json.dumps(evidence), flush=True)
    try:
        client.write_many(writes)
        evidence["write_call_returned"] = True
        time.sleep(1)
        # Area loading can compact/reallocate entity components during the
        # released frame. Re-resolve auto-selected objects, then apply the same
        # ownership, uniqueness and stationary-pose checks to the live objects.
        # Explicit addresses retain their original strict lifetime check.
        if lifetime is not None:
            evidence["after"] = relocation_readback(
                client, args.address, component, auto_address=auto_address,
                auto_component=auto_component, lifetime=lifetime, evidence=evidence)
        else:
            evidence["after"] = actor_snapshot(client, args.address)
            if component is not None:
                evidence["after"]["physics"] = physics_snapshot(client, evidence["after"], component)
                evidence["reacquired"] = {"actor_address": args.address, "physics_component": component}
        if evidence["after"]["uuid"] != before["uuid"]:
            raise RuntimeError("game identity changed during relocation")
        if (
            args.position is not None
            and math.dist(evidence["after"]["position"], args.position) > 0.2
        ):
            raise RuntimeError("relocation did not settle at the requested position")
        if args.angles is not None:
            yaw, pitch = args.angles
            expected_forward = [
                math.cos(yaw) * math.cos(pitch),
                math.sin(yaw) * math.cos(pitch),
                -math.sin(pitch),
            ]
            if (
                math.dist(evidence["after"]["camera"]["forward"], expected_forward)
                > 0.02
            ):
                raise RuntimeError("camera did not settle at the requested orientation")
        evidence["status"] = (
            "idle_only_unverified"
            if args.position is not None and component is None
            else "applied"
        )
    except Exception as exc:
        evidence.update(status="unverified", error=str(exc),
                        failure_phase="verification" if evidence["write_call_returned"] else "write")
        if evidence["write_call_returned"]:
            raise RuntimeError(f"post-write verification failed: {exc}") from exc
        raise
    finally:
        output.write_text(json.dumps(evidence, indent=2) + "\n")
    print(json.dumps(evidence["after"]))
    return 0


def snapshot(args):
    from rpcs3ctl import PineClient, read_pid

    if sys.platform != "linux":
        raise RuntimeError("bulk snapshot currently requires Linux /proc")
    if not 0 <= args.start < args.end <= 0x100000000:
        raise ValueError("invalid guest address range")
    client = PineClient(args.ipc_port)
    if (
        client.query_string("id") != "NPUB31202"
        or client.query_string("game-version") != "01.24"
    ):
        raise RuntimeError("expected running Destiny NPUB31202 01.24")
    pid = args.pid or read_pid()
    if not pid:
        raise RuntimeError("no tracked RPCS3 process")
    if Path(f"/proc/{pid}/comm").read_text().strip() != "rpcs3":
        raise RuntimeError("PID is not RPCS3")
    with Path(args.rpcs3_log).open(errors="replace") as stream:
        log = stream.read(1024 * 1024)
    match = re.search(r"vm::g_base_addr = ([0-9a-fA-F]+)", log)
    if not match:
        raise RuntimeError("guest memory base missing from RPCS3 log")
    base = int(match[1], 16)
    out = Path(args.output_dir)
    out.mkdir(parents=True, exist_ok=False)
    manifest = {
        "process_start_ticks": Path(f"/proc/{pid}/stat").read_text().split()[21],
        "pid": pid,
        "guest_base": base,
        "time": time.time(),
        "uuid": client.query_string("uuid"),
        "segments": [],
    }
    try:
        manifest["pose_before"] = pose_snapshot(client)
    except RuntimeError:
        pass
    start = time.monotonic()
    with open(f"/proc/{pid}/mem", "rb", buffering=0) as mem:
        mem.seek(base + 0x10000)
        if mem.read(4) != struct.pack(">I", client.read("read32", 0x10000)):
            raise RuntimeError("/proc guest mapping does not match PINE")
        for line in Path(f"/proc/{pid}/maps").read_text().splitlines():
            address, perms, *_ = line.split()
            lo, hi = (int(x, 16) for x in address.split("-"))
            lo, hi = max(lo, base + args.start), min(hi, base + args.end)
            if (
                lo >= hi
                or not perms.startswith("r")
                or (not args.include_readonly and perms[1] != "w")
            ):
                continue
            guest = lo - base
            filename = f"{guest:08x}.bin"
            mem.seek(lo)
            data = mem.read(hi - lo)
            if len(data) != hi - lo:
                raise RuntimeError("short guest-memory read")
            (out / filename).write_bytes(data)
            manifest["segments"].append(
                {"address": guest, "size": len(data), "file": filename}
            )
    try:
        manifest["pose_after"] = pose_snapshot(client)
    except RuntimeError:
        pass
    manifest["duration"] = time.monotonic() - start
    (out / "snapshot.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps(manifest))
    return 0


def compare(args):
    # Optional NumPy is only needed for the offline scan, not emulator control.
    import numpy as np

    if len(args.snapshots) < 2:
        raise ValueError("at least two snapshots required")
    roots = [Path(p) for p in args.snapshots]
    manifests = [json.loads((p / "snapshot.json").read_text()) for p in roots]
    if len({(m["uuid"], m["pid"], m["process_start_ticks"]) for m in manifests}) != 1:
        raise ValueError("snapshots must belong to the same game process")
    segments = [{s["address"]: s for s in m["segments"]} for m in manifests]
    candidates = []
    for addr, seg in segments[0].items():
        if any(addr not in m or m[addr]["size"] != seg["size"] for m in segments[1:]):
            continue
        arrays = [
            np.fromfile(root / m[addr]["file"], dtype=">f4")
            for root, m in zip(roots, segments)
        ]
        if len(arrays[0]) < 3:
            continue
        valid = np.ones(len(arrays[0]), dtype=bool)
        for a in arrays:
            valid &= np.isfinite(a) & (np.abs(a) <= args.limit)
        delta = arrays[-1].astype("float64") - arrays[0]
        valid &= (np.abs(delta) >= args.min_change) & (np.abs(delta) <= args.max_change)
        if len(arrays) >= 3:
            # First two snapshots should be stationary baselines. Eliminate
            # continuously changing animation/time values before moving.
            valid &= (
                np.abs(arrays[1].astype("float64") - arrays[0]) <= args.idle_tolerance
            )
        for index in np.flatnonzero(valid):
            candidates.append(
                {
                    "address": int(addr + index * 4),
                    "hex": f"0x{addr + index * 4:08x}",
                    "values": [float(a[index]) for a in arrays],
                    "delta": float(delta[index]),
                }
            )
    Path(args.output).write_text(json.dumps(candidates, indent=2) + "\n")
    print(json.dumps({"candidates": len(candidates), "output": str(args.output)}))
    return 0


def configure(sub):
    from rpcs3ctl import rpcs3_runtime_log_path

    parser = sub.add_parser(
        "memory", help="Snapshot/diff guest memory of the owned Linux RPCS3 process."
    )
    commands = parser.add_subparsers(dest="memory_command", required=True)
    from rpcs3_vitals import configure as configure_vitals
    configure_vitals(commands)
    peek = commands.add_parser(
        "pose",
        help="Read the 01.24 camera subsystem player pose cache; observational only.",
    )
    peek.add_argument("--ipc-port", type=int, default=28012)
    peek.set_defaults(func=pose)
    root = commands.add_parser(
        "actor", help="Observe the 01.24 Tower transform or control camera input angles"
    )
    root.add_argument(
        "--address",
        type=lambda x: x if x == "auto" else int(x, 0),
        default="auto",
        help="Discover the current local-player allocation, or use an explicit address with ownership checks",
    )
    root.add_argument("--ipc-port", type=int, default=28012)
    root.add_argument(
        "--physics-component",
        type=lambda x: x if x == "auto" else int(x, 0),
        help="Use auto on Linux to discover the live player component, or an explicit observed address; ownership is validated",
    )
    root.add_argument("--observe-motion", action="store_true",
                      help="Read-only moving telemetry using an explicit component and full owner; never establishes relocation readiness")
    root.add_argument("--expect-owner", type=lambda value: int(value, 0),
                      help="Full owner generation from the prior stationary component discovery")
    root.add_argument("--position", nargs=3, type=float)
    root.add_argument(
        "--allow-unverified-position",
        action="store_true",
        help="RE probes only: this transform write is overwritten by movement",
    )
    root.add_argument("--expect", nargs=3, type=float)
    root.add_argument(
        "--angles",
        nargs=2,
        type=float,
        metavar=("YAW", "PITCH"),
        help="Camera input angles in radians; positive pitch looks down",
    )
    root.add_argument("--expect-angles", nargs=2, type=float, metavar=("YAW", "PITCH"))
    root.add_argument("--output")
    root.set_defaults(func=actor)
    snap = commands.add_parser("snapshot")
    snap.add_argument("--output-dir", required=True)
    snap.add_argument("--pid", type=int)
    snap.add_argument("--ipc-port", type=int, default=28012)
    snap.add_argument("--rpcs3-log", default=str(rpcs3_runtime_log_path()))
    snap.add_argument("--start", type=lambda x: int(x, 0), default=0x10000)
    snap.add_argument("--end", type=lambda x: int(x, 0), default=0x80000000)
    snap.add_argument(
        "--include-readonly",
        action="store_true",
        help="Include protected data pages and executable pages too",
    )
    snap.set_defaults(func=snapshot)
    diff = commands.add_parser(
        "compare",
        help="First two dumps idle, last dump after movement (requires NumPy).",
    )
    diff.add_argument("snapshots", nargs="+")
    diff.add_argument("--output", required=True)
    diff.add_argument("--limit", type=float, default=100000)
    diff.add_argument("--min-change", type=float, default=0.05)
    diff.add_argument("--max-change", type=float, default=25)
    diff.add_argument("--idle-tolerance", type=float, default=0.0001)
    diff.set_defaults(func=compare)
    locate = commands.add_parser(
        "locate-pose",
        help="Find float triples matching the observed pose across dumps (NumPy).",
    )
    locate.add_argument("snapshots", nargs="+")
    locate.add_argument(
        "--field", choices=["position", "forward", "up"], default="position"
    )
    locate.add_argument("--tolerance", type=float, default=0.002)
    locate.add_argument(
        "--z-offset-range",
        nargs=2,
        type=float,
        help="Match position XY and allow this Z offset, e.g. a physics capsule centre",
    )
    locate.add_argument("--output", required=True)
    locate.set_defaults(func=locate_pose)
    motion = commands.add_parser(
        "locate-motion",
        help="Find XYZ triples with the same translation as the camera, allowing a constant offset",
    )
    motion.add_argument("snapshots", nargs="+")
    motion.add_argument("--tolerance", type=float, default=0.003)
    motion.add_argument("--output", required=True)
    motion.set_defaults(func=locate_motion)


def locate_pose(args):
    import numpy as np

    roots = [Path(p) for p in args.snapshots]
    manifests = [json.loads((p / "snapshot.json").read_text()) for p in roots]
    if len({(m["uuid"], m["pid"], m["process_start_ticks"]) for m in manifests}) != 1:
        raise ValueError("snapshots must belong to the same game process")
    matches = None
    values = {}
    for root, manifest in zip(roots, manifests):
        before = np.array(manifest["pose_before"][args.field])
        after = np.array(manifest["pose_after"][args.field])
        if np.max(np.abs(before - after)) > args.tolerance:
            raise ValueError("pose changed during snapshot; take a stationary sample")
        found = set()
        for seg in manifest["segments"]:
            a = np.fromfile(root / seg["file"], dtype=">f4")
            if len(a) < 3:
                continue
            with np.errstate(invalid="ignore", over="ignore"):
                z = np.abs(a[2:] - before[2]) <= args.tolerance
                if args.z_offset_range:
                    if args.field != "position":
                        raise ValueError("Z offsets only apply to position")
                    z = (a[2:] - before[2] >= args.z_offset_range[0]) & (
                        a[2:] - before[2] <= args.z_offset_range[1]
                    )
                indices = np.flatnonzero(
                    (np.abs(a[:-2] - before[0]) <= args.tolerance)
                    & (np.abs(a[1:-1] - before[1]) <= args.tolerance)
                    & z
                )
            for index in indices:
                address = int(seg["address"] + index * 4)
                found.add(address)
                values.setdefault(address, []).append(
                    [float(v) for v in a[index : index + 3]]
                )
        matches = found if matches is None else matches & found
    result = [
        {"address": addr, "hex": f"0x{addr:08x}", "values": values[addr]}
        for addr in sorted(matches or [])
    ]
    Path(args.output).write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"candidates": len(result), "output": str(args.output)}))
    return 0


def locate_motion(args):
    import numpy as np

    if len(args.snapshots) < 2:
        raise ValueError(
            "at least two stationary samples at different positions required"
        )
    roots = [Path(p) for p in args.snapshots]
    manifests = [json.loads((p / "snapshot.json").read_text()) for p in roots]
    if len({(m["uuid"], m["pid"], m["process_start_ticks"]) for m in manifests}) != 1:
        raise ValueError("snapshots must belong to the same game process")
    poses = [m["pose_before"] for m in manifests]
    for pose, manifest in zip(poses, manifests):
        if (
            np.max(np.abs(np.array(pose["forward"]) - poses[0]["forward"]))
            > args.tolerance
        ):
            raise ValueError(
                "keep camera orientation fixed between translation samples"
            )
        if (
            np.max(
                np.abs(np.array(pose["position"]) - manifest["pose_after"]["position"])
            )
            > args.tolerance
        ):
            raise ValueError("pose changed during snapshot")
    expected = [np.array(p["position"]) - poses[0]["position"] for p in poses]
    if max(np.linalg.norm(d) for d in expected) < 0.1:
        raise ValueError("samples need measurable translation")
    segments = [{s["address"]: s for s in m["segments"]} for m in manifests]
    result = []
    for addr, seg in segments[0].items():
        if any(addr not in m or m[addr]["size"] != seg["size"] for m in segments[1:]):
            continue
        with np.errstate(invalid="ignore", over="ignore"):
            arrays = [
                np.fromfile(root / m[addr]["file"], dtype=">f4").astype("float64")
                for root, m in zip(roots, segments)
            ]
            if len(arrays[0]) < 3:
                continue
            valid = np.ones(len(arrays[0]) - 2, dtype=bool)
            for values, delta in zip(arrays, expected):
                difference = values - arrays[0]
                for axis in range(3):
                    v = values[axis : len(values) - 2 + axis]
                    d = difference[axis : len(values) - 2 + axis]
                    valid &= (
                        np.isfinite(v)
                        & (np.abs(v) < 10000)
                        & (np.abs(d - delta[axis]) <= args.tolerance)
                    )
            for index in np.flatnonzero(valid):
                result.append(
                    {
                        "address": int(addr + index * 4),
                        "hex": f"0x{addr + index * 4:08x}",
                        "values": [a[index : index + 3].tolist() for a in arrays],
                        "offset_from_camera": (
                            arrays[0][index : index + 3] - poses[0]["position"]
                        ).tolist(),
                    }
                )
    Path(args.output).write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"candidates": len(result), "output": str(args.output)}))
    return 0
