"""Audit only this isolated source delta against every frozen baseline row."""

from pathlib import Path
import difflib
import hashlib
import json
import tarfile

ROOT = Path('/tmp/d1-visual-semantics-20261026/presentation-mode3-source')
OUT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P01-map-mode3-source005')
BASELINE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure')


def digest(path):
    return dict(bytes=path.stat().st_size, sha256=hashlib.sha256(path.read_bytes()).hexdigest())


def main():
    manifest = json.loads((BASELINE / 'baseline-manifest.json').read_text())
    changed = [row['path'] for row in manifest['files']
               if digest(ROOT / row['path'])['sha256'] != row['sha256']]
    assert changed == ['v2/internal/bap/server.go'], changed
    names = {row['path'] for row in manifest['files']}
    extra = sorted(p.relative_to(ROOT).as_posix() for p in ROOT.rglob('*')
                   if p.is_file() and p.relative_to(ROOT).as_posix() not in names)
    private = ['v2/internal/bap/visual_semantics_probe_fixture.go',
               'v2/internal/bap/visual_semantics_probe_fixture_test.go',
               'v2/internal/bap/visual_semantics_public_map_fixture.go',
               'v2/internal/bap/visual_semantics_public_map_fixture_test.go']
    generated = [name for name in extra if name.startswith('tools/__pycache__/') and name.endswith('.pyc')]
    assert [name for name in extra if name not in generated] == private, extra
    with tarfile.open(BASELINE / 'source-snapshot.tar') as archive:
        members = [member for member in archive.getmembers()
                   if member.name.lstrip('./') == changed[0]]
        assert len(members) == 1
        original = archive.extractfile(members[0]).read().decode()
    entry = ''.join(difflib.unified_diff(original.splitlines(True), (ROOT / changed[0]).read_text().splitlines(True),
                                        fromfile='a/' + changed[0], tofile='b/' + changed[0]))
    patch = entry
    for name in private:
        patch += ''.join(difflib.unified_diff([], (ROOT / name).read_text().splitlines(True),
                                             fromfile='/dev/null', tofile='b/' + name))
    (OUT / 'complete-private-overlay005.patch').write_text(patch)
    template = (OUT / 'visual_semantics_probe.go.tmpl').read_text()
    template = template.replace('REQUEST_PATH_LITERAL', '"/run/server/visual-probe-map-mode3-005/request.json"')
    template = template.replace('RECEIPT_PATH_LITERAL', '"/run/server/visual-probe-map-mode3-005/receipts.jsonl"')
    template = template.replace('SOURCE_DIGEST_LITERAL', json.dumps(manifest['source_digest']))
    entry += ''.join(difflib.unified_diff(template.splitlines(True), (ROOT / private[0]).read_text().splitlines(True),
                                         fromfile='common-rendered', tofile=private[0]))
    (OUT / 'private-entry005.diff').write_text(entry)
    record = dict(status='focused_tests_passed_pending_root_build_review',
                  baseline_source_digest=manifest['source_digest'], baseline_files_checked=len(manifest['files']),
                  changed_baseline_files=changed, new_private_files=private,
                  generated_decoder_pycache={name: digest(ROOT / name) for name in generated},
                  files={name: digest(ROOT / name) for name in changed + private},
                  artifacts={name: digest(OUT / name) for name in
                             ['focused-tests001.log', 'complete-private-overlay005.patch',
                              'private-entry005.diff', 'native-writer-records005.json']},
                  no_server_binary_build=True, runtime_started=False,
                  diagnostic='Initial decoder path assertion used ordinal notation and refused before output; corrected to exact native descriptor-offset /40/0/40/c. Producer/test inputs unchanged.')
    (OUT / 'source-checks005.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(record))


if __name__ == '__main__':
    main()
