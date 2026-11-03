#!/usr/bin/env python3
"""Retain only the two review roots released after root review148."""

import importlib.util
from pathlib import Path


def main():
    helper = Path(__file__).with_name("archive_review_downloads.py")
    spec = importlib.util.spec_from_file_location("review_archive", helper)
    archive = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(archive)
    archive.NAMES = ["d1-root-ghostlink-review", "d1-root-material-review"]
    archive.REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-006"
    archive.RECEIPT = helper.with_name("local-review-cleanup-006.json")
    archive.main()


if __name__ == "__main__":
    main()
