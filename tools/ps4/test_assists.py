"""Safety regressions for the build-specific owned-player diagnostic helpers."""

import json
from pathlib import Path
import struct
import tempfile
import unittest
from unittest.mock import patch

from assist_memory import Memory
import vitality_assist as vitality
import super_assist as super_energy


class ReferenceMemory:
    """Small independent image of the measured level-one native damage layout."""

    def __init__(self):
        self.base = 0x37FD01E60
        self.player_state = dict(pid=3732702, start_ticks=37099430,
                                 body=0x65FAC421, owner=0x2FFB81D3)
        self.identity = dict(component=self.base, definition=0x80A6A128, view=0xA28,
                             schema=0x80AAC4E7, handle=0x7DFAC42C)
        self.data = bytearray(0xA00)
        for offset, value in ((0x30, 65), (0x34, 65), (0xC0, 85), (0xC4, 85)):
            struct.pack_into('<f', self.data, offset, value)
        for offset, value in ((0x2F0, 4), (0x2F8, 0x368), (0x318, 4), (0x320, 0x370),
                              (0x660, 4), (0x690, 4)):
            struct.pack_into('<Q', self.data, offset, value)
        for offset, value in ((0x65C, 0x80800184), (0x668, 0x808028DF),
                              (0x68C, 0x80800184), (0x698, 0x80802C31)):
            struct.pack_into('<I', self.data, offset, value)
        self.writes = []
        self.fail_write = None
        self.after_write = None

    def guard_player(self, expected):
        if expected != self.player_state:
            raise ValueError('owned player changed')
        return dict(self.player_state)

    def component(self, expected, player):
        self.guard_player(player)
        if expected != self.identity:
            raise ValueError('component identity changed')
        return self.base

    def read(self, address, fmt):
        return struct.unpack_from('<' + fmt, self.data, address - self.base)

    def pointer(self, address):
        return self.read(address, 'Q')[0]

    def u32(self, address):
        return self.read(address, 'I')[0]

    def write(self, address, data):
        if len(self.writes) + 1 == self.fail_write:
            self.fail_write = None
            raise OSError('injected write failure')
        offset = address - self.base
        self.writes.append((offset, data))
        self.data[offset:offset + len(data)] = data
        if self.after_write is not None:
            self.after_write(self)


class ReferenceSuperMemory(ReferenceMemory):
    """Measured Golden Gun charge, publication and native instruction image."""

    def __init__(self):
        super().__init__()
        self.base = 0x37FD17C30
        self.identity = dict(component=self.base, definition=0x80A6A0AB, view=0x1450,
                             schema=0x808023E7, handle=0x69FAC496)
        self.data = bytearray(0xC00)
        self.code = dict(super_energy.CODE)
        struct.pack_into('<I', self.data, 0x198, 1)
        struct.pack_into('<I', self.data, 0x1F8, 1)
        struct.pack_into('<f', self.data, 0x1FC, .25)
        struct.pack_into('<f', self.data, 0xBEC, .25)

    def read(self, address, fmt):
        if address in self.code:
            return (self.code[address],)
        return super().read(address, fmt)


class SuperTests(unittest.TestCase):
    def setUp(self):
        self.memory = ReferenceSuperMemory()
        self.player = dict(self.memory.player_state)
        self.identity = dict(self.memory.identity)

    def advance_recharge(self, _seconds):
        if self.memory.writes:
            return
        energy = struct.unpack_from('<f', self.memory.data, 0x1FC)[0] + .001
        struct.pack_into('<f', self.memory.data, 0x1FC, energy)
        struct.pack_into('<f', self.memory.data, 0xBEC, energy)

    def refill(self, output):
        with patch.object(super_energy.time, 'sleep', side_effect=self.advance_recharge):
            return super_energy.refill(self.memory, self.player, self.identity, output)

    def test_one_charge_write_is_journalled_and_native_readiness_is_observed(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'super.jsonl'
            def native_tick(memory):
                rows = [json.loads(line) for line in output.read_text().splitlines()]
                self.assertEqual(rows[-1]['status'], 'planned')
                # Independent native transition: clamp, publish, release the charge.
                struct.pack_into('<f', memory.data, 0x1FC, 1)
                struct.pack_into('<f', memory.data, 0xBEC, 1.00005)
                struct.pack_into('<I', memory.data, 0x1F8, 0)
            self.memory.after_write = native_tick
            result = self.refill(output)
            rows = [json.loads(line) for line in output.read_text().splitlines()]
        self.assertEqual(result['available_charges'], 1)
        self.assertEqual(rows[-1]['status'], 'native_ready')
        self.assertEqual(self.memory.writes,
                         [(0x1FC, struct.pack('<f', .9999))])

    def test_a_replaced_body_is_never_adopted_after_the_one_write(self):
        self.memory.after_write = lambda memory: memory.player_state.update(body=1)
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(ValueError, 'player changed'):
                self.refill(Path(directory) / 'super.jsonl')
        self.assertEqual(len(self.memory.writes), 1)

    def test_native_instruction_or_counter_change_refuses_writes(self):
        for mutation in ('code', 'counter', 'nan'):
            with self.subTest(mutation=mutation), tempfile.TemporaryDirectory() as directory:
                memory = ReferenceSuperMemory()
                if mutation == 'code':
                    memory.code[0x9B2604] = b'\0' * 9
                elif mutation == 'counter':
                    struct.pack_into('<I', memory.data, 0x198, 2)
                else:
                    struct.pack_into('<f', memory.data, 0xBEC, float('nan'))
                with self.assertRaises(ValueError):
                    super_energy.refill(memory, dict(memory.player_state), dict(memory.identity),
                                        Path(directory) / 'super.jsonl')
                self.assertEqual(memory.writes, [])

    def test_full_charge_and_existing_receipt_refuse_additional_writes(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'super.jsonl'
            struct.pack_into('<f', self.memory.data, 0x1FC, 1)
            super_energy.refill(self.memory, self.player, self.identity, output)
            with self.assertRaises(FileExistsError):
                super_energy.refill(self.memory, self.player, self.identity, output)
        self.assertEqual(self.memory.writes, [])

    def test_hammer_of_sol_requires_its_exact_owned_component(self):
        self.memory.player = lambda: dict(self.player)
        self.memory.identity.update(definition=0x80A7E2AC, view=0x15D0)
        self.memory.owned_components = lambda _player: [dict(self.memory.identity)]
        with self.assertRaisesRegex(ValueError, 'golden-gun'):
            super_energy.discover(self.memory)
        player, hammer = super_energy.discover(self.memory, 'hammer-of-sol')
        self.assertEqual(super_energy.inspect(self.memory, player, hammer)['energy'], .25)
        with self.assertRaisesRegex(ValueError, 'unsupported super component'):
            super_energy.inspect(self.memory, player, dict(hammer, view=0x1450))

    def test_no_native_transition_does_not_repeat_the_write(self):
        with tempfile.TemporaryDirectory() as directory:
            with patch.object(super_energy.time, 'monotonic', side_effect=[0, 6]):
                with self.assertRaisesRegex(ValueError, 'do not repeat'):
                    self.refill(Path(directory) / 'super.jsonl')
        self.assertEqual(len(self.memory.writes), 1)

    def test_active_drain_and_stalled_recharge_refuse_before_writing(self):
        for change in (0, -.001):
            with self.subTest(change=change), tempfile.TemporaryDirectory() as directory:
                def native_phase(_seconds):
                    energy = struct.unpack_from('<f', self.memory.data, 0x1FC)[0] + change
                    struct.pack_into('<f', self.memory.data, 0x1FC, energy)
                with patch.object(super_energy.time, 'sleep', side_effect=native_phase):
                    with self.assertRaisesRegex(ValueError, 'active or stalled cast refused'):
                        super_energy.refill(self.memory, self.player, self.identity,
                                            Path(directory) / 'super.jsonl')
                self.assertEqual(self.memory.writes, [])


class VitalityTests(unittest.TestCase):
    def setUp(self):
        self.memory = ReferenceMemory()
        self.player = dict(self.memory.player_state)
        self.identity = dict(self.memory.identity)

    def run_probe(self, output):
        # Independent elapsed clock: one assisted interval followed by expiry.
        with patch.object(vitality.time, 'monotonic', side_effect=[0, 2]):
            vitality.run(self.memory, self.player, self.identity, 100, 1, output)

    def test_bounded_trial_restores_original_and_journals_before_writes(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'journal.jsonl'
            def receipt_exists(memory):
                rows = [json.loads(line) for line in output.read_text().splitlines()]
                self.assertEqual(rows[-1]['status'], 'planned')
            self.memory.after_write = receipt_exists
            self.run_probe(output)
            rows = [json.loads(line) for line in output.read_text().splitlines()]
        self.assertEqual(rows[-1]['status'], 'restored')
        self.assertEqual([row['operation'] for row in rows if row['status'] == 'verified'],
                         ['scale', 'restore'])
        self.assertEqual([offset for offset, _ in self.memory.writes], [0x30, 0xC0, 0x30, 0xC0])
        self.assertEqual(vitality.inspect(self.memory, self.player, self.identity)['limits'],
                         (65, 65, 85, 85))

    def test_partial_write_is_not_retried_and_original_stats_restore(self):
        self.memory.fail_write = 2
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(OSError, 'injected'):
                self.run_probe(Path(directory) / 'journal.jsonl')
        self.assertEqual([offset for offset, _ in self.memory.writes], [0x30, 0x30, 0xC0])
        self.assertEqual(vitality.inspect(self.memory, self.player, self.identity)['limits'],
                         (65, 65, 85, 85))

    def test_respawn_after_write_does_not_write_the_new_player(self):
        def respawn(memory):
            memory.player_state['body'] += 1
        self.memory.after_write = respawn
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'journal.jsonl'
            with self.assertRaisesRegex(ValueError, 'player changed'):
                self.run_probe(output)
            rows = [json.loads(line) for line in output.read_text().splitlines()]
        self.assertEqual(len(self.memory.writes), 1)
        self.assertEqual(rows[-1]['status'], 'restore_refused')

    def test_wrong_array_schema_refuses_all_writes(self):
        struct.pack_into('<I', self.memory.data, 0x698, 0x808028DF)
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(ValueError, 'arrays differ'):
                self.run_probe(Path(directory) / 'journal.jsonl')
        self.assertEqual(self.memory.writes, [])

    def test_existing_modification_is_not_scaled_again(self):
        struct.pack_into('<f', self.memory.data, 0x30, 6500)
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(ValueError, 'baseline'):
                self.run_probe(Path(directory) / 'journal.jsonl')
        self.assertEqual(self.memory.writes, [])

    def test_nonfinite_or_unbounded_requests_refuse_before_memory_access(self):
        for scale, seconds in ((float('nan'), 1), (float('inf'), 1), (101, 1),
                               (100, float('nan')), (100, 601), (100, 0)):
            with self.subTest(scale=scale, seconds=seconds):
                with self.assertRaises(ValueError):
                    vitality.run(None, None, None, scale, seconds, Path('/unused'))

    def test_reused_component_generation_is_rejected(self):
        memory = object.__new__(Memory)
        memory.u32 = lambda address: 0x20 if address == 0x2A89800 else 0x12340002
        memory.pointer = lambda address: 0x300000000 if address == 0x2A897F8 else 0
        memory.read = lambda address, fmt: (-1,)
        with self.assertRaisesRegex(ValueError, 'retired or reused'):
            memory.resolve(0x12340001)


if __name__ == '__main__':
    unittest.main()
