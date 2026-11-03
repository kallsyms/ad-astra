#!/usr/bin/env python3
"""Read one currently bound F2 actor; no guest calls, writes, or death inference."""
import argparse,json,math,struct,sys,time
sys.path.insert(0,"/run/tools")
from rpcs3ctl import PineClient,read_pid
from rpcs3_transition_state import verify_peer
from rpcs3_sensor_catalog import catalog
p=argparse.ArgumentParser();p.add_argument("--registry",required=True,type=lambda s:int(s,16));p.add_argument("--index",required=True,type=int);p.add_argument("--output",required=True)
a=p.parse_args();pid=read_pid();verify_peer(28012,pid);c=PineClient(28012)
if c.query_string("uuid")!="PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a":raise RuntimeError("wrong executable UUID")
def words(addr,count):return c.read_many([("read32",addr+4*i) for i in range(count)])
def u(addr):return c.read("read32",addr)
x=catalog(c)
entries=[e for e in x["sensors"] if int(e["key"],16)==a.registry and e["variant"]==2 and e["index"]==a.index]
if len(entries)!=1:raise RuntimeError("expected exact one loaded F2 controller")
e=entries[0]
if e["auth_schema"]!="80800868" or e["sense_schema"]!="808005d9" or e["initial_pending"]:raise RuntimeError("wrong schemas or pending initial authority")
r,s=e["resource_address"],e["sensor_address"]
identity=words(s,4);expected=[a.registry,0x02000000|a.index,0x808005d9,0x80800868]
if identity!=expected:raise RuntimeError("wrong live sensor identity")
header=words(r,3);sensor_handle=u(r+0x104);activity=u(s+0x3c);handle=u(r+0x174)
result={"sample_unix":time.time(),"pid":pid,"sensor":e,"resource_header_words":header,"bound_actor_handle":f"{handle:08x}","bound":handle!=0xffffffff,"native_bound_handle_source":"00255a18 controller+0x174","raw_controller_byte_14c":c.read("read8",r+0x14c),"retirement_is_death":False,"safe_player_landing":False}
guards=[]
if handle!=0xffffffff:
    actors,stride=words(0x01a1e168,2);entities,entity_stride=words(0x01a1d9e8,2)
    if stride!=0x28e0 or entity_stride!=0xc0 or not all(0x60000000<=v<0x68000000 for v in (actors,entities)):raise RuntimeError("unsupported actor/entity tables")
    actor=actors+(handle&8191)*stride
    controller,_,actual,owner=words(actor+0x24,4)
    if actual!=handle:raise RuntimeError("stale actor allocation")
    result.update(actor_address=actor,raw_actor_word_24=f"{controller:08x}",entity_owner=f"{owner:08x}")
    guards.append((actor+0x2c,[handle,owner]))
    if owner!=0xffffffff:
        entity=entities+(owner&8191)*entity_stride;row=words(entity,entity_stride//4)
        if row[3]!=owner:raise RuntimeError("stale entity owner")
        pos=list(struct.unpack(">3f",struct.pack(">3I",*row[36:39])))
        if not all(math.isfinite(v) and abs(v)<10000 for v in pos):raise RuntimeError("invalid actor location")
        result.update(entity_address=entity,position=pos,entity_flags_raw=f"{row[1]:08x}")
        guards.append((entity+12,[owner]))
    if words(0x01a1e168,2)!=[actors,stride] or words(0x01a1d9e8,2)!=[entities,entity_stride]:raise RuntimeError("actor/entity table lifetime changed")
for addr,values in guards:
    if words(addr,len(values))!=values:raise RuntimeError("actor/entity ownership changed during read")
if u(r+0x174)!=handle or words(s,4)!=identity or u(s+0x3c)!=activity or words(r,3)!=header or u(r+0x104)!=sensor_handle:raise RuntimeError("F2 controller lifetime changed during read")
from pathlib import Path
out=Path(a.output)
with out.open("x") as f:json.dump(result,f,indent=2);f.write("\n")
print(json.dumps(result,indent=2))
