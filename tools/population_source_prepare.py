#!/usr/bin/env python3
"""Prepare an exact, block-verified raw population dependency cohort.

The package directory must be a previously prepared signed-manifest view.
Creates a fresh output directory; never changes installed packages or old extracts.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys

import package_sensor_catalog as package
from population_roster_audit import REPO, requested_scenarios

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--packages', type=Path, required=True)
parser.add_argument('--manifest-report', type=Path, required=True)
parser.add_argument('--tag-meta', type=Path, required=True)
parser.add_argument('--library-dir', type=Path)
parser.add_argument('--catalog', action='append')
parser.add_argument('--scenario', action='append')
parser.add_argument('--content', type=Path, default=REPO / 'v2/internal/bap/content')
parser.add_argument('--output-dir', type=Path, required=True)
args = parser.parse_args()
packages = args.packages.resolve(strict=True)
manifest = json.loads(args.manifest_report.read_text())
registered = {entry['filename'] for entry in manifest['registrations']}
if {p.name for p in packages.glob('*.pkg')} != registered:
    raise ValueError('package view differs from its manifest registration receipt')
root = args.output_dir.resolve()
root.mkdir(parents=True, exist_ok=False)
meta = args.tag_meta.resolve(strict=True)
source = root / 'tags'
source.mkdir()
steps = []


def fetch(label, requested):
    existing = package.load_tags(source)
    requested_tags = {int(value, 16) if isinstance(value, str) else value for value in requested}
    selected = sorted(requested_tags - set(existing))
    if not selected:
        return
    request_path = root / ('verified-request-' + label + '.json')
    request_path.write_text(json.dumps([f'{x:08x}' for x in selected], indent=2) + '\n')
    verifier = Path(__file__).resolve().parent / 'verify_package_tag_blocks.py'
    verify = subprocess.run(
        [sys.executable, str(verifier), '--packages', str(packages), '--tags', str(request_path)],
        text=True, capture_output=True,
    )
    (root / ('verified-integrity-' + label + '.json')).write_text(verify.stdout)
    if verify.returncode:
        raise RuntimeError(f'{label}: verification failed {verify.stderr}')
    receipt = json.loads(verify.stdout)
    if receipt['issues']:
        raise RuntimeError(f'{label}: {receipt["issues"]}')
    env = dict(os.environ)
    if args.library_dir:
        previous = env.get('LD_LIBRARY_PATH')
        env['LD_LIBRARY_PATH'] = str(args.library_dir.resolve())
        if previous:
            env['LD_LIBRARY_PATH'] += os.pathsep + previous
    with (root / ('verified-extract-' + label + '.log')).open('w') as log:
        command = [str(meta), str(packages), '-v', 'd1_ttk', '-p', 'ps3', '--extract-dir', str(source)]
        command.extend(f'0x{tag:08x}' for tag in selected)
        process = subprocess.run(
            command, cwd=args.library_dir or meta.parent, env=env, stdout=log, stderr=log,
        )
    if process.returncode:
        raise RuntimeError(f'{label}: extraction failed; inspect log')
    now = package.load_tags(source)
    if set(selected) - set(now):
        raise RuntimeError(f'{label}: tags not extracted {set(selected)-set(now)}')
    steps.append(dict(label=label, **receipt))
    print(label, len(selected), flush=True)


scenarios = requested_scenarios(args)
fetch('scenarios', scenarios.values())
tags = package.load_tags(source)
states = [state for tag in set(scenarios.values())
          for state in package.parse_scenario(tags[tag][1])['states']]
fetch('entries', [state['entry_tag'] for state in states])
tags = package.load_tags(source)
entries = [package.parse_scene_entry(tags[int(state['entry_tag'], 16)][1]) for state in states]
fetch('resources', [entry['resource_list'] for entry in entries])
tags = package.load_tags(source)
groups = [package.parse_resource_list(tags[int(entry['resource_list'], 16)][1]) for entry in entries]
objects = {tag for lists in groups for group in lists for tag in group}
fetch('objects', objects)
tags = package.load_tags(source)
parsed = [package.parse_object(tags[int(tag, 16)][1]) for tag in objects]
placed = {tag for obj in parsed for placement in obj['placements']
          for tag in placement['placed_tags']}
fetch('placements', placed)
tags = package.load_tags(source)
targets = set()
for tag in placed:
    cls, blob, _ = tags[int(tag, 16)]
    if cls == package.INDIRECT_CLASS and len(blob) == 48 and package.word(blob, 0) == 48:
        target = package.word(blob, 12)
        if target != package.ABSENT:
            targets.add(target)
fetch('configs', targets)
tags = package.load_tags(source)
# Decode only the manifest-qualified directly placed configurations.
catalog = package.build_catalog(tags, {int(tag, 16) for tag in objects})
if catalog['missing_tags']:
    raise RuntimeError(catalog['missing_tags'])
definitions = set()
for obj in catalog['objects']:
    for placement in obj['placements']:
        for binding in placement['bindings']:
            if binding['variant'] == 1 and binding['component_class'] == '808007bc':
                blob = tags[int(binding['config_tag'], 16)][1]
                definitions.add(package.word(blob, binding['descriptor_offset'] + 0x44))
fetch('squad-definitions', definitions)
tags = package.load_tags(source)
report = dict(
    manifest_sha256=manifest['manifest_sha256'],
    manifest_report_sha256=hashlib.sha256(args.manifest_report.read_bytes()).hexdigest(),
    packages=str(packages),
    scenarios={name: f'{tag:08x}' for name, tag in scenarios.items()},
    steps=steps,
    tag_count=len(tags),
    source_hashes={f'{tag:08x}': hashlib.sha256(entry[1]).hexdigest() for tag, entry in tags.items()},
)
(root / 'verified-source-receipt.json').write_text(json.dumps(report, indent=2) + '\n')
print('complete', len(tags), flush=True)
