import unittest
from unittest.mock import Mock, patch

import roi_siege_observe as siege


class SiegeObservationTest(unittest.TestCase):
    def test_component_identities_match_installed_source(self):
        source = siege.load_contract(siege.DEFAULT_CONTRACT)['siege_binding']
        damage = source['damage']
        self.assertEqual(int(source['config'], 16), siege.CONFIG)
        self.assertEqual(int(source['damage_component'], 16), siege.DAMAGE)
        self.assertEqual(siege.COMPONENTS[siege.DAMAGE], (damage['view'], int(damage['schema'], 16)))
        self.assertEqual(len(damage['meters']), 5)
        self.assertEqual(int(source['device_component'], 16), siege.DEVICE)
        self.assertEqual(siege.COMPONENTS[siege.DEVICE],
                         (source['device_definition_view'], int(source['device_definition_schema'], 16)))

    def test_replaced_managed_binding_stops_before_reading_component(self):
        binding = (0x200004000, (3, 5))
        replaced = (0x200005000, (4, 5))
        with (patch.object(siege, 'managed_binding', return_value=replaced),
              patch.object(siege, 'observe') as damage):
            with self.assertRaisesRegex(siege.Stopped, 'allocation changed'):
                siege.rig_sample(Mock(), {}, (3, 5, binding), {})
            damage.assert_not_called()

    def test_reused_device_cannot_supply_motion_evidence(self):
        memory = Mock()
        memory.u32.return_value = 0
        memory.read.side_effect = [(712.0, 419.0, 106.0), (siege.DEVICE, *siege.COMPONENTS[siege.DEVICE])]
        memory.resolve.return_value = 0x20000A000
        binding = (0x200004000, (3, 5))
        components = {siege.DAMAGE: (0x200006000, 10, 5), siege.DEVICE: (0x200008000, 11, 5)}
        contract = siege.load_contract(siege.DEFAULT_CONTRACT)
        with (patch.object(siege, 'managed_binding', return_value=binding),
              patch.object(siege, 'object_row', return_value=0x200007000),
              patch.object(siege, 'observe'), patch.object(siege, 'device_values') as motion):
            with self.assertRaisesRegex(siege.Stopped, 'device generation'):
                siege.rig_sample(memory, contract, (3, 5, binding), components)
            motion.assert_not_called()


if __name__ == '__main__':
    unittest.main()
