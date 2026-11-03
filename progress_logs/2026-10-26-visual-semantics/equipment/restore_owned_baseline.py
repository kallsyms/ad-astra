#!/usr/bin/env python3
"""Preserve the stopped disposable trial, then restore its exact saved baseline."""

import hashlib
import json
import os
import shutil
import sqlite3
from pathlib import Path


ROOT = Path("/run")
CLOSED = ROOT / "evidence/server/variant2-run002-final-closed-20261027"
DATABASE = ROOT / "server/server.sqlite"
BASELINE = ROOT / "evidence/server/variant2-run001-closed/server.sqlite"
CONFIG = ROOT / "client/rpcs3/config.yml"
ORIGINAL_CONFIG = ROOT / "evidence/client/config-before-null-audio.yml"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    # The supervisor separately stopped the exact owned server and game before
    # invoking this script. Never run against another trial or a live server.
    if digest(BASELINE) != "7080bb5617cf4c69f7b0d225585fc02cfa285912e4e21a089061a1e5aba7febe":
        raise SystemExit("exact pretrial database required")
    if digest(CONFIG) != "921091eb545a0591cebe45580df57d7fd52bb351b9217daa084b901ea0c0425c":
        raise SystemExit("qualified current configuration changed")
    if digest(ORIGINAL_CONFIG) != "d78e67d488a75198211511011599833fafbc5a125ecb423e77ad509767d99834":
        raise SystemExit("exact original configuration required")
    backup = CLOSED / "server.sqlite"
    recovering = CLOSED.exists()
    if recovering:
        if not backup.is_file() or digest(DATABASE) != digest(CLOSED / "raw-server.sqlite"):
            raise RuntimeError("existing preservation stage differs from the stopped source")
        connection = sqlite3.connect(f"file:{backup}?mode=ro", uri=True)
        try:
            if connection.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
                raise RuntimeError("preserved database integrity failed")
        finally:
            connection.close()
    else:
        CLOSED.mkdir(exist_ok=False)
        shutil.copytree(ROOT / "evidence/server/variant2-run002-traces", CLOSED / "traces")
        source = sqlite3.connect(f"file:{DATABASE}?mode=ro", uri=True)
        destination = sqlite3.connect(backup)
        try:
            source.backup(destination)
            if destination.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
                raise RuntimeError("preserved database integrity failed")
        finally:
            destination.close()
            source.close()
        shutil.copyfile(DATABASE, CLOSED / "raw-server.sqlite")
    archived_sidecars = []
    for suffix in ("-wal", "-shm"):
        sidecar = Path(str(DATABASE) + suffix)
        if sidecar.exists():
            target = CLOSED / ("raw-server.sqlite" + suffix)
            if target.exists():
                raise RuntimeError("fresh sidecar archive path required")
            shutil.copyfile(sidecar, target)
            if digest(sidecar) != digest(target):
                raise RuntimeError("sidecar archive verification failed")
            sidecar.unlink()
            archived_sidecars.append(target.name)
    temporary_database = DATABASE.with_name("server.sqlite.restore-20261027")
    if temporary_database.exists():
        raise RuntimeError("fresh restore path required")
    shutil.copyfile(BASELINE, temporary_database)
    os.replace(temporary_database, DATABASE)
    shutil.copyfile(CONFIG, CLOSED / "config-before-restoration.yml")
    temporary_config = CONFIG.with_name("config.yml.restore-20261027")
    if temporary_config.exists():
        raise RuntimeError("fresh configuration restore path required")
    shutil.copyfile(ORIGINAL_CONFIG, temporary_config)
    os.replace(temporary_config, CONFIG)
    receipt = {
        "owned_trial": "a7950x equipment 20261026",
        "precondition": "Exact owned game and server were stopped independently before this script.",
        "closed_directory": str(CLOSED),
        "consistent_final_database_sha256": digest(backup),
        "closed_raw_database_sha256": digest(CLOSED / "raw-server.sqlite"),
        "archived_sqlite_sidecars": archived_sidecars,
        "recovered_cross_mount_archive_failure": recovering,
        "restored_database_sha256": digest(DATABASE),
        "restored_config_sha256": digest(CONFIG),
        "database_integrity": "ok",
        "scope": "Whole consistent pretrial DB restored; no partial resurrection of retired keys. Original Cubeb configuration restored after visual trials; no causal audio claim.",
    }
    (CLOSED / "restoration-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
