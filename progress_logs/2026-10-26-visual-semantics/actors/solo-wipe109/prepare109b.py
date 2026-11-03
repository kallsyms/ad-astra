"""Create one private authored-Blast startup qualifier; originals are read-only."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

OLD = Path('/tmp/d1-f37-walker111')
ROOT = Path('/dev/shm/d1-solo-wipe109')


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    manifest = json.loads((OLD / 'source177.json').read_text())
    for record in manifest['files']:
        assert sha(OLD / 'source177' / record['path']) == record['sha256'], record['path']
    fixture = OLD / 'arrived111.sqlite'
    assert sha(fixture) == 'f539ab477a42078086c24fbafb91a358a4d8f1c7c8d6880f73fb123f052f893d'
    assert not Path(str(fixture) + '-wal').exists()
    stage = ROOT / 'source109'
    assert not stage.exists()
    stage.mkdir()
    for record in manifest['files']:
        target = stage / record['path']
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(OLD / 'source177' / record['path'], target)
        assert sha(target) == record['sha256']
    bap = stage / 'v2/internal/bap'
    continuation = bap / 'visual_f37_continuation.go'
    code = continuation.read_text().replace('172.30.234.20', '172.31.209.20')
    needle = '\tcore.MissionAuthority[core.lifetimeSensorKey()] = life\n'
    assert code.count(needle) == 1
    retarget = '''	if os.Getenv("D1_SOLO_WIPE109") == "actual178" {
        if core.Startup == nil || core.Startup.definition == nil {
            return fmt.Errorf("owned earned Blast startup metadata absent")
        }
        metadata := *core.Startup.definition
        metadata.Playable = WorldLoadReference{Unknown00: 1, Index: 16, Hash: EmptyDefinitionHash}
        metadata.PlayablePhaseIndex, metadata.PlayablePhaseHash = life.PhaseIndex, life.PhaseHash
        metadata.InitialPhaseHash = life.PhaseHash
        // This earned occurrence already owns its objective. Cold admission
        // replays neither the opening objective nor a completed intro movie.
        metadata.NoObjective, metadata.ObjectiveName, metadata.ObjectiveRegistry = true, "", 0
        metadata.CinematicName, metadata.CinematicRegistry = "", 0
        startup, err := newConfiguredDestinationStartup(core, metadata)
        if err != nil { return err }
        startup.Lifetime = life
        core.Startup = startup
    }
'''
    continuation.write_text(code.replace(needle, retarget + needle))
    timing = bap / 'visual_f37_timing.go'
    code = timing.read_text()
    needle = 'command.Objective == "devils_lair_walker" && a.f37Timing == nil {'
    assert code.count(needle) == 1
    code = code.replace(needle, 'command.Objective == "devils_lair_walker" && a.f37Timing == nil && os.Getenv("D1_SOLO_WIPE109") != "actual178" {')
    timing.write_text(code)
    # The original helper remains compiled for its existing refusal checks;
    # our admission helper never calls its generated Ready/Started inputs.
    original_test = bap / 'visual_f37_caller_test.go'
    original_test.write_text(original_test.read_text().replace('172.30.234.20', '172.31.209.20'))
    new_test = bap / 'solo_wipe109_test.go'
    new_test.write_bytes((ROOT / 'input/solo_wipe109_test.go.txt').read_bytes())
    changed = [continuation, timing, original_test, new_test]
    subprocess.run(['/usr/local/go/bin/gofmt', '-w', *map(str, changed)], check=True)
    rows = []
    for path in sorted(stage.rglob('*')):
        if path.is_file():
            rows.append({'path': str(path.relative_to(stage)), 'bytes': path.stat().st_size, 'sha256': sha(path)})
    receipt = {'scope': 'Private actual178 startup replay only; no native/server build.',
               'base': str(OLD / 'source177'), 'all_base_2576_pins_verified': True,
               'fixture': str(fixture), 'fixture_sha256': sha(fixture),
               'actual_input_sha256': sha(ROOT / 'input/actual-primary-C06-109.json'),
               'planned_client_IP': '172.31.209.20', 'SharedTower': False,
               'RequireAuthentication': False, 'LocalAccountBindings': {'172.31.209.20': 'local-account'},
               'private_delta': [str(path.relative_to(stage)) for path in changed],
               'files': rows}
    (ROOT / 'source109.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print('frozen source109', len(rows), sha(ROOT / 'source109.json'))


if __name__ == '__main__':
    main()
