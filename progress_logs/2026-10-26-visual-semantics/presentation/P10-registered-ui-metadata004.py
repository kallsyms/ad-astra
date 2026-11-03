#!/usr/bin/env python3
"""Validate only advertised UI-core metadata; no decompression or runtime access."""
import hashlib
import json
from pathlib import Path
import struct

SOURCE = Path("/tmp/d1-visual-semantics-20261026/source")
MANIFEST = SOURCE / "internal/manifest/content/ps3-51273.json"
INSTALL = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR")
BASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/P10-registered-ui004")


def exact(path, offset, size):
    with path.open("rb") as stream:
        stream.seek(offset)
        data = stream.read(size)
    assert len(data) == size
    return data


def main():
    document = json.loads(MANIFEST.read_text())
    records = [r for r in document["content"]["packages"] if r["name"].startswith("ps3_globals_0151_")]
    assert len(records) == 5
    assert not BASE.exists()
    BASE.mkdir(parents=True)
    view = BASE / "packages"
    view.mkdir()
    result = {"manifest_sha256": hashlib.sha256(MANIFEST.read_bytes()).hexdigest(),
              "policy": "Advertised registered metadata candidate, not proof of actual native runtime revision.",
              "packages": [], "named_tags": [], "root": {}}
    paths = {}
    for record in records:
        namespace = record["namespace"]
        directory = {0xd00000bb: INSTALL / "packages", 0xa0000001: INSTALL / "a0000001/packages"}[namespace]
        path = directory / record["name"]
        header = exact(path, 0, 0x140)
        assert struct.unpack_from(">H", header, 4)[0] == record["id"] == 337
        assert struct.unpack_from(">Q", header, 8)[0] == record["header_id"]
        patch = struct.unpack_from(">H", header, 0x20)[0]
        assert int(path.stem.rsplit("_", 1)[1]) == patch
        paths[patch] = path
        tables = {}
        for name, header_offset, stride in [("entries", 0xb4, 16), ("blocks", 0xd0, 32), ("named", 0xec, 68)]:
            count, offset = struct.unpack_from(">II", header, header_offset)
            body = exact(path, offset, count * stride)
            expected = header[header_offset+8:header_offset+28].hex()
            actual = hashlib.sha1(body).hexdigest()
            assert actual == expected
            tables[name] = {"count": count, "offset": offset, "sha1": actual}
        (view / path.name).symlink_to(path)
        result["packages"].append({"path": str(path), "namespace": f"{namespace:08x}",
                                   "patch": patch, "header_id": f"{record['header_id']:016x}",
                                   "header_sha256": hashlib.sha256(header).hexdigest(), "tables": tables})
    latest = max(paths)
    row = next(r for r in result["packages"] if r["patch"] == latest)
    table = row["tables"]["named"]
    data = exact(paths[latest], table["offset"], table["count"]*68)
    for index in range(table["count"]):
        entry = data[index*68:(index+1)*68]
        tag, kind = struct.unpack_from(">II", entry)
        name = entry[8:].split(b"\0", 1)[0].decode("utf-8")
        result["named_tags"].append({"tag": f"{tag:08x}", "class": f"{kind:08x}", "name": name})
    root = exact(paths[latest], row["tables"]["entries"]["offset"], 16)
    reference, type_word, info = struct.unpack(">IIQ", root)
    block, start, size = info & 0x3fff, ((info >> 14) & 0x3fff)*16, (info >> 28) & 0x3fffffff
    result["root"] = {"tag": "80aa2000", "reference": f"{reference:08x}", "type": (type_word >> 16)&255,
                      "subtype": type_word&255, "starting_block": block, "starting_offset": start, "size": size,
                      "blocks": []}
    remaining = size
    while remaining:
        raw = exact(paths[latest], row["tables"]["blocks"]["offset"]+block*32, 32)
        offset, length, patch, flags = struct.unpack(">IIHH", raw[:12])
        assert patch in paths
        body = exact(paths[patch], offset, length)
        assert hashlib.sha1(body).hexdigest() == raw[12:].hex()
        result["root"]["blocks"].append({"block": block, "source": str(paths[patch]), "offset": offset,
                                         "size": length, "flags": f"{flags:04x}", "sha1": raw[12:].hex()})
        remaining -= min(remaining, 0x40000-start)
        block += 1
        start = 0
    output = BASE / "metadata.json"
    output.write_text(json.dumps(result, indent=2)+"\n")
    print(json.dumps({"output": str(output), "sha256": hashlib.sha256(output.read_bytes()).hexdigest(),
                      "named_tags": result["named_tags"], "root": result["root"]}))


if __name__ == "__main__":
    main()
