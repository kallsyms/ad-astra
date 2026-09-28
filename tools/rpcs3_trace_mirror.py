#!/usr/bin/env python3
"""Mirror an append-only remote JSONL trace without publishing partial rows.

Existing output must be an exact complete-line prefix. Rotation, truncation,
transport failure, or a mismatched resume prefix stops the mirror; callers must
preserve the old trace and explicitly choose a new output for a new lifetime.
"""
import argparse
import base64
import hashlib
import inspect
import json
import os
from pathlib import Path
import shlex
import subprocess
import time


def read_chunk(path, offset, identity=None, prefix_sha256=None, limit=4 << 20):
    """Read one complete-line suffix from one unchanged remote file lifetime."""
    if offset < 0 or limit < 1:
        raise ValueError('invalid trace offset or chunk limit')
    with open(path, 'rb') as source:
        before = os.fstat(source.fileno())
        current = [before.st_dev, before.st_ino]
        if identity is not None and identity != current:
            raise ValueError('remote trace identity changed')
        if before.st_size < offset:
            raise ValueError('remote trace truncated')
        if prefix_sha256 is not None:
            digest = hashlib.sha256()
            remaining = offset
            while remaining:
                block = source.read(min(1 << 20, remaining))
                if not block:
                    raise ValueError('remote trace truncated during prefix verification')
                digest.update(block)
                remaining -= len(block)
            if digest.hexdigest() != prefix_sha256:
                raise ValueError('remote trace resume prefix differs')
        source.seek(offset)
        data = source.read(min(limit, before.st_size-offset))
        end = data.rfind(b'\n') + 1
        if not end and len(data) == limit:
            raise ValueError('trace row exceeds chunk limit')
        data = data[:end]
        after = os.stat(path)
        if [after.st_dev, after.st_ino] != current or after.st_size < before.st_size:
            raise ValueError('remote trace rotated or truncated during read')
    return dict(identity=current, offset=offset, next_offset=offset+len(data),
                observed_size=before.st_size,
                data=base64.b64encode(data).decode('ascii'))


def append_chunk(output, response, offset, identity):
    """Validate the transfer boundary before publishing any new trace bytes."""
    if response['offset'] != offset or (identity is not None and response['identity'] != identity):
        raise ValueError('trace transfer lifetime or offset differs')
    data = base64.b64decode(response['data'], validate=True)
    if response['next_offset'] != offset+len(data) or (data and not data.endswith(b'\n')):
        raise ValueError('trace transfer is not a complete-line suffix')
    # A malformed completed row is an error, never a silently skipped frame.
    for line in data.splitlines():
        json.loads(line)
    if os.fstat(output.fileno()).st_size != offset:
        raise ValueError('local trace changed outside mirror')
    output.write(data)
    output.flush()
    return response['next_offset'], response['identity']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--host', required=True)
    parser.add_argument('--remote-path', required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--stop-file', type=Path)
    parser.add_argument('--interval', type=float, default=.5)
    args = parser.parse_args()
    if not 0 < args.interval <= 10:
        parser.error('interval must be in (0,10] seconds')
    args.output.parent.mkdir(parents=True, exist_ok=True)
    script = ('import os,hashlib,base64,json,sys\n' + inspect.getsource(read_chunk)
              + '\nprint(json.dumps(read_chunk(**json.load(sys.stdin))))\n')
    command = ['ssh', '-o', 'BatchMode=yes', args.host,
               'python3 -c ' + shlex.quote(script)]
    with args.output.open('a+b') as output:
        # Supported hosts are POSIX. This also prevents two instances of this
        # mirror from publishing into the same file.
        import fcntl
        fcntl.flock(output, fcntl.LOCK_EX | fcntl.LOCK_NB)
        offset = os.fstat(output.fileno()).st_size
        if offset:
            output.seek(-1, os.SEEK_END)
            if output.read(1) != b'\n':
                raise ValueError('existing trace ends in a partial row; preserve and repair explicitly')
        output.seek(0)
        digest = hashlib.file_digest(output, 'sha256').hexdigest()
        identity = None
        while not (args.stop_file and args.stop_file.exists()):
            request = dict(path=args.remote_path, offset=offset, identity=identity,
                           prefix_sha256=digest)
            result = subprocess.run(command, input=json.dumps(request), text=True,
                                    capture_output=True, check=True, timeout=30)
            response = json.loads(result.stdout)
            offset, identity = append_chunk(output, response, offset, identity)
            if digest is not None:
                print(json.dumps(dict(status='prefix_verified', offset=offset,
                                      verified_prefix_bytes=request['offset'],
                                      identity=identity, prefix_sha256=digest)), flush=True)
            digest = None
            if offset == response['observed_size'] or response['next_offset'] == request['offset']:
                time.sleep(args.interval)


if __name__ == '__main__':
    main()
