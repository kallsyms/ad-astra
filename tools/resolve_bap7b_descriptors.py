#!/usr/bin/env python3
"""Resolve live BAP 0x7b parent/child descriptor handles through PINE."""

from __future__ import annotations

from pathlib import Path
import sys


TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))

from rpcs3ctl import DEFAULT_IPC_PORT, PineClient  # noqa: E402


BAP_TABLE_PTR = 0x019068C4
SCHEMA_REGISTRY_PTR = 0x0175C1F0


def logical32(value: int) -> int:
    return value & 0xFFFFFFFF


def signed32(value: int) -> int:
    value &= 0xFFFFFFFF
    if value & 0x80000000:
        return value - 0x100000000
    return value


def rotl32(value: int, bits: int) -> int:
    value &= 0xFFFFFFFF
    return ((value << bits) | (value >> (32 - bits))) & 0xFFFFFFFF


def ppc_mask(mb: int, me: int) -> int:
    bit_numbers = range(mb, me + 1) if mb <= me else list(range(mb, 32)) + list(range(0, me + 1))
    mask = 0
    for bit in bit_numbers:
        mask |= 1 << (31 - bit)
    return mask


def schema_bucket_index(handle: int) -> int:
    shifted = logical32(signed32(handle) >> 13)
    selector = (rotl32(shifted, 14) & ppc_mask(18, 31)) | 0x3FF
    return shifted & selector


def resolve_schema_token(client: PineClient, handle: int) -> tuple[int, int, int, int]:
    if handle == 0 or handle == 0xFFFFFFFF:
        return 0, 0, 0, 0
    registry_owner = client.read("read32", SCHEMA_REGISTRY_PTR)
    registry = client.read("read32", registry_owner)
    bucket_index = schema_bucket_index(handle)
    bucket = logical32(registry + bucket_index * 0x40)
    base = client.read("read32", bucket + 0x10)
    stride = client.read("read32", bucket + 0x30)
    mask = client.read("read32", bucket + 0x34)
    schema = logical32(base + (handle & 0x1FFF) * stride)
    resolved = logical32(schema - (client.read("read32", schema + 0x08) & mask))
    token = client.read("read32", resolved + 0x04)
    return bucket_index, bucket, resolved, token


def resolve_schema_token_text(client: PineClient, handle: int) -> str:
    if handle == 0 or handle == 0xFFFFFFFF:
        return "schema=0x00000000 token=0x00000000"
    registry_owner = client.read("read32", SCHEMA_REGISTRY_PTR)
    registry = client.read("read32", registry_owner)
    bucket_index = schema_bucket_index(handle)
    bucket = logical32(registry + bucket_index * 0x40)
    try:
        base = client.read("read32", bucket + 0x10)
        stride = client.read("read32", bucket + 0x30)
        mask = client.read("read32", bucket + 0x34)
    except Exception as exc:  # noqa: BLE001 - diagnostic script
        return (
            f"bucket={bucket_index} bucket_addr=0x{bucket:08x} "
            f"bucket_read_error={exc}"
        )
    schema = logical32(base + (handle & 0x1FFF) * stride)
    try:
        schema_word_08 = client.read("read32", schema + 0x08)
        resolved = logical32(schema - (schema_word_08 & mask))
        token = client.read("read32", resolved + 0x04)
    except Exception as exc:  # noqa: BLE001 - diagnostic script
        return (
            f"bucket={bucket_index} bucket_addr=0x{bucket:08x} "
            f"base=0x{base:08x} stride=0x{stride:08x} mask=0x{mask:08x} "
            f"schema_candidate=0x{schema:08x} schema_read_error={exc}"
        )
    return (
        f"bucket={bucket_index} bucket_addr=0x{bucket:08x} "
        f"base=0x{base:08x} stride=0x{stride:08x} mask=0x{mask:08x} "
        f"schema=0x{resolved:08x} token=0x{token:08x}"
    )


def main() -> int:
    client = PineClient(DEFAULT_IPC_PORT)
    table = client.read("read32", BAP_TABLE_PTR)
    registry_owner = client.read("read32", SCHEMA_REGISTRY_PTR)
    registry = client.read("read32", registry_owner)
    print(f"table=0x{table:08x}")
    print(f"schema_registry_owner=0x{registry_owner:08x}")
    print(f"schema_registry=0x{registry:08x}")
    for parent in range(16):
        slot = table + parent * 0x40 + 0x40
        parent_type = client.read("read32", slot + 0x00)
        parent_key = client.read("read32", slot + 0x18)
        parent_state = client.read("read8", slot + 0x34)
        parent_seq = client.read("read32", slot + 0x38)
        printed_parent = False
        for child_class in range(4):
            desc = table + parent * 0x40 + child_class * 0x10 + 0x2A3C0
            offset = client.read("read32", desc + 0x00)
            stride = client.read("read32", desc + 0x04)
            handle = client.read("read32", desc + 0x0C)
            if handle == 0:
                continue
            if not printed_parent:
                print(
                    f"parent={parent:02d} slot=0x{slot:08x} "
                    f"type={parent_type} key={parent_key} "
                    f"state={parent_state} seq=0x{parent_seq:08x}"
                )
                printed_parent = True
            resolution = resolve_schema_token_text(client, handle)
            print(
                f"  class={child_class} desc=0x{desc:08x} "
                f"off=0x{offset:08x} stride=0x{stride:08x} "
                f"handle=0x{handle:08x} {resolution}"
            )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
