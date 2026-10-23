"""Index repeated subtitle assets and shared sequence bindings without inferring eligibility."""
from collections import defaultdict
from pathlib import Path
import hashlib
import json
from run_trials import ROOT, WORK


def analyze(mission):
    directory = WORK/'assets'/mission/'geometry'
    bindings_path = directory/'sequence-bindings.json'
    metadata_path = directory/'sequence-metadata.json'
    resources = defaultdict(set)
    for binding in json.loads(bindings_path.read_text()):
        identifier = f"{binding['key']}:{binding['family']}:{binding['index']}"
        for definition in binding['definitions']:
            resource = definition.get('sequence', {}).get('resource_tag')
            if resource and resource != 'ffffffff':
                resources[resource].add(identifier)
    subtitle_uses = defaultdict(list)
    metadata = json.loads(metadata_path.read_text())
    for sequence in metadata['sequences']:
        for component in sequence['components']:
            for group, events in component.get('events', {}).items():
                for event in events:
                    for field in event.get('audio_subtitle_fields', []):
                        subtitle = field.get('subtitle')
                        if not subtitle or not subtitle.get('resolved'):
                            continue
                        key = f"{subtitle['bank']}:{subtitle['hash']}"
                        subtitle_uses[key].append({
                            'sequence': sequence['resource'],
                            'component_index': component['index'],
                            'component_resource': component['resource'],
                            'group': group,
                            'event_index': event['index'],
                            'role': field['role'],
                            'audio_resource': field['audio_resource'],
                            'authored_event_delay_seconds': event.get('delay_seconds'),
                            'text_sha256': subtitle['text_sha256'],
                            'bound_controller_ids': sorted(resources[sequence['resource']]),
                        })
    repeated = {key: value for key, value in subtitle_uses.items()
                if len({use['sequence'] for use in value}) > 1}
    shared = {key: sorted(value) for key, value in resources.items() if len(value) > 1}
    return {
        'mission': mission,
        'sources': {path.name: hashlib.sha256(path.read_bytes()).hexdigest()
                    for path in (bindings_path, metadata_path)},
        'distinct_subtitle_bank_hash_pairs': len(subtitle_uses),
        'subtitle_assets_in_multiple_sequences': repeated,
        'sequence_resources_bound_by_multiple_controller_ids': shared,
        'limits': 'Repeated references establish source reuse, not that all paths are eligible, execute, or have identical conditions. Event delays are not resolved playback times. This index was built by the coordinator after pilot evaluation and was not supplied to candidate workers.',
    }


if __name__ == '__main__':
    output = [analyze(mission) for mission in ['guardian', 'spire']]
    (ROOT/'source-ambiguities.json').write_text(json.dumps(output, indent=2)+'\n')
    for result in output:
        print(result['mission'], result['distinct_subtitle_bank_hash_pairs'],
              'subtitle assets;', len(result['subtitle_assets_in_multiple_sequences']),
              'repeated across sequences;', len(result['sequence_resources_bound_by_multiple_controller_ids']),
              'shared sequence resources')
