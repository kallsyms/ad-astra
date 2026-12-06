#!/usr/bin/env python3
"""Read-only checks for an explicitly selected local mission trial profile."""

import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import sys


DEFAULT_CATALOG = Path(__file__).resolve().parents[1] / "v2/internal/investment/import_progressions.json"
CHARACTER_LEVEL_HASH = 1716568313
WEAPON_BUCKETS = ("primary", "special", "heavy")


def open_readonly(path):
    connection = sqlite3.connect(Path(path).resolve().as_uri() + "?mode=ro", uri=True)
    connection.row_factory = sqlite3.Row
    connection.execute("PRAGMA query_only=ON")
    return connection


def level_definition(path):
    raw = Path(path).read_bytes()
    catalog = json.loads(raw)
    matches = [d for d in catalog["progressions"] if d["hash"] == CHARACTER_LEVEL_HASH]
    if len(matches) != 1:
        raise ValueError("catalog must contain exactly one character_level progression")
    definition = matches[0]
    if (type(definition["slot"]) is not int or not 0 <= definition["slot"] < 127
            or not isinstance(definition["steps"], list)
            or not definition["steps"]
            or any(type(n) is not int or n < -1 for n in definition["steps"])):
        raise ValueError("invalid character_level definition")
    return definition, hashlib.sha256(raw).hexdigest()


def progression_rank(definition, total):
    """Match investment.ProgressionDefinition.Rank, including zero-cost steps."""
    rank = 0
    for cost in definition["steps"]:
        if cost < 0 or total < cost:
            return rank, total, cost
        total -= cost
        rank += 1
    if definition["repeat"] and definition["steps"][-1] > 0:
        cost = definition["steps"][-1]
        return rank + total // cost, total % cost, cost
    return rank, 0, 0


def inspect_profile(connection, account_id, character_id, expected_display_name,
                    catalog=DEFAULT_CATALOG, require_primary=False):
    definition, digest = level_definition(catalog)
    report = {
        "account_id": account_id, "character_id": character_id,
        "expected_display_name": expected_display_name,
        "catalog": {"path": str(catalog), "sha256": digest,
                    "level_hash": CHARACTER_LEVEL_HASH, "level_slot": definition["slot"]},
        "issues": [],
    }

    def issue(code, message):
        report["issues"].append({"code": code, "message": message})

    # Select named public/profile columns only; never read account auth material.
    account = connection.execute(
        "SELECT id,display_name,selected_character_id FROM accounts WHERE id=?",
        (account_id,)).fetchone()
    character = connection.execute(
        "SELECT id,account_id,level,light,progression_json FROM characters WHERE id=?",
        (character_id,)).fetchone()
    if account is None:
        issue("account_missing", "Requested account does not exist.")
    else:
        report["account"] = dict(account)
        if account["display_name"] != expected_display_name:
            issue("display_identity_mismatch", "Stored display name differs from expected public shadNet identity.")
        if account["selected_character_id"] != character_id:
            issue("selected_character_mismatch", "Account selection differs from the requested trial character.")
    if character is None:
        issue("character_missing", "Requested character does not exist.")
        report["ok"] = False
        return report
    report["character"] = {key: character[key] for key in ("id", "account_id", "level", "light")}
    if character["account_id"] != account_id:
        issue("character_owner_mismatch", "Requested character belongs to another account.")

    # Membership and runtime item definitions are separate wire records. A
    # hand-edited fixture can otherwise advertise one weapon and materialize
    # another under the same key, invalidating subsequent gameplay evidence.
    references = connection.execute(
        "SELECT r.runtime_key_hex,r.raw_bap_kind AS reference_kind,"
        "i.raw_bap_kind AS item_kind FROM selected_item_references r "
        "JOIN items i ON i.runtime_key_hex=r.runtime_key_hex "
        "WHERE r.character_id=? AND r.raw_bap_kind!=i.raw_bap_kind",
        (character_id,)).fetchall()
    for reference in references:
        issue("item_reference_kind_mismatch",
              f"Item {reference['runtime_key_hex']} has kind {reference['item_kind']} "
              f"but its selected reference advertises {reference['reference_kind']}.")

    profile = json.loads(character["progression_json"])
    slot = definition["slot"]
    initial = profile.get("initial_progressions") or []
    total, source = 0, "projected_default_zero"
    if slot < len(initial):
        values = initial[slot]
        if not isinstance(values, list) or len(values) != 3:
            raise ValueError("invalid initial character level progression")
        total, source = values[0], "initial_progressions"
    # Match ListRewardProgressions: only counters with a persisted layout project.
    earned = connection.execute(
        "SELECT p.value0 FROM reward_progressions p "
        "JOIN reward_progression_layouts l ON l.character_id=p.character_id "
        "WHERE p.character_id=? AND p.slot=?", (character_id, slot)).fetchone()
    if earned is not None:
        total, source = earned["value0"], "reward_progressions"
    if type(total) is not int or not 0 <= total <= 2147483647:
        raise ValueError("character level progression total must be a nonnegative int32")
    rank, progress, next_cost = progression_rank(definition, total)
    projected_level = min(40, max(1, rank))
    report["level_progression"] = {
        "source": source, "total": total, "native_rank": rank,
        "level": projected_level, "progress": progress, "next_cost": next_cost,
    }
    if character["level"] != projected_level:
        issue("level_progression_mismatch", f"Stored level {character['level']} differs from progression-derived level {projected_level}.")

    # items.container is the equipment projection authority. The legacy
    # character_equipment table can be empty for valid imported/demo equipment.
    rows = connection.execute(
        "SELECT id,owner_account_id,character_id,runtime_key_hex,raw_bap_kind,name,"
        "bucket,container,power_level FROM items "
        "WHERE lower(bucket) IN ('primary','special','heavy') "
        "AND (owner_account_id=? OR character_id=?) ORDER BY bucket,id",
        (account_id, character_id)).fetchall()
    weapons = {bucket: {"owned": [], "equipped": []} for bucket in WEAPON_BUCKETS}
    for row in rows:
        item = dict(row)
        bucket = item["bucket"].lower()
        if item["owner_account_id"] == account_id:
            weapons[bucket]["owned"].append(item)
        if item["character_id"] == character_id:
            if item["owner_account_id"] != account_id:
                issue("weapon_owner_mismatch", f"Weapon {item['id']} on trial character belongs to another account.")
            if item["container"] == "equipped":
                weapons[bucket]["equipped"].append(item)
                key = item["runtime_key_hex"]
                if (not isinstance(key, str) or not 1 <= len(key) <= 16
                        or any(c not in "0123456789abcdefABCDEF" for c in key)
                        or int(key, 16) == 0):
                    issue("invalid_equipped_key", f"Equipped weapon {item['id']} has an invalid runtime key.")
    report["weapons"] = weapons
    for bucket, summary in weapons.items():
        if len(summary["equipped"]) > 1:
            issue("duplicate_equipped_bucket", f"Multiple {bucket} weapons are equipped on trial character.")
    if require_primary and not weapons["primary"]["equipped"]:
        issue("primary_not_equipped", "Combat trial requires an equipped primary; backpack ownership does not equip it.")
    report["ok"] = not report["issues"]
    return report


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("db", type=Path, help="existing trial SQLite DB or consistent SQLite backup")
    parser.add_argument("--account", required=True)
    parser.add_argument("--character", required=True)
    parser.add_argument("--expected-display-name", required=True, help="public shadNet name; no credentials")
    parser.add_argument("--catalog", type=Path, default=DEFAULT_CATALOG)
    parser.add_argument("--require-primary", action="store_true", help="require equipped primary for combat; omit for weaponless intro")
    args = parser.parse_args(argv)
    try:
        connection = open_readonly(args.db)
        try:
            connection.execute("BEGIN")  # One consistent read snapshot, including WAL.
            report = inspect_profile(connection, args.account, args.character,
                                     args.expected_display_name, args.catalog, args.require_primary)
        finally:
            connection.close()
    except (OSError, sqlite3.Error, ValueError, KeyError, TypeError) as error:
        print(json.dumps({"ok": False, "error": str(error)}), file=sys.stderr)
        return 2
    print(json.dumps(report, indent=2))
    return 0 if report["ok"] else 1


if __name__ == "__main__":
    sys.exit(main())
