#!/usr/bin/env python3
"""Extend only an installed private actor fixture with concrete typed domains."""
import argparse
import hashlib
import json
from pathlib import Path

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--source-root', type=Path, required=True)
parser.add_argument('--manifest', type=Path, required=True)
args = parser.parse_args()
source = args.source_root.resolve()
checkout = Path(__file__).resolve().parents[3]
if source == checkout or not (source / '.visual-baseline-manifest.json').exists():
    raise SystemExit('requires a separately extracted, manifested private source copy')
path = source / 'v2/internal/bap/visual_semantics_probe_fixture.go'
original = path.read_bytes()
text = original.decode()
marker = '\tcase "object":\n\t\tstate = &ObjectInitialState{}'
replacement = '''\tcase "object":
		state = &ObjectInitialState{}
	case "actor":
		state = &ActorSensorState{}
	case "squad":
		state = &SquadSensorState{}
	case "device":
		state = &DeviceControllerState{}
	case "ghost_link":
		state = &GhostLinkState{}
	case "player_monitor":
		state = &PlayerMonitorState{}
	case "trigger":
		state = &TriggerInitialState{}
	case "holder":
		state = &HolderSensorState{}'''
if text.count(marker) != 1:
    raise SystemExit('typed decoder insertion point changed')
text = text.replace(marker, replacement, 1)
marker = '\tcase *ObjectInitialState:\n\t\treturn *value, nil'
replacement = '''\tcase *ObjectInitialState:
		return *value, nil
	case *ActorSensorState:
		return *value, nil
	case *SquadSensorState:
		return *value, nil
	case *DeviceControllerState:
		return *value, nil
	case *GhostLinkState:
		return *value, nil
	case *PlayerMonitorState:
		return *value, nil
	case *TriggerInitialState:
		return *value, nil
	case *HolderSensorState:
		return *value, nil'''
if text.count(marker) != 1:
    raise SystemExit('typed value insertion point changed')
text = text.replace(marker, replacement, 1)
# A baseline with tagged interface values cannot be safely recreated by plain
# JSON. The standard decoder rejects it; do not infer concrete command/filter
# types from coincident field shapes. Later cases need explicit tagged DTOs.
marker = '\tif err := activity.projectStoryCommands(ctx, "visual-probe/"+request.CaseID, []storySensorCommand{command}); err != nil {'
if text.count(marker) != 1:
    raise SystemExit('publication journal insertion point changed')
planned = '\tfixture.receipt(map[string]any{"status": "planned", "case_id": request.CaseID, "request": request,\n\t\t"context": contextRecord, "planned_unix_milli": time.Now().UnixMilli()})\n'
if '"status": "planned"' not in text:
    text = text.replace(marker, planned + marker, 1)
path.write_text(text)
record = dict(format_version=1, source_root=str(source),
    original_fixture_sha256=hashlib.sha256(original).hexdigest(),
    actor_fixture_sha256=hashlib.sha256(text.encode()).hexdigest(),
    added_domains=['actor','squad','device','ghost_link','player_monitor','trigger','holder'],
    planned_publication_journal=True,
    bounds='Uses existing native codecs and common exact session/scene/controller guard.',
    limits=['Actor command unions and nonnull holder target unions are rejected by ordinary JSON decoding until an explicit tagged DTO is provided.',
            'Changing a device target with unchanged revision intentionally tests rejection; accepted-target tests require disclosed matched lifecycle revision controls.',
            'Retained record serialization is supporting state evidence; exact outgoing S05 bytes must be independently joined from the original trace.'])
args.manifest.write_text(json.dumps(record,indent=2)+'\n')
print(json.dumps(record,indent=2))
