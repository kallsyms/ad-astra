"""One continuous A/B/restored Taniks recording; failures preserve the client."""

import importlib.util
import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/taniks042")
OUT = ROOT / "evidence/client/window053"
CLIENT = "d1-environment-taniks042-client"
BASE = ["docker", "exec", "-e", "PYTHONPATH=/run/observer/reader-tools:/run/tools:/run/observer",
        CLIENT, "python3"]
RESULT = dict(field_publications=[], samples=[], recording_scope="Independent continuous60s A/B/restored observation; no shield/AI meaning assumed.")


def save():
    (OUT / "window-result.json").write_text(json.dumps(RESULT, indent=2) + "\n")


def sample(kind, label, revision, generation):
    target = "/run/evidence/client/window053/" + label + ".json"
    common = ["--binding", "/run/evidence/client/taniks-binding.json", "--linked-reader", "/run/observer/read_receiver061.py",
              "--tools", "/run/observer/reader-tools", "--output", target]
    if kind == "UI":
        command = BASE + ["/run/observer/read_taniks_ui052.py", "--source040", "/run/observer/native-consumer040.json",
                          "--source041", "/run/observer/reader-source041.json", "--hud-reader", "/run/observer/P12-direct-wrapper-read192.py"] + common
    else:
        command = BASE + ["/run/observer/read_controller044.py", "--generation", str(generation), "--revision", str(revision)] + common
    started = time.time()
    try:
        result = subprocess.run(command, capture_output=True, text=True, timeout=12)
        entry = dict(kind=kind, label=label, started_unix=started, completed_unix=time.time(), exit=result.returncode,
                     stdout=result.stdout[-1000:], stderr=result.stderr[-2000:])
    except subprocess.TimeoutExpired as error:
        entry = dict(kind=kind, label=label, started_unix=started, completed_unix=time.time(), timeout=str(error))
    RESULT["samples"].append(entry)
    save()
    return OUT / (label + ".json")


def observed(path):
    return path.exists() and json.loads(path.read_text()).get("qualified") is True


def request(action, ui, controller):
    argv = ["python3", str(ROOT / "observer/request053.py"), action, "--config", str(ROOT / "caller-config.json"),
            "--binding", str(ROOT / "evidence/client/taniks-binding.json"), "--controller", str(controller)]
    if ui is not None and ui.exists():
        argv.extend(["--ui", str(ui)])
    result = subprocess.run(argv, capture_output=True, text=True, timeout=8)
    RESULT["field_publications" if action in ("publish", "restore") else "observations"].append(
        dict(action=action, completed_unix=time.time(), exit=result.returncode, stdout=result.stdout, stderr=result.stderr))
    save()
    if result.returncode != 0:
        raise RuntimeError("typed request refused or uncertain; preserve and never resend: " + action)


def image(label):
    result = subprocess.run(["python3", str(ROOT / "control042.py"), "screenshot", "--full-screen",
                             "/run/evidence/client/window053/" + label + ".png"], capture_output=True, text=True, timeout=8)
    RESULT.setdefault("images", []).append(dict(label=label, time=time.time(), exit=result.returncode, output=result.stdout, stderr=result.stderr))
    save()


def main():
    OUT.mkdir(exist_ok=True)
    (OUT / "window-once.lock").open("x").close()
    inspected = json.loads((ROOT / "evidence/probe/requests/inspect.receipt.json").read_text())
    generation = inspected["result"]["actor"]["Generation"]
    RESULT["observations"] = []
    module_path = ROOT / "observer/bounded_recording009.py"
    import hashlib
    if hashlib.sha256(module_path.read_bytes()).hexdigest() != "046b861aca98190e3df441c39d6b2274d8420e3bdbfabb543cc7e8c78406c13a":
        raise RuntimeError("frozen owned recorder differs")
    spec = importlib.util.spec_from_file_location("recording009", module_path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    recording = module.BoundedRecording(["docker", "exec", CLIENT], OUT, "/run/evidence/client/window053")
    deadline = None
    try:
        recording.start()
        deadline = time.monotonic() + 60
        RESULT["recording_first_frame"] = recording.first_frame
        save()
        ui = sample("UI", "capture-UI", 0, generation)
        controller = sample("controller", "capture-controller", 0, generation)
        if not observed(ui) or not observed(controller):
            raise RuntimeError("cold A binding refused; no field publication")
        request("capture", ui, controller)
        image("A-original")
        ui = sample("UI", "immediate-A-UI", 0, generation)
        controller = sample("controller", "immediate-A-controller", 0, generation)
        if not observed(ui) or not observed(controller):
            raise RuntimeError("immediate A binding refused; no field publication")
        recording.check()
        request("publish", ui, controller)
        written_at = time.monotonic()
        time.sleep(2)
        sample("UI", "B-UI", 1, generation)
        sample("controller", "B-controller", 1, generation)
        image("B-original")
        while time.monotonic() < written_at + 12:
            try:
                recording.check()
            except RuntimeError as error:
                RESULT["recording_error"] = str(error)
                save()
            time.sleep(0.1)
        # UI observations can refuse without blocking independently qualified
        # same-owner restoration or terminating the continuous recording.
        ui = sample("UI", "before-restore-UI", 1, generation)
        controller = sample("controller", "before-restore-controller", 1, generation)
        if not observed(controller):
            raise RuntimeError("same-owner completed B controller not qualified; no guessed restoration")
        request("restore", ui, controller)
        time.sleep(2)
        sample("UI", "A2-UI", 2, generation)
        sample("controller", "A2-controller", 2, generation)
        image("A2-original")
    except Exception as error:
        RESULT["error"] = repr(error)
        save()
    finally:
        # Keep the full independent clip after an observer/request failure.
        # The recorder's existing process/start/argv guard owns any stop.
        if deadline is not None:
            while time.monotonic() < deadline:
                try:
                    recording.check()
                except RuntimeError as error:
                    RESULT["recording_error"] = str(error)
                    break
                time.sleep(0.1)
        try:
            recording.finish()
        except Exception as error:
            RESULT["recording_finish_error"] = repr(error)
        RESULT["completed_unix"] = time.time()
        save()


if __name__ == "__main__":
    main()
