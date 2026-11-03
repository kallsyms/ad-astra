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
def entity_interface_exports(blob, guid):
    """Resolve every native interface export in an entity definition.

    This GUID hash table is separate from the component's serialized views
    and superclass chain. Native 00284e28 resolves its bucket; 002049e0 selects
    the first 28-byte export, and enumeration continues over the encoded count.
    Several components can export the same interface, including default no-op
    implementations. An export alone does not establish a sensed property.
    """
    if package.word(blob, 0) != len(blob) or package.word(blob, 8) != 0x80800906:
        raise ValueError("unsupported entity interface root")
    if not isinstance(guid, int) or not 0 <= guid <= 0xffffffff:
        raise ValueError("interface GUID must be a 32-bit integer")
    descriptor = 0x28
    seed, capacity, hash_relative, _, exports_relative, export_count = struct.unpack_from(
        ">6I", blob, descriptor)
    if not capacity or capacity & (capacity - 1) or capacity > 65536:
        raise ValueError("invalid entity interface hash capacity")
    hash_start = descriptor + hash_relative + 0x18
    export_start = descriptor + exports_relative + 0x20
    if (hash_start < descriptor or hash_start + capacity * 8 > len(blob)
            or export_start < descriptor or export_start + export_count * 28 > len(blob)):
        raise ValueError("entity interface table outside resource")
    value = ((guid ^ seed) + (guid << 4)) & 0xffffffff
    value ^= value >> 10
    value = (value + (value << 7)) & 0xffffffff
    value ^= value >> 13
    bucket = value & (capacity - 1)
    for _ in range(capacity):
        found, packed = struct.unpack_from(">2I", blob, hash_start + bucket * 8)
        if found == guid:
            first, count = packed >> 16, packed & 0x7fff
            if first >= 0x8000 or not count or first + count > export_count:
                raise ValueError("entity interface export range outside table")
            result = []
            for index in range(first, first + count):
                offset = export_start + index * 28
                values = struct.unpack_from(">7I", blob, offset)
                result.append(dict(
                    guid=f"{guid:08x}", hash_bucket=bucket, export_index=index,
                    offset=offset, unknown_00=values[0], runtime_offset=values[1],
                    unknown_08=values[2], native_class_reference=f"{values[3]:08x}",
                    component_resource=f"{values[4]:08x}", definition_view_offset=values[5],
                    interface_metadata=f"{values[6]:08x}"))
            return result
        if not packed & 0x8000:
            return []
        bucket = (bucket + 1) & (capacity - 1)
    raise ValueError("entity interface hash probe did not terminate")
p=Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/equipment-configured-pattern5-001/bound-entity/80a6a014_ref-80800734_type-10_subtype-00.bin")
b=p.read_bytes()
assert len(b)==13572 and hashlib.sha256(b).hexdigest()=="e9e0e7feff9e73c1b64036c83771a932451368b333668aa3ca2e254289ad464c"
out={"entity":"80a6a014","sha256":hashlib.sha256(b).hexdigest(),"components":[f"{word(b,a):08x}" for a in array(b,16,0x80800715,12)],"interface_exports":{f"{g:08x}":entity_interface_exports(b,g) for g in [0x19298a0a,0xfafb2ebe]},"scope":"Exact configured exports only; no live activation or final damage effect."}
print(json.dumps(out,indent=2))
