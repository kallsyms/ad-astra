"""Keep attempt015 immutable; prepare fixed paths and immediate aim/fire for016."""

import ast
import hashlib
import json
from pathlib import Path


OWN = Path(__file__).resolve().parent
source = OWN / "readers"
destination = OWN / "readers016"
destination.mkdir(exist_ok=True)
original = (source / "run_index012_visible.py").read_text()
assert hashlib.sha256(original.encode()).hexdigest() == "6ef060c282fdd3a31f2a19967efc15f48de8006950ad45c2ac865747e2caae2e"
records = []
for path in sorted(source.iterdir()):
    if not path.is_file():
        continue
    text = path.read_text()
    if path.suffix == ".py":
        text = text.replace('server/stat-index012/source"', 'server/stat-index012/source016"')
        text = text.replace('server/stat-index012/source:/run/tools', 'server/stat-index012/source016:/run/tools')
    if path.name in {"run_index012_visible.py", "submit_index012_encounter.py"}:
        text = text.replace('subject/stat-index012"', 'subject/stat-index012/retry016"')
        text = text.replace('"/run/evidence/stat-index012"', '"/run/evidence/stat-index012/retry016"')
    if path.name == "guard_original_index012.py":
        text = text.replace('native-stat-index012/runtime012"', 'native-stat-index012/runtime012/retry016"')
    if path.name == "run_index012_visible.py":
        start = text.index('        run(EXEC + ["python3", SOURCE_GUEST + "/aim_attack_shank28.py"', text.index('"target-final-before")'))
        end = text.index('        delayed = []', start)
        text = text[:start] + '''        result["aim_fire_attempt_started_at"] = time.time()
        run(EXEC + ["python3", SOURCE_GUEST + "/aim_fire_once016.py", "--pid", str(args.pid),
                    "--guardian", str(args.guardian), "--target", str(target),
                    "--baseline", guest + "/target-final-before.json",
                    "--output", guest + "/aim-final.json"], "aim-and-ordinary-R1")
        fire = json.loads((output / "aim-final.json").read_text())
        result["shot_pulses_submitted"] = fire["shot_pulses_submitted"]
        result["shot_submitted_at"] = fire["fire_requested_at"]
''' + text[end:]
        marker = '    finally:\n        if video is not None:'
        assert text.count(marker) == 1
        text = text.replace(marker, '''    finally:
        fire_receipt = output / "aim-final.json"
        if fire_receipt.exists():
            fire = json.loads(fire_receipt.read_text())
            result["shot_pulses_submitted"] = fire["shot_pulses_submitted"]
            result["shot_submitted_at"] = fire.get("fire_requested_at")
        if video is not None:''')
    if path.suffix == ".py":
        ast.parse(text)
    out = destination / path.name
    out.write_text(text)
    records.append(dict(file=out.name, sha256=hashlib.sha256(out.read_bytes()).hexdigest()))
helper = OWN / "aim_fire_once016.py"
ast.parse(helper.read_text())
(destination / helper.name).write_bytes(helper.read_bytes())
records.append(dict(file=helper.name, sha256=hashlib.sha256(helper.read_bytes()).hexdigest()))
receipt = dict(scope="Fixed successor paths and immediate guarded camera-to-ordinary-R1; no Go/server behavior change",
               original_controller_sha256=hashlib.sha256(original.encode()).hexdigest(), files=records,
               retained="attempt015 originals/source/results untouched; same World producer and target guards",
               native_scope="Only guarded local camera angles and standard single R1; own-health assist separately journaled")
(OWN / "derivation016.json").write_text(json.dumps(receipt, indent=2) + "\n")
print(json.dumps({"files": len(records), "syntax": "passed"}))
