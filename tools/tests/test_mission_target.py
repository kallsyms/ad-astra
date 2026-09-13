import struct
import sys
from pathlib import Path
import unittest
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from rpcs3_mission_target import STRIDE,DEFINITION,find_target

class MissionTargetTests(unittest.TestCase):
    def fixture(self, definitions, stale=False):
        data=bytearray(STRIDE*8192)
        for i,d in enumerate(definitions):
            for off,v in [(4,0x9c020),(12,100+i),(0x3c,1000+i)]:
                struct.pack_into('>I',data,i*STRIDE+off,v)
            struct.pack_into('>3f',data,i*STRIDE+0x90,-580,-516,61.4)
        def words(a,n):
            if n==1:return [999 if stale else 100+(a-0x6000000c)//STRIDE]
            i=a-1000;return [0,definitions[i]]+[0]*13+[100+i]
        return data,words

    def test_acolyte_is_not_the_named_wizard(self):
        data,words=self.fixture([0x80cd02e7,DEFINITION])
        found=find_target(data,0x60000000,lambda h:h,words)
        self.assertEqual(found['owner'],101)

    def test_stale_generation_and_duplicate_boss_fail_closed(self):
        for definitions,stale in [([DEFINITION],True),([DEFINITION,DEFINITION],False)]:
            data,words=self.fixture(definitions,stale)
            with self.assertRaises(RuntimeError):find_target(data,0x60000000,lambda h:h,words)
