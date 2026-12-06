from contextlib import nullcontext
import json
from pathlib import Path
from types import SimpleNamespace
import tempfile
import unittest
from unittest.mock import patch

import coordinate_travel as travel
from player_position import NoLiveBody


class CoordinateTravelTests(unittest.TestCase):
    def test_settled_scene_waits_for_new_live_body_before_restoring_table(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "points.json"
            points = [dict(group="11111111", position=[i, 2, 3], rotation=[0, 0, 0, 1])
                      for i in range(2)]
            path.write_text(json.dumps([dict(points=points, transform=dict(
                position=[0, 0, 0], rotation=[0, 0, 0, 1]))]))
            original, _ = travel.placement_table(path, "11111111", [])
            args = SimpleNamespace(placements=path, current=24, session="s", activity="a",
                                   phase="p", group="11111111", xyz=[10, 11, 12], socket=path,
                                   inspect=False, start_ticks=123, fallback_group=[])
            source = dict(body=1, position=[2, 1, 0])
            landed = dict(body=2, position=args.xyz)
            players = iter([source, NoLiveBody("loading"), landed])
            live = bytearray(original)
            def player():
                value = next(players)
                if isinstance(value, BaseException):
                    raise value
                return value
            memory = SimpleNamespace(player=player, guard_player=lambda _: source,
                                     fd=3, start_ticks=123,
                                     write=lambda at, data: live.__setitem__(slice(at, at + len(data)), data))
            occurrences = iter([1, 1, 2, 2])

            def request(socket, body=None):
                if body is not None:
                    return None
                occurrence = next(occurrences)
                return [dict(session="s", activity="a", phase="p", current=24,
                             scene_ready=True, current_hash="11111111", goal_phase=0,
                             load_pending=False, groups=[dict(group="11111111")],
                             observation_occurrence=occurrence)]

            events = []
            with (patch.object(travel, "find_table", return_value=0),
                  patch.object(travel, "paused", return_value=nullcontext()),
                  patch.object(travel, "request", side_effect=request),
                  patch.object(travel.os, "pread", side_effect=lambda _, n, at: bytes(live[at:at+n])),
                  patch.object(travel.time, "sleep")):
                travel.travel(args, memory, lambda kind, **kw: events.append(kind))
            self.assertEqual(bytes(live), original)
            self.assertEqual(events, ["prepared", "accepted", "landed", "restored"])

    def test_failed_native_request_restores_every_candidate_and_preserves_other_rows(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "points.json"
            points = [dict(group=group, position=[i, 2, 3], rotation=[0, 0, 0, 1])
                      for i, group in enumerate(["11111111", "22222222", "11111111", "33333333"])]
            path.write_text(json.dumps([dict(points=points, transform=dict(
                position=[0, 0, 0], rotation=[0, 0, 0, 1]))]))
            original, _ = travel.placement_table(path, "11111111", ["33333333"])
            state = dict(session="s", activity="a", phase="p", current=24, scene_ready=True,
                         current_hash="22222222", goal_phase=0, load_pending=False,
                         groups=[dict(group="11111111")])
            args = SimpleNamespace(placements=path, current=24, session="s", activity="a",
                                   phase="p", group="11111111", xyz=[10, 11, 12], socket=path,
                                   inspect=False, start_ticks=123, fallback_group=["33333333"])
            live = bytearray(original)
            body = dict(position=[2, 1, 0])
            def write(at, data):
                live[at:at + len(data)] = data
            memory = SimpleNamespace(player=lambda: body, guard_player=lambda _: body,
                                     fd=3, start_ticks=123, write=write)

            def request(socket, body=None):
                if body is None:
                    return [state]
                expected = bytearray(original)
                for i in (0, 2, 3):
                    start = i * travel.RECORD.size + 16
                    expected[start:start + 12] = travel.XYZ.pack(*args.xyz)
                self.assertEqual(live, expected)
                raise RuntimeError("load declined")

            events = []
            with (patch.object(travel, "find_table", return_value=0),
                  patch.object(travel, "paused", return_value=nullcontext()),
                  patch.object(travel, "request", side_effect=request),
                  patch.object(travel.os, "pread", side_effect=lambda _, n, at: bytes(live[at:at+n])),
                  patch.object(travel.time, "sleep")):
                with self.assertRaisesRegex(RuntimeError, "load declined"):
                    travel.travel(args, memory, lambda kind, **kw: events.append(kind))
            self.assertEqual(bytes(live), original)
            self.assertEqual(events, ["prepared", "restored"])


if __name__ == "__main__":
    unittest.main()
