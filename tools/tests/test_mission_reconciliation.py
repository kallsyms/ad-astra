"""Mission statistics must agree with independent incidents and native bit lengths."""
import contextlib
import io
import sys
import unittest
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from analyze_mission_reconciliation import analyze, classify
from analyze_story_sensors import sensor_records
from decode_bap_schema_bits import BitReader, ElfImageClient, decode_schema
from diff_bap_capture import load_frames
ROOT=Path(__file__).resolve().parents[2]
CAPTURE=ROOT/'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
ELF=ROOT/'.d1/ps3-capture/EBOOT.1.24.elf'

class MissionReconciliation(unittest.TestCase):
    @unittest.skipUnless(CAPTURE.exists() and ELF.exists(),'requires capture and local schema ELF')
    def test_quantized_actor_sense_consumes_exact_packet(self):
        client=ElfImageClient(ELF,0x10000)
        wanted={1718:266,1719:267,1721:268,1722:269}
        for f in load_frames(CAPTURE):
            if f.conn_index!=9 or f.id!=8 or f.frame_order not in (51260,51289) or f.context not in wanted:continue
            p=f.payload
            self.assertEqual(p[9:13],b'\0\0\0\6')
            b=BitReader(p[21:])
            b.read_uint(64);b.read_uint(2)
            self.assertEqual(b.read_bit(),1)
            with contextlib.redirect_stdout(io.StringIO()):
                decode_schema(client,b,0x80800357,depth=0,max_depth=12,path='root',seen=set(),decode_arrays=True,array_show_empty=False,array_entry_limit=0)
            self.assertEqual(b.read_uint(32),wanted.pop(f.context))
            self.assertEqual(b.read_bit(),0)
            self.assertLessEqual(b.remaining(),7)
            self.assertEqual(b.read_uint(b.remaining()),0)
        self.assertEqual(wanted,{})

    def test_companion_tags_are_not_extra_kills(self):
        self.assertEqual(classify([606,1484,1893,1948,3053]),'precision_kill')
        self.assertEqual(classify([606,1484,1662,2184]),'death')
        self.assertIsNone(classify([1948,3053]))

    @unittest.skipUnless(CAPTURE.exists(),'requires hardware capture')
    def test_individual_reports_match_recorded_warmind_results(self):
        result=analyze(CAPTURE,{13,14,15,16},0,1781653960,1781654880)
        self.assertEqual(result['counts'],dict(kills=63,precision_kills=6,deaths=2))
        self.assertEqual(result['malformed_incidents'],[])

    @unittest.skipUnless(CAPTURE.exists() and ELF.exists(),'requires hardware capture and local schema ELF')
    def test_statistics_and_reward_sensor_decode_to_exact_record_lengths(self):
        client=ElfImageClient(ELF,0x10000)
        wanted={(47521,489),(51696,2658)}
        for f in load_frames(CAPTURE):
            if f.conn_index!=9 or f.id!=9 or f.payload[9:13]!=b'\0\0\0\5': continue
            for rec in sensor_records(f.payload[17:],True)['records']:
                key=(f.frame_order,rec['bits'])
                if rec['variant']!=15 or key not in wanted:continue
                reader=BitReader(bytes.fromhex(rec['payload_hex']))
                self.assertEqual(reader.read_uint(2),1)
                with contextlib.redirect_stdout(io.StringIO()):
                    decode_schema(client,reader,0x808008d0,depth=0,max_depth=15,
                                  path='root',seen=set(),decode_arrays=True,
                                  array_show_empty=False,array_entry_limit=0)
                self.assertEqual(reader.nbit,rec['bits'])
                self.assertEqual(reader.read_uint(reader.remaining()),0)
                wanted.remove(key)
        self.assertEqual(wanted,set())

if __name__=='__main__': unittest.main()
