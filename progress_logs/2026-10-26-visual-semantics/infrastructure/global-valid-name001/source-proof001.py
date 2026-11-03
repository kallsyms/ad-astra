#!/usr/bin/env python3
"""Bounded provenance for the unnamed required S01 tail Boolean."""
from dataclasses import asdict
import hashlib
import json
from pathlib import Path
import sys

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs

ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from decode_bap_schema_bits import ElfImageClient, read_fields
from elf_ppc_refs import parse_sections

original_path = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
boot_path = Path.home() / "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf"
original, boot = original_path.read_bytes(), boot_path.read_bytes()
assert hashlib.sha256(original).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
assert hashlib.sha256(boot).hexdigest() == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
sections = parse_sections(original)


def read(address, size):
    section = next(s for s in sections if s.addr <= address and address + size <= s.addr + s.size)
    offset = section.offset + address - section.addr
    raw = original[offset:offset + size]
    assert len(raw) == size and raw == boot[offset:offset + size]
    return raw


client = ElfImageClient(original_path, 0x10000)
_, root = client.schema_root_for_handle(0x80800B8F)
outer = next(f for f in read_fields(client, root) if f.object_offset == 0x60)
assert outer.nested_handle == 0x80800CC5
_, tail_root = client.schema_root_for_handle(outer.nested_handle)
field = read_fields(client, tail_root)[0]
assert field.object_offset == 0 and field.type_id == 2 and not field.has_presence
cs = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
spans = []
for role, start, stop in [
    ("constructor_zero_and_tail_bounds", 0x1D9F50, 0x1D9FA4),
    ("constructor_tail_zero_and_map_count", 0x1DA004, 0x1DA07C),
    ("selected_account_tail_getter", 0x273E04, 0x273E48),
    ("typed_tail_forwarder", 0x337540, 0x3375C0),
    ("tail_identifier_reader", 0x33762C, 0x337654),
    ("tail_active_index_reader", 0x3398C8, 0x3398FC),
    ("whole_tail_snapshot_and_local_true_fallback", 0x36EAA4, 0x36EAF4),
    ("forwarded_tail_identifier_comparison", 0x5368EC, 0x536930),
]:
    raw = read(start, stop - start)
    instructions = list(cs.disasm(raw, start))
    assert sum(i.size for i in instructions) == len(raw), role
    spans.append(dict(role=role, start=f"{start:08x}", stop_exclusive=f"{stop:08x}",
        bytes=len(raw), raw_hex=raw.hex(), sha256=hashlib.sha256(raw).hexdigest(), boot_equal=True,
        disassembly="\n".join(f"{i.address:08x}: {i.mnemonic} {i.op_str}".rstrip() for i in instructions)))
result = dict(id="global-unknown60-bounded-native-provenance001", source_id="sym_1f2371ad7d63565fab02c7ab",
    schema=dict(outer_handle="80800b8f", outer_root=f"{root:08x}", outer_field=asdict(outer),
        tail_handle="80800cc5", tail_root=f"{tail_root:08x}", required_boolean=asdict(field)),
    original_elf_sha256=hashlib.sha256(original).hexdigest(), boot_elf_sha256=hashlib.sha256(boot).hexdigest(),
    patch_manifest="progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
    spans=spans, limit="Only constructor, typed getters and immediate forwarding consumers were examined. Other indirect consumers/meaning remain unresolved; no unused or no-visible-effect conclusion.")
output = Path(__file__).with_name("native-proof001.json")
with output.open("x") as stream:
    json.dump(result, stream, indent=2)
    stream.write("\n")
print(json.dumps(dict(path=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
    spans=len(spans), bytes=sum(s["bytes"] for s in spans))))
