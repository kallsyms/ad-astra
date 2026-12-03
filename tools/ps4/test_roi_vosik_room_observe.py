"""Offline controls for the Splicer's Den observer's source and lifetime joins."""

import gzip
import json
from pathlib import Path
import unittest
from unittest.mock import Mock

import roi_vosik_room_observe as observer


class RoomObservationTest(unittest.TestCase):
    def test_exact_room_instances_and_volume_keys_match_installed_export(self):
        logs = observer.DEFAULT_CONTRACT.parent
        with gzip.open(logs / 'roi-raid-vosik-device-targets.json.gz', 'rt') as stream:
            devices = {row['index']: row for row in json.load(stream)['controllers']}
        with gzip.open(logs / 'roi-raid-vosik-travel-volumes.json.gz', 'rt') as stream:
            volumes = {row['key']: row for row in json.load(stream)['volumes']}
        for index, (lock, light, volume) in enumerate(observer.ROOMS):
            with self.subTest(room=index):
                actual_lock = devices[58 + 3 * index]
                actual_light = devices[59 + 3 * index]
                self.assertEqual(actual_lock['placement_identity'], f'{lock:016x}')
                self.assertEqual(actual_lock['target_placements'][0]['template'], '817a470f')
                self.assertEqual(actual_light['placement_identity'], f'{light:016x}')
                self.assertEqual(volumes[f'9d51e118:58:{volume}']['name'],
                                 f'promise_safe_house[{index}].tv_safe_house')

    def test_mutually_different_full_owner_handles_do_not_join(self):
        lock = observer.ROOMS[0][0]
        memory = Mock()
        components = {(lock, observer.LOCK_DEVICE): [(8, 12, 0x14FA0020)],
                      (lock, observer.LOCK_DAMAGE): [(16, 15, 0x14FB0020)]}
        row = observer.room_sample(memory, {}, components, 0)
        self.assertEqual(row['status'], 'different-lock-lifetimes')
        self.assertNotIn('damage', row)
        self.assertNotIn('device', row)
        self.assertEqual(memory.mock_calls, [])

    def test_native_device_requires_a_stable_full_component(self):
        memory = Mock()
        address, handle, owner = 0x200818000, 0x14fa0020, 0x40fa0030
        memory.resolve.return_value = address
        memory.u32.return_value = owner
        memory.read.side_effect = [(0.25, 1.0), (3, 2), (0.25, 1.0), (3, 2)]
        self.assertEqual(observer.device_values(memory, (address, handle, owner)),
                         dict(entity='40fa0030', component='14fa0020', current=0.25,
                              target=1.0, applied_revision=3, immediate_revision=2))
        memory.read.side_effect = [(0.25, 1.0), (3, 2), (0.5, 1.0), (3, 2)]
        with self.assertRaisesRegex(ValueError, 'changed'):
            observer.device_values(memory, (address, handle, owner))
        memory.resolve.return_value = address + 16
        memory.read.side_effect = [(0.25, 1.0), (3, 2)]
        with self.assertRaisesRegex(ValueError, 'changed'):
            observer.device_values(memory, (address, handle, owner))

    def test_protection_requires_the_actual_live_owned_attachment(self):
        guardian = 0x40fa0030
        effect, address = 0x141a0025, 0x200918000
        memory = Mock()
        memory.resolve.return_value = address
        memory.u32.return_value = guardian
        player = {'owner': guardian}
        components = {(guardian, observer.INVINCIBILITY): [(address, effect, guardian)]}
        protection = observer.guardian_sample(memory, {}, components, player)
        self.assertEqual(protection['attachment_components'], ['141a0025'])
        self.assertIsNone(protection['damage_flags'])
        memory.resolve.side_effect = ValueError('retired effect')
        stale = observer.guardian_sample(memory, {}, components, player)
        self.assertEqual(stale['attachment_components'], [])
        self.assertEqual(stale['attachment_status'], 'transient')


if __name__ == '__main__':
    unittest.main()
