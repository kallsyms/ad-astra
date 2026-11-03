from copy import deepcopy
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch

import aim_fire010 as aim
from unit_reference001 import unit_identity


def target(unit=2000, handle=300):
    return dict(owner=99, entity=1000, unit=unit, unit_handle=handle, definition=0x8108E476)


class UnitReferenceCases(unittest.TestCase):
    def test_storage_addresses_are_not_generational_identity(self):
        self.assertEqual(unit_identity(target()), unit_identity(target(unit=2016)))
        for key in ('owner', 'unit_handle', 'definition'):
            changed = target()
            changed[key] += 1
            self.assertNotEqual(unit_identity(target()), unit_identity(changed))

    def observe(self, units):
        client = Mock()
        client.read.side_effect = lambda operation,address: 100 if address == 0x01ABC8AC else 32
        actor = dict(position=list(aim.FIRING_FLOOR))
        args = SimpleNamespace(pid=123,start_ticks=456,guardian=789,target_owner=99)
        with patch.object(aim,'verify_peer'), patch.object(aim,'process_identity',return_value=(123,456)), \
                patch.object(aim,'player_snapshot',return_value=(actor,789)), \
                patch.object(aim,'current_target',side_effect=units), \
                patch.object(aim,'read_aim_target',return_value=(99,[-628,762,-1134])) as read:
            result = aim.observe_owned(client,args,target())
        client.write_many.assert_not_called()
        return result,read.call_count

    def test_mixed_physical_read_is_discarded_then_fresh_bracket_qualifies(self):
        result,calls = self.observe([target(),target(unit=2016),target(unit=2016),target(unit=2016)])
        self.assertEqual(calls,2)
        self.assertEqual(result['target'],target(unit=2016))

    def test_foreign_full_handle_is_never_adopted(self):
        with self.assertRaisesRegex(RuntimeError,'allocation changed'):
            self.observe([target(),target(handle=301)])

    def test_repeated_storage_motion_is_bounded_and_never_qualifies(self):
        with self.assertRaisesRegex(RuntimeError,'moved during observation'):
            self.observe([target(),target(unit=2016),target(unit=2016),target(unit=2032)])


if __name__ == '__main__':
    unittest.main()
