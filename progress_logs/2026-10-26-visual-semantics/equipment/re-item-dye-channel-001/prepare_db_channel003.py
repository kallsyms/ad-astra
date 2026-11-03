"""Prepare only the disclosed stopped Scoutmail Channel fixture.

This is an offline helper, not a server hook. It refuses another source, owner,
item or starting appearance and preserves the original database byte-for-byte.
"""

import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import sys
import time


SOURCE_SHA256 = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
ITEM_KEY = "60000019d457a789"
PUBLIC_NAME = "RPCS3_zW1vui6EYA"


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def readonly(path):
    return sqlite3.connect(f"file:{path}?immutable=1", uri=True)


def normalized(value):
    if isinstance(value, bytes):
        return {"blob_hex": value.hex()}
    if isinstance(value, (list, tuple)):
        return [normalized(child) for child in value]
    return value


def snapshot(connection):
    schema = connection.execute(
        "SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name"
    ).fetchall()
    tables = {}
    for (name,) in connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"
    ):
        quoted = '"' + name.replace('"', '""') + '"'
        rows = [normalized(row) for row in connection.execute("SELECT * FROM " + quoted)]
        tables[name] = sorted(rows, key=lambda row: json.dumps(row, sort_keys=True))
    return schema, tables


def table_digest(rows):
    raw = json.dumps(rows, sort_keys=True, separators=(",", ":")).encode()
    return hashlib.sha256(raw).hexdigest()


def inspect(path):
    with readonly(path) as connection:
        assert connection.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not connection.execute("PRAGMA foreign_key_check").fetchall()
        return snapshot(connection)


def main(source, output):
    source = source.resolve(strict=True)
    assert source.is_file() and digest(source) == SOURCE_SHA256
    source_stat = source.stat()
    wal = Path(str(source) + "-wal")
    assert not wal.exists() or wal.stat().st_size == 0
    source_schema, source_tables = inspect(source)
    with readonly(source) as connection:
        assert connection.execute("SELECT count(*) FROM accounts").fetchone()[0] == 1
        old_name = connection.execute(
            "SELECT display_name FROM accounts WHERE id='local-account'"
        ).fetchone()[0]
        character = connection.execute(
            "SELECT account_id,runtime_key_hex,class,level,light FROM characters "
            "WHERE id='titan-light8'"
        ).fetchone()
        assert character == ("local-account", "200000000ef35ec8", "titan", 20, 1)
        item = connection.execute(
            "SELECT owner_account_id,character_id,runtime_key_hex,public_hash,"
            "raw_bap_kind,bucket,container FROM items WHERE id=?", (ITEM_KEY,)
        ).fetchone()
        assert item == (
            "local-account", "titan-light8", ITEM_KEY, 248874959,
            32979, "chest", "equipped",
        )
        shaders = connection.execute(
            "SELECT runtime_key_hex,raw_bap_kind FROM items "
            "WHERE character_id='titan-light8' AND bucket='shader' AND container='equipped'"
        ).fetchall()
        assert shaders == [("60000019d42416ae", 36208)]
        assert not connection.execute("SELECT * FROM item_visual_state").fetchall()

    output.mkdir(parents=True, exist_ok=False)
    original = output / "original-source.sqlite"
    prepared = output / "prepared-A.sqlite"
    shutil.copyfile(source, original)
    shutil.copyfile(source, prepared)
    assert digest(original) == SOURCE_SHA256
    with sqlite3.connect(prepared) as connection:
        connection.execute("PRAGMA foreign_keys=ON")
        connection.execute("PRAGMA journal_mode=DELETE")
        connection.execute(
            "UPDATE accounts SET display_name=? WHERE id='local-account'", (PUBLIC_NAME,)
        )
        connection.execute(
            "INSERT INTO item_visual_state(item_id,state_json) VALUES(?,?)",
            (ITEM_KEY, json.dumps([{"channel": 0, "color": 3805}], separators=(",", ":"))),
        )

    prepared_schema, prepared_tables = inspect(prepared)
    assert prepared_schema == source_schema
    changed_setup = [
        name for name in source_tables if source_tables[name] != prepared_tables[name]
    ]
    assert set(changed_setup) <= {"accounts", "item_visual_state"}

    phases = {}
    for phase, channel in [("A", 0), ("B", 1), ("A2", 0)]:
        path = output / f"{phase}.sqlite"
        shutil.copyfile(prepared, path)
        if phase == "B":
            with sqlite3.connect(path) as connection:
                cursor = connection.execute(
                    "UPDATE item_visual_state SET state_json=? WHERE item_id=?",
                    (json.dumps([{"channel": channel, "color": 3805}], separators=(",", ":")),
                     ITEM_KEY),
                )
                assert cursor.rowcount == 1
        schema, tables = inspect(path)
        assert schema == prepared_schema
        changed = [name for name in tables if tables[name] != prepared_tables[name]]
        assert changed == (["item_visual_state"] if phase == "B" else [])
        with readonly(path) as connection:
            rows = connection.execute("SELECT item_id,state_json FROM item_visual_state").fetchall()
        assert len(rows) == 1 and rows[0][0] == ITEM_KEY
        assert json.loads(rows[0][1]) == [{"channel": channel, "color": 3805}]
        phases[phase] = {
            "path": str(path), "sha256": digest(path), "bytes": path.stat().st_size,
            "saved_override": json.loads(rows[0][1]), "tables_different_from_A": changed,
            "table_hashes": {name: table_digest(rows) for name, rows in tables.items()},
        }

    assert phases["A"]["sha256"] == phases["A2"]["sha256"] == digest(prepared)
    assert len({path.stat().st_ino for path in output.glob("*.sqlite")}) == 5
    assert all(path.stat().st_nlink == 1 for path in output.glob("*.sqlite"))
    assert digest(source) == SOURCE_SHA256
    final_stat = source.stat()
    assert (source_stat.st_size, source_stat.st_mtime_ns, source_stat.st_ino) == (
        final_stat.st_size, final_stat.st_mtime_ns, final_stat.st_ino
    )
    receipt = {
        "epoch": time.time(), "scope": "Stopped private fixture preparation only; no runtime",
        "source": str(source), "source_sha256": SOURCE_SHA256,
        "source_original_bytes_and_metadata_held": True,
        "schema_held": True, "tables_compared": len(source_tables),
        "setup_changed_tables": changed_setup,
        "prebaseline_account_name_change": {
            "id": "local-account", "old": old_name, "new": PUBLIC_NAME,
            "role": "Same assigned RPCN1 metadata in every phase",
        },
        "prebaseline_visual_row": {"item_id": ITEM_KEY, "override": [{"channel": 0, "color": 3805}]},
        "phases": phases, "B_only_saved_value_change": "override[0].channel0->1",
        "Color_held": 3805, "A2_exact_A_before_login": True,
        "normal_projection_coeffects": {
            "A": [[0, 3805], [1, 568], [2, 569]],
            "B": [[0, 567], [1, 3805], [2, 569]],
            "scope": "DB Channel routing; emitted Channel values stay0/1/2 and two Colors cochange",
        },
        "no_serving_hook_build_or_production_change": True,
    }
    receipt_path = output / "preparation-receipt003.json"
    receipt_path.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({
        "receipt": str(receipt_path), "sha256": digest(receipt_path),
        "phase_sha256": {phase: data["sha256"] for phase, data in phases.items()},
        "source_held": True, "tables_compared": len(source_tables),
    }))


if __name__ == "__main__":
    assert len(sys.argv) == 3, "usage: prepare_db_channel003.py SOURCE_DB NEW_OUTPUT_DIRECTORY"
    main(Path(sys.argv[1]), Path(sys.argv[2]))
