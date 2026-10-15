import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_echo_wall_probe as probe


FIXTURE = Path(__file__).resolve().parents[2] / "testdata/research/ps3/analysis/20261010-echo-wall-allocation-probe/retained-read-fixture.json"


class RetainedClient:
    """Actual floor resolver words; mutations below are refusal controls."""

    def __init__(self):
        fixture = json.loads(FIXTURE.read_text())
        self.floor = fixture["reads"][0]["snapshot"]
        row = self.floor["bound_resolution"]
        self.values = {0x01896D4C: row["allocation_root"], 0x01896D50: row["resource_root"],
                       row["allocation_root"]: row["allocation_base"],
                       row["allocation_root"] + 0x10: row["allocation_stride"],
                       row["allocation_table"] + 0x18: row["metadata"],
                       row["metadata"]: row["metadata_fields"][0],
                       row["metadata"] + 8: row["metadata_fields"][1],
                       row["metadata"] + 0x18: row["metadata_fields"][2],
                       row["metadata"] + 0x1C: row["metadata_fields"][3],
                       row["metadata_fields"][0] + 0x1C: row["capacity"],
                       row["marker_address"]: row["marker"],
                       row["resource_table"] + 0x10: row["pool_data"],
                       row["resource_table"] + 0x30: row["pool_stride"],
                       row["resource_table"] + 0x34: row["mask"],
                       row["slot"] + 8: row["offset_word"]}
        for index, word in enumerate(row["header"]):
            self.values[row["component"] + 4 * index] = int(word, 16)
        for offset, word in zip(probe.PHYSICAL_OFFSETS, self.floor["physical_words"]):
            self.values[row["component"] + offset] = int(word, 16)
        self.reads = []

    def read(self, operation, address):
        self.reads.append((operation, address))
        return self.values[address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]


class EchoWallProbeTests(unittest.TestCase):
    def test_retained_floor_resolves_exact_allocation(self):
        client = RetainedClient()
        reference = [int(word, 16) for word in client.floor["bound_resolution"]["reference"]]
        result = probe.Reader(client).binding(reference, 0x80FEAFEE)
        self.assertEqual(result["component"], client.floor["bound_resolution"]["component"])
        state = probe.Reader(client).physical_state(result)
        self.assertEqual(state["power_current"], 1)
        self.assertEqual(state["motion_current"], 0)
        self.assertEqual(state["owner"], int(client.floor["raw_1c"], 16))

    def test_historical_empty_walls_do_not_follow_physical_memory(self):
        fixture = json.loads(FIXTURE.read_text())
        client = RetainedClient()
        for row in fixture["reads"][1]["snapshot"]["results"]:
            self.assertTrue(row["bound_empty"])
            self.assertIsNone(probe.Reader(client).binding([int(word, 16) for word in row["logical_words"][-2:]], 0x80FEAAFF))
        self.assertEqual(client.reads, [])

    def test_floor_fixture_does_not_qualify_a_wall_config(self):
        client = RetainedClient()
        reference = [int(word, 16) for word in client.floor["bound_resolution"]["reference"]]
        with self.assertRaisesRegex(RuntimeError, "identity or generation"):
            probe.Reader(client).binding(reference, 0x80FEAAFF)

    def test_lifetime_capacity_stride_and_header_refusals(self):
        for kind in ("marker", "capacity", "stride", "schema", "handle", "pool"):
            with self.subTest(kind=kind):
                client = RetainedClient()
                row = client.floor["bound_resolution"]
                address, value = {
                    "marker": (row["marker_address"], row["marker"] ^ 1),
                    "capacity": (row["metadata_fields"][0] + 0x1C, row["slot_index"]),
                    "stride": (row["allocation_root"] + 0x10, 0),
                    "schema": (row["component"] + 8, 0),
                    "handle": (row["component"] + 0x14, 0),
                    "pool": (row["resource_table"] + 0x10, 0x68000000),
                }[kind]
                client.values[address] = value
                reference = [int(word, 16) for word in row["reference"]]
                with self.assertRaises(RuntimeError):
                    probe.Reader(client).binding(reference, 0x80FEAFEE)

    def test_partial_empty_and_guest_bounds_refused_before_read(self):
        client = RetainedClient()
        with self.assertRaises(RuntimeError):
            probe.Reader(client).binding([0, 0xFFFFFFFF], 0x80FEAAFF)
        for address, size in ((0, 4), (0x60000001, 4), (0x6FFFFFFC, 8), (0x60000000, 0)):
            with self.assertRaises(RuntimeError):
                probe.bounded(address, size)
        self.assertEqual(client.reads, [])

    def test_nonfinite_or_out_of_range_motion_refused(self):
        for value in (0x7FC00000, 0x7F800000, 0xBF800000, 0x40000000):
            client = RetainedClient()
            reference = [int(word, 16) for word in client.floor["bound_resolution"]["reference"]]
            binding = probe.Reader(client).binding(reference, 0x80FEAFEE)
            client.values[binding["component"] + 0x190] = value
            with self.assertRaisesRegex(RuntimeError, "current or target"):
                probe.Reader(client).physical_state(binding)

    def test_existing_output_refused_before_peer_or_pine(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "snapshot.json"
            output.write_text("retained")
            args = ["probe", "--pid", "1", "--starttime", "2", "--guardian", "3", "--output", str(output)]
            with patch.object(sys, "argv", args), patch.object(probe, "PineClient") as pine, patch.object(probe, "verify_peer") as peer:
                with self.assertRaises(FileExistsError):
                    probe.main()
                pine.assert_not_called()
                peer.assert_not_called()
            self.assertEqual(output.read_text(), "retained")

    def test_wrong_schema_activity_pending_or_duplicate_sensor_refused(self):
        row = json.loads(FIXTURE.read_text())["reads"][1]["snapshot"]["results"][0]["entry"]
        self.assertEqual(probe.select({"sensors": [row]}, 22, 45), row)
        for changes in ({"activity": 24}, {"initial_pending": True}, {"update_pending": True}, {"auth_schema": "00000000"}):
            with self.assertRaises(RuntimeError):
                probe.select({"sensors": [dict(row, **changes)]}, 22, 45)
        with self.assertRaises(RuntimeError):
            probe.select({"sensors": [row, row]}, 22, 45)


if __name__ == "__main__":
    unittest.main()
