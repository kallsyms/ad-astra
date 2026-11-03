"""Synthetic short-bracket controls; no fabricated gameplay observations."""
import copy
import sys
import unittest
from pathlib import Path

tools = next((path / "tools" for path in Path(__file__).resolve().parents
              if (path / "tools").is_dir()), Path("/run/tools"))
sys.path.insert(0, str(tools))
import read_cursor001 as reader


ACTOR = dict(owner=0x57FB8011, unit_handle=0x15F58001, definition=reader.ENTITY,
             actor_handle=0x3DF58000, generation=1, retired=0,
             initial_pending=False, update_pending=False,
             resource_handle=0x01FA1234, sensor_handle=0x02FA4567,
             resource_address=0x60700000, actor_address=0x60900000)


class Client:
    def __init__(self, cursor=1, revision=2, position=1, count=1):
        self.values = [cursor, revision, position, count]
        self.reads = 0
        self.second = None

    def read_many(self, operations):
        self.asserted = operations
        if operations != [("read32", ACTOR["resource_address"] + offset)
                          for offset in (0x114, 0x118, 0x188, 0x190)]:
            raise AssertionError("unexpected cursor read addresses or operation")
        self.reads += 1
        return list(self.second if self.reads == 2 and self.second else self.values)


def inputs(enabled=True):
    return dict(named_input_present=enabled, interface_row41_selected=enabled)


class CursorControls(unittest.TestCase):
    def subject(self, client=None, actors=None, enabled=True):
        sequence = iter(actors or [copy.deepcopy(ACTOR), copy.deepcopy(ACTOR)])
        return reader.CursorReader(client or Client(), lambda: next(sequence),
                                   lambda _client, address: inputs(enabled))

    def test_executed_zero_and_skipped_count(self):
        for cursor, enabled in [(0, True), (1, False)]:
            with self.subTest(cursor=cursor):
                sample = self.subject(Client(cursor=1), enabled=enabled).read()
                self.assertEqual(sample["command"]["acknowledged_cursor"], 1)
                self.assertEqual(sample["toggle"]["named_input_present"], enabled)
                self.assertFalse(sample["command"]["has_current"])

    def test_owner_generation_and_pending_refuse(self):
        for key, value in [("owner", ACTOR["owner"] + 1), ("generation", 2),
                           ("retired", 1), ("initial_pending", True),
                           ("update_pending", True)]:
            with self.subTest(key=key):
                changed = dict(ACTOR, **{key: value})
                with self.assertRaises(RuntimeError):
                    self.subject(actors=[ACTOR, changed]).read()

    def test_storage_move_refuses_failed_sample(self):
        moved = dict(ACTOR, resource_address=ACTOR["resource_address"] + 16)
        with self.assertRaises(reader.IncoherentRead):
            self.subject(actors=[ACTOR, moved]).read()

    def test_cache_change_refuses_failed_sample(self):
        client = Client()
        client.second = [1, 3, 1, 1]
        with self.assertRaises(reader.IncoherentRead):
            self.subject(client).read()

    def test_shape_zero_revision_and_active_command_refuse(self):
        for arguments in [dict(cursor=0), dict(cursor=2), dict(revision=0), dict(position=0), dict(count=2)]:
            with self.subTest(arguments=arguments):
                with self.assertRaises(RuntimeError):
                    self.subject(Client(**arguments)).read()

    def test_inconsistent_named_row_refuses(self):
        subject = self.subject()
        subject.input_reader = lambda _client, _actor: dict(
            named_input_present=False, interface_row41_selected=True)
        with self.assertRaises(reader.IncoherentRead):
            subject.read()

    def test_transport_errors_propagate(self):
        subject = self.subject()
        def failed(_operations):
            raise OSError("PINE transport stopped")
        subject.client.read_many = failed
        with self.assertRaisesRegex(OSError, "PINE transport stopped"):
            subject.read()


if __name__ == "__main__":
    unittest.main()
