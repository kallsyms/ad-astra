"""Read and write JSON files that may be stored gzip-compressed.

The server embeds its catalogs as `*.json.gz`. A `.gz` suffix selects gzip;
any other suffix is plain UTF-8 text. Compressed output uses mtime 0 and no
embedded filename, so regenerating unchanged data is byte-stable.
"""
import gzip
import json
from pathlib import Path


def is_gzip_path(path):
    return Path(path).suffix == ".gz"


def read_bytes(path):
    """Return the uncompressed content, so hashes do not depend on storage."""
    path = Path(path)
    raw = path.read_bytes()
    if is_gzip_path(path):
        raw = gzip.decompress(raw)
    return raw


def read_json(path):
    return json.loads(read_bytes(path))


def write_text(path, text):
    path = Path(path)
    data = text.encode("utf-8")
    if is_gzip_path(path):
        data = gzip.compress(data, compresslevel=9, mtime=0)
    path.write_bytes(data)


def write_json(path, value, *, trailing_newline=True, **dumps_kwargs):
    text = json.dumps(value, **dumps_kwargs)
    if trailing_newline:
        text += "\n"
    write_text(path, text)
