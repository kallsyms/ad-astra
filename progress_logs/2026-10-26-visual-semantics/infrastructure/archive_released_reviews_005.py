#!/usr/bin/env python3
"""Archive only the completed F11 root review after sealed-source preflight."""

import importlib.util
import json
from pathlib import Path


def main():
    helper = Path(__file__).with_name("archive_review_downloads.py")
    preflight = json.loads(helper.with_name("f11-review-archive-preflight.json").read_text())
    assert preflight["remote_verification"]["all_artifact_hashes_match"]
    assert preflight["archive_scope"] == ["/tmp/d1-root-f11-review"]
    spec = importlib.util.spec_from_file_location("review_archive", helper)
    archive = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(archive)
    archive.NAMES = ["d1-root-f11-review"]
    archive.REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-005"
    archive.RECEIPT = helper.with_name("local-review-cleanup-005.json")
    archive.main()


if __name__ == "__main__":
    main()
