#!/usr/bin/env python3
"""Stage only a private policy copy and existing typed F34 publication guards."""

import difflib
import hashlib
import json
from pathlib import Path
import shutil
import subprocess


OLD = Path('/tmp/d1-visual-semantics-20261026/presentation-rewards-v3-source')
NEW = Path('/tmp/d1-visual-semantics-20261026/presentation-wipe-timer-source002')
OUT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P03-timer-source-qualification001')
PACKAGE = Path('v2/internal/bap')


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def once(text, before, after):
    assert text.count(before) == 1, before
    return text.replace(before, after, 1)


manifest_path = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/equipment-rewards-quantity-source-001/source-manifest.json')
manifest = json.loads(manifest_path.read_text())
assert manifest['source'] == str(OLD)
assert not NEW.exists()
for row in manifest['files']:
    source = OLD / row['path']
    assert source.is_file() and source.stat().st_size == row['bytes'] and digest(source) == row['sha256'], row['path']
for row in manifest['files']:
    source, target = OLD / row['path'], NEW / row['path']
    target.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy2(source, target)

path = NEW / PACKAGE / 'activity.go'
text = path.read_text()
text = once(text, '\t\t\towner = account.ID + "/" + character.ID',
            '\t\t\tdefinition = visualWipeTimerPolicy(definition, account.ID, character.ID, character.RuntimeKeyHex)\n\t\t\towner = account.ID + "/" + character.ID')
path.write_text(text)

path = NEW / PACKAGE / 'visual_semantics_probe_fixture.go'
text = path.read_text()
text = text.replace('visual-probe-rewards-003', 'visual-probe-wipe-timer-001')
text = once(text, '\tState      json.RawMessage\n}', '\tState      json.RawMessage\n\tWipeScope  *visualWipeTimerScope\n}')
text = once(text, '\tcontextRecord := map[string]any{"session_id": session.id,', '''	var wipeScope *visualWipeTimerScope
	if request.Domain == "wipe" {
		var err error
		wipeScope, err = visualWipeTimerContext(request, activity, session, core)
		if err != nil {
			session.mu.Unlock()
			return nil, err
		}
	}
	contextRecord := map[string]any{"session_id": session.id,''')
text = once(text, '''		fixture.Baselines[request.BaselineID] = visualProbeBaseline{Session: session, Core: core, Activity: activity,
			Generation: session.resourceJoinGeneration, Occurrence: core.PhaseScenes.occurrence, Epoch: wire.sensorEpoch,
			Current: *wire.current, Key: key, Domain: request.Domain, State: currentJSON}''', '''		fixture.Baselines[request.BaselineID] = visualProbeBaseline{Session: session, Core: core, Activity: activity,
			Generation: session.resourceJoinGeneration, Occurrence: core.PhaseScenes.occurrence, Epoch: wire.sensorEpoch,
			Current: *wire.current, Key: key, Domain: request.Domain, State: currentJSON, WipeScope: wipeScope}''')
text = once(text, '\tsession.mu.Unlock()\n\tvar desired []byte', '''	if request.Domain == "wipe" && (baseline.WipeScope == nil || wipeScope == nil || *baseline.WipeScope != *wipeScope) {
		session.mu.Unlock()
		return nil, fmt.Errorf("captured checkpoint, serial, simulator or world changed")
	}
	session.mu.Unlock()
	var desired []byte''')
text = once(text, '\tcommand.PublicationGuard = publicationGuard', '''	command.PublicationGuard = publicationGuard
	if request.Domain == "wipe" {
		after, ok := command.State.(HardWipeState)
		if !ok || baseline.WipeScope == nil {
			return nil, fmt.Errorf("typed wipe authority or captured scope missing")
		}
		command.PublicationGuard = visualWipeTimerPublicationGuard{
			Base: visualProbePublicationGuard{Baseline: baseline}, Scope: *baseline.WipeScope,
			After: after, Deadline: request.DeadlineUnixMilli,
		}
	}''')
path.write_text(text)
shutil.copy2(OUT / 'private-wipe-timer-fixture.go.txt', NEW / PACKAGE / 'visual_semantics_wipe_timer_fixture.go')
gofmt = '/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/gofmt'
changed = ['activity.go', 'visual_semantics_probe_fixture.go', 'visual_semantics_wipe_timer_fixture.go']
subprocess.run([gofmt, '-w', *[str(NEW / PACKAGE / name) for name in changed]], check=True)
patch = ''
for name in changed:
    before = (OLD / PACKAGE / name).read_text() if (OLD / PACKAGE / name).exists() else ''
    patch += ''.join(difflib.unified_diff(before.splitlines(True), (NEW / PACKAGE / name).read_text().splitlines(True),
                                        fromfile='qualified-rewards003/' + str(PACKAGE / name),
                                        tofile='private-wipe-timer001/' + str(PACKAGE / name)))
with (OUT / 'private-delta002.patch').open('x') as stream:
    stream.write(patch)
for row in manifest['files']:
    assert digest(OLD / row['path']) == row['sha256'], row['path']
report = {'status': 'staged_for_source_review_focused_tests_not_run', 'base_source': str(OLD), 'source': str(NEW),
          'base_manifest': str(manifest_path), 'base_manifest_sha256': digest(manifest_path),
          'verified_base_files': len(manifest['files']), 'old_source_postcheck_unchanged': True,
          'changed_files': {str(PACKAGE / name): digest(NEW / PACKAGE / name) for name in changed},
          'patch_sha256': digest(OUT / 'private-delta002.patch'), 'patch_lines': len(patch.splitlines()),
          'policy': 'Exact owned local-account/titan-light8 Lair launch receives a policy copy with30s countdown; original global map remains unchanged.',
          'build_started': False, 'runtime_started': False}
with (OUT / 'staged-source-receipt002.json').open('x') as stream:
    stream.write(json.dumps(report, indent=2) + '\n')
print(json.dumps(report))
