import struct
import sys
from pathlib import Path
import unittest
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from rpcs3_mission_target import STRIDE,DEFINITION,find_target,find_targets

class MissionTargetTests(unittest.TestCase):
    def fixture(self, definitions, stale=False):
        data=bytearray(STRIDE*8192)
        for i,d in enumerate(definitions):
            for off,v in [(4,0x9c020),(12,8192+i),(0x3c,1000+i)]:
                struct.pack_into('>I',data,i*STRIDE+off,v)
            struct.pack_into('>3f',data,i*STRIDE+0x90,-580,-516,61.4)
        def words(a,n):
            if n==1:return [999 if stale else 8192+(a-0x6000000c)//STRIDE]
            i=a-1000;return [0,definitions[i]]+[0]*13+[8192+i]
        return data,words

    def test_acolyte_is_not_the_named_wizard(self):
        data,words=self.fixture([0x80cd02e7,DEFINITION])
        found=find_target(data,0x60000000,lambda h:h,words)
        self.assertEqual(found['owner'],8193)

    def test_stale_generation_and_duplicate_boss_fail_closed(self):
        for definitions,stale in [([DEFINITION],True),([DEFINITION,DEFINITION],False)]:
            data,words=self.fixture(definitions,stale)
            with self.assertRaises(RuntimeError):find_target(data,0x60000000,lambda h:h,words)

    def test_rejects_stale_table_copy_and_includes_observed_object_flag(self):
        data,words=self.fixture([0x80cd0170])
        struct.pack_into('>I',data,4,0x5c020)
        self.assertEqual(len(find_targets(data,0x60000000,lambda h:h,words)),1)
        # A copied row retains matching object/header owner but is not its slot.
        data[STRIDE:2*STRIDE]=data[:STRIDE]
        data[:STRIDE]=bytes(STRIDE)
        self.assertEqual(find_targets(data,0x60000000,lambda h:h,words),[])

    def test_unit_listing_retains_owner_generation_guards(self):
        data,words=self.fixture([0x80cd0142,0x80cd02c5])
        self.assertEqual([v['definition'] for v in find_targets(data,0x60000000,lambda h:h,words)],
                         ['80cd0142','80cd02c5'])
        data,words=self.fixture([0x80cd0142],stale=True)
        self.assertEqual(find_targets(data,0x60000000,lambda h:h,words),[])

    def test_observed_warmind_flag_keeps_identity_checks(self):
        for stale in (False, True):
            data, words = self.fixture([0x80ccb8eb], stale=stale)
            struct.pack_into('>I', data, 4, 0x9e020)
            found = find_targets(data, 0x60000000, lambda h: h, words)
            self.assertEqual(len(found), 0 if stale else 1)
        data, words = self.fixture([0x80ccb8eb])
        struct.pack_into('>I', data, 4, 0x9e030)
        self.assertEqual(find_targets(data, 0x60000000, lambda h: h, words), [])

    def test_observed_heavy_unit_flags_keep_identity_checks(self):
        observed = (
            (0x80ccb8ee, 0x9d020),
            (0x8108e476, 0x9d030),
            (0x8108e476, 0x9f020),
            (0x8108e476, 0x9f030),
        )
        for definition, flags in observed:
            for stale in (False, True):
                data, words = self.fixture([definition], stale=stale)
                struct.pack_into('>I', data, 4, flags)
                found = find_targets(data, 0x60000000, lambda h: h, words)
                self.assertEqual(len(found), 0 if stale else 1)
        data, words = self.fixture([0x80ccb8ee])
        struct.pack_into('>I', data, 4, 0x9d040)
        self.assertEqual(find_targets(data, 0x60000000, lambda h: h, words), [])
