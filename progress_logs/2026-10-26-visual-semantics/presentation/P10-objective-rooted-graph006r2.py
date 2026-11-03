#!/usr/bin/env python3
"""Follow only typed children of retained main HUD80aa9999; stop on Objective UID."""
import collections
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import time

sys.dont_write_bytecode = True
SOURCE = Path('/tmp/d1-visual-semantics-20261026/source')
BASE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/P10-objective-count006')
VIEW = Path('/tmp/d1-visual-semantics-20261026/P10-objective-count006-view')
INSTALL = Path('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR')
TOOL_DIR = Path('/home/nickgregory/d1-destination-core-20260926/tool')
EXTRACTOR = TOOL_DIR / 'target/debug/examples/tag_meta'
MAX_PROGRAMS, MAX_BYTES = 200, 5 * 1024 * 1024
TARGET_UID = 'a4f986c0ca06ebb8'
sys.path.insert(0, str(SOURCE / 'tools'))
from verify_package_tag_blocks import verify


def sha(data):
    return hashlib.sha256(data).hexdigest()


def save(name, value):
    name = str(Path(name).with_name(Path(name).stem + '.r2' + Path(name).suffix))
    with (BASE / name).open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def exact(path, offset, size):
    with path.open('rb') as stream:
        stream.seek(offset)
        data = stream.read(size)
    assert len(data) == size
    return data


manifest_bytes = (SOURCE / 'internal/manifest/content/ps3-51273.json').read_bytes()
assert sha(manifest_bytes) == 'f320b666edab90c257c37461c1fca974907532866a7663e089fcb65dd6c4da42'
manifest = json.loads(manifest_bytes)
assert sha((BASE / 'inspect_cui_program.py').read_bytes()) == 'c0c8e35d9c4dc901cfba9e9db5a8a101cfb0eb0836115068d1c3fa77a945d3fd'
assert sha(EXTRACTOR.read_bytes()) == '7fc9d9a50d05b14e059c27b0416987647ceb8babd2ad8e740016134e0e52d6a5'
assert sha((SOURCE / 'tools/verify_package_tag_blocks.py').read_bytes()) == 'f9ca6572646e9238450b426cd80ee83bf633604cfe5368cf94cd4030b9aef29d'
spec = importlib.util.spec_from_file_location('qualified_cui_inspector', BASE / 'inspect_cui_program.py')
inspector = importlib.util.module_from_spec(spec)
spec.loader.exec_module(inspector)
VIEW.mkdir(exist_ok=True)
(BASE / 'programs').mkdir(exist_ok=True)
packages = {}


def package_for(tag):
    value = int(tag, 16)
    identifier = ((value >> 13) & 0x3ff) | (0x400 if value & 0x01000000 else 0)
    if identifier in packages:
        return packages[identifier]
    records = [row for row in manifest['content']['packages'] if row['id'] == identifier]
    assert records
    package_view = VIEW / f'{identifier:04x}'
    package_view.mkdir(exist_ok=False)
    result = []
    for record in records:
        directory = {0xd00000bb: INSTALL / 'packages', 0xa0000001: INSTALL / 'a0000001/packages'}[record['namespace']]
        path = directory / record['name']
        header = exact(path, 0, 0x140)
        assert struct.unpack_from('>H', header, 4)[0] == identifier
        assert struct.unpack_from('>Q', header, 8)[0] == record['header_id']
        patch = struct.unpack_from('>H', header, 0x20)[0]
        assert int(path.stem.rsplit('_', 1)[1]) == patch
        tables = {}
        for name, offset, stride in (('entries', 0xb4, 16), ('blocks', 0xd0, 32), ('named', 0xec, 68)):
            count, start = struct.unpack_from('>II', header, offset)
            expected = header[offset + 8:offset + 28].hex()
            body = exact(path, start, count * stride)
            actual = hashlib.sha1(body).hexdigest()
            empty = count == 0 and start == 0 and expected == '00' * 20
            assert empty or actual == expected
            tables[name] = dict(count=count, offset=start, sha1=actual, expected_sha1=expected, explicit_empty=empty)
        (package_view / path.name).symlink_to(path)
        result.append(dict(path=str(path), package_view=str(package_view), patch=patch, header_sha256=sha(header), tables=tables))
    packages[identifier] = max(result, key=lambda row: row['patch'])
    save(f'package-{identifier:04x}.json', dict(package_id=f'{identifier:04x}', registrations=result))
    return packages[identifier]


def entry_for(tag):
    package = package_for(tag)
    offset = package['tables']['entries']['offset'] + (int(tag, 16) & 0x1fff) * 16
    raw = exact(Path(package['path']), offset, 16)
    reference, type_word, info = struct.unpack('>IIQ', raw)
    assert reference == 0x80802dd5
    return dict(package=package['path'], package_view=package['package_view'], offset=offset, raw=raw.hex(), reference=f'{reference:08x}',
                type_word=f'{type_word:08x}', bytes=(info >> 28) & 0x3fffffff)


def extract(tag, entry):
    block_proof = verify(Path(entry['package_view']), [tag])
    assert not block_proof['issues']
    existing = list((BASE / 'programs' / tag).glob(tag + '_ref-80802dd5_*.bin'))
    if existing:
        assert tag == '80aa9999' and len(existing) == 1
        blob = existing[0].read_bytes()
        assert sha(blob) == '4dcb51ae9202965e6d84cc203f27907f29c03bc06431e4e5077e14567fdaff07'
        save(tag + '-reused-extraction.json', dict(source=str(existing[0]), sha256=sha(blob), entry=entry, block_proof=block_proof))
        return blob, str(existing[0].relative_to(BASE))
    destination = BASE / 'programs' / (tag + '-r2')
    destination.mkdir(exist_ok=False)
    command = [str(EXTRACTOR), '-v', 'd1_ttk', '-p', 'ps3', '--extract-dir', str(destination), entry['package_view'], tag]
    environment = os.environ.copy()
    environment['LD_LIBRARY_PATH'] = str(TOOL_DIR)
    started = time.time()
    try:
        completed = subprocess.run(command, cwd=TOOL_DIR, env=environment, capture_output=True, text=True, timeout=60)
    except subprocess.TimeoutExpired as error:
        save(tag + '-extraction-timeout.json', dict(command=command, start=started, end=time.time(),
             stdout=(error.stdout or b'').decode(errors='replace'), stderr=(error.stderr or b'').decode(errors='replace')))
        raise
    save(tag + '-extraction.json', dict(command=command, cwd=str(TOOL_DIR), LD_LIBRARY_PATH=str(TOOL_DIR),
         start=started, end=time.time(), returncode=completed.returncode,
         stdout=completed.stdout, stderr=completed.stderr, entry=entry, block_proof=block_proof))
    completed.check_returncode()
    files = list(destination.glob(tag + '_ref-80802dd5_*.bin'))
    if len(files) != 1:
        raise ValueError(f'{tag}: extractor produced {len(files)} qualified payloads; original stdout/stderr retained')
    blob = files[0].read_bytes()
    assert len(blob) == entry['bytes']
    return blob, str(files[0].relative_to(BASE))


root_source = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/P10-objective-count003-sealed/remaining-direct003/80aa9999_ref-80802dd5_type-10_subtype-00.bin')
root_bytes = root_source.read_bytes()
assert sha(root_bytes) == '4dcb51ae9202965e6d84cc203f27907f29c03bc06431e4e5077e14567fdaff07'
queue = collections.deque([dict(tag='80aa9999', path=['80aa2040', '80aa9999'], edge=None)])
queued = {'80aa9999'}
programs, edges, found = [], [], []
total_bytes, failure, limit = 0, None, None
try:
    while queue and not found:
        if len(programs) >= MAX_PROGRAMS:
            limit = 'max200 programs'
            break
        reached = queue.popleft()
        tag = reached['tag']
        entry = entry_for(tag)
        if not 0 < entry['bytes'] <= MAX_BYTES - total_bytes:
            limit = 'max5MiB payload'
            break
        blob, output = extract(tag, entry)
        parsed = inspector.inspect_program(blob)
        total_bytes += len(blob)
        widgets = [row for row in parsed['widgets'] if row['class_uid'] == TARGET_UID]
        program = dict(tag=tag, path=reached['path'], source_edge=reached['edge'], entry=entry,
                       payload=output, bytes=len(blob), sha256=sha(blob),
                       counts={key: len(parsed[key]) for key in ('children', 'widgets', 'path_prefixes', 'bindings')})
        programs.append(program)
        save(tag + '-parsed.json', parsed)
        for widget in widgets:
            component = 1 + sum(row['count'] for row in parsed['children']) + widget['local_index']
            outgoing = [row for row in parsed['bindings'] if row['source_component'] == component]
            property16 = [row for row in outgoing if [(pair['code'], pair['argument']) for pair in row['source_path']['pairs']] == [(0x610, 0)]]
            found.append(dict(program=tag, path=reached['path'], widget=widget, local_component=component,
                              outgoing=outgoing, direct_property16=property16,
                              mapping_limit='Local component formula from native allocation starting counter1 plus typed child counts; actual loading/visibility is not established.'))
        print(json.dumps(dict(program=tag, count=len(programs), bytes=total_bytes, objective_instances=len(widgets))), flush=True)
        if found:
            break
        for child in parsed['children']:
            if child['tag'] == 'ffffffff':
                continue
            edge = dict(parent=tag, child=child['tag'], array_offset=child['offset'], start=child['start'], count=child['count'])
            edges.append(edge)
            if child['tag'] not in queued:
                queued.add(child['tag'])
                queue.append(dict(tag=child['tag'], path=[*reached['path'], child['tag']], edge=edge))
except BaseException as error:
    failure = dict(type=type(error).__name__, message=str(error))
    raise
finally:
    save('graph-result006.json', dict(status='found Objective UID' if found else 'bounded incomplete' if failure or limit else 'rooted graph exhausted',
         root='80aa9999', manifest_sha256=sha(manifest_bytes), programs=programs, edges=edges,
         found=found, programs_count=len(programs), bytes=total_bytes,
         limits=dict(programs=MAX_PROGRAMS, bytes=MAX_BYTES), stopped_by_limit=limit, failure=failure,
         remaining_frontier=list(queue), scope='Typed authored child edges only; no raw-byte UID search, global packages sweep, runtime or semantic promotion.'))
