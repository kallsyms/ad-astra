#!/usr/bin/env python3
"""Create an exact Go overlay; never modify the retained frozen source."""
import hashlib
import json
from pathlib import Path
import subprocess

SOURCE = Path('/tmp/d1-visual-semantics-20261026/environment-phase-only-source')
STAGE = Path('/tmp/d1-visual-semantics-20261026/world-ref028')
PACKAGE = SOURCE / 'v2/internal/bap'
STAGE.mkdir(parents=True, exist_ok=True)


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise RuntimeError(f'exact source seam missing: {old[:100]}')
    return text.replace(old, new)


helper = Path('/tmp/environment_world_ref028.go').read_bytes()
digest = hashlib.sha256(helper).hexdigest()
fixture = (PACKAGE / 'visual_semantics_probe_fixture.go').read_text()
fixture = replace_once(fixture, '\tRequestSHA                string\n',
                       '\tRequestSHA                string\n\tWorldClockTrial *environmentWorldClockTrial\n')
fixture = replace_once(fixture,
    'func (fixture *visualProbeFixture) applyActivity(request visualSemanticsProbeRequest, activity *activityInstance, session *Session) (any, error) {',
    'func (fixture *visualProbeFixture) applyActivity(request visualSemanticsProbeRequest, activity *activityInstance, session *Session) (any, error) {\n'
    '\tif (request.Domain == "world_interval" || request.Domain == "world_reference") { return fixture.applyEnvironmentWorldClock(request, activity, session) }')
fixture = replace_once(fixture,
    'const visualProbeRequestPath = "/run/server/environment-probe-request.json"',
    'const visualProbeRequestPath = "/run/server/world-clock019-request.json"')
fixture = replace_once(fixture,
    'const visualProbeReceiptPath = "/run/evidence/environment-live-v3/server/probe-receipts.jsonl"',
    'const visualProbeReceiptPath = "/run/evidence/world-clock019/server/probe-receipts.jsonl"')
old_digest = next(line for line in fixture.splitlines() if line.startswith('const visualProbeSourceDigest = '))
fixture = replace_once(fixture, old_digest, f'const visualProbeSourceDigest = "{digest}"')
fixture = replace_once(fixture, '\t\tvar lastDigest string\n',
    '\t\tvar lastDigest, pendingDigest string\n\t\tvar firstSeen time.Time\n\t\tattempts := 0\n')
fixture = replace_once(fixture, '\t\t\tstarted := time.Now()\n',
    '\t\t\tstarted := time.Now()\n\t\t\tif pendingDigest != digest { pendingDigest, firstSeen, attempts = digest, started, 0 }\n\t\t\tattempts++\n')
fixture = replace_once(fixture,
    '\t\t\tif errors.Is(err, errVisualProbePending) && request.DeadlineUnixMilli > time.Now().UnixMilli() {\n\t\t\t\tcontinue\n\t\t\t}',
    '\t\t\tif errors.Is(err, errVisualProbePending) && request.DeadlineUnixMilli > time.Now().UnixMilli() {\n'
    '\t\t\t\tif attempts == 1 { fixture.receipt(map[string]any{"case_id":request.CaseID,"status":"planned","request_sha256":digest,"first_seen_unix_milli":firstSeen.UnixMilli(),"attempt_count":attempts,"pending_reason":err.Error(),"request":request}) }\n'
    '\t\t\t\tcontinue\n\t\t\t}')
fixture = replace_once(fixture,
    '"started_unix_milli": started.UnixMilli(), "finished_unix_milli": time.Now().UnixMilli(), "result": result, "status": "written"}',
    '"started_unix_milli": started.UnixMilli(), "finished_unix_milli": time.Now().UnixMilli(), "result": result, "status": "written", "first_seen_unix_milli":firstSeen.UnixMilli(), "attempt_count":attempts}')

phase = (PACKAGE / 'environment_lifetime_phase_only.go').read_text()
phase = replace_once(phase,
    'case "visual-probe/ENV-LIFETIME-PHASE-002-A-control3", "visual-probe/ENV-LIFETIME-PHASE-002-A2-playing3":',
    'case "visual-probe/ENV-LIFETIME-PHASE-002-A-control3", "visual-probe/ENV-LIFETIME-PHASE-002-A2-playing3", "visual-probe/ENV-WORLD-CLOCK019-cleanup-playing3", "visual-probe/ENV-WORLD-REF028-cleanup-playing3":')
phase = replace_once(phase,
    'case "visual-probe/ENV-LIFETIME-PHASE-002-B-results7":',
    'case "visual-probe/ENV-LIFETIME-PHASE-002-B-results7", "visual-probe/ENV-WORLD-CLOCK019-setup-results7", "visual-probe/ENV-WORLD-REF028-setup-results7":')

files = {
    'visual_semantics_probe_fixture.go': fixture.encode(),
    'environment_lifetime_phase_only.go': phase.encode(),
    'environment_world_clock019.go': helper,
    'environment_world_clock019_test.go': Path('/tmp/environment_world_clock019_test.go').read_bytes(),
    'environment_world_ref028_test.go': Path('/tmp/environment_world_ref028_test.go').read_bytes(),
}
overlay = {}
for name, content in files.items():
    path = STAGE / name
    path.write_bytes(content)
    overlay[str(PACKAGE / name)] = str(path)
subprocess.run(['/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/gofmt', '-w']
               + list(overlay.values()), check=True)
# The receipt names the exact formatted helper that the compiler reads.
digest = hashlib.sha256((STAGE / 'environment_world_clock019.go').read_bytes()).hexdigest()
fixture_path = STAGE / 'visual_semantics_probe_fixture.go'
formatted_fixture = fixture_path.read_text()
old_digest = next(line for line in formatted_fixture.splitlines() if line.startswith('const visualProbeSourceDigest = '))
fixture_path.write_text(replace_once(formatted_fixture, old_digest, f'const visualProbeSourceDigest = "{digest}"'))
subprocess.run(['/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/gofmt', '-w', str(fixture_path)], check=True)
(STAGE / 'overlay.json').write_text(json.dumps({'Replace': overlay}, indent=2) + '\n')
(STAGE / 'stage.json').write_text(json.dumps({
    'source': str(SOURCE), 'source_modified': False, 'helper_sha256': digest,
    'files': {name: hashlib.sha256((STAGE / name).read_bytes()).hexdigest() for name in files},
    'overlay': str(STAGE / 'overlay.json'),
}, indent=2) + '\n')
print(json.dumps({'stage': str(STAGE), 'helper_sha256': digest, 'source_modified': False}))
