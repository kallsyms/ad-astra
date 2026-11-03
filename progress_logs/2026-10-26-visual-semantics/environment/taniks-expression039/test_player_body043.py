"""Distinct spawned-object/body namespaces and recycled ownership controls."""
import unittest
from unittest import mock
import test_read_taniks_ui042 as UI
import test_controller042 as CONTROLLER
import player_body043 as BODY

READ = UI.module('taniks043', UI.HERE/'read_taniks_ui043.py')
CONTROL = UI.module('controller043', UI.HERE/'read_controller043.py')
PREPARE = UI.module('prepare043', UI.HERE/'prepare_binding043.py')
REQUEST = UI.module('request043', UI.HERE/'request043.py')


def adapt(memory, binding):
    for address, value in BODY.CODE.items():
        memory.put(address, value)
    memory.put(0x200644, 0x4006)
    slot = 0x60300000 + 6*24
    memory.put(slot+4, 0)
    memory.put(slot+8, (slot-0x60106000)&0xFFFFFFFF)
    memory.put(0x6010601C, binding['player_owner'])
    memory.put(0x60000000+(binding['player_owner']&8191)*0xC0+0xC, binding['player_owner'])
    return memory,binding


class PlayerBodyControls(unittest.TestCase):
    def test_distinct_object_and_body_qualify_UI_controller_bootstrap(self):
        memory,binding=adapt(*CONTROLLER.controller_fixture())
        ui=READ.sample(memory,binding,UI.LINKED,UI.HUD,UI.SOURCE040,UI.SOURCE041,{})
        controller=CONTROL.sample(memory,binding,UI.LINKED,7,0)
        prepared=PREPARE.prepare(memory,binding['player']['character_key_hex'],(975,123),binding['player_owner'],7,UI.LINKED,CONTROL)
        self.assertEqual(ui['player']['avatar'],0x4006)
        self.assertEqual(ui['player']['body_owner'],binding['player_owner'])
        self.assertEqual(prepared['binding']['target_owner'],binding['target_owner'])
        ui.update(qualified=True,completed_unix=100)
        controller.update(qualified=True,completed_unix=100,expected_revision=0)
        binding.update(process=[975,123])
        REQUEST.native_context(ui,controller,binding,dict(character_key_hex=binding['player']['character_key_hex'],process=[975,123]),101,0,True)

    def test_recycled_object_foreign_body_and_retired_entity_refuse(self):
        for address,value in [(0x60300000+6*24+4,1),(0x6010601C,0x77700003),
                              (0x60000000+2*0xC0+0xC,0x77700003)]:
            with self.subTest(address=hex(address)):
                memory,binding=adapt(*CONTROLLER.controller_fixture());memory.put(address,value)
                with self.assertRaises(RuntimeError):
                    CONTROL.sample(memory,binding,UI.LINKED,7,0)

    def test_object_body_change_during_final_read_refuses(self):
        memory,binding=adapt(*CONTROLLER.controller_fixture())
        memory.change=0x6010601C
        with self.assertRaisesRegex(RuntimeError,'changed during sample'):
            CONTROL.sample(memory,binding,UI.LINKED,7,0)

    def test_canonical_lookup_source_change_refuses(self):
        memory,binding=adapt(*CONTROLLER.controller_fixture());memory.put(0x1FB3C8,0)
        with self.assertRaisesRegex(RuntimeError,'source changed'):
            CONTROL.sample(memory,binding,UI.LINKED,7,0)

    def test_retained_042_late_target_control_still_refuses(self):
        memory,binding=adapt(*CONTROLLER.controller_fixture());original=memory.read
        def recycle(operation,address):
            value=original(operation,address)
            if address==0x0137EE68 and memory.calls[address]==2:memory.put(0x600000CC,0x24E80001)
            return value
        memory.read=recycle
        with self.assertRaisesRegex(RuntimeError,'allocation|ownership|lifetime'):
            READ.sample(memory,binding,UI.LINKED,UI.HUD,UI.SOURCE040,UI.SOURCE041,{})


if __name__=='__main__':unittest.main()
