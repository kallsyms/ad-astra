"""Inspect only the authored asset identified by the guarded native F32 read."""

import hashlib
import json
import os
from pathlib import Path
import struct
import subprocess


TAG = 0x80CC3A29
DEFINITION_OFFSET = 0x464
MANIFEST = Path("/tmp/d1-visual-semantics-20261026/source/internal/manifest/content/ps3-51273.json")
INSTALL = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR")
BASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/P01-authored-mode-source005")
VIEW = Path("/tmp/d1-visual-semantics-20261026/presentation-authored-mode005")
TOOL_ROOT = Path("/home/nickgregory/d1-destination-core-20260926/tool")


def exact(path, offset, size):
    with path.open("rb") as stream:
        stream.seek(offset)
        data = stream.read(size)
    if len(data) != size:
        raise ValueError("bounded package read outside file")
    return data


def main():
    package_id, entry_index = (TAG >> 13) & 0x3FF, TAG & 0x1FFF
    records = [row for row in json.loads(MANIFEST.read_text())["content"]["packages"]
               if row["id"] == package_id]
    assert len(records) == 3
    BASE.mkdir()
    VIEW.mkdir()
    packages, paths = [], {}
    for row in records:
        assert row["namespace"] == 0xA0000001
        path = INSTALL / "a0000001/packages" / row["name"]
        header = exact(path, 0, 0x140)
        assert struct.unpack_from(">H", header, 4)[0] == package_id
        assert struct.unpack_from(">Q", header, 8)[0] == row["header_id"]
        patch = struct.unpack_from(">H", header, 0x20)[0]
        assert patch == int(path.stem.rsplit("_", 1)[1])
        tables = {}
        for name, offset, stride in [("entries", 0xB4, 16), ("blocks", 0xD0, 32)]:
            count, start = struct.unpack_from(">II", header, offset)
            assert count < 1 << 20
            data = exact(path, start, count * stride)
            assert hashlib.sha1(data).digest() == header[offset + 8:offset + 28]
            tables[name] = {"count": count, "offset": start, "sha1": hashlib.sha1(data).hexdigest()}
        (VIEW / path.name).symlink_to(path)
        paths[patch] = path
        packages.append({"path": str(path), "patch": patch, "header_id_hex": f"{row['header_id']:016x}",
                         "header_sha256": hashlib.sha256(header).hexdigest(), "tables": tables})
    latest = max(paths)
    selected = next(row for row in packages if row["patch"] == latest)
    assert entry_index < selected["tables"]["entries"]["count"]
    entry = exact(paths[latest], selected["tables"]["entries"]["offset"] + 16 * entry_index, 16)
    reference, type_word, info = struct.unpack(">IIQ", entry)
    block, start, size = info & 0x3FFF, ((info >> 14) & 0x3FFF) * 16, (info >> 28) & 0x3FFFFFFF
    assert 0 < size < 2 << 20
    remaining, verified = size, []
    while remaining:
        assert block < selected["tables"]["blocks"]["count"]
        value = exact(paths[latest], selected["tables"]["blocks"]["offset"] + block * 32, 32)
        offset, length, patch, flags = struct.unpack(">IIHH", value[:12])
        assert patch in paths, "Referenced patch outside this advertised candidate view"
        stored = exact(paths[patch], offset, length)
        assert hashlib.sha1(stored).digest() == value[12:]
        verified.append({"block": block, "patch": patch, "flags": flags,
                         "offset": offset, "size": length, "sha1": value[12:].hex()})
        remaining -= min(remaining, 0x40000 - start)
        start, block = 0, block + 1
    metadata = {"tag": f"{TAG:08x}", "package_id": package_id, "entry_index": entry_index,
                "reference": f"{reference:08x}", "type_word": f"{type_word:08x}", "size": size,
                "packages": packages, "verified_blocks": verified,
                "policy": "Manifest-selected metadata candidate; not proof of the native loaded patch revision."}
    (BASE / "metadata.json").open("x").write(json.dumps(metadata, indent=2) + "\n")
    (VIEW / "oo2core_3_win64.dll").symlink_to(TOOL_ROOT / "oo2core_3_win64.dll")
    environment = os.environ.copy()
    environment["LD_LIBRARY_PATH"] = str(TOOL_ROOT)
    command = [str(TOOL_ROOT / "target/debug/examples/tag_meta"), str(VIEW), f"{TAG:08x}",
               "-v", "d1_ttk", "-p", "ps3", "--extract-dir", str(BASE / "extract001")]
    result = subprocess.run(command, cwd=VIEW, env=environment, capture_output=True, text=True)
    (BASE / "extract001.log").open("x").write(result.stdout + result.stderr)
    assert result.returncode == 0, "Single-asset extraction failed; preserve exact log"
    outputs = list((BASE / "extract001").glob(f"{TAG:08x}_*.bin"))
    assert len(outputs) == 1
    payload = outputs[0].read_bytes()
    assert len(payload) == size
    # Native 003a67ac: definition base + signed-relative +0x58 + index*20.
    count = struct.unpack_from(">I", payload, DEFINITION_OFFSET + 0x44)[0]
    relative = struct.unpack_from(">i", payload, DEFINITION_OFFSET + 0x48)[0]
    rows_start = DEFINITION_OFFSET + relative + 0x58
    assert 0 < count <= 64 and rows_start >= 0 and rows_start + count * 20 <= len(payload)
    rows = [{"index": i, "offset": rows_start + 20 * i,
             "raw_hex": payload[rows_start + 20 * i:rows_start + 20 * (i + 1)].hex(),
             "mode_raw": payload[rows_start + 20 * i + 0x11]}
            for i in range(count)]
    receipt = {"metadata": metadata, "command": command, "cwd": str(VIEW),
               "payload": str(outputs[0]), "payload_sha256": hashlib.sha256(payload).hexdigest(),
               "definition_offset": DEFINITION_OFFSET, "rows": rows,
               "limit": "Exact known source tag/definition offset from native read; row data remains a package candidate until native readback."}
    (BASE / "receipt.json").open("x").write(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"receipt": str(BASE / "receipt.json"), "payload_sha256": receipt["payload_sha256"], "rows": rows}))


if __name__ == "__main__":
    main()
