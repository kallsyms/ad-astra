"""Actual first-encounter entity has the same exact expression/UI endpoint."""
import unittest
import test_player_body043 as BASE

UI = BASE.UI
BASE.READ = UI.module('taniks044', UI.HERE/'read_taniks_ui044.py')
BASE.CONTROL = UI.module('controller044', UI.HERE/'read_controller044.py')
BASE.PREPARE = UI.module('prepare044', UI.HERE/'prepare_binding044.py')
BASE.REQUEST = UI.module('request044', UI.HERE/'request044.py')
original_adapt = BASE.adapt


def adapt(memory, binding):
    original_adapt(memory, binding)
    handle = 0x80D54778
    table = 0x150000 + UI.LINKED.pool_index(handle)*64
    data = memory.read('read32',table+0x10)
    slot = data + (handle&8191)*0x1000
    memory.put(slot+8,(slot-0x72002000)&0xFFFFFFFF)
    memory.put(0x60102004,handle)
    return memory,binding


BASE.adapt = adapt


class FirstTaniksControls(BASE.PlayerBodyControls):
    def test_other_planned_entity_refuses_in_this_exact_trial(self):
        memory,binding=adapt(*BASE.CONTROLLER.controller_fixture())
        memory.put(0x60102004,0x80D547D3)
        with self.assertRaisesRegex(RuntimeError,'target definition'):
            BASE.CONTROL.sample(memory,binding,UI.LINKED,7,0)


if __name__=='__main__':unittest.main()
