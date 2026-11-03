#!/usr/bin/env python3
"""Build one explicit private earned-fixture migration; never mutate its source."""

import argparse
import base64
import hashlib
import json
import shutil
import sqlite3
from pathlib import Path


INSTANCE = "dread-patrol-c26771dedb6ecb4b5e69e2190eca030f"
SOURCE_SHA = "c783e5d7f1fad121a8115a7f0b793ae46e2f77cf1e2bc38232e4208052f8ae2e"
SNAPSHOT_SHA = "88d0784bb5798c5e0fdbc0f778ad95e7c25c318c9b5bc0e41a3addd9f90f75a6"
OLD_DEFINITION = "1658e2d0d21bf555307534cc68484d1c2aa15916ead9b2b5fd34c815e5ea4952"


def digest(path):
    result = hashlib.sha256()
    with Path(path).open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            result.update(block)
    return result.hexdigest()


def encode(value):
    if isinstance(value, bytes):
        return {"sqlite_blob_base64": base64.b64encode(value).decode("ascii")}
    return value


def table_facts(connection):
    result = {}
    tables = connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"
    ).fetchall()
    for (name,) in tables:
        quoted = '"' + name.replace('"', '""') + '"'
        cursor = connection.execute("SELECT * FROM " + quoted)
        columns = [column[0] for column in cursor.description]
        rows = [json.dumps([encode(value) for value in row], separators=(",", ":"),
                           ensure_ascii=False) for row in cursor]
        rows.sort()
        payload = json.dumps({"columns": columns, "rows": rows},
                             separators=(",", ":"), ensure_ascii=False).encode()
        result[name] = {"rows": len(rows), "sha256": hashlib.sha256(payload).hexdigest()}
    return result


def migrate(source, replay_path, destination, receipt_path):
    source, replay_path = Path(source).resolve(), Path(replay_path).resolve()
    destination, receipt_path = Path(destination).resolve(), Path(receipt_path).resolve()
    assert source != destination and not destination.exists() and not receipt_path.exists()
    assert digest(source) == SOURCE_SHA, "not the immutable earned revision67 database"
    replay = json.loads(replay_path.read_text())
    assert replay["original"]["instance_id"] == INSTANCE
    assert replay["original"]["revision"] == 67
    assert replay["original"]["definition_hash"] == OLD_DEFINITION
    assert replay["restored_earned_comparisons"]
    assert all(replay["restored_earned_comparisons"].values())
    restored = replay["ordinary_scene_ready_preview"]["state"]
    assert restored["phase"] == "plant1" and restored["raceArmed"] is False
    assert restored["raceCharge"] == 0 and restored["raceCheckpoints"] == {}
    reconstructed = replay["reconstructed"]
    assert reconstructed["instance_id"] == INSTANCE
    assert reconstructed["owner"] == replay["original"]["owner"]
    assert reconstructed["activity_hash"] == replay["original"]["activity_hash"]
    assert reconstructed["pending"] == []
    assert reconstructed["definition_hash"] != OLD_DEFINITION
    for key in replay["restored_earned_comparisons"]:
        assert replay["original"]["state"][key] == restored[key], key
        if key not in {"raceCharge", "raceCheckpoints"}:
            assert replay["original"]["state"][key] == reconstructed["state"][key], key
    original = sqlite3.connect("file:" + str(source) + "?mode=ro&immutable=1", uri=True)
    original_revision, original_json = original.execute(
        "SELECT revision,state_json FROM game_instances WHERE id=?", (INSTANCE,)
    ).fetchone()
    assert original_revision == 67
    assert hashlib.sha256(original_json.encode()).hexdigest() == SNAPSHOT_SHA
    assert json.loads(original_json) == replay["original"]
    before = table_facts(original)
    assert len(before) == 58
    history = original.execute(
        "SELECT revision,event_json FROM game_events WHERE instance_id=? ORDER BY revision", (INSTANCE,)
    ).fetchall()
    receipts = original.execute(
        "SELECT * FROM game_event_receipts WHERE instance_id=? ORDER BY event_id", (INSTANCE,)
    ).fetchall()
    assert len(history) == 67 and len(receipts) == 25
    destination.parent.mkdir(parents=True, exist_ok=True)
    with source.open("rb") as input_file, destination.open("xb") as output_file:
        shutil.copyfileobj(input_file, output_file)
    assert digest(destination) == SOURCE_SHA
    current = sqlite3.connect(destination)
    migrated = dict(reconstructed)
    migrated["revision"] = 68
    # This is an explicit fixture schema migration from current reducer output,
    # not a production upgrade or a claim that dry-run commands reached a client.
    migration_event = {
        "event_id": "fixture/dread-policy083/capability-migration",
        "type": "fixture.capability-migrated",
        "data": {
            "original_snapshot_sha256": SNAPSHOT_SHA,
            "replay_sha256": digest(replay_path),
            "old_definition_hash": OLD_DEFINITION,
            "new_definition_hash": migrated["definition_hash"],
            "offline_commands": len(replay["offline_commands_not_native_delivery"]),
            "native_delivery_claim": False,
            "requires_fresh_native_admission_and_ordinary_resume": True,
        },
    }
    with current:
        changed = current.execute(
            "UPDATE game_instances SET revision=?,state_json=? WHERE id=? AND revision=? AND state_json=?",
            (68, json.dumps(migrated, separators=(",", ":")), INSTANCE, 67, original_json),
        )
        assert changed.rowcount == 1
        current.execute(
            "INSERT INTO game_events(instance_id,revision,event_json) VALUES(?,?,?)",
            (INSTANCE, 68, json.dumps(migration_event, separators=(",", ":"))),
        )
    after = table_facts(current)
    changed_tables = [name for name in before if before[name] != after[name]]
    assert changed_tables == ["game_events", "game_instances"]
    assert history == current.execute(
        "SELECT revision,event_json FROM game_events WHERE instance_id=? AND revision<=67 ORDER BY revision", (INSTANCE,)
    ).fetchall()
    assert receipts == current.execute(
        "SELECT * FROM game_event_receipts WHERE instance_id=? ORDER BY event_id", (INSTANCE,)
    ).fetchall()
    assert current.execute("PRAGMA integrity_check").fetchall() == [("ok",)]
    current.close()
    original.close()
    assert digest(source) == SOURCE_SHA
    receipt = {
        "id": "dread-earned-current-fixture083",
        "scope": "Private explicit capability-schema migration from current real reducer replay; no runtime/native validation or policy grade.",
        "original_database": {"sha256": SOURCE_SHA, "bytes": source.stat().st_size},
        "fixture_database": {"sha256": digest(destination), "bytes": destination.stat().st_size},
        "replay": {"sha256": digest(replay_path), "bytes": replay_path.stat().st_size},
        "changed_tables": changed_tables,
        "all_other_tables_equal": True,
        "table_facts_before": before,
        "table_facts_after": after,
        "original_67_events_byte_equal": True,
        "original_25_receipts_equal": True,
        "earned_facts_after_ordinary_restore_equal": replay["restored_earned_comparisons"],
        "explicit_migration_event": migration_event,
        "limits": [
            "All current outbox commands were drained into an offline sink, not sent to or consumed by RPCS3.",
            "New presentation bookkeeping and transient race differences are retained in the replay report, not hidden by copying old fields.",
            "Actual fresh owner/Current/Ready/Started, ordinary Resume and new beacon1 interaction remain runtime prerequisites.",
            "No account/provider rebind, current database-schema migration, server build or native boot occurred here.",
        ],
    }
    with receipt_path.open("x") as output:
        json.dump(receipt, output, indent=2)
        output.write("\n")
    return receipt


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", required=True)
    parser.add_argument("--replay", required=True)
    parser.add_argument("--destination", required=True)
    parser.add_argument("--receipt", required=True)
    arguments = parser.parse_args()
    migrate(arguments.source, arguments.replay, arguments.destination, arguments.receipt)
