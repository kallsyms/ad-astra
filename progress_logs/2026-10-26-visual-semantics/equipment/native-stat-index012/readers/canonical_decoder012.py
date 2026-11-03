"""Use the installed approved runtime ELF as an in-memory canonical decoder view."""
import hashlib
import json
from pathlib import Path

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

RUNTIME = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
CANONICAL_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
RUNTIME_SHA = "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"


def canonical_decoder():
    manifest = json.loads(Path(__file__).with_name("runtime-patches.json").read_text())
    assert manifest["source_sha256"] == CANONICAL_SHA
    assert manifest["output_sha256"] == RUNTIME_SHA and len(manifest["patches"]) == 3
    image = ElfImageClient(RUNTIME, 0x10000)
    assert hashlib.sha256(image.data).hexdigest() == RUNTIME_SHA
    restored = bytearray(image.data)
    for patch in manifest["patches"]:
        assert patch["status"] == "applied"
        offset = int(patch["file_offset"], 0)
        old, new = bytes.fromhex(patch["old"]), bytes.fromhex(patch["new"])
        assert len(old) == len(new) and restored[offset:offset + len(new)] == new
        restored[offset:offset + len(old)] = old
    assert hashlib.sha256(restored).hexdigest() == CANONICAL_SHA
    image.data = bytes(restored)
    return NativeSchemaReader(image)
