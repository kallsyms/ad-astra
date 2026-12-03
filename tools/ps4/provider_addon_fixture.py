#!/usr/bin/env python3
"""Prepare an explicitly local AppContent metadata fixture from a real grant.

This narrow sandbox helper neither grants an entitlement nor creates a license,
key or game payload. It reads the local provider's exact active unified grant
and ordinary grant audit, then writes only the two public SFO fields consumed
by the existing add-on loader. Use only in a copied, opted-in test profile.
"""

import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import struct
import time


TITLE_ID = "CUSA00219"
SERVICE_LABEL = 0
ENTITLEMENT_LABEL = "DESTINYRISEIRON1"
PRODUCT_ID = "UP0002-CUSA00219_00-DESTINYRISEIRON1"
PRODUCT_SOURCE = "https://store.playstation.com/en-us/product/" + PRODUCT_ID
TAKEN_KING_LABEL = "DESTINYTAKENKING"
TAKEN_KING_PRODUCT_ID = "UP0002-CUSA00219_00-" + TAKEN_KING_LABEL


def qualified_grant(database, user_id, now, entitlement_label=ENTITLEMENT_LABEL):
    """Read the provider record; do not infer ownership from installed packages."""
    if entitlement_label not in (ENTITLEMENT_LABEL, TAKEN_KING_LABEL):
        raise ValueError("the requested product has no qualified local fixture binding")
    with closing(sqlite3.connect(Path(database).resolve().as_uri() + "?mode=ro", uri=True)) as db:
        account = db.execute("SELECT admin FROM account WHERE user_id=?", (user_id,)).fetchone()
        if account != (0,):
            raise ValueError("the non-admin local gameplay fixture is required")
        row = db.execute(
            "SELECT entitlement_type,active_date,inactive_date,is_consumable "
            "FROM entitlement WHERE user_id=? AND title_id=? AND service_label=? AND label=?",
            (user_id, TITLE_ID, SERVICE_LABEL, entitlement_label),
        ).fetchone()
        if row is None:
            raise ValueError("the exact title/service unified grant is absent")
        kind, active, inactive, consumable = row
        if kind != "unified" or consumable or active > now or inactive is not None and now >= inactive:
            raise ValueError("an active nonconsumable unified grant is required")
        reason = f"{entitlement_label} (title {TITLE_ID}, service label {SERVICE_LABEL})"
        audit = db.execute(
            "SELECT id FROM admin_audit WHERE action='entitlement_grant' "
            "AND target_user_id=? AND reason=? ORDER BY id DESC LIMIT 1",
            (user_id, reason),
        ).fetchone()
        if audit is None:
            raise ValueError("the normal operator grant audit is absent")
    return dict(user_id=user_id, title_id=TITLE_ID, service_label=SERVICE_LABEL,
                label=entitlement_label, entitlement_type=kind, active_date=active,
                inactive_date=inactive, consumable=False, operator_grant_audit_id=audit[0])


def public_sfo():
    """PSF1.1 text entries, as read by shadPS4 PSF::Open and LoadAddonFolder."""
    keys = bytearray()
    data = bytearray()
    entries = bytearray()
    for key, value in (("CATEGORY", "ac"), ("CONTENT_ID", PRODUCT_ID)):
        key_offset = len(keys)
        keys.extend(key.encode("ascii") + b"\0")
        encoded = value.encode("ascii") + b"\0"
        maximum = (len(encoded) + 3) & ~3
        entries.extend(struct.pack("<HHIII", key_offset, 0x0204, len(encoded), maximum, len(data)))
        data.extend(encoded)
        data.extend(bytes(maximum - len(encoded)))
    key_offset = 20 + len(entries)
    data_offset = (key_offset + len(keys) + 3) & ~3
    header = b"\0PSF" + struct.pack("<4I", 0x101, key_offset, data_offset, 2)
    return header + entries + keys + bytes(data_offset - key_offset - len(keys)) + data


def prepare(database, user_id, output, now=None):
    grant = qualified_grant(database, user_id, int(time.time()) if now is None else now)
    output = Path(output)
    if output.exists() or output.is_symlink():
        raise ValueError("the isolated add-on output must be a new directory")
    sfo = public_sfo()
    relative = Path(TITLE_ID) / ENTITLEMENT_LABEL / "sce_sys" / "param.sfo"
    output.mkdir(parents=True)
    target = output / relative
    target.parent.mkdir(parents=True)
    target.write_bytes(sfo)
    return dict(format_version=1, fixture="local provider-backed virtual add-on metadata",
                grant=grant, product_id=PRODUCT_ID, product_source=PRODUCT_SOURCE,
                files=[dict(path=relative.as_posix(), size=len(sfo), sha256=hashlib.sha256(sfo).hexdigest())],
                payload_files=0, license_files=0, entitlement_keys=0,
                profile_opt_in="General.addon_install_dir in a copied profile only",
                scope="enumeration and first key/mount/file boundary; native ownership is not established",
                boundary="record a key/mount request and stop before supplying missing data or changing returns")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--provider-db", type=Path, required=True)
    parser.add_argument("--user-id", type=int, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    report = prepare(args.provider_db, args.user_id, args.output_dir)
    args.report.write_text(json.dumps(report, indent=2) + "\n")
    print("Prepared one public metadata file from the exact active operator grant; no key or payload")


if __name__ == "__main__":
    main()
