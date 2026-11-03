import argparse
import json
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import observe_start_pulse as observer


class ObserverTests(unittest.TestCase):
    def run_standard_press(self, fail_readback=False):
        with tempfile.TemporaryDirectory() as folder:
            client = object.__new__(observer.ObservedClient)
            client.records = []
            client.journal = Path(folder) / "readbacks.jsonl"
            state, writes = {}, []

            def write(unused, **values):
                writes.append(values)
                state["buttons"] = values.get("buttons", 0)

            def read(unused, port):
                if fail_readback:
                    raise RuntimeError("independent diagnostic read failed")
                return {"port": port, "buttons": state["buttons"], "connected": True}

            args = argparse.Namespace(path=__file__, output_dir=None, port=0, dry_run=False)
            runner = observer.control.FlowRunner(args, {"steps": []})
            runner.pad_client = client
            with mock.patch.object(observer.control.PineClient, "d1_pad_set", write), \
                    mock.patch.object(observer.control.PineClient, "d1_pad_get", read), \
                    mock.patch.object(observer.control.time, "sleep") as sleep:
                runner.execute_press("press", {"button": "start", "duration": 0.08,
                                             "preconnect": 0.2, "neutral_ttl_ms": 30000})
            rows = [json.loads(line) for line in client.journal.read_text().splitlines()]
            self.assertEqual([row["expected_buttons"] for row in rows], [0, 16, 0])
            self.assertEqual([row.get("buttons", 0) for row in writes], [0, 16, 0])
            self.assertEqual([call.args[0] for call in sleep.call_args_list], [0.2, 0.08])
            self.assertEqual(writes[-1]["ttl_ms"], 30000)
            return rows

    def test_existing_flow_journals_each_set_and_matching_readback(self):
        rows = self.run_standard_press()
        self.assertTrue(all(row["mask_matches"] for row in rows))
        self.assertEqual([row["overlay_readback"]["buttons"] for row in rows], [0, 16, 0])

    def test_failed_observation_still_allows_standard_neutral_release(self):
        rows = self.run_standard_press(fail_readback=True)
        self.assertTrue(all(not row["mask_matches"] for row in rows))
        self.assertTrue(all("readback_error" in row for row in rows))


if __name__ == "__main__":
    unittest.main()
