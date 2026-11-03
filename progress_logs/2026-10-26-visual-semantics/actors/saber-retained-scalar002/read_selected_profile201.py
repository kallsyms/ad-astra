"""Read the exact owned CE child; no engine-cUnit or action-host assumptions.

The generic object's counter, indirection and parent-root contracts follow
equipment generic-object-pool-guard-source021. Only source-used metadata/slot
fields are fenced; unrelated global counters and opaque prefix words are logged.
"""
import struct
import time

from read_scalar002 import IncoherentRead, stable_actor

COMPONENT = 0x80CC20CE
DEFINITION = 0x808022CB
PREFIX = [COMPONENT, 1412, DEFINITION]
PHASE_TWO = 0x60BC3E2D
PROFILES = {0x8F4: 0x2EA8FB98, 0x928: 0xF3DD5BA2,
            0x95C: PHASE_TWO, 0x990: 0x528900CD}
POOL = 0x01A21CB0
ABSENT = 0xFFFFFFFF


def pointer(value, size):
    if not isinstance(value, int) or value % 4 or not 0x10000 <= value <= 0x70000000 - size:
        raise RuntimeError("generic object pointer exceeds its qualified domain")
    return value


def token_for(identity, counter, index):
    if identity & 0x40000000:
        return (0x80000000 | ((counter & 7) << 27)
                | ((identity & 0x3FFF) << 13) | index)
    return (((counter & 0xFF) << 23) | ((identity & 0x3FF) << 13) | index)


class Snapshot:
    def __init__(self, client):
        self.client = client
        self.end = time.monotonic() + 3
        self.bytes = 0
        self.critical = {}

    def read(self, method, address, retain=True, installed=False):
        aligned = address if method == "read32" else address & ~3
        if installed:
            if aligned % 4 or not 0x10000 <= aligned <= 0x80000000 - 4:
                raise RuntimeError("installed definition read exceeds its qualified domain")
        else:
            pointer(aligned, 4)
        if time.monotonic() >= self.end or self.bytes + 4 > 16384:
            raise RuntimeError("owned profile read exceeded its time/byte bound")
        self.bytes += 4
        value = self.client.read(method, address)
        key = (method, address, installed)
        if retain:
            if key in self.critical and self.critical[key] != value:
                raise IncoherentRead("owned profile field changed within its bracket")
            self.critical[key] = value
        return value

    def words(self, address, count, retain_indices=()):
        return [self.read("read32", address + 4 * i, i in retain_indices) for i in range(count)]

    def finish(self):
        for (method, address, installed), value in self.critical.items():
            if self.read(method, address, retain=False, installed=installed) != value:
                raise IncoherentRead("owned profile metadata changed before final readback")


class Objects:
    def __init__(self, snapshot, diagnostic=None):
        self.read = snapshot
        self.diagnostic = {} if diagnostic is None else diagnostic
        # Native001f8610/000be148: fixed own pool, independent of gear registry.
        self.header = snapshot.words(POOL, 16, (2, 3, 4, 6, 7, 8, 9, 12))
        self.diagnostic["pool_header"] = self.header
        h = self.header
        if h[3:5] != [24, 8192] or h[6:10] != [4, 24, ABSENT, ABSENT]:
            raise RuntimeError("generic child pool differs from its native constructor")
        pointer(h[2], h[3] * h[4])

    def object(self, token, child=False):
        if not isinstance(token, int) or not 0 <= token < ABSENT:
            raise RuntimeError("invalid generic object token")
        index = token & 8191
        slot = self.header[2] + index * 24
        # Root next-link and child parent-link are different roles. Do not
        # require unrelated refcounts/opaque slot fields to remain frozen.
        indices = (1, 2, 3) if child else (1, 2, 5)
        words = self.read.words(slot, 6, indices)
        counter = words[1]
        expected_token = token_for(self.header[12], counter & self.header[8], index)
        detail = dict(role="child" if child else "root", token=token, slot=slot,
                      slot_words=words, counter=counter, expected_token=expected_token)
        self.diagnostic.setdefault("objects", []).append(detail)
        if expected_token != token:
            raise RuntimeError("generic object full pool generation differs")
        address = pointer((slot - (words[2] & self.header[9])) & ABSENT, 32)
        prefix = self.read.words(address, 8, (0, 1, 2, 5, 7) if child else ())
        detail.update(address=address, prefix=prefix)
        if child and prefix[5] != token:
            raise RuntimeError("child prefix token differs from its own pool slot")
        return dict(token=token, address=address, counter=counter, prefix=prefix,
                    slot=slot, slot_words=words)

    def roots(self, head):
        result = {}
        while head != ABSENT:
            if head in result or len(result) >= 16:
                raise RuntimeError("owned entity root chain exceeded its cycle/length bound")
            item = self.object(head)
            result[head] = item
            head = item["slot_words"][5]
        return result


class SelectedProfileReader:
    def __init__(self, client, resolve, guard, target, handle, expected=None):
        self.client, self.resolve, self.guard, self.target = client, resolve, guard, target
        self.handle = handle
        self.actor = stable_actor(guard())
        self.expected = expected
        self.diagnostic = {}

    def read(self):
        started = time.time()
        self.diagnostic = dict(actor_identity=list(self.actor))
        actor = self.guard()
        if stable_actor(actor) != self.actor:
            raise RuntimeError("selected profile actor lifetime changed")
        content = self.target(self.client, actor["owner"], actor["definition"])
        if content["unit_handle"] != actor["unit_handle"]:
            raise RuntimeError("owned content resource generation changed")
        self.diagnostic["content"] = content
        snapshot = Snapshot(self.client)
        objects = Objects(snapshot, self.diagnostic)
        roots = objects.roots(content["unit_handle"])
        if roots[content["unit_handle"]]["address"] != content["unit"]:
            raise RuntimeError("generic root and independently bound content resource differ")
        child = objects.object(self.handle, child=True)
        prefix = child["prefix"]
        if prefix[:3] != PREFIX or prefix[7] != actor["owner"]:
            raise RuntimeError("CE child definition/type/full entity owner differs")
        parent = child["slot_words"][3]
        if parent not in roots:
            raise RuntimeError("CE child parent is outside the exact owned entity chain")
        root = roots[parent]
        if root["prefix"][0] & 2:
            raise RuntimeError("CE parent fails native active-root interface filter")
        logical = dict(actor_identity=list(self.actor), component_handle=self.handle,
                       child_counter=child["counter"], parent_root=parent, parent_counter=root["counter"])
        if self.expected is not None and logical != self.expected:
            raise RuntimeError("CE child or parent full lifetime changed")
        address = pointer(child["address"], 0x1D4)
        value_started = time.time()
        kind = snapshot.read("read8", address + 0x1D0)
        pair = snapshot.words(address + 0x180, 2, (0, 1))
        selected = None
        if kind == 2:
            if pair[0] != COMPONENT or pair[1] not in PROFILES:
                raise RuntimeError("selected CE kind2 pair is not an authored profile")
            # Installed definition references retain the qualified signed-bank
            # resolver's address range, separate from runtime object storage.
            profile = self.resolve(self.client, pair[0]) + pair[1]
            if profile % 4 or not 0x10000 <= profile <= 0x80000000 - 48:
                raise RuntimeError("installed CE profile reference exceeds its domain")
            selected = snapshot.read("read32", profile, installed=True)
            if selected != PROFILES[pair[1]]:
                raise RuntimeError("selected CE profile definition hash differs")
        first_value_end = time.time()
        snapshot.finish()
        if snapshot.read("read32", root["address"], retain=False) & 2:
            raise IncoherentRead("CE parent became inactive within its read bracket")
        value_validated = time.time()
        after = self.target(self.client, actor["owner"], actor["definition"])
        if after != content or stable_actor(self.guard()) != self.actor:
            raise IncoherentRead("owned entity/content moved or changed during CE read")
        if self.expected is None:
            self.expected = logical
        return dict(read_start_unix=value_started, read_end_unix=value_validated,
                    observation_start_unix=started, observation_end_unix=time.time(),
                    first_value_end_unix=first_value_end, logical=logical,
                    selected_kind=kind, selected_pair=pair, selected_profile_hash=selected,
                    component=child, parent=root, root_chain=list(roots),
                    pool_header=objects.header, bytes_read=snapshot.bytes)


def sample_with_selected_profile(scalar, dispatch, profile):
    from read_command_buffer078 import sample_with_dispatch
    before = profile.read()
    sample = sample_with_dispatch(scalar, dispatch)
    after = profile.read()
    keys = ("logical", "selected_kind", "selected_pair", "selected_profile_hash")
    if any(before[key] != after[key] for key in keys):
        raise IncoherentRead("selected CE profile changed across scalar observation")
    sample.update(profile_before=before, profile=after, native_clock=clock_sample(profile.client))
    return sample


def clock_sample(client):
    """Same qualified timing-trial clock; bracket only the actual tick read."""
    address = client.read("read32", 0x01AB6710)
    if address % 4 or not 0x10000 <= address <= 0x80000000 - 16:
        raise RuntimeError("native clock pointer exceeds its qualified domain")
    rate, step_word = client.read_many([("read32", address + n) for n in (4, 8)])
    step = struct.unpack(">f", struct.pack(">I", step_word))[0]
    if rate != 30 or not 0 < step <= 1:
        raise RuntimeError("native clock definition changed")
    start = time.time()
    ticks = client.read("read32", address + 12)
    end = time.time()
    if client.read("read32", 0x01AB6710) != address:
        raise IncoherentRead("native clock moved during read")
    return dict(address=address, rate=rate, step_word=step_word, ticks=ticks,
                tick_read_start_unix=start, tick_read_end_unix=end)
