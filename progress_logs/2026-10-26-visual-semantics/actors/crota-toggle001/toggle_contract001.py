"""Finite caller checks for the authored Crota shield-stun input only."""
from copy import deepcopy

NAME = 0x1702F77D
BIT = 1 << 41


def command(state):
    changes = state["Commands"]
    entries = changes["Entries"]
    if (not state["Enabled"] or state["Generation"] <= 0
            or state["Route"] is not None or state["Passengers"] is not None
            or changes["StartingCursor"] != 0 or len(entries) != 1
            or entries[0]["Key"]["NameHash"] != NAME
            or entries[0]["Value"] != {"Schema": 0x808007B3}
            or not isinstance(entries[0]["Key"]["Enabled"], bool)):
        raise RuntimeError("unexpected complete Crota actor command shape")
    return changes["Revision"], entries[0]["Key"]["Enabled"]


def committed(before, after, enabled):
    revision, _ = command(before)
    actual_revision, actual_enabled = command(after)
    expected = deepcopy(before)
    expected["Commands"]["Revision"] = revision + 1
    expected["Commands"]["Entries"][0]["Key"]["Enabled"] = enabled
    if after != expected or (actual_revision, actual_enabled) != (revision + 1, enabled):
        raise RuntimeError("whole committed actor differs from sole toggle plus fresh revision")


def native_pair(toggle, baseline):
    # Inactive retained tails are not set members. The initial set, interface,
    # other active names and every other evaluated mask bit remain controlled.
    if (toggle["interface_reference"] != baseline["interface_reference"]
            or toggle["initial_names"] != baseline["initial_names"]
            or [x for x in toggle["retained_names"] if x != NAME]
            != [x for x in baseline["retained_names"] if x != NAME]
            or int(toggle["mask_hex"], 16) & ~BIT != int(baseline["mask_hex"], 16) & ~BIT
            or toggle["retained_names"].count(NAME) > 1):
        raise RuntimeError("foreign interface, input name or evaluated mask bit")
    return toggle["named_input_present"], toggle["interface_row41_selected"]


def allowed(previous, expected):
    # The retained command set changes before the merged evaluator mask.
    return {(previous, previous), (expected, previous), (expected, expected)}
