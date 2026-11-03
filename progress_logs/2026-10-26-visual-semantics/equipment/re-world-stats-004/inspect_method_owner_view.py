from pathlib import Path
import struct,json,hashlib,types
def word(blob, offset):
    if offset < 0 or offset + 4 > len(blob):
        raise ValueError(f'word outside tag at {offset:#x}')
    return struct.unpack_from('>I', blob, offset)[0]
def array(blob, offset, element_class, stride):
    count = word(blob, offset)
    relative = word(blob, offset + 4)
    if count > 32768:
        raise ValueError('array count exceeds slot bound')
    if count == 0 and relative == 0:
        return []
    header = offset + 4 + struct.unpack('>i', struct.pack('>I', relative))[0]
    if (word(blob, header - 4) != 0x80800184 or word(blob, header) != count
            or word(blob, header + 4) != element_class
            or word(blob, header + 8) or word(blob, header + 12)):
        raise ValueError(f'invalid array header at {header:#x}')
    start = header + 16
    if start + count * stride > len(blob):
        raise ValueError('array exceeds tag')
    return [start + i * stride for i in range(count)]
package=types.SimpleNamespace(word=word,array=array)
def pointer(blob, field):
    delta = struct.unpack_from(">i", blob, field)[0]
    if not delta:
        return None
    target = field + delta
    if not 4 <= target < len(blob):
        raise ValueError("component relative pointer outside resource")
    return target
def layout(blob, native_types=None):
    if package.word(blob, 0) != len(blob):
        raise ValueError("component size mismatch")
    result = {}
    for field, role in ((4, "initial_state"), (8, "runtime"), (12, "definition")):
        offset = pointer(blob, field)
        if offset is None:
            result[role] = None
            continue
        schema = f"{package.word(blob, offset - 4):08x}"
        row = dict(offset=offset, schema=schema)
        if native_types is not None and schema in native_types:
            row["inheritance"] = [entry["schema"] for entry in
                                   package_native_types.ancestry(native_types, schema)]
            row["native_size"] = native_types[schema]["size"]
            if offset + row["native_size"] > len(blob):
                raise ValueError("component native extent outside resource")
        result[role] = row
    result["interfaces"] = [dict(offset=pointer(blob, row),
                                  schema=f"{package.word(blob, row + 4):08x}",
                                  unknown_08=package.word(blob, row + 8))
                             for row in package.array(blob, 24, 0x80800930, 12)]
    # Separate the serialized runtime views from the descriptor inheritance.
    # In particular, definition+8 names a runtime schema, not its parent class.
    return result
p=Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/source-followup-011/compiled-method-owner-qualified/80aa2c97_ref-80800861_type-10_subtype-00.bin")
b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=="ea673e6398c8b906e1c856195802ecdf4bfaf463770b782e823fd17a15ace204"
view=3416;parent=view+struct.unpack_from(">i",b,view)[0]
record={"tag":"80aa2c97","sha256":hashlib.sha256(b).hexdigest(),"layout":layout(b),"view":view,"view_words":[f"{word(b,view+i):08x}" for i in range(0,32,4)],"view_parent":parent,"view_parent_class":f"{word(b,parent-4):08x}","parent_words":{f"{parent+i:04x}":f"{word(b,parent+i):08x}" for i in range(-4,96,4)}}
print(json.dumps(record,indent=2))
