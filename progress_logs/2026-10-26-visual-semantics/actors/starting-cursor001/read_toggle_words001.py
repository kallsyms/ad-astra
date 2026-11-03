"""Bounded named-input words within an already qualified native actor.

The caller owns full process/controller/actor/owner guards after these reads.
No guest call, memory write, catalog scan or semantic action label is added.
"""

NAME = 0x1702F77D
INTERFACE_ROW = 41
ACTOR_STRIDE = 0x28E0


class ToggleReadRace(RuntimeError):
    def __init__(self, before, after):
        super().__init__("named-input words changed during the bounded sample")
        self.partial = {"before": before, "after": after}


def words(client, address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


def once(client, actor):
    if actor % 4 or not 0x60000000 <= actor <= 0x68000000 - ACTOR_STRIDE:
        raise RuntimeError("qualified actor allocation lies outside its source arena")
    interface = client.read("read32", actor + 0x1C)
    if interface == 0xFFFFFFFF:
        raise RuntimeError("actor interface reference is absent")
    initial = words(client, actor + 0x1E78, 7)
    retained = words(client, actor + 0x1E94, 7)
    mask = words(client, actor + 0x1E70, 2)
    for raw in (initial, retained):
        if not 0 <= raw[0] <= 6:
            raise RuntimeError("native named-input set exceeds its six-entry capacity")
    mask_value = mask[0] << 32 | mask[1]
    return dict(interface_reference=interface, initial_raw=initial, retained_raw=retained,
                initial_names=initial[1:1 + initial[0]],
                retained_names=retained[1:1 + retained[0]], mask_words=mask,
                mask_hex=f"{mask_value:016x}",
                named_input_present=NAME in retained[1:1 + retained[0]],
                interface_row41_selected=bool(mask_value & (1 << INTERFACE_ROW)))


def sample(client, actor):
    before, after = once(client, actor), once(client, actor)
    if before != after:
        raise ToggleReadRace(before, after)
    return before
