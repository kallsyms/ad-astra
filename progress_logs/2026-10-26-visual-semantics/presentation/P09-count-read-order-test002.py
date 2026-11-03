#!/usr/bin/env python3
"""Narrow late-read ordering regression; mocked memory is not a live-owner proof."""
import contextlib
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

BASE = Path(__file__).parent
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
RESOURCE, SENSOR, PLAYER = 0x61001000, 0x61002000, 0x60010000
ENTRY = dict(key='25211add',variant=32,index=0,resource_handle=1,
             resource_address=RESOURCE,sensor_address=SENSOR)
HARDWARE = 4
HARDWARE_SHA = hashlib.sha256(HARDWARE.to_bytes(8,'big')).hexdigest()
LIFETIME = dict(process=(123,456),uuid=UUID,owner=0x1234)

class Memory:
    def __init__(self, mutation):
        self.mutation, self.f32_reads = mutation, 0
        self.words = {
          0x01896d50:0x100000,0x100000:0x120000,
          0x120010:0x61000000,0x120030:0x1000,0x120034:0,
          RESOURCE:0x80d5e2b8,RESOURCE+4:1124,RESOURCE+8:0x80802993,
          RESOURCE+0x104:2,SENSOR:0x25211add,SENSOR+4:32<<24,SENSOR+12:0x80802a1b,
          0x01a1d714:0x30000000,0x01a1d728:PLAYER,0x01a1d72c:0x1b0,
          PLAYER+4:0,PLAYER+8:HARDWARE,PLAYER+0x18:0x2000000021f35ec8,
          PLAYER+0x4c:0,0x01a1dec0:77,0x01ab6710:0x02000000,
          0x0200000c:40,0x0189b33c:20<<16,
          RESOURCE+0x110:1,RESOURCE+0x13c:1,RESOURCE+0x3d0:1,
          RESOURCE+0x400:1,RESOURCE+0x404:1,RESOURCE+0x3d4:1,
        }
        for index in range(20):self.words[0x30000008+index*4]=0x1234 if index==0 else 0xffffffff
    def read(self, kind, address):return self.words.get(address,0)
    def read_many(self, requests):
        values=[self.read(kind,address) for kind,address in requests]
        if requests and requests[-1][1]==RESOURCE+0x3d4:
            self.f32_reads+=1
            if self.f32_reads==2:
                if self.mutation=='resource_link':self.words[RESOURCE+0x104]=3
                if self.mutation=='registry':self.words[0x01a1dec0]=78
                if self.mutation=='clock_root':self.words[0x01ab6710]=0x02001000
        return values

def run_reader(filename, mutation, output):
    memory=Memory(mutation)
    mocks={
      'rpcs3ctl':dict(PineClient=lambda port:memory),
      'rpcs3_assist_probe':dict(process_identity=lambda pid:(pid,456)),
      'rpcs3_memory':dict(relocation_lifetime=lambda client,expected=None:(LIFETIME,0x60000200),
                           actor_snapshot=lambda client,address:dict(address=address)),
      'rpcs3_sensor_catalog':dict(catalog=lambda client:dict(sensors=[ENTRY],activity_registry=77)),
      'rpcs3_transition_state':dict(verify_peer=lambda port,pid:None),
    }
    modules={}
    for name, attributes in mocks.items():
        module=types.ModuleType(name);module.__dict__.update(attributes);modules[name]=module
    argv=['reader','--pid','123','--character','2000000021f35ec8',
          '--hardware-sha256',HARDWARE_SHA,'--group','0','--output',str(output)]
    with patch.dict(sys.modules,modules),patch.object(sys,'argv',argv):
        spec=importlib.util.spec_from_file_location('actual_count_reader',BASE/filename)
        module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
        module.main()

class ReadOrder(unittest.TestCase):
    def test_current_exact_late_mutations_refuse_and_unchanged_passes(self):
        with tempfile.TemporaryDirectory() as tmp:
            output=Path(tmp)/'positive.json'
            run_reader('P09-count-read-native002.py',None,output)
            row=json.loads(output.read_text())
            self.assertEqual(row['native_f32']['objective_count_signed'],1)
            self.assertEqual(row['timing_after']['completed_buffer_sequence'],20)
            for mutation in ['resource_link','registry','clock_root']:
                with self.subTest(mutation=mutation):
                    target=Path(tmp)/(mutation+'.json')
                    with self.assertRaises(RuntimeError):run_reader('P09-count-read-native002.py',mutation,target)
                    self.assertFalse(target.exists())
                    # Confirm these exact late mutations reproduce the old gap.
                    run_reader('P09-count-read-native001.py',mutation,target)
                    self.assertTrue(target.exists())

if __name__=='__main__':unittest.main()
