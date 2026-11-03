#!/usr/bin/env python3
"""Archive only the seven exact review paths released after root review144."""

import importlib.util
from pathlib import Path


def main():
    helper = Path(__file__).with_name("archive_review_downloads.py")
    spec = importlib.util.spec_from_file_location("review_archive", helper)
    archive = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(archive)
    archive.NAMES = [
        "d1-root-f4-review", "d1-root-featurecolor2-review", "d1-root-dye-roster-review",
        "d1-root-p08-review", "d1-root-mask018-review", "d1-root-restriction-review",
        "d1-mask016-original.jsonl",
    ]
    archive.REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-004"
    archive.RECEIPT = helper.with_name("local-review-cleanup-004.json")
    archive.main()


if __name__ == "__main__":
    main()
