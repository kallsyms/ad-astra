"""Decode package string banks and their shifted UTF-8 text."""

import struct


def word(data: bytes, offset: int, fmt: str = ">I") -> int:
    size = struct.calcsize(fmt)
    if offset < 0 or offset + size > len(data):
        raise ValueError(f"out-of-bounds read at {offset:#x}")
    return struct.unpack_from(fmt, data, offset)[0]


def table(data: bytes, offset: int, stride: int) -> tuple[int, int]:
    count = word(data, offset)
    start = offset + 20 + word(data, offset + 4, ">i")
    if start < 0 or start + count * stride > len(data):
        raise ValueError(f"invalid table at {offset:#x}")
    return count, start


def decode_text(data: bytes, shift: int) -> str:
    # D1 shifts the final byte of each encoded UTF-8 character.
    out = bytearray(data)
    offset = 0
    while offset < len(out):
        lead = out[offset]
        width = 1 if lead < 0xc0 else 2 if lead < 0xe0 else 3 if lead < 0xf0 else 4
        offset += width
        if offset > len(out):
            raise ValueError("truncated string character")
        out[offset - 1] = (out[offset - 1] + shift) & 255
    # Some package strings use non-UTF-8 UI glyph bytes. Preserve their place;
    # callers can still match the surrounding text.
    return out.decode("utf-8", errors="replace").rstrip("\0")


def decode_bank(container: bytes, english: bytes) -> dict[int, str]:
    count, hashes = table(container, 4, 4)
    combinations, start = table(english, 36, 8)
    if count != combinations:
        raise ValueError("string hash/combination count mismatch")
    result = {}
    for i in range(count):
        pos = start + i * 8
        parts = pos + word(english, pos, ">i")
        part_count = word(english, pos + 4)
        if parts < 0 or parts + part_count * 20 > len(english):
            raise ValueError("invalid string parts")
        chunks = []
        for j in range(part_count):
            part = parts + j * 20
            begin = part + 4 + word(english, part + 4, ">i")
            length = word(english, part + 12, ">H")
            shift = word(english, part + 16, ">H")
            if begin < 0 or begin + length > len(english):
                raise ValueError("invalid string data")
            chunks.append(decode_text(english[begin:begin + length], shift))
        result[word(container, hashes + i * 4)] = "".join(chunks)
    return result
