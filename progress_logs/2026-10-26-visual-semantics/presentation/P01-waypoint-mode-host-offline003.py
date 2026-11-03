"""Exercise the exact qualification host path with stubbed native/transport I/O."""

import importlib.util
import json
from pathlib import Path
import sys
import tempfile


PATH = Path(__file__).with_name("P01-waypoint-mode-host003.py")
SPEC = importlib.util.spec_from_file_location("host_qualification", PATH)
HOST = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(HOST)


class Helper:
    def __init__(self, failure):
        self.events = []
        self.failure = failure

    def request(self, suffix, action, **arguments):
        assert action == "inspect" and arguments["field"] == ""
        self.events.append(["request", action])
        (HOST.BASE / "request.json").write_text("{}")
        return {"session_id": "activity-offline003", "character_key": "2000000011f35ec8",
                "current": {"Index": 56}, "epoch": 0}

    def movement_checkpoint(self):
        self.events.append(["ordinary_walk"])

    def pad(self, *arguments):
        self.events.append(["pad", *arguments])

    def screenshot(self, label):
        self.events.append(["original_capture", label])

    def pose(self):
        return {"owner": 123, "address": 456, "uuid": HOST.PREFIX,
                "angles": [1, 0], "position": [47, -738, 10]}

    def record(self, kind, **arguments):
        self.events.append(["record", kind])

    def docker(self, *arguments):
        self.events.append(["docker", *arguments])
        if arguments[1] == "/run/tools/rpcs3ctl.py":
            assert arguments[2] in {"stop", "status"}
            return '{"processes":[],"tracked_pid":null}'
        assert arguments[1] == "/tmp/P01-mode003-P01-read-waypoint-mode003.py"
        assert arguments[2:] == ("--admission", "/tmp/P01-mode003-native-admission.json",
                                  "--definition-helper", "/tmp/P01-mode003-P05-read-summary-definition002.py",
                                  "--output", "/run/evidence/client/P01-MODE-003-native001.json")
        if self.failure:
            raise RuntimeError("stub native-reader refusal")
        return '{"mode":"read-only","fixture":true}'


checks = []
for failure in (False, True):
    with tempfile.TemporaryDirectory(prefix="mode-host-offline-") as temporary:
        HOST.BASE = Path(temporary)
        helper = Helper(failure)
        HOST.load_helper = lambda session: helper
        HOST.time.sleep = lambda seconds: None
        commands = []

        def run(arguments, **keywords):
            commands.append(arguments)
            if arguments[0] == "python3":
                assert arguments[1] == str(HOST.BASE / "P01-mode-admission003.py")
                (HOST.BASE / "native-admission.json").write_text('{"checks_passed":true}')
            else:
                assert arguments[:2] == ["docker", "cp"]
                assert arguments[3].startswith(HOST.CLIENT + ":/tmp/P01-mode003-")

        HOST.subprocess.run = run
        sys.argv = [str(PATH), "activity-offline003"]
        try:
            HOST.main()
        except RuntimeError as error:
            assert failure and str(error) == "stub native-reader refusal"
        else:
            assert not failure
        assert [e for e in helper.events if e[0] == "request"] == [["request", "inspect"]]
        assert any(e[:2] == ["record", "owned_native_stop"] for e in helper.events)
        assert (HOST.BASE / "request.disabled-after-inspect.json").exists()
        assert not (HOST.BASE / "request.json").exists()
        checks.append({"branch": "native refusal" if failure else "successful read",
                       "only_request": "inspect", "native_stop": True, "request_disabled": True,
                       "commands": commands, "events": helper.events})
print(json.dumps({"status": "passed", "runtime": False, "branches": checks}, indent=2))
