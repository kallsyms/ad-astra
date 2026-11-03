#!/usr/bin/env python3
"""Make one independent earned AC prefix clone, never rewind the source DB."""

import argparse
import contextlib
import hashlib
import json
from pathlib import Path
import sqlite3


INSTANCE = "devils-lair-760355278d91ee667aa95e2a77aa04b9"
SOURCE_SHA = "c6c5b1f5bfbd011698ce0407da4d01412c935b39614ea6d33aed0cd71025836b"
PROOF_SHA = "b5a36c74ec508fe142fc6062312d3edd24a82366036206b9e73d62f494f26ee4"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def connect(path, readonly=False):
    uri = "file:" + str(path.resolve()) + ("?mode=ro" if readonly else "?mode=rw")
    return contextlib.closing(sqlite3.connect(uri, uri=True))


def tables(connection):
    result = {}
    for (name,) in connection.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
        if name.startswith("sqlite_"):
            continue
        quoted = '"' + name.replace('"', '""') + '"'
        rows = []
        for row in connection.execute("SELECT * FROM " + quoted):
            values = [dict(blob=value.hex()) if isinstance(value, bytes) else value for value in row]
            rows.append(json.dumps(values, separators=(",", ":"), ensure_ascii=True).encode())
        rows.sort()
        result[name] = dict(rows=len(rows), sha256=digest(b"\n".join(rows)))
    return result


def checked(connection):
    assert connection.execute("PRAGMA integrity_check").fetchone() == ("ok",)
    assert connection.execute("PRAGMA foreign_key_check").fetchall() == []


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--proof", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--receipt", required=True, type=Path)
    args = parser.parse_args()
    assert not args.output.exists() and not args.receipt.exists(), "new owned paths required"
    assert digest(args.source.read_bytes()) == SOURCE_SHA, "immutable closed AC source differs"
    proof_bytes = args.proof.read_bytes()
    assert digest(proof_bytes) == PROOF_SHA, "sealed exact replay proof differs"
    proof = json.loads(proof_bytes)
    prefix = proof["earned_original_prefix"]
    assert prefix["instance_id"] == INSTANCE and prefix["revision"] == 3151
    assert prefix["owner"] == "local-account/titan-light8" and prefix["pending"] == []
    assert prefix["state"]["phase"] == "reach_blast" and prefix["state"]["sceneEpoch"] == 1
    assert proof["full_final_raw_snapshot_equal"] is True
    # Explicit version identities only; retain every recovered gameplay leaf.
    migrated = json.loads(json.dumps(prefix))
    migrated["activity_hash"] = 4227723344
    migrated["definition_hash"] = proof["metadata_migrated_prefix"]["definition_hash"]
    raw = json.dumps(migrated, separators=(",", ":"), ensure_ascii=True)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with connect(args.source, True) as source:
        checked(source)
        before = tables(source)
        original_events = source.execute(
            "SELECT revision,event_json FROM game_events WHERE instance_id=? AND revision<=3151 ORDER BY revision", (INSTANCE,)
        ).fetchall()
        original_receipts = source.execute(
            "SELECT event_id,revision FROM game_event_receipts WHERE instance_id=? AND revision<=3151 ORDER BY event_id", (INSTANCE,)
        ).fetchall()
        assert [row[0] for row in original_events] == list(range(1, 3152))
        assert len(original_receipts) == 3038
        with contextlib.closing(sqlite3.connect(args.output)) as destination:
            source.backup(destination)
            destination.commit()
    with connect(args.output) as target:
        # The clone has no live writer. Make all committed changes explicit in
        # its main file before hashing or handing it to the ordinary Go store.
        target.execute("PRAGMA journal_mode=DELETE")
        target.execute("PRAGMA foreign_keys=ON")
        with target:
            target.execute("DELETE FROM game_events WHERE instance_id=? AND revision>3151", (INSTANCE,))
            target.execute("DELETE FROM game_event_receipts WHERE instance_id=? AND revision>3151", (INSTANCE,))
            changed = target.execute("UPDATE game_instances SET revision=3151,state_json=? WHERE id=? AND revision=7487", (raw, INSTANCE))
            assert changed.rowcount == 1, "exact original final revision required"
        checked(target)
        after = tables(target)
        assert [name for name in before if before[name] != after[name]] == [
            "game_event_receipts", "game_events", "game_instances"]
        assert target.execute("SELECT revision,event_json FROM game_events WHERE instance_id=? ORDER BY revision", (INSTANCE,)).fetchall() == original_events
        assert target.execute("SELECT event_id,revision FROM game_event_receipts WHERE instance_id=? ORDER BY event_id", (INSTANCE,)).fetchall() == original_receipts
        assert target.execute("SELECT revision FROM game_instances WHERE id=?", (INSTANCE,)).fetchone() == (3151,)
        assert json.loads(raw)["state"] == prefix["state"]
        # All other instance rows are checked independently of the table hash.
        with connect(args.source, True) as source:
            query = "SELECT * FROM game_instances WHERE id<>? ORDER BY id"
            assert source.execute(query, (INSTANCE,)).fetchall() == target.execute(query, (INSTANCE,)).fetchall()
    assert digest(args.source.read_bytes()) == SOURCE_SHA, "source changed during read-only preparation"
    result = dict(
        id="earned-AC-disposable-continuation013", source_sha256=SOURCE_SHA,
        output=str(args.output), output_sha256=digest(args.output.read_bytes()),
        source_proof_sha256=PROOF_SHA, source_untouched=True,
        instance=INSTANCE, revision=3151, prefix_events=3151, prefix_receipts=3038,
        next_CAS_event_slot_free=True, gameplay_state_equal_to_exact_earned_prefix=True,
        raw_prebind_snapshot_sha256=digest(raw.encode()),
        migrated_metadata=["activity_hash=4227723344", "definition_hash=" + migrated["definition_hash"]],
        tables_before=before, tables_after=after,
        limits=["Original later-earned character/items/quests/awards remain held, not rewound or re-granted.",
                "No live native or mission event was replayed; only this independent clone contains prefix history.",
                "Current OpenDefinition and native admission remain separate caller controls."],
    )
    with args.receipt.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps({key: result[key] for key in ("id", "output_sha256", "raw_prebind_snapshot_sha256")}))


if __name__ == "__main__":
    main()
