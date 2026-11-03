"""Exercise complete read guards for a naturally retired15 after measured stop17."""
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import types

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / "tools"))
import importlib.util


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


prior = load(HERE / "P38-read-controls689.py", "image689")
for mode in ("retired15", "still_pending15", "unattempted15", "foreign_character"):
    image = prior.Image(mode)
    image.put(image.controllers[17] + 0x108, 0xFFFFFFFF, 0xFF000000)
    image.put(image.controllers[17] + 0x128, 0xFFFFFFFF, 0xFFFFFFFF, 0x00010000)
    state = 0x01000000 if mode == "still_pending15" else 0 if mode == "unattempted15" else 0x00010000
    image.put(image.controllers[15] + 0x128, 0xFFFFFFFF, 0xFFFFFFFF, state)
    fake = types.ModuleType("rpcs3ctl")
    fake.PineClient = lambda *args: image
    fake.ipc_socket_path = lambda port: Path("/not-a-live-socket")
    sys.modules["rpcs3ctl"] = fake
    helper = load(HERE / "P38-f5-stop-read738.py", "read738")
    original = helper.load

    def dependencies(path, expected, name):
        module = original(path, expected, name)
        if name == "p12_read192":
            def guard(pid, start):
                assert (pid, start) == (123, 456)
                image.process_checks += 1
            module.process_guard = guard
        return module

    helper.load = dependencies
    utility = HERE / "P36-f5-readiness399.py"
    with tempfile.TemporaryDirectory(prefix="p38-poststop-control-") as tmp:
        output = Path(tmp) / "result.json"
        sys.argv = [str(HERE / "P38-f5-stop-read738.py"), "--pid", "123", "--start-ticks", "456",
                    "--guardian", hex(image.guardian), "--character", hex(image.character),
                    "--base-reader", str(prior.old.BASE), "--binding-reader", str(prior.old.BINDING),
                    "--utility-reader", str(utility), "--utility-sha256", hashlib.sha256(utility.read_bytes()).hexdigest(),
                    "--source", str(HERE / "P38-marker255-source615.json"),
                    "--liveness-source", str(HERE / "P38-trigger-domain-correction687.json"),
                    "--phase", "post-stop", "--output", str(output)]
        code = helper.main()
        result = json.loads(output.read_text())
    assert (code == 0 and result["qualified"]) == (mode == "retired15"), (mode, result)
    print(json.dumps({"case": mode, "passed": True, "qualified": result["qualified"],
                      "stage": result["stage"], "error": result.get("error")}))
