#!/usr/bin/env python3
"""Archive only the next exact coordinator-released review download copies."""

import importlib.util
from pathlib import Path
import sys


def main():
    helper = Path(__file__).with_name("archive_review_downloads.py")
    spec = importlib.util.spec_from_file_location("review_archive", helper)
    archive = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(archive)
    archive.NAMES = [
        "d1-root-weapons-review", "d1-root-launch-review", "d1-root-stats013-review",
        "d1-root-stats013-files.txt", "d1-root-carrier-review", "d1-root-rolls-review",
        "d1-root-discovery-review", "d1-root-spawn-review", "d1-root-spawn-files.txt",
        "d1-root-vault-review", "d1-root-vault-files.txt", "d1-root-actor8-review",
        "d1-root-actor8-files.txt",
    ]
    archive.REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-003"
    archive.RECEIPT = helper.with_name("local-review-cleanup-003.json")
    archive.finish_verified_archive() if "--finish-verified-archive" in sys.argv else archive.main()


if __name__ == "__main__":
    main()
