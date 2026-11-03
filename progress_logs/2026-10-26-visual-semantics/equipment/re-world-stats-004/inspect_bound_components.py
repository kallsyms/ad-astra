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
r=Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/equipment-configured-pattern5-001/components")
result=[]
for tag,want in [("80aa2c93","8953d6ac76e7120f0b40aea9034e7aa3fa3d4a4460d1cb80c0ccc7b1a708f918"),("80aabd1d","bb6080715a4440fed0d023049ed4a8029011babc1800277e2b4cf5e58c4c9c39")]:
 paths=list(r.glob(tag+"_ref-80800861_*.bin"));assert len(paths)==1
 b=paths[0].read_bytes();assert hashlib.sha256(b).hexdigest()==want
 v=layout(b)
 x={"tag":tag,"bytes":len(b),"sha256":want,"views":v}
 if tag=="80aabd1d":
  runtime=v["runtime"]["offset"];field=runtime+0x80;delta=struct.unpack_from(">i",b,field)[0];target=field+delta if delta else None
  x["runtime_config_pointer"]={"field":field,"delta":delta,"target":target}
  if target is not None and 0<=target and target+0x74<=len(b):
   x["config_words"]=[f"{word(b,target+i):08x}" for i in range(0,0x74,4)]
  x["tail_words"]={f"{i:03x}":f"{word(b,i):08x}" for i in range(max(0,len(b)-0xe0),len(b)-3,4)}
 result.append(x)
print(json.dumps(result,indent=2))
