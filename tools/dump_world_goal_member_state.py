#!/usr/bin/env python3
"""Read one world-controller goal-member scheduler state through PINE.

This is a read-only runtime diagnostic for the v1.24 client.  The manager
pointer and per-member stride come from the accessors around 0x00340250 and
0x00340c08.  It deliberately reports a partial status interpretation: the
final status-3 branch also depends on a resolved object's mode, which this
small snapshot does not chase.
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))

from rpcs3ctl import DEFAULT_IPC_PORT, PineClient  # noqa: E402


GOAL_MEMBER_MANAGER_SLOT = 0x01ABC8B0
GOAL_MEMBER_STRIDE = 0x6368
GLOBAL_JOIN_SINGLETON = 0x01A1D670


def signed32(value: int) -> int:
    return value - 0x1_0000_0000 if value & 0x8000_0000 else value


def partial_status(snapshot: dict[str, int]) -> tuple[str, str]:
    if snapshot["manager_ready"] == 0 or snapshot["field_88_signed"] == -1:
        return "5", "manager is not ready or member selector is -1"

    selector = snapshot["field_88_signed"]
    if selector == 0 and snapshot["global_join_gate_04"] == 0:
        return "5", "selector 0 is disabled by the global join gate"
    if selector in (1, 2) and snapshot["global_join_gate_05"] == 0:
        return "5", "selector 1/2 is disabled by the global join gate"

    if snapshot["flags_a8"] & 0x07 == 0:
        return "0", "member activation bits a8[0:2] are clear"
    if snapshot["flags_a9"] & 0x05:
        return "1", "member flag a9 bit 0 or 2 is set"
    if snapshot["flags_a9"] & 0x02:
        return "2", "member flag a9 bit 1 is set"
    return "0-or-3", "final result depends on the resolved member object's mode"


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--member", type=lambda value: int(value, 0), default=2)
    parser.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    parser.add_argument("--json", action="store_true", help="Emit JSON only.")
    args = parser.parse_args()
    if not 0 <= args.member < 23:
        parser.error("member must be in the v1.24 range 0..22")

    client = PineClient(args.port)
    manager = client.read("read32", GOAL_MEMBER_MANAGER_SLOT)
    if manager == 0:
        raise SystemExit(f"goal-member manager slot 0x{GOAL_MEMBER_MANAGER_SLOT:08x} is null")

    slot = manager + args.member * GOAL_MEMBER_STRIDE
    global_join_state = client.read("read64", GLOBAL_JOIN_SINGLETON + 8)
    snapshot = {
        "member": args.member,
        "manager": manager,
        "slot": slot,
        "manager_ready": client.read("read8", manager + 0x80),
        "field_88": client.read("read32", slot + 0x88),
        "field_8c": client.read("read32", slot + 0x8C),
        "field_90": client.read("read8", slot + 0x90),
        "flags_a8": client.read("read8", slot + 0xA8),
        "flags_a9": client.read("read8", slot + 0xA9),
        "global_join_state": global_join_state,
        "global_join_gate_04": client.read("read8", global_join_state + 4) if global_join_state else 0,
        "global_join_gate_05": client.read("read8", global_join_state + 5) if global_join_state else 0,
    }
    snapshot["field_88_signed"] = signed32(snapshot["field_88"])
    status, reason = partial_status(snapshot)
    snapshot["partial_status"] = status
    snapshot["partial_status_reason"] = reason

    if args.json:
        print(json.dumps(snapshot, sort_keys=True))
        return 0

    print(
        f"member={args.member} manager=0x{manager:08x} slot=0x{slot:08x} "
        f"manager_ready={snapshot['manager_ready']}"
    )
    print(
        f"+0x88=0x{snapshot['field_88']:08x} ({snapshot['field_88_signed']}) "
        f"+0x8c=0x{snapshot['field_8c']:08x} +0x90=0x{snapshot['field_90']:02x}"
    )
    print(
        f"+0xa8=0x{snapshot['flags_a8']:02x} +0xa9=0x{snapshot['flags_a9']:02x} "
        f"global_join_state=0x{global_join_state:08x} "
        f"gates=0x{snapshot['global_join_gate_04']:02x}/0x{snapshot['global_join_gate_05']:02x}"
    )
    print(f"partial_status={status} reason={reason}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
