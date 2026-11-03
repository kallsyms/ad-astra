#!/usr/bin/env python3
"""Retain only the completed Root170 Reference review before local removal."""

import importlib.util
from pathlib import Path


def main():
    helper = Path(__file__).with_name("archive_review_downloads.py")
    spec = importlib.util.spec_from_file_location("review_archive", helper)
    archive = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(archive)
    archive.NAMES = ["d1-root-filter-reference-review"]
    archive.REMOTE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/local-review-cleanup-012"
    archive.RECEIPT = helper.with_name("local-review-cleanup-012.json")
    archive.AUTHORIZATION = "Root explicitly released the completed Root170 filter Reference review, including root-original-decoded.json, after independent review."
    archive.main()


if __name__ == "__main__":
    main()
