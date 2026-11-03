#!/usr/bin/env python3
"""Apply the sealed CUI inspector to the exact seven retained source003 programs."""
import hashlib
import importlib.util
import json
from pathlib import Path
import struct


SOURCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P10-objective-count003-sealed')
OUTPUT = SOURCE.with_name('P10-objective-count004')
TOOL = OUTPUT / 'inspect_cui_program.py'
TOOL_SHA = 'c0c8e35d9c4dc901cfba9e9db5a8a101cfb0eb0836115068d1c3fa77a945d3fd'
MANIFEST_SHA = 'b89465992b393bcc3946984bd7f1cc28fa1e193c9aa58a27f2fc92951107461c'
TARGET_UID = 'a4f986c0ca06ebb8'
TAGS = {'80aa2040', '80aa9999', '80aa2049', '80aa2044', '80aae8f1', '80aa204b', '80aa204c'}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def save(name, value):
    with (OUTPUT / name).open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


assert digest(TOOL.read_bytes()) == TOOL_SHA
manifest_bytes = (SOURCE / 'manifest003.json').read_bytes()
assert digest(manifest_bytes) == MANIFEST_SHA
manifest = json.loads(manifest_bytes)
indexed = {row['path']: row for row in manifest['files']}
graph_path = SOURCE / 'exact-program-graph004.json'
assert digest(graph_path.read_bytes()) == indexed[graph_path.name]['sha256']
prior = {row['tag']: row for row in json.loads(graph_path.read_text())['programs']}
assert set(prior) == TAGS
paths = sorted(row for row in indexed if row.endswith('.bin'))
assert len(paths) == 7 and {Path(path).name[:8] for path in paths} == TAGS
spec = importlib.util.spec_from_file_location('sealed_cui_inspector', TOOL)
inspector = importlib.util.module_from_spec(spec)
spec.loader.exec_module(inspector)
summaries = []
for relative in paths:
    path = SOURCE / relative
    blob = path.read_bytes()
    expected = indexed[relative]
    tag = path.name[:8]
    assert (len(blob), digest(blob)) == (expected['bytes'], expected['sha256'])
    assert (len(blob), digest(blob)) == (prior[tag]['bytes'], prior[tag]['sha256'])
    try:
        parsed = inspector.inspect_program(blob)
    except inspector.ProgramError as error:
        refusal = dict(tag=tag, source=relative, sha256=digest(blob), error=str(error))
        save(tag + '-refusal004.json', refusal)
        summaries.append(dict(**refusal, status='refused'))
        continue
    # Independent source003 reader retained these raw component rows before
    # the new binding parser existed. Compare every UID/offset/tail exactly.
    assert len(parsed['widgets']) == len(prior[tag]['widgets'])
    for old, new in zip(prior[tag]['widgets'], parsed['widgets']):
        assert (new['offset'], new['class_uid'], new['instance_name_hash'], new['raw_tail']) == (
            old['offset'], old['uid'], old['word8'], old['word12'])
    assert [row['tag'] for row in parsed['children']] == [row['tag'] for row in prior[tag]['children']]
    # Check source/destination raw scalar slots and all decoded pair bytes;
    # no semantic property name is inferred from a matching numeric ordinal.
    for binding in parsed['bindings']:
        offset = binding['offset']
        assert binding['source_component'] == struct.unpack_from('>H', blob, offset)[0]
        assert binding['destination_component'] == struct.unpack_from('>H', blob, offset + 12)[0]
        assert binding['raw_variant_tail'] == blob[offset + 24:offset + 32].hex()
        for path_kind in ('source_path', 'destination_path'):
            for pair in binding[path_kind]['pairs']:
                assert (pair['code'], pair['argument']) == struct.unpack_from('>hh', blob, pair['offset'])
    target = [row for row in parsed['widgets'] if row['class_uid'] == TARGET_UID]
    parsed.update(source=relative, root_class_provenance='Existing sealed source003 extraction/ref80802dd5; not inferred by the inspector.')
    output_name = tag + '-bindings004.json'
    save(output_name, parsed)
    summaries.append(dict(tag=tag, source=relative, bytes=len(blob), sha256=digest(blob), status='parsed',
                          counts={key: len(parsed[key]) for key in ('children', 'widgets', 'path_prefixes', 'bindings')},
                          objective_widget_records=target,
                          objective_property16_binding='not evaluated: target class absent from this local component table' if not target else 'requires exact native component-index mapping',
                          output=output_name))
summary = dict(status='bounded seven-program application', source_root=str(SOURCE),
               source_manifest_sha256=MANIFEST_SHA, parser_sha256=TOOL_SHA,
               target_class_uid=TARGET_UID, target_property_ordinal=16,
               programs=summaries, total_bytes=sum(row['bytes'] for row in summaries),
               objective_class_occurrences=sum(len(row.get('objective_widget_records', [])) for row in summaries),
               limits=['Only these seven program-local component tables and bindings were inspected.',
                       'No nested-template extraction, global absence, loaded widget/revision, visibility or field semantics is inferred.',
                       'Unidentified property16 paths are not ObjectiveCount evidence. Binding variant tails remain opaque.'])
save('summary004.json', summary)
print(json.dumps(summary))
