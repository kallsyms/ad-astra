"""Observe the owned SABER unit's requested and selected controller profiles.

003b5c04 case4 selects resolve(unit+2cc)+e00, whose first word is the
entity datum used by 003c9168. Action20 writes its requested name at +e4.
003b5b90 selects the controller through unit+228/+22c. 00410704 selects
a kind2 authored profile and 00418840 copies its resource/offset pair into
controller+180/+184. No profile parameter is assigned an inferred unit/role.
"""

import struct
import time

from read_scalar002 import IncoherentRead, stable_actor


EMPTY = 0x811C9DC5
PHASE_TWO = 0x60BC3E2D
COMPONENT = 0x80CC20CE
PREFIX = [COMPONENT, 1412, 0x808022CB]
PROFILES = {0x8F4: 0x2EA8FB98, 0x928: 0xF3DD5BA2,
            0x95C: PHASE_TWO, 0x990: 0x528900CD}


def pointer(value, size, installed=False):
    lower, upper = (0x10000, 0x80000000) if installed else (0x60000000, 0x68000000)
    if not isinstance(value, int) or value % 4 or not lower <= value <= upper - size:
        raise RuntimeError("profile storage outside its source-specific address domain")
    return value


def words(client, address, count):
    values = client.read_many([("read32", address + 4 * i) for i in range(count)])
    if len(values) != count:
        raise RuntimeError("incomplete profile read")
    return values


class ProfileReader:
    def __init__(self, client, resolve, guard, target):
        self.client, self.resolve, self.guard, self.target = client, resolve, guard, target
        self.actor = stable_actor(guard())

    def locate(self):
        client = self.client
        actor = self.guard()
        if stable_actor(actor) != self.actor:
            raise RuntimeError("profile actor lifetime changed")
        target = self.target(client, actor["owner"], actor["definition"])
        if target["unit_handle"] != actor["unit_handle"]:
            raise RuntimeError("profile unit generation differs from bound actor")
        unit = pointer(target["unit"], 0x2D0)
        actor_handle = client.read("read32", unit + 0x20)
        base, stride = words(client, 0x01A1E168, 2)
        if actor_handle != actor["actor_handle"] or stride != 0x28E0:
            raise RuntimeError("unit and F2 actor resources differ")
        actor_address = pointer(base + (actor_handle & 8191) * stride, 0x34)
        if (self.resolve(client, actor_handle) != actor_address
                or words(client, actor_address + 0x2C, 2) != [actor_handle, actor["owner"]]):
            raise RuntimeError("profile actor full generation/owner changed")
        controller_handle, offset = words(client, unit + 0x228, 2)
        action_handle = client.read("read32", unit + 0x2CC)
        if (any(not 0 < handle < 0x80000000 for handle in (controller_handle, action_handle))
                or not 0 <= offset < 1 << 20):
            raise RuntimeError("profile unit references are not bounded runtime resources")
        controller = pointer(self.resolve(client, controller_handle) + offset, 0x1D4)
        subsystem = pointer(self.resolve(client, action_handle) + 0xE00, 0xE8)
        if words(client, controller, 3) != PREFIX:
            raise RuntimeError("profile controller is not the authored SABER component")
        if client.read("read32", subsystem) != actor["owner"]:
            raise RuntimeError("profile action subsystem belongs to another unit")
        return dict(actor_identity=self.actor, unit_handle=target["unit_handle"],
                    unit=unit, actor=actor_address, controller_handle=controller_handle,
                    controller_offset=offset, controller=controller,
                    action_handle=action_handle, subsystem=subsystem)

    def values(self, location):
        client = self.client
        controller, subsystem = location["controller"], location["subsystem"]
        kind = client.read("read8", controller + 0x1D0)
        pair = words(client, controller + 0x180, 2)
        selected = None
        if kind == 2:
            if pair[0] != COMPONENT or pair[1] not in PROFILES:
                raise RuntimeError("selected controller profile is not an authored kind2 row")
            profile = pointer(self.resolve(client, pair[0]) + pair[1], 48, installed=True)
            selected = client.read("read32", profile)
            if selected != PROFILES[pair[1]]:
                raise RuntimeError("selected profile definition/hash differs")
        return dict(requested_profile_hash=client.read("read32", subsystem + 0xE4),
                    selected_kind=kind, selected_pair=pair, selected_profile_hash=selected,
                    action_flags=client.read("read16", subsystem + 0xE0),
                    action_flags_e2=client.read("read8", subsystem + 0xE2))

    def read(self):
        started = time.time()
        before = self.locate()
        values = self.values(before)
        after = self.locate()
        final = self.values(after)
        keys = ("requested_profile_hash", "selected_kind", "selected_pair", "selected_profile_hash")
        if before != after or any(values[key] != final[key] for key in keys):
            raise IncoherentRead("profile storage or selection changed within its read bracket")
        return dict(read_start_unix=started, read_end_unix=time.time(),
                    addresses=before, final_action_flags=[final["action_flags"], final["action_flags_e2"]],
                    **values)


def clock_sample(client):
    """Existing rpcs3_timing_trial clock, with timestamps around the tick read."""
    address = pointer(client.read("read32", 0x01AB6710), 16, installed=True)
    rate, step_word = words(client, address + 4, 2)
    step = struct.unpack(">f", struct.pack(">I", step_word))[0]
    if rate != 30 or not 0 < step <= 1:
        raise RuntimeError("native clock definition changed")
    start = time.time()
    ticks = client.read("read32", address + 12)
    end = time.time()
    if client.read("read32", 0x01AB6710) != address:
        raise IncoherentRead("native clock storage moved during read")
    return dict(address=address, rate=rate, step_word=step_word, ticks=ticks,
                tick_read_start_unix=start, tick_read_end_unix=end)


def sample_with_profile(scalar, dispatch, profile):
    from read_command_buffer078 import sample_with_dispatch
    before = profile.read()
    sample = sample_with_dispatch(scalar, dispatch)
    after = profile.read()
    keys = ("requested_profile_hash", "selected_kind", "selected_pair", "selected_profile_hash")
    if (before["addresses"]["actor_identity"] != after["addresses"]["actor_identity"]
            or any(before[key] != after[key] for key in keys)):
        raise IncoherentRead("profile selection changed across the scalar read")
    sample.update(profile_before=before, profile=after, native_clock=clock_sample(profile.client))
    return sample
