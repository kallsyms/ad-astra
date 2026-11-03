"""Run bounded shield CLI controls in a CPU-only disconnected target image."""
import hashlib
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/p12-shield452")
BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/p12-wrapper192")
IMAGE = "e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328"
CASES = json.loads('[{"name": "original", "phase": "inspect", "mode": "normal", "receipt": null, "expected": 0, "write": false}, {"name": "a", "phase": "shield-A-notified", "mode": "notified-positive", "receipt": "original.json", "expected": 0, "write": true}, {"name": "b", "phase": "shield-B", "mode": "normal", "receipt": "a.json", "expected": 0, "write": true}, {"name": "a2", "phase": "shield-A2", "mode": "normal", "receipt": "b.json", "expected": 0, "write": true}, {"name": "restore", "phase": "restore", "mode": "normal", "receipt": "a2.json", "expected": 0, "write": true}, {"name": "notified-no-flag", "phase": "shield-A-notified", "mode": "notified-no-flag", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-full-current", "phase": "shield-A-notified", "mode": "notified-full-current", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-excluded-pool", "phase": "shield-A-notified", "mode": "notified-excluded-pool", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-foreign-limits", "phase": "shield-A-notified", "mode": "notified-foreign-limits", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-source-code", "phase": "shield-A-notified", "mode": "notified-source-code", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-cache-mismatch", "phase": "shield-A-notified", "mode": "notified-cache-mismatch", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-clear-before-write", "phase": "shield-A-notified", "mode": "notified-clear-before-write", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-owner-during-bracket", "phase": "shield-A-notified", "mode": "notified-owner-during-bracket", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-state-during-bracket", "phase": "shield-A-notified", "mode": "notified-state-during-bracket", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-flag-during-bracket", "phase": "shield-A-notified", "mode": "notified-flag-during-bracket", "receipt": "original.json", "expected": 2, "write": false}, {"name": "bad-owner", "phase": "shield-B", "mode": "bad-owner", "receipt": "a.json", "expected": 2, "write": false}, {"name": "bad-character", "phase": "shield-B", "mode": "bad-character", "receipt": "a.json", "expected": 2, "write": false}, {"name": "bad-generation", "phase": "shield-B", "mode": "bad-generation", "receipt": "a.json", "expected": 2, "write": false}, {"name": "retired-vitality", "phase": "shield-B", "mode": "retired-vitality", "receipt": "a.json", "expected": 2, "write": false}, {"name": "extra-linked-component", "phase": "shield-B", "mode": "extra-linked-component", "receipt": "a.json", "expected": 2, "write": false}, {"name": "bad-array-schema", "phase": "shield-B", "mode": "bad-array-schema", "receipt": "a.json", "expected": 2, "write": false}, {"name": "bad-pool-flags", "phase": "shield-B", "mode": "bad-pool-flags", "receipt": "a.json", "expected": 2, "write": false}, {"name": "wrong-dispatch", "phase": "shield-B", "mode": "wrong-dispatch", "receipt": "a.json", "expected": 2, "write": false}, {"name": "foreign-limit-assist", "phase": "shield-B", "mode": "foreign-limit-assist", "receipt": "a.json", "expected": 2, "write": false}, {"name": "forged-original", "phase": "shield-B", "mode": "forged-original", "receipt": "a.json", "expected": 2, "write": false}, {"name": "unqualified-previous", "phase": "shield-B", "mode": "unqualified-previous", "receipt": "a.json", "expected": 2, "write": false}, {"name": "cache-equation-mismatch", "phase": "shield-B", "mode": "cache-equation-mismatch", "receipt": "a.json", "expected": 2, "write": false}, {"name": "b-without-a", "phase": "shield-B", "mode": "normal", "receipt": "original.json", "expected": 2, "write": false}, {"name": "restore-foreign", "phase": "restore", "mode": "restore-foreign-limits", "receipt": "b.json", "expected": 2, "write": false}, {"name": "pre-native-drift", "phase": "shield-B", "mode": "pre-native-drift", "receipt": "a.json", "expected": 0, "write": true}, {"name": "post-native-regeneration", "phase": "shield-B", "mode": "post-native-regeneration", "receipt": "a.json", "expected": 0, "write": true}, {"name": "post-opposite-current", "phase": "shield-B", "mode": "post-opposite-current", "receipt": "a.json", "expected": 0, "write": true}, {"name": "post-current-range", "phase": "shield-B", "mode": "post-current-range", "receipt": "a.json", "expected": 0, "write": true}, {"name": "native-scalar-drift", "phase": "shield-B", "mode": "native-scalar-drift", "receipt": "a.json", "expected": 0, "write": true}, {"name": "post-excluded-pool", "phase": "shield-B", "mode": "post-excluded-pool", "receipt": "a.json", "expected": 2, "write": true}, {"name": "post-maximum-during-tuple", "phase": "shield-B", "mode": "post-maximum-during-tuple", "receipt": "a.json", "expected": 2, "write": true}, {"name": "post-owner-during-tuple", "phase": "shield-B", "mode": "post-owner-during-tuple", "receipt": "a.json", "expected": 2, "write": true}, {"name": "post-cache-outside-range", "phase": "shield-B", "mode": "post-cache-outside-range", "receipt": "a.json", "expected": 2, "write": true}, {"name": "a2-cannot-fit", "phase": "shield-A2", "mode": "a2-cannot-fit", "receipt": "b.json", "expected": 2, "write": false}, {"name": "restore-native-current", "phase": "restore", "mode": "previous-state-changed", "receipt": "b.json", "expected": 0, "write": true}, {"name": "notified-health-damaged", "phase": "shield-A-notified", "mode": "notified-health-damaged", "receipt": "original.json", "expected": 2, "write": false}, {"name": "notified-shield-zero", "phase": "shield-A-notified", "mode": "notified-shield-zero", "receipt": "original.json", "expected": 2, "write": false}, {"name": "original82", "phase": "inspect", "mode": "baseline82", "receipt": null, "expected": 0, "write": false}, {"name": "a82", "phase": "shield-A-notified", "mode": "notified-positive", "receipt": "original82.json", "expected": 0, "write": true}, {"name": "b82", "phase": "shield-B", "mode": "normal", "receipt": "a82.json", "expected": 0, "write": true}, {"name": "a282", "phase": "shield-A2", "mode": "normal", "receipt": "b82.json", "expected": 0, "write": true}, {"name": "restore82", "phase": "restore", "mode": "normal", "receipt": "a282.json", "expected": 0, "write": true}]')
started = time.time()
results = []
for case in CASES:
    output = ROOT / "controls456" / (case["name"] + ".json")
    argv = ["docker", "run", "--rm", "--network", "none", "--cpus", "1", "--memory", "512m",
            "--entrypoint", "python3", "-v", str(BASE) + ":/base:ro",
            "-v", str(ROOT / "input456") + ":/input:ro",
            "-v", str(ROOT / "controls456") + ":/out", IMAGE,
            "/input/P12-shield-observed-controls454.py", "--wrapper-controls",
            "/base/P12-wrapper-cli-preflight193.py", "--reader", "/base/P12-direct-wrapper-read192.py",
            "--writer", "/input/P12-shield-observed452.py", "--definition",
            "/base/static248/80a6a11f_ref-80800861_type-10_subtype-00.bin",
            "--mode", case["mode"], "--phase", case["phase"], "--output", "/out/" + output.name]
    if case["receipt"]:
        argv += ["--receipt", "/out/" + case["receipt"]]
    run = subprocess.run(argv, capture_output=True, text=True, timeout=12)
    body = json.loads(output.read_text()) if output.exists() else {}
    passed = run.returncode == case["expected"] and body.get("write_attempted") == case["write"]
    row = dict(case, argv=argv, returncode=run.returncode, stdout=run.stdout, stderr=run.stderr,
               status=body.get("status"), error=body.get("error"),
               write_attempted=body.get("write_attempted"), passed=passed,
               output_sha256=hashlib.sha256(output.read_bytes()).hexdigest() if output.exists() else None)
    results.append(row)
    print(json.dumps({k:row[k] for k in ("name", "passed", "status", "error")}), flush=True)
    if not passed:
        break
# Expected numeric endpoints are independent literals from the qualified pool0 equation.
checks = []
if all(x["passed"] for x in results) and len(results) == len(CASES):
    for name, limits, scalars, cache in [
        ("a", [65,65,85,85], [.5,1], [85,85,32.5,65]),
        ("b", [130,130,85,85], [.25,1], [85,85,32.5,130]),
        ("a2", [65,65,85,85], [.5,1], [85,85,32.5,65]),
        ("a82", [82.5,82.5,85,85], [.5,1], [85,85,41.25,82.5]),
        ("b82", [165,165,85,85], [.25,1], [85,85,41.25,165]),
        ("a282", [82.5,82.5,85,85], [.5,1], [85,85,41.25,82.5]),
    ]:
        body = json.loads((ROOT / "controls456" / (name + ".json")).read_text())
        good = (body["expected"]["limits"] == limits
                and body["expected"]["scalars"][:2] == scalars
                and body["observed_sample"]["cache_values"] == cache)
        # A changes only shield fraction; B/A2 only shield pair+fraction, never health max/scalar.
        component = body["before"]["component"]
        addresses = {x[1] for x in body["writes"]}
        allowed = {component+0x4b0} if name.startswith("a") and not name.startswith("a2") else {component+0x20,component+0x24,component+0x4b0}
        good = good and addresses.issubset(allowed)
        checks.append(dict(name=name, passed=good, expected_limits=limits, expected_cache=cache,
                           actual_write_addresses=sorted(addresses)))
inputs = []
for path in [*sorted((ROOT / "input456").glob("*.py")), BASE/"P12-direct-wrapper-read192.py",
             BASE/"P12-wrapper-cli-preflight193.py",
             BASE/"static248/80a6a11f_ref-80800861_type-10_subtype-00.bin"]:
    data = path.read_bytes()
    inputs.append(dict(path=str(path), bytes=len(data), sha256=hashlib.sha256(data).hexdigest()))
receipt = dict(id="P12-shield-cli-validation456", started_unix=started, finished_unix=time.time(),
               image=IMAGE, network="none", gpu=False, inputs=inputs, results=results,
               independent_numeric_checks=checks, passed=sum(x["passed"] for x in results),
               expected=len(CASES), failed=[x["name"] for x in results if not x["passed"]],
               numeric_failed=[x["name"] for x in checks if not x["passed"]],
               scope="fresh full-main fixture only; no actual PINE/gameplay/visible result")
(ROOT / "validation456.json").write_text(json.dumps(receipt, indent=2) + "\n")
raise SystemExit(0 if len(results)==len(CASES) and not receipt["failed"] and not receipt["numeric_failed"] else 2)
