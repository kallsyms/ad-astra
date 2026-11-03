"""Read one source-qualified scalar from an already owned native component.

The runtime adapter supplies the existing process/player/fixed-actor guards and
generation-aware component resolver. This module has no discovery or writes.
"""

import math
import struct
import time


COMPONENT = 0x80D580D1
DEFINITION = 0x808005A8
ENTITY = 0x80D580B7
DEFINITION_OFFSET = 184


class ActorPending(RuntimeError):
    """Same owned actor awaits ordinary native authority dispatch."""


class IncoherentRead(RuntimeError):
    """Physical component storage moved within one read bracket."""


def stable_actor(state):
    """Retain identity, not physical storage addresses or an inferred life bit."""
    keys = ("owner", "unit_handle", "definition", "actor_handle", "generation")
    values = tuple(state[key] for key in keys)
    if (state.get("retired") or state["definition"] != ENTITY
            or any(not isinstance(v, int) or not 0 < v < 0xFFFFFFFF for v in values)):
        raise RuntimeError("fixed actor identity is not ready")
    if state.get("initial_pending") or state.get("update_pending"):
        raise ActorPending("same actor awaits native authority dispatch")
    return values


class ScalarReader:
    def __init__(self, client, resolve, guard, handle, owner, monotonic=time.monotonic,
                 wall=time.time):
        if not 0 < handle < 0xFFFFFFFF or not 0 < owner < 0xFFFFFFFF:
            raise ValueError("exact component handle and enemy owner required")
        self.client = client
        self.resolve = resolve
        self.guard = guard
        self.handle = handle
        self.owner = owner
        self.monotonic = monotonic
        self.wall = wall
        self.actor = stable_actor(guard())
        if self.actor[0] != owner:
            raise RuntimeError("component owner differs from fixed actor")

    def read(self):
        sample_start = self.monotonic()
        if stable_actor(self.guard()) != self.actor:
            raise RuntimeError("fixed actor lifetime changed")
        address = self.resolve(self.client, self.handle)
        if not 0x60000000 <= address < 0x68000000 - 0x64 or address % 16:
            raise RuntimeError("scalar component outside qualified storage")
        offsets = (0, 4, 8, 0x14, 0x1C, 0x20, 0x24)
        expected = [COMPONENT, DEFINITION_OFFSET, DEFINITION, self.handle,
                    self.owner, 1, 28]
        actual = self.client.read_many([
            ("read32", address + offset) for offset in offsets])
        if actual != expected:
            raise RuntimeError("scalar component identity or authored layout changed")
        # Native setter: THIS + signed32(THIS+24) + index*20 +44 (hex).
        # The sole name is index 0; metadata 1/0x1c therefore gives THIS+60.
        cell = address + 28 + 0x44
        read_start_unix = self.wall()
        read_start_monotonic = self.monotonic()
        word = self.client.read("read32", cell)
        read_end_monotonic = self.monotonic()
        read_end_unix = self.wall()
        value = struct.unpack(">f", struct.pack(">I", word))[0]
        if not math.isfinite(value) or not -100 <= value <= 100:
            raise RuntimeError("scalar value outside the native setter bounds")
        # A new address between samples is valid moving storage. A move within
        # this bracket makes this observation incoherent and refuses it.
        if self.resolve(self.client, self.handle) != address:
            raise IncoherentRead("scalar storage moved within the read bracket")
        if (self.client.read_many([
                ("read32", address + offset) for offset in offsets]) != expected
                or stable_actor(self.guard()) != self.actor):
            raise RuntimeError("scalar component or actor identity changed during observation")
        return dict(component_handle=self.handle, component_address=address,
                    scalar_address=cell, owner=self.owner, actor_identity=self.actor,
                    word=word, value=value, sample_start_monotonic=sample_start,
                    sample_end_monotonic=self.monotonic(),
                    read_start_monotonic=read_start_monotonic,
                    read_end_monotonic=read_end_monotonic,
                    read_start_unix=read_start_unix, read_end_unix=read_end_unix)


def immediate_post_write(sample, written_unix, expected, maximum_delay=0.5):
    """Only a whole post-write read bracket qualifies the immediate value."""
    start, end = sample["read_start_unix"], sample["read_end_unix"]
    if (sample["value"] != expected or not written_unix <= start <= end
            or end - written_unix > maximum_delay):
        raise RuntimeError("no immediate qualified post-write scalar value")
    return sample
