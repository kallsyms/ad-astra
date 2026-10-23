"""Preserve public recording qualification and low-resolution full media on NAS."""
from pathlib import Path
import concurrent.futures
import json
import os
import subprocess

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/siege-warmind')
ROOT.mkdir(parents=True, exist_ok=True)
ENV = dict(os.environ, PYTHONPATH='/tmp/d1-strike-audio-sources-20261022/python-libs')
SOURCES = {'a': '1mgd_gLulFU', 'b': '0na5X-HHyWg', 'c': 'DPwD2PomI74', 'd': 'VgeXtV3beIU'}


def metadata(item):
    letter, identity = item
    target = ROOT / f'source-{letter}.metadata.json'
    base = ['python3', '-m', 'yt_dlp', '--force-ipv4']
    url = 'https://www.youtube.com/watch?v=' + identity
    if target.exists() and target.stat().st_size:
        info = json.loads(target.read_text())
    else:
        info = None
    if info is None:
        with target.open('w') as out, (ROOT / f'source-{letter}.metadata.log').open('w') as log:
            result = subprocess.run([*base, '--skip-download', '--dump-single-json', url], env=ENV, stdout=out, stderr=log)
        if result.returncode:
            print(json.dumps(dict(source=letter, id=identity, metadata_failed=True)), flush=True)
            return
    info = json.loads(target.read_text())
    print(json.dumps(dict(source=letter, id=identity, title=info['title'], duration=info['duration'],
                          upload_date=info['upload_date'], channel=info['channel'])), flush=True)
    # A/B/D are unqualified candidates until their actual frames are reviewed.
    # C is the previously inspected hard-mode source, kept as variant context.
    if letter not in 'abd':
        return
    for kind, fmt in [('video', 'bestvideo[height<=360]/bestvideo'), ('audio', 'bestaudio')]:
        if any(p.suffix != '.log' for p in ROOT.glob(f'source-{letter}.{kind}.*')):
            continue
        with (ROOT / f'source-{letter}.{kind}.download.log').open('w') as log:
            subprocess.run([*base, '-f', fmt, '-o', str(ROOT / f'source-{letter}.{kind}.%(ext)s'), url],
                           env=ENV, stdout=log, stderr=log, check=True)


with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
    list(pool.map(metadata, SOURCES.items()))
