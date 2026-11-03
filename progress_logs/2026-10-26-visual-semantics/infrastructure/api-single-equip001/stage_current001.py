"""Reuse the existing remote dependency stage, copying only changed inputs."""

import hashlib
import json
import subprocess
import tarfile
from pathlib import Path


ROOT = Path.cwd()
WORK = ROOT / ".d1/runlogs/api-single-equip001"
REMOTE = "/tmp/d1-api-single-equip001"
BASE = "/tmp/d1-general-vault-take001/combined-private-source004"
EXISTING_OVERLAY = "/tmp/d1-api-mutation-recipient001/overlay.json"
EXPECTED = "/tmp/d1-api-mutation-recipient001/source-input001.json"
EVIDENCE = ROOT / "progress_logs/2026-10-26-visual-semantics/infrastructure/api-single-equip001"


def main():
    manifest = json.loads(subprocess.check_output(["ssh", "epyc2", "cat " + EXPECTED]))["files"]
    paths = set(manifest)
    paths.add("v2/internal/bap/testdata/starter-native-creation-retail.json")
    paths.add("v2/internal/bap/testdata/activity-scoreboard-entry-native.json")
    for directory in {str(Path(path).parent) for path in paths if path.endswith(".go")}:
        paths.update(str(path.relative_to(ROOT)) for path in (ROOT / directory).glob("*.go"))
    desired = {}
    for relative in sorted(paths):
        path = ROOT / relative
        if path.is_file():
            raw = path.read_bytes()
            desired[relative] = {"sha256": hashlib.sha256(raw).hexdigest(), "bytes": len(raw)}
    request = {"base": BASE, "overlay": EXISTING_OVERLAY, "files": desired}
    payload = json.dumps(request)
    program = "request=" + repr(payload) + r'''
import json,hashlib,os
request=json.loads(request)
replace=json.load(open(request['overlay']))['Replace']
needed=[]
for relative,pin in request['files'].items():
    original=request['base']+'/'+relative
    effective=replace.get(original,original)
    if not effective or not os.path.isfile(effective) or hashlib.sha256(open(effective,'rb').read()).hexdigest()!=pin['sha256']:
        needed.append(relative)
extras=[]
for directory in {os.path.dirname(path) for path in request['files'] if path.endswith('.go')}:
    for name in os.listdir(request['base']+'/'+directory):
        relative=directory+'/'+name
        if name.endswith('.go') and relative not in request['files']:
            extras.append(relative)
print(json.dumps({'needed':needed,'excluded_extra_go_files':sorted(extras),'replace':replace}))
'''
    scan = json.loads(subprocess.check_output(["ssh", "epyc2", "python3 -"], input=program.encode()))
    overlay = scan["replace"]
    for relative in scan["needed"]:
        overlay[BASE + "/" + relative] = REMOTE + "/current/" + relative
    for relative in scan["excluded_extra_go_files"]:
        overlay[BASE + "/" + relative] = ""
    for original in list(overlay):
        if original.startswith(BASE + "/") and original.endswith(".go"):
            relative = original[len(BASE) + 1:]
            if relative not in desired:
                overlay[original] = ""
                if relative not in scan["excluded_extra_go_files"]:
                    scan["excluded_extra_go_files"].append(relative)
    helper = "v2/internal/accountservice/api_single_equip001_test.go"
    overlay[BASE + "/" + helper] = REMOTE + "/browser_fixture001_test.go"
    (WORK / "overlay.json").write_text(json.dumps({"Replace": overlay}, indent=2) + "\n")
    source = {
        "base": BASE, "existing_overlay": EXISTING_OVERLAY, "existing_production_manifest": EXPECTED,
        "files": desired, "copied_current_files": scan["needed"],
        "excluded_extra_go_files": scan["excluded_extra_go_files"],
        "helper_virtual_path": helper,
        "scope": "Exact current dependency inputs over an unchanged reused stage. Private deltas are replaced where their bytes differ; unlisted Go additions are excluded. No production source is mutated.",
    }
    (WORK / "source-input001.json").write_text(json.dumps(source, indent=2) + "\n")
    with tarfile.open(WORK / "input.tar", "w") as archive:
        for name in ["overlay.json", "source-input001.json"]:
            archive.add(WORK / name, arcname=name)
        archive.add(EVIDENCE / "browser_fixture001_test.go.txt", arcname="browser_fixture001_test.go")
        archive.add(EVIDENCE / "run_browser001.py", arcname="run_browser001.py")
        for relative in scan["needed"]:
            archive.add(ROOT / relative, arcname="current/" + relative)
    subprocess.run(["ssh", "epyc2", "mkdir -p " + REMOTE], check=True)
    with (WORK / "input.tar").open("rb") as stream:
        subprocess.run(["ssh", "epyc2", "tar -xf - -C " + REMOTE], stdin=stream, check=True)
    print(json.dumps({"current_inputs": len(desired), "copied_files": len(scan["needed"]),
                      "excluded_extra_go_files": len(scan["excluded_extra_go_files"]),
                      "transfer_bytes": (WORK / "input.tar").stat().st_size}))


if __name__ == "__main__":
    main()
