#!/usr/bin/env python3
"""Record one standard-discovered owned component; no HUD search or writes."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path


FROZEN_READER_SHA256 = '6ab0e00b2d9efd83a8a00136bbae498222e202edf5a9457da86220d41529f255'
DEFINITION = 0x80A6A11F
DEFINITION_VIEW_OFFSET = 1924
DEFINITION_SCHEMA_RESOURCE = 0x80AABD40


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--reader', required=True, type=Path)
    parser.add_argument('--qualification', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    if hashlib.sha256(args.reader.read_bytes()).hexdigest() != FROZEN_READER_SHA256:
        raise RuntimeError('reviewed read-only dependency changed')
    spec = importlib.util.spec_from_file_location('p12_frozen_reader', args.reader)
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    expected = json.loads(args.qualification.read_text())
    with args.output.open('x') as stream:
        result = dict(status='partial', native_writes=0, native_calls=0,
                      controller_actions=0, generic_owner_candidate_scans=0)
        try:
            client = reader.PineClient(28012)
            before = reader.qualified_owner(client, expected)
            result['before'] = before
            component = before['component']
            if not 0 <= before['resource_handle'] < 0x80000000:
                raise RuntimeError('only the established positive component-handle domain is supported')
            pool = reader.resource(client, before['resource_handle'])
            prefix = client.read_many([('read32', component + off)
                                       for off in range(0, 0x20, 4)])
            if (pool['resolved'] != component or prefix[:3] != [
                    DEFINITION, DEFINITION_VIEW_OFFSET, DEFINITION_SCHEMA_RESOURCE]
                    or prefix[5] != before['resource_handle'] or prefix[7] != before['owner']):
                raise RuntimeError('exact owned resource/layout header differs')
            result.update(pool=pool, component_prefix_words=prefix,
                          definition_view_offset=prefix[1],
                          known_fixed_limit_offsets=['0x20', '0x24', '0x98', '0x9c'],
                          native_fixed_interface_schema='8080236c',
                          native_fixed_interface_size=1168,
                          serialized_runtime_view_offset=80,
                          serialized_runtime_gap_to_definition=1844,
                          extent_limit='Pool slot stride and serialized offsets are recorded '
                                       'separately. Full live allocation extent is not inferred.')
            after = reader.qualified_owner(client, expected)
            if (reader.resource(client, before['resource_handle']) != pool
                    or after != before
                    or client.read_many([('read32', component + off)
                                         for off in range(0, 0x20, 4)]) != prefix):
                raise RuntimeError('target component/player/cache observation changed')
            result.update(after=after, status='targeted read-only component layout recorded',
                          getter_bridge='HUD API wrapper and its00292670 descriptor remain '
                                        'separate; no wrapper fields are read from this component.')
        except Exception as error:
            result['refusal'] = repr(error)
        finally:
            json.dump(result, stream, indent=2)
            stream.write('\n')
    print(json.dumps(dict(status=result['status'], refusal=result.get('refusal'))))
    return 1 if 'refusal' in result else 0


if __name__ == '__main__':
    raise SystemExit(main())
