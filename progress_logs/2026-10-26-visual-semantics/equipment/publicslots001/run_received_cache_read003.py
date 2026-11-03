#!/usr/bin/env python3
"""Run the unchanged qualified reader on Python lacking hashlib.file_digest."""
import hashlib
import runpy


if not hasattr(hashlib, 'file_digest'):
    def file_digest(handle, algorithm):
        digest = hashlib.new(algorithm)
        for block in iter(lambda: handle.read(1024 * 1024), b''):
            digest.update(block)
        return digest

    hashlib.file_digest = file_digest

runpy.run_path('/run/read_received_compact003.py', run_name='__main__')
