"""Build only the source-qualified private idle-load correction on EPYC2."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import time

SOURCE = Path("/tmp/d1-visual-semantics-20261026/environment-object-timer-source")
ROOT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/object-timer-build011")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


before = json.loads((ROOT.parent / "object-timer-build010/source-after010.json").read_text())
assert all(sha(SOURCE / name) == digest for name, digest in before.items())
with (ROOT / "source-before011.json").open("x") as output:
    json.dump(before, output, indent=2)
helper = SOURCE / "v2/internal/bap/visual_semantics_object_timer006.go"
hook = SOURCE / "v2/internal/bap/visual_semantics_probe_fixture.go"
shutil.copyfile(helper, ROOT / "helper.before011.go.txt")
shutil.copyfile(hook, ROOT / "hook.before011.go.txt")
patch = ROOT / "object-timer-idle-goal-contract015.diff"
subprocess.run(["git", "apply", "--check", str(patch)], cwd=SOURCE, check=True)
subprocess.run(["git", "apply", str(patch)], cwd=SOURCE, check=True)
text = helper.read_text()
old = "request.CaseID != environmentObjectTimerPrefix+request.Action ||"
assert text.count(old) == 1
text = text.replace(old, '(request.CaseID != environmentObjectTimerPrefix+request.Action &&\n'
                    '\t\t\t!(request.Action == "inspect" && request.CaseID == "ENV-OBJECT-TIMER015-inspect")) ||')
old = '"scene": "finale", "stage": "waiting", "ordinary_oversoul_deadline": false, "before": before}'
assert text.count(old) == 1
text = text.replace(old, '"scene": "finale", "stage": "waiting", "ordinary_oversoul_deadline": false, "before": before,\n'
                    '\t\t"load_goal_phase": core.Load.GoalPhase, "load_goal_reference": core.Load.Goal}')
helper.write_text(text)
test = SOURCE / "v2/internal/bap/visual_semantics_object_timer_idle015_test.go"
assert not test.exists()
shutil.copyfile(ROOT / "object-timer-idle-goal-contract015-test.go.txt", test)
with test.open("a") as output:
    output.write('''
func TestEnvironmentObjectTimerUniqueReadOnlyInspectionCase(t *testing.T) {
    fixture, _, session := environmentObjectTimerTestContext(t)
    session.selectedCore.Load = MembershipLoadState{Goal: WorldLoadReference{Index: -1, Hash: EmptyDefinitionHash}}
    request := environmentObjectTimerTestRequest("inspect", session)
    request.CaseID = "ENV-OBJECT-TIMER015-inspect"
    request.ExpectedSessionID = ""
    value, err := fixture.apply(request)
    if err != nil { t.Fatalf("unique read-only inspection refused: %v", err) }
    result := value.(map[string]any)
    if result["load_goal_phase"] != int8(0) || result["load_goal_reference"].(WorldLoadReference).Index != -1 {
        t.Fatal("actual idle load reference not retained")
    }
    if fixture.ObjectTimerTrial != nil || len(session.outbound) != 0 { t.Fatal("read-only alias captured or published") }
    request.Action = "setup_u"
    request.ExpectedSessionID = session.id
    if _, err = fixture.apply(request); err == nil { t.Fatal("read-only case alias admitted a mutation") }
}
''')
subprocess.run(["gofmt", "-w", str(helper), str(test)], check=True)
digest = sha(helper)
text, count = re.subn(r'const visualProbeSourceDigest = "[a-f0-9]+"',
                      'const visualProbeSourceDigest = "' + digest + '"', hook.read_text())
assert count == 1
hook.write_text(text)
subprocess.run(["gofmt", "-w", str(hook)], check=True)
environment = os.environ.copy()
environment.update(GOMAXPROCS="2", GOTOOLCHAIN="local", GOCACHE="/tmp/d1-visual-semantics-20261026/go-native-cache",
                   GOTMPDIR="/tmp/d1-visual-semantics-20261026/go-tmp-object-timer011")
Path(environment["GOTMPDIR"]).mkdir(exist_ok=True)
go = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go"
row = dict(start=time.time(), helper_digest=digest,
           private_files={str(path.relative_to(SOURCE)): sha(path) for path in (helper, hook, test)},
           operations=[], production_files_changed=0,
           scope="Remove only unsupported Goal.Index32 eligibility; retain settled phase/current/lifetime/publication/owner and full captured Goal pin. One exact read-only case alias, raw load observation; no mutation alias or TTL change.")
for label, command in (
        ("focused-tests", [go, "test", "-p", "2", "-count=1", "-run", "^TestEnvironmentObjectTimer", "./v2/internal/bap"]),
        ("build", [go, "build", "-p", "2", "-o", str(ROOT / "d1-v2-server-object-timer011"), "./v2/cmd/d1-v2-server"])):
    started = time.time()
    result = subprocess.run(command, cwd=SOURCE, env=environment, capture_output=True, text=True, timeout=180)
    row["operations"].append(dict(label=label, argv=command, start=started, end=time.time(),
                                  exit_code=result.returncode, stdout=result.stdout, stderr=result.stderr))
    (ROOT / (label + ".stdout")).write_text(result.stdout)
    (ROOT / (label + ".stderr")).write_text(result.stderr)
    if result.returncode:
        break
row["all_passed"] = len(row["operations"]) == 2 and all(item["exit_code"] == 0 for item in row["operations"])
row["end"] = time.time()
if row["all_passed"]:
    row["binary_sha256"] = sha(ROOT / "d1-v2-server-object-timer011")
with (ROOT / "private-build011.json").open("x") as output:
    json.dump(row, output, indent=2)
print(json.dumps(row))
assert row["all_passed"]
