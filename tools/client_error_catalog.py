#!/usr/bin/env python3
"""Look up D1 PS3 1.24 client errors, or rebuild the catalog from local game data.

Lookup needs no game files. Build inputs stay local; output contains names,
hashes, addresses and derived conditions, not executable or package payloads.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import struct
from pathlib import Path

from elf_ppc_refs import parse_sections

DATA = Path(__file__).resolve().parent / "data"
CATALOG = DATA / "client_errors_124.json"
RE_RULES = DATA / "client_error_re"
ELF_SHA256 = "e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206"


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
    # the extracted error codenames are ASCII and do not depend on those glyphs.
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


def error_name(text: str) -> str | None:
    match = re.search(r"(?:error code\s*:?|search(?:ing)? for\s*:?|search)\s*([a-z]+)\s*\.?$", text, re.I)
    return match.group(1).lower() if match else None


def load_conditions(families: Path = RE_RULES) -> dict[str, list[dict]]:
    """Different family files can contribute to the same code (for example a
    public-transition predicate and its upstream phase producer).
    """
    result: dict[str, list[dict]] = {}
    for path in sorted(families.glob("*.json")):
        for code, conditions in json.loads(path.read_text()).items():
            if not re.fullmatch(r"0x[0-9a-f]{3}", code) or int(code, 16) >= 0x11c:
                raise ValueError(f"invalid error code {code!r} in {path}")
            if not isinstance(conditions, list) or not conditions:
                raise ValueError(f"empty or invalid conditions for {code} in {path}")
            for condition in conditions:
                if (condition.get("confidence") not in ("proven", "inferred", "unresolved")
                        or not condition.get("meaning") or not condition.get("evidence")):
                    raise ValueError(f"invalid condition for {code} in {path}")
                result.setdefault(code, []).append(dict(condition, source=path.name))
    return result


def coverage(catalog: dict) -> dict:
    groups: dict[str, list[str]] = {k: [] for k in ("proven", "inferred", "unresolved", "unannotated")}
    for entry in catalog["errors"]:
        levels = {c.get("confidence", "unresolved") for c in entry["conditions"]}
        level = next((k for k in groups if k in levels), "unannotated")
        groups[level].append(entry["id"])
    return {"scope": "Best-supported annotation per code, not proof that every producer is traced.",
            "total": len(catalog["errors"]),
            "named": sum(e["name"] is not None for e in catalog["errors"]),
            "counts": {k: len(v) for k, v in groups.items()}, "codes": groups}


class Elf:
    def __init__(self, path: Path):
        self.data = path.read_bytes()
        self.sha256 = hashlib.sha256(self.data).hexdigest()
        if self.sha256 != ELF_SHA256:
            raise ValueError("expected the unmodified PS3 1.24 ELF; addresses are version-specific")
        self.sections = parse_sections(self.data)

    def word(self, address: int) -> int:
        for section in self.sections:
            if section.addr <= address and address + 4 <= section.addr + section.size:
                return word(self.data, section.offset + address - section.addr)
        raise ValueError(f"unmapped ELF address {address:#x}")


def extract_error_ids(elf: Elf) -> list[dict]:
    # This constructor is straight-line immediate loads/stores. Do not execute
    # the game or silently skip unknown integer instructions on other builds.
    registers: dict[int, int] = {}
    stores = {}
    for pc in range(0x356c60, 0x357e44, 4):
        inst = elf.word(pc)
        op, dest, source = inst >> 26, (inst >> 21) & 31, (inst >> 16) & 31
        immediate = inst & 0xffff
        signed = (immediate ^ 0x8000) - 0x8000
        if inst in (0x7c470c0e, 0x1040128c, 0x7c4521ce, 0x38210040):
            continue  # VMX outside the table, or stack restoration at return.
        if inst == 0x4e800020:
            break
        if op == 15:  # addis / lis
            registers[dest] = ((registers[source] if source else 0) + (signed << 16)) & 0xffffffff
        elif op in (12, 14):  # addic, addi
            registers[dest] = ((registers[source] if source else 0) + signed) & 0xffffffff
        elif op == 24:  # ori
            registers[source] = registers[dest] | immediate
        elif op == 36:  # stw
            address = (registers[source] + signed) & 0xffffffff
            if not 0x1abcac0 <= address < 0x1abcac0 + 0x11c * 8:
                raise ValueError(f"unexpected constructor store {address:#x}")
            if address in stores:
                raise ValueError("duplicate constructor store")
            stores[address] = (registers[dest], pc)
        else:
            raise ValueError(f"unsupported constructor instruction {inst:08x} at {pc:08x}")
    if len(stores) != 0x11c * 2:
        raise ValueError("incomplete error constructor")
    result = []
    for code in range(0x11c):
        address = 0x1abcac4 + code * 8
        value, pc = stores[address]
        result.append({"code": code, "id": f"0x{code:03x}", "dialog_hash": f"0x{value:08x}",
                       "initializer_pc": f"0x{pc:08x}"})
    return result


def session_mappings(elf: Elf) -> list[dict]:
    result = []
    for base, domain, secondary, startup in [
        (0x12f9d24, 0, None, True), (0x12f9d9c, 0, None, False),
        (0x12f9e14, 1, 0, None), (0x12f9e8c, 1, 1, None),
    ]:
        for i in range(30):
            result.append({"code": elf.word(base + i * 4), "source": "activity_slot_state",
                           "state": i + 9, "domain": domain, "secondary": secondary,
                           "startup": startup, "table_va": f"0x{base:08x}"})
    for base, domain, secondary in [(0x12f9ca0, 0, None), (0x12f9ccc, 1, 0), (0x12f9cf8, 1, 1)]:
        for i in range(11):
            result.append({"code": elf.word(base + i * 4), "source": "session_reason",
                           "reason": i, "domain": domain, "secondary": secondary,
                           "table_va": f"0x{base:08x}"})
    return result


def build(args: argparse.Namespace) -> None:
    elf = Elf(args.elf)
    entries = extract_error_ids(elf)
    container_path = args.banks / f"{args.container}_container.bin"
    container = container_path.read_bytes()
    english_tag = word(container, 12)
    english_path = args.banks / f"{english_tag:08x}_english.bin"
    strings = decode_bank(container, english_path.read_bytes())
    dialogs = args.dialogs.read_bytes()
    count, start = table(dialogs, args.dialog_table_offset, 32)
    rows = {}
    for i in range(count):
        offset = start + i * 32
        key = word(dialogs, offset)
        if key in rows:
            raise ValueError(f"duplicate dialog ID {key:#x}")
        rows[key] = (offset, word(dialogs, offset + 12))
    conditions = load_conditions()
    mappings = session_mappings(elf)
    for entry in entries:
        dialog = rows.get(int(entry["dialog_hash"], 16))
        if dialog:
            offset, body = dialog
            text = strings.get(body)
            entry.update(dialog_offset=f"0x{offset:x}", body_hash=f"0x{body:08x}",
                         name=error_name(text) if text else None,
                         resolution="named" if text and error_name(text) else "non_codename" if text else "missing_string")
        else:
            entry.update(name=None, resolution="missing_dialog")
        entry["conditions"] = conditions.get(entry["id"], [])
        entry["state_mappings"] = [{k: v for k, v in m.items() if k != "code"}
                                   for m in mappings if m["code"] == entry["code"]]
        entry["default_predicates"] = [i for i in range(38) if elf.word(0x12f9c08 + i * 4) == entry["code"]]
    payload = {
        "version": "Destiny PS3 NPUB31202 1.24", "elf_sha256": elf.sha256,
        "dialog_tag": args.dialogs.name.split("_")[0],
        "dialog_sha256": hashlib.sha256(dialogs).hexdigest(),
        "string_container": args.container, "english_tag": f"{english_tag:08x}",
        "english_sha256": hashlib.sha256(english_path.read_bytes()).hexdigest(),
        "scope": "Static numeric/name mapping and bounded predicates; UI names alone do not prove a root cause.",
        "errors": entries,
    }
    args.output.write_text(json.dumps(payload, indent=2) + "\n")
    print(f"Wrote {len(entries)} codes ({sum(e['name'] is not None for e in entries)} named) to {args.output}")


def decode_trace(text: str, catalog: dict) -> list[dict]:
    """Read custom RPCS3 D1 hit records; retain only error-hook scalar fields.

    Do not copy raw register/memory dumps into reports: they can contain peer
    keys. Repeated snapshots are left intact and retain their source line.
    """
    entries = {e["code"]: e for e in catalog["errors"]}
    result = []
    for line_number, line in enumerate(text.splitlines(), 1):
        for match in re.finditer(r"\bhit,([0-9a-fA-F]{8}),([^|\r\n]*)", line):
            pc = int(match.group(1), 16)
            if pc not in (0x355d54, 0x535ee4):
                continue
            header = match.group(2).split(",", 3)
            if len(header) != 4 or not re.fullmatch(r"[0-9a-fA-F]+", header[1]):
                continue
            fields = dict(re.findall(r"\b(r3|r4|r5)=([0-9a-fA-F]+)\b", match.group(2)))
            if "r4" not in fields:
                continue
            code = int(fields["r4"], 16) & 0xffffffff
            if code == 0xffffffff or code < 16 or code == 0x119:
                continue  # Ordinary transition/no-error sentinels.
            entry = entries.get(code, {})
            event = {"line": line_number, "pc": f"0x{pc:08x}", "code": code,
                     "lr": f"0x{int(header[1], 16):08x}",
                     "id": f"0x{code:03x}", "name": entry.get("name"),
                     "hook": "transition_request" if pc == 0x355d54 else "error_latch",
                     "conditions": entry.get("conditions", [])}
            if pc == 0x355d54 and "r3" in fields:
                event["target_stage"] = int(fields["r3"], 16) & 0xffffffff
            result.append(event)
    return result


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    lookup = sub.add_parser("lookup")
    lookup.add_argument("query", help="animal name, decimal code, or 0x-prefixed numeric code")
    lookup.add_argument("--json", action="store_true")
    lookup.add_argument("--catalog", type=Path, default=CATALOG)
    trace = sub.add_parser("trace", help="decode saved custom RPCS3 hit records without contacting the emulator")
    trace.add_argument("path", type=Path)
    trace.add_argument("--catalog", type=Path, default=CATALOG)
    report = sub.add_parser("coverage", help="report evidence strength and remaining untraced codes")
    report.add_argument("--catalog", type=Path, default=CATALOG)
    generate = sub.add_parser("build")
    generate.add_argument("--elf", type=Path, required=True)
    generate.add_argument("--banks", type=Path, required=True)
    generate.add_argument("--container", default="80aa24d6")
    generate.add_argument("--dialogs", type=Path, required=True)
    generate.add_argument("--dialog-table-offset", type=lambda v: int(v, 0), default=0x198)
    generate.add_argument("--output", type=Path, default=CATALOG)
    args = parser.parse_args()
    if args.command == "build":
        build(args)
        return
    catalog = json.loads(args.catalog.read_text())
    if args.command == "coverage":
        print(json.dumps(coverage(catalog), indent=2))
        return
    if args.command == "trace":
        for event in decode_trace(args.path.read_text(), catalog):
            print(json.dumps(event))
        return
    try:
        code = int(args.query, 0)
    except ValueError:
        code = None
    hits = [e for e in catalog["errors"] if e["code"] == code or e["name"] == args.query.lower()]
    if not hits:
        parser.exit(1, "No matching code in this version's catalog.\n")
    if args.json:
        print(json.dumps(hits, indent=2))
        return
    for entry in hits:
        print(f"{entry['id']} ({entry['code']}): {entry['name'] or entry['resolution']}")
        print(f"Dialog {entry['dialog_hash']}; initializer {entry['initializer_pc']}")
        for condition in entry["conditions"]:
            print(f"  [{condition.get('confidence', 'unrated')}] {condition['meaning']}")
            print(f"  Evidence: {condition['evidence']}")
        for mapping in entry["state_mappings"]:
            print("  " + json.dumps(mapping, sort_keys=True))
        if entry["default_predicates"]:
            print(f"  Default for 0x0035ead4 predicate(s): {entry['default_predicates']}")
        if not entry["conditions"]:
            print("  Root predicate not yet annotated; a UI name is not a diagnosis.")


if __name__ == "__main__":
    main()
