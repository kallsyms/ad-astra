#!/usr/bin/env python3
"""Prepare a review-only clone of the exact earned Shadow disposable fixture.

This never starts a server/emulator or edits an existing database/profile.
The restoration bootstrap is confined to a separately reviewed source overlay.
"""

import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import stat


INSTANCE = "shadow-thief-f05034b78885c11fd0e5817094830bbb"
DATABASE_SHA256 = "5649e2240a13f19cecd0ca8c434536db42a66abf9f620192c4f98058d275dd87"
SNAPSHOT_SHA256 = "549d8bc3112a619baacdeeeadd4235a5be066abf778ea0e4a9864c6fca3e421b"
SOURCE_MANIFEST_SHA256 = "b2063bef7331c93a9d9438ac104db889b3331ff5a981873268f800c8c89942e1"
BINARY_SHA256 = "09601c72f2659233f1aff9db297360f495ccb2dff916e5303dcc55aa32b571c6"


def sha256(path):
    digest = hashlib.sha256()
    with path.open("rb") as source:
        for chunk in iter(lambda: source.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def regular_file(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"requires a regular nonsymlink file: {path}")
    return path.resolve(strict=True)


def json_value(value):
    if isinstance(value, bytes):
        return {"sqlite_blob_base64": base64.b64encode(value).decode("ascii")}
    return value


def inspect_database(path):
    if sha256(path) != DATABASE_SHA256:
        raise ValueError("database differs from the exact immutable earned backup")
    with sqlite3.connect(path.as_uri() + "?mode=ro&immutable=1", uri=True) as connection:
        if connection.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
            raise ValueError("backup integrity check failed")
        if connection.execute("PRAGMA foreign_key_check").fetchall():
            raise ValueError("backup foreign key check failed")
        row = connection.execute("SELECT revision,state_json FROM game_instances WHERE id=?", (INSTANCE,)).fetchone()
        if row is None or row[0] != 2148 or hashlib.sha256(row[1].encode()).hexdigest() != SNAPSHOT_SHA256:
            raise ValueError("earned snapshot identity/revision/bytes differ")
        snapshot = json.loads(row[1])
        state = snapshot["state"]
        if (snapshot["script_hash"] != "c4a50ec908b84057a56a3f6e4d235cacbaaa86381d9c7d6c0c58834701f4f79f"
                or snapshot["definition_hash"] != "9d9f7948b45d9adc1e2c048a65e769d531104f444f1171d1b3c7ad2235e685bd"
                or state["phase"] != "chase" or state["scene"] != "ketch"
                or state["sceneEpoch"] != 3 or state["observationEpoch"] != 0
                or any(state[name] is not True for name in ("boardingEarned", "eyeComplete", "walkerComplete"))
                or state["retreats"].get("chase-taniks") is not True
                or state["finalEntered"] is not False or state["completed"] is not False):
            raise ValueError("earned Shadow phase/script/remaining final gate differs")
        if snapshot["owner"] != "generated-destination/generated-destination:titan-light8" or snapshot["pending"]:
            raise ValueError("earned owner or outbox differs")
        events = connection.execute("SELECT count(*) FROM game_events WHERE instance_id=?", (INSTANCE,)).fetchone()[0]
        receipts = connection.execute("SELECT count(*) FROM game_event_receipts WHERE instance_id=?", (INSTANCE,)).fetchone()[0]
        awards = connection.execute("SELECT count(*) FROM activity_awards WHERE instance_id=?", (INSTANCE,)).fetchone()[0]
        if (events, receipts, awards) != (2148, 2105, 0):
            raise ValueError("earned event/receipt/reward history differs")
        tables = {}
        for (name,) in connection.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
            quoted = '"' + name.replace('"', '""') + '"'
            cursor = connection.execute("SELECT * FROM " + quoted)
            rows = sorted(json.dumps([json_value(value) for value in row], ensure_ascii=True, separators=(",", ":")) for row in cursor)
            encoded = json.dumps({"columns": [column[0] for column in cursor.description], "rows": rows}, separators=(",", ":")).encode()
            tables[name] = {"rows": len(rows), "sha256": hashlib.sha256(encoded).hexdigest()}
        if len(tables) != 49:
            raise ValueError("exact earned table inventory differs")
    return {"database_sha256": DATABASE_SHA256, "snapshot_sha256": SNAPSHOT_SHA256, "instance_id": INSTANCE,
            "revision": 2148, "events": events, "event_receipts": receipts, "activity_awards": awards, "tables": tables}


def write_journal(path, record):
    with path.open("a", encoding="utf-8") as output:
        output.write(json.dumps(record, sort_keys=True) + "\n")
        output.flush()
        os.fsync(output.fileno())


def prepare(database, binary, source_manifest, output):
    database = regular_file(database)
    binary = regular_file(binary)
    source_manifest = regular_file(source_manifest)
    if sha256(binary) != BINARY_SHA256:
        raise ValueError("requires the pinned isolated restoration binary")
    if sha256(source_manifest) != SOURCE_MANIFEST_SHA256:
        raise ValueError("requires the exact isolated restoration source manifest")
    if output.exists() or output.is_symlink():
        raise ValueError("output must be a new directory; existing trials are never modified")
    original = inspect_database(database)
    output.mkdir(mode=0o700, parents=True, exist_ok=False)
    journal = output / "setup-journal.jsonl"
    write_journal(journal, {"stage": "planned", "exact_earned_snapshot_review_fixture": True, "approval_pending": True, "native_release": False,
                            "source_database": str(database), "source_binary": str(binary),
                            "source_manifest_sha256": SOURCE_MANIFEST_SHA256, "original": original})
    try:
        clone = output / "restored-disposable.sqlite"
        executable = output / "d1-v2-server.earned-shadow-restore"
        shutil.copyfile(database, clone)
        clone.chmod(0o600)
        shutil.copyfile(binary, executable)
        executable.chmod(stat.S_IRUSR | stat.S_IWUSR | stat.S_IXUSR)
        copied = inspect_database(clone.resolve())
        if copied != original or sha256(database) != DATABASE_SHA256 or sha256(executable) != BINARY_SHA256:
            raise ValueError("copy/source verification failed; fixture is not released")
        copied_manifest = output / "source-manifest.json"
        shutil.copyfile(source_manifest, copied_manifest)
        if sha256(copied_manifest) != SOURCE_MANIFEST_SHA256:
            raise ValueError("copied source manifest differs; fixture is not released")
        provenance = {"stage": "prepared", "approval_pending": True, "review_only": True, "instance_id": INSTANCE, "original": original,
                      "binary_sha256": BINARY_SHA256, "source_manifest_sha256": SOURCE_MANIFEST_SHA256,
                      "database": str(clone.resolve()), "binary": str(executable.resolve()),
                      "environment": {"D1_EARNED_SHADOW_RESTORE": INSTANCE}, "server_seed": "none",
                      "rows_deleted": 0, "gameplay_credit_fabricated": False, "native_release": False,
                      "remaining_gameplay": ["fresh native Current56/Ready/Started and physics", "actual boss-room187 entry", "final Taniks health gates/adds/real death", "results/rewards/return"]}
        (output / "restoration-provenance.json").write_text(json.dumps(provenance, indent=2) + "\n")
        write_journal(journal, provenance)
        return provenance
    except Exception as error:
        write_journal(journal, {"stage": "failed", "reason": str(error), "native_release": False})
        raise


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--database", type=Path, required=True)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--source-manifest", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    try:
        result = prepare(args.database, args.binary, args.source_manifest, args.output_dir)
    except (OSError, ValueError, sqlite3.Error) as error:
        parser.exit(1, f"restoration setup refused: {error}\n")
    print(json.dumps({"stage": result["stage"], "instance_id": result["instance_id"], "database": result["database"],
                      "binary_sha256": result["binary_sha256"], "native_release": False}, indent=2))


if __name__ == "__main__":
    main()
