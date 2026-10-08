import math
import contextlib
import json
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock, patch
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_mission_aim import aim_angles, camera_assist, read_aim_target, require_object_target
from rpcs3_mission_target import UUID
import test_interaction_target


class MissionAimTests(unittest.TestCase):
    @contextlib.contextmanager
    def camera_fixture(self, mode, next_mode=None, owner_changed=False, target_error=None):
        actor = dict(address=0x60000090, position=[0, 0, 0],
                     angles_address=0x30000038, uuid=UUID,
                     camera=dict(camera_mode=mode, position=[0, -2.5, 1.65]))
        snapshots = [actor, actor]
        if next_mode is not None:
            snapshots.append(dict(actor, camera=dict(actor['camera'], camera_mode=next_mode)))
        client = Mock()
        client.status.return_value = {'status': 'running'}
        client.read.side_effect = [123, 456] if owner_changed else None
        client.read.return_value = 123
        process = Mock(returncode=0)
        process.poll.return_value = None if next_mode is not None else 0
        process.communicate.return_value = (b'', b'')
        with (
            tempfile.TemporaryDirectory() as folder,
            patch('rpcs3ctl.PineClient', return_value=client),
            patch('rpcs3_memory.actor_snapshot', side_effect=snapshots) as snapshot,
            patch('rpcs3_memory.discover_actor_address', return_value=actor['address']),
            patch('rpcs3_mission_aim.read_aim_target', return_value=(789, [10, 0, 0]),
                  side_effect=target_error),
            patch('rpcs3_mission_aim.subprocess.Popen', return_value=process) as launch,
            patch('rpcs3_mission_aim.subprocess.run') as clear,
            patch('rpcs3_mission_aim.time.sleep'),
        ):
            yield client, launch, clear, process, snapshot, Path(folder)/'writes.jsonl'

    def test_held_relic_aim_faces_from_player_root_without_starting_fire(self):
        with self.camera_fixture(0) as (client, launch, clear, _, _, evidence):
            camera_assist({'owner': 789}, 0, 0, evidence)
            writes = client.write_many.call_args.args[0]
            self.assertEqual([write[1] for write in writes], [0x30000038, 0x3000003c])
            planned = json.loads(evidence.read_text().splitlines()[0])
            self.assertEqual(planned['angles'], [0, 0])
            self.assertEqual(planned['aim_origin'], [0, 0, 0])
            launch.assert_not_called()
            clear.assert_called_once()

    def test_first_person_fire_keeps_camera_origin_and_bounded_controller_input(self):
        with self.camera_fixture(4) as (client, launch, clear, _, _, evidence):
            camera_assist({'owner': 789}, 0, .5, evidence)
            client.write_many.assert_called_once()
            planned = json.loads(evidence.read_text().splitlines()[0])
            self.assertAlmostEqual(planned['angles'][0], math.atan2(2.5, 10))
            self.assertGreater(planned['angles'][1], 0)
            self.assertEqual(launch.call_args.args[0][-4:], ['l1', 'r1', '--duration', '0.5'])
            clear.assert_called_once()

    def test_held_relic_firing_and_unknown_camera_are_rejected_before_writes(self):
        for mode, seconds in [(0, .5), (1, 0)]:
            with self.subTest(mode=mode), self.camera_fixture(mode) as fixture:
                client, launch, clear, _, _, evidence = fixture
                with self.assertRaisesRegex(RuntimeError, 'ownership changed'):
                    camera_assist({'owner': 789}, 0, seconds, evidence)
                client.write_many.assert_not_called()
                launch.assert_not_called()
                clear.assert_called_once()

    def test_relic_aim_preserves_player_target_and_actor_reader_guards(self):
        for failure in ['player', 'target', 'actor']:
            with self.subTest(failure=failure), self.camera_fixture(
                    0, owner_changed=failure == 'player',
                    target_error=RuntimeError('target retired') if failure == 'target' else None) as fixture:
                client, launch, _, _, snapshot, evidence = fixture
                if failure == 'actor':
                    initial = dict(address=0x60000090)
                    snapshot.side_effect = [initial, RuntimeError('following camera owner mismatch')]
                with self.assertRaises(RuntimeError):
                    camera_assist({'owner': 789}, 0, 0, evidence)
                client.write_many.assert_not_called()
                launch.assert_not_called()

    def test_switching_to_following_camera_stops_in_progress_fire(self):
        with self.camera_fixture(4, next_mode=0) as fixture:
            client, launch, clear, process, _, evidence = fixture
            with self.assertRaisesRegex(RuntimeError, 'ownership changed'):
                camera_assist({'owner': 789}, 0, .5, evidence)
            client.write_many.assert_called_once()
            launch.assert_called_once()
            process.terminate.assert_called_once()
            clear.assert_called_once()

    def test_foot_origin_uses_camera_height_and_downward_positive_pitch(self):
        yaw, pitch = aim_angles([0, 0, 1.65], [10, 0, 0], 1)
        self.assertAlmostEqual(yaw, 0)
        self.assertAlmostEqual(pitch, math.atan2(.65, 10))
        yaw, pitch = aim_angles([0, 0, 1.65], [0, 10, 5], 1)
        self.assertAlmostEqual(yaw, math.pi/2)
        self.assertLess(pitch, 0)

    def test_rejects_stale_or_degenerate_targets(self):
        for target in ([0, 0, 0], [100, 0, 0], [float('nan'), 0, 0], [0, 0, 10]):
            with self.subTest(target=target), self.assertRaises(ValueError):
                aim_angles([0, 0, 0], target, 0)

    def test_object_geometry_has_an_explicit_bound_without_widening_npc_aim(self):
        origin = [-631.104, 783.973, -1134.347]
        oversoul = [-531.104, 783.973, -1084.347]
        yaw, pitch = aim_angles(origin, oversoul, 0, 'object')
        self.assertAlmostEqual(yaw, 0)
        self.assertAlmostEqual(pitch, -math.atan2(50, 100))
        with self.assertRaises(ValueError):
            aim_angles(origin, oversoul, 0)
        for position in ([150, 0, 0], [float('nan'), 0, 0], [0, 0, 100]):
            with self.subTest(position=position), self.assertRaises(ValueError):
                aim_angles([0, 0, 0], position, 0, 'object')

    def test_object_mode_requires_same_controller_owner_generation_and_live_witness(self):
        memory, entry, _, position = test_interaction_target.InteractionTargetTest().fixture()
        resource, sensor = entry['resource_address'], entry['sensor_address']
        memory.words[resource+0x1f0] = 7
        memory.words[resource+0x1f4] = 0x01000000
        memory.words[0x01a1dec0] = 2
        target = dict(target_kind='object', key=entry['key'], index=entry['index'],
                      definition='80ccaf24', entity_handle='2bfb81c1', sensed_generation=7,
                      activity_registry=2, sensor_entry=entry)
        # Only the activity-registry guard is read16; the fixture stores words.
        word_read = memory.read
        memory.read = lambda kind, address: word_read('read32', address)
        self.assertEqual(read_aim_target(memory, target), (0x2bfb81c1, position))
        for field, address in [('controller', sensor), ('generation', resource+0x1f0),
                               ('entity', resource+0x2e4), ('activity', 0x01a1dec0)]:
            original = memory.words[address]
            memory.words[address] = original+1
            with self.subTest(field=field), self.assertRaises(RuntimeError):
                read_aim_target(memory, target)
            memory.words[address] = original
        memory.words[resource+0x1f4] = 0
        with self.assertRaises(RuntimeError):
            read_aim_target(memory, target)

    def test_replacement_object_cannot_silently_become_current_target(self):
        target = dict(key='f8b8a075', index=3, definition='8108e38a',
                      entity_handle='11f88042', sensed_generation=2,
                      sensed_has_live_entity=True, position=[-531, 784, -1084])
        for field, value in [('index', 2), ('definition', '8108e388'),
                             ('entity_handle', '22f88042'), ('sensed_generation', 3)]:
            observed = dict(target, **{field: value})
            with self.subTest(field=field), self.assertRaises(RuntimeError):
                require_object_target(observed, target)


if __name__ == '__main__':
    unittest.main()
