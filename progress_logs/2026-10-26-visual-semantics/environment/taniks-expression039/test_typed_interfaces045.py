"""GUID keys and independently materialized component resource handles."""
import unittest
import test_first_taniks044 as BASE

UI = BASE.UI
BASE.BASE.READ = UI.module('taniks045', UI.HERE/'read_taniks_ui045.py')
original_adapt = BASE.adapt


def adapt(memory, binding):
    original_adapt(memory, binding)
    memory.put(0x01179D38, 0x9FB9B3CC)
    memory.put(0x010D09B4, 0x3FD3A9FC)
    # Authored GUID hash keys; runtime class IDs remain separately checked.
    for table, guid, type_id in [(0x7200201C, 0x3FD3A9FC, 0x1234),
                                  (0x7200301C, 0x9FB9B3CC, 0x5678)]:
        memory.put(table+0x98,guid)
        memory.put(table+0x120+0xC,type_id)
    runtime_table=0x150000+2*64
    memory.put(runtime_table+0x34,0xFFFFFFFF)
    for handle, component in [(0x4007,0x60103100),(0x4008,0x60102100)]:
        slot=0x60100000+(handle&8191)*0x1000
        memory.put(slot+8,(slot-component)&0xFFFFFFFF)
        memory.put(component+0x14,handle)
    return memory,binding


BASE.BASE.adapt=adapt


class TypedInterfaceControls(BASE.FirstTaniksControls):
    def test_self_resource_references_and_containing_group_references_both_resolve_exact_receiver(self):
        memory, binding = adapt(*BASE.BASE.CONTROLLER.controller_fixture())
        memory.words(0x60102100 + 0x188, [0x4007, 0, 0, 26])
        memory.words(0x60102100 + 0x68 + 12, [0x4008, 0])
        memory.words(0x160000, [0x4008, 0x68])
        result = BASE.BASE.READ.sample(memory, binding, UI.LINKED, UI.HUD,
                                       UI.SOURCE040, UI.SOURCE041, {})
        self.assertTrue(result["qualified"])

    def test_foreign_getter_and_registered_receiver_refuse(self):
        for address in (0x60102100 + 0x188, 0x60102100 + 0x68 + 12):
            memory, binding = adapt(*BASE.BASE.CONTROLLER.controller_fixture())
            memory.put(address, 0x4005)
            with self.assertRaisesRegex(ValueError, "getter|request reference"):
                BASE.BASE.READ.sample(memory, binding, UI.LINKED, UI.HUD,
                                       UI.SOURCE040, UI.SOURCE041, {})

    def test_schema_id_cannot_replace_authored_GUID(self):
        memory,binding=adapt(*BASE.BASE.CONTROLLER.controller_fixture())
        memory.put(0x7200301C+0x98,0x5678)
        with self.assertRaisesRegex(ValueError,'missing or ambiguous'):
            BASE.BASE.READ.sample(memory,binding,UI.LINKED,UI.HUD,UI.SOURCE040,UI.SOURCE041,{})

    def test_component_self_handle_cannot_resolve_another_allocation(self):
        memory,binding=adapt(*BASE.BASE.CONTROLLER.controller_fixture())
        memory.put(0x60103114,0x4008)
        with self.assertRaisesRegex(ValueError,'self-handle, address or owner'):
            BASE.BASE.READ.sample(memory,binding,UI.LINKED,UI.HUD,UI.SOURCE040,UI.SOURCE041,{})


if __name__=='__main__':unittest.main()
