from pathlib import Path
import sys
import unittest
from unittest.mock import Mock
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from rpcs3_memory import referenced_player_transform

class PlayerReferenceTests(unittest.TestCase):
    def test_agreeing_owner_resolves_live_table(self):
        c=Mock();c.read_many.return_value=[0x60200000,0xc0,0x62fb82e0,0x62fb82e0];c.read.return_value=0x62fb82e0
        self.assertEqual(referenced_player_transform(c,0x306e8fb0),0x60200000+0x2e0*0xc0+0x90)

    def test_rejects_disagreement_and_stale_generation(self):
        for values,table_owner in [([0x60200000,0xc0,0x62fb82e0,0x62fb82e1],0x62fb82e0),([0x60200000,0xc0,0x62fb82e0,0x62fb82e0],0x12fb82e0),([0x60200000,0xc0,0xffffffff,0xffffffff],0xffffffff)]:
            c=Mock();c.read_many.return_value=values;c.read.return_value=table_owner
            with self.assertRaises(RuntimeError):referenced_player_transform(c,0x306e8fb0)
            c.write_many.assert_not_called()
