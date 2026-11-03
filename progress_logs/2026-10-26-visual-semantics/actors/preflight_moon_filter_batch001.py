#!/usr/bin/env python3
"""Replay real Go result JSON through the exact Filter host/transport methods."""
import copy
import importlib.util
import json
from pathlib import Path
import sys
import tempfile
from types import SimpleNamespace
from unittest.mock import patch

import preflight_moon_capture_reader as fixtures


HERE = Path(__file__).resolve().parent


class Clock:
    def __init__(self):
        self.value = 0.0
    def time(self):
        return 1800000000 + self.value
    def monotonic(self):
        return self.value
    def sleep(self, seconds):
        self.value += seconds


def main():
    fixtures.install_stubs()
    player_path = HERE.parent / "identity/filter-operation-readonly.py"
    spec = importlib.util.spec_from_file_location("player_filter_source_reader", player_path)
    players = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(players)
    sys.modules["player_filter_source_reader"] = players
    import run_moon_capture_filter_batch001 as module
    actual = json.loads((HERE / "capture-filter-actual-results004.json").read_text())["rows"]
    assert len(actual) == 5
    outcomes = []
    for variant in ("success-delayed-native", "uncertain-B-no-retry", "known-B-window-failure-cleanup"):
        clock = Clock()
        with tempfile.TemporaryDirectory(prefix="d1-moon-filter-host-") as temporary:
            root = Path(temporary)
            (root / "probe").mkdir()
            qualifier = dict(process=[77, 88], guardian=0x20008001, occurrence=1,
                             defense_reset_revision=3, player={}, current=8)
            held = dict(target=dict(entity_handle="20008002", sensed_generation=9),
                        native=dict(configured_fixed=108000), component_handle=0x40008001)
            memory = fixtures.Memory()
            rows = []
            labels = ("capture-original", "setup-unused-B", "N-original-control", "B-excluded", "C-original")
            for index, label in enumerate(labels):
                row = dict(case_id="CAPTURE_FILTER001-" + label,
                    status="observed" if index == 0 else "written", binary_sha256="a" * 64,
                    result=copy.deepcopy(actual[index]["result"]))
                if variant == "uncertain-B-no-retry" and index == 3:
                    row["status"] = "uncertain"
                rows.append(row)
            cleanup = copy.deepcopy(rows[-1])
            cleanup["case_id"] = "CAPTURE_FILTER001-finally-original-A"
            rows.append(cleanup)
            (root / "probe/receipts.jsonl").write_text("".join(json.dumps(row) + "\n" for row in rows))
            pair = {"222": dict(cache_words=[1] + [0] * 27), "226": dict(cache_words=[2] + [0] * 27)}
            state = dict(index=222, desired=222, transition=0, remaining=106800, previous=0)

            def observe(batch, allowed, deadline=None):
                clock.sleep(.03)
                if batch.desired_filter != state["desired"]:
                    state.update(desired=batch.desired_filter, transition=clock.monotonic() + .3)
                if clock.monotonic() >= state["transition"]:
                    state["index"] = state["desired"]
                delta = clock.monotonic() - state["previous"]
                if state["index"] == 222:
                    state["remaining"] -= delta * 600
                state["previous"] = clock.monotonic()
                value = dict(native=dict(filter=[0x25211ADD, 33, state["index"]],
                    reset_revision=3, hold_reset=0, capturing_team=0, raw_contact_mask=1,
                    effective_contact_mask=1 if state["index"] == 222 else 0,
                    rate_selector=5 if state["index"] == 222 else 0,
                    remaining_fixed=state["remaining"], remaining_fixed_end=state["remaining"]),
                    filter_pair=copy.deepcopy(pair))
                batch.last_native = value
                batch.samples.append(value)
                return value

            def screenshot(command, **kwargs):
                path = Path(command[3])
                if variant == "known-B-window-failure-cleanup" and path.name.startswith("B-"):
                    raise RuntimeError("offline B-window capture failure")
                path.write_bytes(b"offline screenshot stub; no visual evidence")
                return SimpleNamespace(returncode=0)

            with patch.object(module.time, "monotonic", clock.monotonic), \
                 patch.object(module.time, "time", clock.time), \
                 patch.object(module.time, "sleep", clock.sleep), \
                 patch.object(module.common.reader, "PineClient", lambda port: memory), \
                 patch.object(module.common.subprocess, "run", screenshot), \
                 patch.object(module.references, "observe", lambda *args: dict(entries=[dict(index=226, resource_address=0x62100000)])):
                batch = module.FilterBatch(root, root / "case", qualifier, dict(entry={}), held,
                    actual[0]["result"]["session_id"], "a" * 64, {}, filter_context={},
                    character=int(actual[0]["result"]["player_character_key"], 16))
                batch.qualify_post_ghost = lambda: 3
                batch.observe = lambda allowed, deadline=None: observe(batch, allowed, deadline)
                try:
                    module.common.run_batch_with_cleanup(batch)
                except RuntimeError:
                    if variant == "success-delayed-native":
                        raise
                else:
                    assert variant == "success-delayed-native"
            requests = [json.loads(path.read_text()) for path in sorted((root / "probe/requests").glob("*.json"))]
            assert all(request["domain"] == "public_capture_filter" for request in requests)
            assert all(request["parameters"]["expected_reset_revision"] == 3 for request in requests)
            assert all(request["field"] == "/Filter" and request["value"] in (module.A, module.B)
                       for request in requests if request["action"] == "publish")
            if variant == "success-delayed-native":
                assert len(requests) == 5 and batch.authority == batch.original
                assert (root / "case/completed.json").is_file()
            else:
                cleanup = json.loads((root / "case/failure-cleanup.json").read_text())
                if variant == "uncertain-B-no-retry":
                    assert len(requests) == 4 and cleanup["publication_in_flight"] is True
                    assert cleanup["disposition"].startswith("No write")
                else:
                    assert len(requests) == 5 and batch.authority == batch.original
                    assert sum("finally-original-A" in request["case_id"] for request in requests) == 1
            outcomes.append(dict(case=variant, requests=len(requests), final_index=batch.authority["arguments"][1]["capture"]["Filter"]["index"]))
    print(json.dumps(dict(status="passed", cases=outcomes,
        scope="Exact host methods and atomic request filesystem transport consume five real typed-writer result shapes. Native/recording/screenshot stubs only; no live or visual claim."), indent=2))


if __name__ == "__main__":
    main()
