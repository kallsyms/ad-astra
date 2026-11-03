"""Controls for real displacement, traffic and ownership in bounded travel."""
import copy
import contextlib
import importlib.util
import io
import json
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

TOOLS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(TOOLS))
SPEC = importlib.util.spec_from_file_location("floor_travel", TOOLS / "rpcs3_floor_travel.py")
TRAVEL = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(TRAVEL)


class Remote:
    def __init__(self, blocked=False):
        self.position = [0.0, 0.0, 0.0]
        self.actions = []
        self.blocked = blocked
        self.sign = 1
        self.digital = self.analog = self.combined = 100
        self.sample_digital = True

    def action(self, action):
        self.actions.append(action)
        if action["kind"] == "face":
            self.sign = 1 if action["x"] > 0 else -1
            return dict(reached=True)
        if action["kind"] == "press":
            if self.sample_digital:
                self.digital += 1
            self.combined = max(self.combined, min(self.digital, self.analog))
            return
        self.analog += 1
        self.combined = max(self.combined, min(self.digital, self.analog))
        if not self.blocked:
            self.position[0] += self.sign * 0.3


def fixture(blocked=False, input_feedback=False):
    remote = Remote(blocked)
    life = dict(process=[100, 200], uuid=TRAVEL.UUID, owner=0xABCD1234)
    binding = dict(lifetime=life, connection=3, admission_token="0011223344556677")
    plan = dict(points=[[0, 0, 0], [1, 0, 0]], bubble=64,
                selector_hex="08c295f3cf0b10f4b3a6a406",
                sources=[dict(path="original-before.json", sha256="1"*64),
                         dict(path="original-after.json", sha256="2"*64)])
    events = []
    def snapshot():
        feedback = dict(process=life["process"], uuid=life["uuid"], selected_user=0,
                        user_root=0x60001000, controller=0x60002000, config_root=0x60003000,
                        stage=36, effective_substate=0, stage_minimum_ms=60000,
                        inactivity_threshold_ms=900000, clock_ready=0,
                        clock_source="fallback_thread_local_unobserved", clock_ms=None,
                        digital_ms=remote.digital, analog_ms=remote.analog,
                        combined_ms=remote.combined)
        return dict(lifetime=copy.deepcopy(life), position=remote.position[:], camera=4,
                    input_feedback=feedback)
    controller = TRAVEL.Travel(remote, Path("unused.jsonl"), binding, plan,
                               snapshot, events.append, input_feedback=input_feedback)
    return controller, remote, events


class FloorTravelControls(unittest.TestCase):
    def test_movement_and_traffic_do_not_qualify_stale_digital_clock(self):
        controller, remote, events = fixture(input_feedback=True)
        remote.sample_digital = False
        with patch.object(TRAVEL, "traffic", side_effect=range(100, 200)):
            with self.assertRaisesRegex(RuntimeError, "clocks did not all advance"):
                controller.leg([1, 0, 0])
        self.assertGreater(remote.position[0], 0.5)
        self.assertGreater(remote.analog, 100)
        self.assertEqual(remote.digital, 100)
        self.assertEqual(remote.combined, 100)
        self.assertFalse(any(event["kind"] == "leg" for event in events))

    def test_objective_check_and_movement_require_all_native_clock_advances(self):
        controller, remote, _ = fixture(input_feedback=True)
        with patch.object(TRAVEL, "traffic", side_effect=range(100, 200)):
            result = controller.leg([1, 0, 0])
        self.assertEqual([a["control"] for a in remote.actions if a["kind"] == "press"],
                         ["select", "select"])
        self.assertTrue(all(result["input_changes"][key] for key in
                            ("digital_advanced", "analog_advanced", "combined_advanced")))

    def test_snapshot_uses_existing_read_only_input_clock_probe(self):
        expected = dict(process=[100, 200], uuid=TRAVEL.UUID, owner=1)
        ctl = types.ModuleType("rpcs3ctl")
        ctl.PineClient = lambda port: types.SimpleNamespace(status=lambda: dict(status="running"))
        process = types.ModuleType("rpcs3_assist_probe")
        process.process_identity = lambda: (100, 200)
        memory = types.ModuleType("rpcs3_memory")
        memory.relocation_lifetime = lambda client, expected: (expected, 0x60000000)
        memory.actor_snapshot = lambda *args: dict(position=[1, 2, 3], camera=dict(camera_mode=4))
        transition = types.ModuleType("rpcs3_transition_state")
        transition.verify_peer = lambda *args: None
        probe = types.ModuleType("rpcs3_inactivity_probe")
        calls = []
        def inspect(client, identity, *, input_clocks_only):
            calls.append((identity(), input_clocks_only))
            return dict(digital_ms=100, analog_ms=200, combined_ms=100)
        probe.inspect = inspect
        modules = dict(rpcs3ctl=ctl, rpcs3_assist_probe=process, rpcs3_memory=memory,
                       rpcs3_transition_state=transition, rpcs3_inactivity_probe=probe)
        argv = ["snapshot", "/frozen-tools", "/tmp/runtime-root", json.dumps(expected), "1"]
        with patch.dict(sys.modules, modules), patch.object(sys, "argv", argv):
            with contextlib.redirect_stdout(io.StringIO()) as output:
                exec(TRAVEL.SNAPSHOT, {})
        self.assertEqual(calls, [((100, 200), True)])
        self.assertEqual(json.loads(output.getvalue())["input_feedback"],
                         dict(digital_ms=100, analog_ms=200, combined_ms=100))

    def test_face_cannot_be_followed_by_movement_after_lease_stop_or_deadline(self):
        for changed, message in (("lease", "lease lost"), ("stop", "stop requested"),
                                 ("deadline", "leg expired")):
            with self.subTest(changed=changed):
                controller, remote, events = fixture()
                state = dict(owned=True, stopped=False, clock=0)
                controller.lease_owned = lambda: state["owned"]
                controller.stopped = lambda: state["stopped"]
                controller.clock = lambda: state["clock"]
                action = remote.action
                def face_and_change(request):
                    result = action(request)
                    if request["kind"] == "face":
                        if changed == "lease":
                            state["owned"] = False
                        elif changed == "stop":
                            state["stopped"] = True
                        else:
                            state["clock"] = 21
                    return result
                remote.action = face_and_change
                with patch.object(TRAVEL, "traffic", return_value=100):
                    with self.assertRaisesRegex(RuntimeError, message):
                        controller.leg([1, 0, 0])
                self.assertEqual([a["kind"] for a in remote.actions], ["face"])
                self.assertEqual(events, [])

    def test_lost_lease_prevents_transport_and_internal_pad_pulses(self):
        state = dict(owned=True)
        remote = TRAVEL.LeasedRemote("host", "container", "/run/ctl.py", ":99",
                                     lease_owned=lambda: state["owned"])
        with patch.object(TRAVEL.Remote, "command") as command:
            state["owned"] = False
            with self.assertRaisesRegex(RuntimeError, "lease lost"):
                remote.ctl("pad", "clear", "--all")
            command.assert_not_called()
            state["owned"] = True
            def stopped():
                raise RuntimeError("stop requested")
            remote.mutation_gate = stopped
            with self.assertRaisesRegex(RuntimeError, "stop requested"):
                remote.ctl("pad", "stick", "left", "--x", 0, "--y", -1, "--duration", 0.2)
            command.assert_not_called()

    def test_main_does_not_clear_after_lease_loss(self):
        controller, _, _ = fixture()
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            (root / "binding.json").write_text(json.dumps(dict(controller.binding, container="owned")))
            (root / "plan.json").write_text(json.dumps(controller.plan))
            argv = ["floor", "--host", "host", "--container", "owned", "--trace", str(root / "trace"),
                    "--binding", str(root / "binding.json"), "--plan", str(root / "plan.json"),
                    "--lease-path", "/home/test/control.lock", "--stop-file", str(root / "stop"),
                    "--output", str(root / "output")]
            state = dict(owned=True)
            lease = types.SimpleNamespace(stdout=io.StringIO("LOCKED\n"), stdin=io.StringIO(),
                    poll=lambda: None if state["owned"] else 0, wait=lambda timeout: 0)
            def lose():
                state["owned"] = False
                raise RuntimeError("controller lease lost")
            with patch.object(sys, "argv", argv), patch.object(TRAVEL, "LeasedRemote") as remote:
                with patch.object(TRAVEL.subprocess, "Popen", return_value=lease):
                    with patch.object(TRAVEL, "Travel") as travel:
                        travel.return_value.observe.side_effect = lose
                        with self.assertRaisesRegex(RuntimeError, "lease lost"):
                            TRAVEL.main()
                remote.return_value.ctl.assert_not_called()
                remote.return_value.command.assert_not_called()
            self.assertTrue(lease.stdin.closed)

    def test_busy_controller_lease_sends_no_input_or_pad_clear(self):
        controller, _, _ = fixture()
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            binding = dict(controller.binding, container="owned-container")
            (root / "binding.json").write_text(json.dumps(binding))
            (root / "plan.json").write_text(json.dumps(controller.plan))
            args = ["floor", "--host", "owned-host", "--container", "owned-container",
                    "--trace", str(root / "trace"), "--binding", str(root / "binding.json"),
                    "--plan", str(root / "plan.json"), "--lease-path", "/home/test/control.lock",
                    "--stop-file", str(root / "stop"), "--output", str(root / "output")]
            lease = types.SimpleNamespace(stdout=io.StringIO("BUSY\n"), stdin=io.StringIO(),
                                          wait=lambda timeout: 0)
            with patch.object(sys, "argv", args), patch.object(TRAVEL, "Remote") as remote:
                with patch.object(TRAVEL.subprocess, "Popen", return_value=lease):
                    with self.assertRaisesRegex(RuntimeError, "another controller"):
                        TRAVEL.main()
                remote.return_value.ctl.assert_not_called()
                remote.return_value.command.assert_not_called()
            self.assertFalse((root / "output").exists())

    def test_snapshot_checks_process_before_pine_and_keeps_tuple_shape(self):
        expected = dict(process=[100, 200], uuid=TRAVEL.UUID, owner=1)
        pine_calls = []
        ctl = types.ModuleType("rpcs3ctl")
        ctl.PineClient = lambda port: pine_calls.append(port)
        probe = types.ModuleType("rpcs3_assist_probe")
        probe.process_identity = lambda: (100, 201)
        memory = types.ModuleType("rpcs3_memory")
        memory.relocation_lifetime = lambda *a, **kw: None
        memory.actor_snapshot = lambda *a: None
        transition = types.ModuleType("rpcs3_transition_state")
        transition.verify_peer = lambda *a: None
        modules = dict(rpcs3ctl=ctl, rpcs3_assist_probe=probe,
                       rpcs3_memory=memory, rpcs3_transition_state=transition)
        argv = ["snapshot", "/frozen-tools", "/tmp/runtime-root", json.dumps(expected)]
        with patch.dict(sys.modules, modules), patch.object(sys, "argv", argv):
            with self.assertRaisesRegex(RuntimeError, "leased process changed"):
                exec(TRAVEL.SNAPSHOT, {})
        self.assertEqual(pine_calls, [])
        probe.process_identity = lambda: (100, 200)
        ctl.PineClient = lambda port: types.SimpleNamespace(status=lambda: dict(status="running"))
        def lifetime(client, expected):
            self.assertIsInstance(expected["process"], tuple)
            return expected, 0x60000000
        memory.relocation_lifetime = lifetime
        memory.actor_snapshot = lambda *a: dict(position=[1, 2, 3], camera=dict(camera_mode=4))
        with patch.dict(sys.modules, modules), patch.object(sys, "argv", argv):
            with contextlib.redirect_stdout(io.StringIO()) as out:
                exec(TRAVEL.SNAPSHOT, {})
        self.assertEqual(json.loads(out.getvalue())["position"], [1, 2, 3])

    def test_real_displacement_and_advancing_traffic_qualify_both_directions(self):
        controller, remote, events = fixture()
        with patch.object(TRAVEL, "traffic", side_effect=range(100, 200)):
            first = controller.leg([1, 0, 0])
            second = controller.leg([0, 0, 0])
        self.assertGreaterEqual(first["displacement"], 0.5)
        self.assertGreaterEqual(second["displacement"], 0.5)
        self.assertGreater(first["client_time"], first["previous_client_time"])
        moves = [a for a in remote.actions if a["kind"] == "stick"]
        self.assertGreaterEqual(len(moves), 2)
        self.assertTrue(all(a["control"] == "left" for a in moves))
        self.assertTrue(all(e["displacement"] >= 0.15 for e in events if e["kind"] == "movement"))

    def test_blocked_stick_after_successful_look_fails_without_second_push(self):
        controller, remote, events = fixture(blocked=True)
        with patch.object(TRAVEL, "traffic", return_value=100):
            with self.assertRaisesRegex(RuntimeError, "no actual displacement"):
                controller.leg([1, 0, 0])
        self.assertEqual([a["kind"] for a in remote.actions], ["face", "stick"])
        self.assertEqual(events, [])

    def test_look_or_dwell_cannot_be_counted_as_a_leg(self):
        controller, remote, _ = fixture()
        with patch.object(TRAVEL, "traffic", return_value=100):
            with self.assertRaisesRegex(RuntimeError, "not a travel leg"):
                controller.leg([0, 0, 0])
        self.assertEqual(remote.actions, [])

    def test_no_new_gameplay_traffic_refuses_even_after_movement(self):
        controller, _, _ = fixture()
        now = [0]
        def clock():
            now[0] += 0.1
            return now[0]
        controller.clock, controller.sleep = clock, lambda _: None
        with patch.object(TRAVEL, "traffic", return_value=100):
            with self.assertRaisesRegex(RuntimeError, "no new gameplay traffic"):
                controller.leg([1, 0, 0])

    def test_foreign_owner_process_or_camera_refuse_before_control(self):
        for field, value in (("owner", 1), ("process", [100, 201]), ("uuid", "different")):
            controller, remote, _ = fixture()
            state = controller.snapshot()
            state["lifetime"][field] = value
            controller.snapshot = lambda: state
            with patch.object(TRAVEL, "traffic", return_value=100):
                with self.assertRaisesRegex(RuntimeError, "lifetime changed"):
                    controller.leg([1, 0, 0])
            self.assertEqual(remote.actions, [])
        controller, remote, _ = fixture()
        state = controller.snapshot(); state["camera"] = 6
        controller.snapshot = lambda: state
        with patch.object(TRAVEL, "traffic", return_value=100):
            with self.assertRaisesRegex(RuntimeError, "camera changed"):
                controller.leg([1, 0, 0])
        self.assertEqual(remote.actions, [])

    def test_leaving_reviewed_segment_or_stop_request_refuses(self):
        controller, remote, _ = fixture()
        remote.position = [0, 2, 0]
        with patch.object(TRAVEL, "traffic", return_value=100):
            with self.assertRaisesRegex(RuntimeError, "reviewed floor segment"):
                controller.leg([1, 0, 0])
        self.assertEqual(remote.actions, [])
        controller, remote, _ = fixture(); controller.stopped = lambda: True
        with patch.object(TRAVEL, "traffic", return_value=100):
            with self.assertRaisesRegex(RuntimeError, "stop requested"):
                controller.leg([1, 0, 0])
        self.assertEqual(remote.actions, [])

    @patch.object(TRAVEL, "latest_selection", return_value=("08c295f3cf0b10f4b3a6a406", 90))
    def test_exact_admission_current_freshness_and_leave_guards(self, selection):
        base = dict(admission_token="0011223344556677", transitions=[dict(index=64)],
                    last_client=99, events=[])
        binding = dict(connection=3, admission_token=base["admission_token"])
        with patch.object(TRAVEL, "read_activity_sessions", return_value={3: base}):
            self.assertEqual(TRAVEL.traffic(None, binding, 64,
                             selector="08c295f3cf0b10f4b3a6a406", now=100), 99)
        cases = [("admission_token", "other", "admission changed"),
                 ("transitions", [dict(index=48)], "Current changed"),
                 ("last_client", 80, "stale"),
                 ("events", [dict(client=True, kind=14)], "explicitly left")]
        for key, value, message in cases:
            state = copy.deepcopy(base); state[key] = value
            with patch.object(TRAVEL, "read_activity_sessions", return_value={3: state}):
                with self.assertRaisesRegex(RuntimeError, message):
                    TRAVEL.traffic(None, binding, 64,
                                   selector="08c295f3cf0b10f4b3a6a406", now=100)
        selection.return_value = ("08c395f3cf0b10f4b3a6a406", 90)
        with self.assertRaisesRegex(RuntimeError, "selected activity changed"):
            TRAVEL.traffic(None, binding, 64, selector="08c295f3cf0b10f4b3a6a406", now=100)


if __name__ == "__main__":
    unittest.main()
