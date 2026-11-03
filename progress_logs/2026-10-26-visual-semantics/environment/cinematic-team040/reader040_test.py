"""Finite source-class/owner fixtures for Team040; never open PINE."""
import importlib.util
from importlib.machinery import SourceFileLoader
from pathlib import Path
import sys
import os
import unittest
from unittest.mock import patch

BASE=Path(__file__).parents[1]
sys.path.insert(0,os.environ.get('D1_TOOLS',str(Path.cwd()/'tools')))
saved=list(sys.argv)
sys.argv=[sys.argv[0],str(Path(__file__).with_name('reader040.py'))]
spec=importlib.util.spec_from_loader('team040_base',SourceFileLoader('team040_base',str(BASE/'cinematic203-receiver016-test.py.txt')))
base=importlib.util.module_from_spec(spec)
spec.loader.exec_module(base)
sys.argv=saved
reader=base.reader
CHARACTER=0x2000000011F35EC8


def fixture(phase=2,team=1,active=False):
    memory,sensor=base.fixture()
    def resource(handle,address):
        table=0x21000000+reader.bucket(handle)*64
        data=0x30000000+reader.bucket(handle)*0x10000
        memory.put(table+0x10,data)
        memory.put(table+0x30,64)
        memory.put(table+0x34,0xFFFFFFFF)
        slot=data+(handle&0x1FFF)*64
        memory.put(slot+8,(slot-address)&0xFFFFFFFF)
    resource(0x2004,0x46000000)
    resource(0x2005,0x47000000)
    for offset,value in ((0,0x80CD0D12),(4,0x27C),(8,0x8080295E),(0x14,0x80802236),(0x1C,0x2004),(0x104,0x2005),(0x13C,0x2004),(0x140,0x180),(0x144,2)):
        memory.put(0x46000000+offset,value)
    memory.put(0x4600014C,1,1)
    memory.put(0x4600014D,1,1)
    memory.put(0x46000180,CHARACTER,8)
    for offset,value in ((0,0x4786C0E0),(4,0x0C000005),(8,0x80802C30),(12,0x808022A5)):
        memory.put(0x47000000+offset,value)
    memory.put(0x01897C44,0x01AB9D7C)
    memory.put(0x01AB9D7C,0x013E7CF0)
    memory.put(0x013E7CF0+0x98,0x01853EC8)
    memory.put(0x01853EC8,0x002FBA10)
    memory.put(0x01B294F0,0x62000000)
    memory.put(0x01A1D720,0x63000000)
    memory.put(0x01A1D728,0x60010000)
    memory.put(0x01A1D72C,0x1B0)
    memory.put(0x01A1D730,20)
    memory.put(0x63000008,0x63000100)
    memory.put(0x63000108,0x63000200)
    memory.put(0x63000200,1)
    memory.put(0x60010018,CHARACTER,8)
    memory.put(0x60010050,0x2004)
    memory.put(0x60010054,0xFFFFFFFF)
    memory.put(0x4400010C,phase)
    memory.put(0x4400011C,team&255,1)
    memory.put(0x44000114,0x811C9DC5)
    memory.put(0x44000118,255,1)
    memory.put(0x4400011A,65535,2)
    memory.put(0x44000120,1)
    memory.put(0x44000124,CHARACTER,8)
    memory.put(0x440001DC,int(active),1)
    memory.put(0x43000028,0 if active else 0xFFFFFFFF)
    f12=dict(key='4786c0e0',variant=12,index=5,auth_schema='808022a5',sense_schema='80802c30',
             initial_pending=False,update_pending=False,resource_address=0x46000000,
             sensor_address=0x47000000,resource_handle=0x2004)
    return memory,[sensor,f12]


def qualify(memory,sensors,phase=2,team=1,active=False):
    with patch.object(reader,'process_identity',return_value=(123,456)),patch.object(reader,'catalog',return_value=dict(sensors=sensors)):
        return reader.qualify(memory,(123,456),123,phase=phase,team=team,active=active)


class TeamGuards(unittest.TestCase):
    def test_all_four_expected_native_stages(self):
        for phase,team,active in ((2,1,False),(3,1,False),(2,0,True),(2,-1,True)):
            with self.subTest(phase=phase,team=team):
                memory,sensors=fixture(phase,team,active)
                value=qualify(memory,sensors,phase,team,active)
                self.assertEqual(value['owned_F12']['Team'],0)
                self.assertEqual(value['F6_Team'],team)
                self.assertEqual(value['predicate_busy'],active)
    def test_received_core_is_not_the_sensed_readiness_buffer(self):
        memory,sensors=fixture()
        memory.put(0x46000144,0xFFFFFFFF)
        memory.put(0x4600014C,0,1)
        memory.put(0x4600014D,0,1)
        self.assertEqual(qualify(memory,sensors)['owned_F12']['Team'],0)

    def test_wrong_source_owner_team_or_local_player_refused(self):
        for address,value,size in ((0x46000189,1,1),(0x46000180,CHARACTER+1,8),
            (0x46000140,0x184,4),(0x46000008,0x8080295F,4),(0x60010018,CHARACTER+1,8),
            (0x60010050,0x2002,4),(0x620000CC,0xFFFFFFFF,4),(0x63000200,0,4),
            (0x44000114,0,4),(0x44000124,CHARACTER+1,8),(0x44000120,16,4)):
            with self.subTest(address=hex(address)):
                memory,sensors=fixture()
                memory.put(address,value,size)
                with self.assertRaises(RuntimeError):qualify(memory,sensors)
    def test_late_team_or_full_authority_drift_refused(self):
        for target,value,size in ((0x46000189,1,1),(0x440001D8,1,4),(0x620000CC,0xFFFFFFFF,4)):
            memory,sensors=fixture()
            original=memory.read_many
            seen=0
            def changing(requests):
                nonlocal seen
                # Initial and final full F6 snapshots are read by the actual
                # qualifier; inject after the initial source/eligibility read.
                if len(requests)==0xD4//4 and requests[0]==('read32',0x44000108):
                    seen+=1
                    if seen==2:memory.put(target,value,size)
                return original(requests)
            memory.read_many=changing
            with self.assertRaises(RuntimeError):qualify(memory,sensors)


if __name__=='__main__':
    unittest.main(verbosity=2)
