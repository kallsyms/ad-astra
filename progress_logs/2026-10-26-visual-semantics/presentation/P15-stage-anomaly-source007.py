#!/usr/bin/env python3
"""Stage one disposable authored Anomaly/Clash fixture, never the worktree."""
from pathlib import Path
import json
import shutil

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
BUILD = ROOT / 'build-anomaly-results007'
SOURCE = BUILD / 'source'
PACKAGE = Path('v2/internal/bap')


def replace_once(path, old, new):
    text = path.read_text()
    assert text.count(old) == 1, (path, old)
    path.write_text(text.replace(old, new))


def main():
    BUILD.mkdir()
    shutil.copytree(ROOT / 'build-results-team002/source', SOURCE,
                    ignore=shutil.ignore_patterns('._*'))
    package = SOURCE / PACKAGE
    shutil.copyfile(ROOT / 'P15-anomaly-fixture007.go.txt', package / 'visual_semantics_anomaly_fixture.go')
    for catalog in ('pvp_anomaly', 'pvp_anomaly_world'):
        shutil.copyfile(ROOT / (catalog + '_sensor_catalog007.json'), package / 'content' / (catalog + '_sensor_catalog.json'))
    replace_once(package / 'activity_global_definition.go', '\tcopy(s.ActivityIdentifier[:], d.ActivityIdentifier)',
                 '\tvisualAnomalyGlobal(d, &s)\n\tcopy(s.ActivityIdentifier[:], d.ActivityIdentifier)')
    replace_once(package / 'destination_sensors.go', '\tregistry := fmt.Sprintf("%08x", layout.Registry)',
                 '\tvisualAnomalyLayout(scene, &layout)\n\tregistry := fmt.Sprintf("%08x", layout.Registry)')
    replace_once(package / 'activity_admission.go', 'authority := initialPlayerSensorState(key)',
                 'authority := visualAnomalyAdmissionPlayer(key, layout)')
    replace_once(package / 'activity_admission.go', 'missionPlayerState{initialPlayerSensorState(character)}',
                 'missionPlayerState{visualAnomalyAdmissionPlayer(character, layout)}')
    replace_once(package / 'selected_account_core.go', '\tcore.Startup, err = newDestinationStartup(core)',
                 '\tif err := visualAnomalyCore(core); err != nil {\n\t\treturn nil, err\n\t}\n\tcore.Startup, err = newDestinationStartup(core)')
    replace_once(package / 'selected_account_core.go',
                 'admitted.Startup != nil && admitted.Role == SelectedAccountPrimaryStream',
                 '(admitted.Startup != nil || visualAnomalyPublicationKind(admitted) != "") && admitted.Role == SelectedAccountPrimaryStream')
    replace_once(package / 'selected_account_core.go',
                 '\t\t\tkind := admitted.Catalog\n\t\t\tif admitted.Story != nil {',
                 '\t\t\tkind := admitted.Catalog\n\t\t\tif fixtureKind := visualAnomalyPublicationKind(admitted); fixtureKind != "" {\n\t\t\t\tkind = fixtureKind\n\t\t\t}\n\t\t\tif admitted.Story != nil {')

    # Reuse the existing exact-owner Results publisher. The old hot-S01 domain
    # is deliberately removed from this independently versioned fixture.
    framework = package / 'visual_semantics_probe_fixture.go'
    text = framework.read_text()
    text = text.replace('\tif request.Domain == "results_config" {\n\t\treturn fixture.applyVisualResultsConfig(request, activity, session)\n\t}\n', '')
    text = '\n'.join(line for line in text.split('\n') if 'TeamConfigs ' not in line)
    framework.write_text(text.replace('P15-RESULTS-TEAM002-', 'P15-ANOMALY-007-'))
    for name in ('visual_semantics_team_config_fixture.go', 'visual_semantics_team_config_fixture_test.go'):
        (package / name).unlink()
    for name in ('visual_semantics_results_fixture.go', 'visual_semantics_results_fixture_test.go'):
        path = package / name
        text = path.read_text().replace('P15-RESULTS-TEAM002-', 'P15-ANOMALY-007-')
        text = text.replace('"restoration"', '"pvp_anomaly"').replace('storyCommonRegistry', 'visualAnomalyRegistry')
        text = text.replace('Current.Index != 56', 'Current.Index != 0')
        text = text.replace('visualAnomalyRegistry, 15, 0', 'visualAnomalyRegistry, 15, 1')
        text = text.replace('Index: 56', 'Index: 0').replace('Ordinal: 56', 'Ordinal: 0')
        text = text.replace('baseline.Current.Index = 56', 'baseline.Current.Index = 0')
        path.write_text(text)
    assert not list(SOURCE.rglob('._*'))
    print(json.dumps({'source': str(SOURCE), 'runtime_started': False, 'production_worktree_untouched': True}))


if __name__ == '__main__':
    main()
