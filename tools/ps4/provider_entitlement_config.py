#!/usr/bin/env python3
"""Generate an explicit local-provider AppContent sandbox snapshot.

The SDK consumer is generic. This preservation-workspace recipe joins its
audited RoI provider grant to the independently extracted 56578 purchase and
parser contract. Its public purchase-identifier encoding is not a recovered
retail protected key, signed license or RIF.
"""

import argparse
import hashlib
import json
from pathlib import Path
import time

if __package__:
    from .provider_addon_fixture import (
        PRODUCT_ID, TAKEN_KING_LABEL, TAKEN_KING_PRODUCT_ID, qualified_grant,
    )
else:
    from provider_addon_fixture import (
        PRODUCT_ID, TAKEN_KING_LABEL, TAKEN_KING_PRODUCT_ID, qualified_grant,
    )


def purchase_definition(contract):
    native = contract["native_contract"]["entitlement"]
    parser = contract["libc_parser_contract"]
    if (not contract["build"].startswith("56578.") or native["status"] != 0
            or native["category"] != 4 or native["output_size"] != 16
            or native["parser_base"] != 16 or native["accepted_high_nibble"] != "e"
            or parser["width_bits"] != 64 or parser["leading_zero_skip"] is not True
            or parser["overflow_result"] != "ffffffffffffffff"):
        raise ValueError("independent native AppContent/parser contract is not qualified")
    installed = contract["installed_contract"]
    matches = [row for row in installed["offers"]
               if row["symbol"] == "purchase.entitlement_rise_of_iron"]
    if len(matches) != 1:
        raise ValueError("one exact native purchase definition is required")
    offer = matches[0]
    value = int(offer["offer_key"], 16)
    if not 0 <= value <= 0xFFFFFFFF or value & 0xF0000000 != 0xE0000000:
        raise ValueError("purchase key does not belong to the native entitlement category")
    flag = installed["account_offer"]["flag"]
    if not any(int(packed, 16) & 0xFFFF == flag for packed in offer["packed_flags"]):
        raise ValueError("purchase definition does not grant the joined requirement")
    requirements = installed["king"]["requirements"]
    if not requirements or not all(any([1, flag] in expression["steps"]
                                      for expression in group["expressions"])
                                   for group in requirements):
        raise ValueError("native King prerequisite is not joined to the purchase flag")
    return offer


def validate_native_buffer(buffer, purchase_key):
    """Model the independently recovered hex formatter and unsigned64 parser."""
    if len(buffer) != 16:
        raise ValueError("the native key output is exactly 16 bytes")
    number = int(buffer.hex(), 16)
    parsed = min(number, 0xFFFFFFFFFFFFFFFF)  # _Stoul saturates on overflow.
    if parsed & 0xFFFFFFFF != purchase_key or parsed & 0xF0000000 != 0xE0000000:
        raise ValueError("buffer does not encode the source purchase identifier")


def taken_king_definition(projection):
    """Require the independently extracted purchase and account-flag join."""
    if not projection["build"].startswith("56578."):
        raise ValueError("the prerequisite contract is not build 56578")
    matches = [row for row in projection["offers"]
               if row["symbol"] == "purchase.entitlement_r1_s4"]
    if len(matches) != 1:
        raise ValueError("one exact Taken King purchase definition is required")
    offer = matches[0]
    targets = offer["account_offer_targets"]
    if (offer["offer_key"].lower() != "e010000c"
            or offer["public_hash"].lower() != "78e1f4b5"
            or not any(row["source_slot"] == 249 and row["runtime_flag"] == 5021
                       and row["public_hash"].lower() == "78e1f4b5"
                       and int(row["packed_operand"], 16) == 0x0002139D
                       for row in targets)):
        raise ValueError("Taken King purchase does not join its native prerequisite")
    return offer


def configuration_entry(grant, offer):
    purchase_key = int(offer["offer_key"], 16)
    buffer = purchase_key.to_bytes(16, "big")
    validate_native_buffer(buffer, purchase_key)
    return dict(service_label=grant["service_label"], label=grant["label"], status=0,
                entitlement_key_hex=buffer.hex(), active_date=grant["active_date"],
                inactive_date=grant["inactive_date"])


def prepare(database, user_id, contract_path, output_file, now=None, *,
            include_taken_king=False, projection_path=None):
    now = int(time.time()) if now is None else now
    grant = qualified_grant(database, user_id, now)
    contract_bytes = Path(contract_path).read_bytes()
    contract = json.loads(contract_bytes)
    offer = purchase_definition(contract)
    document = dict(version=1, title_id=grant["title_id"],
        entitlements=[configuration_entry(grant, offer)],
        provenance=dict(source="authenticated private-provider operator grant",
                        provider_user_id=user_id, operator_grant_audit_id=grant["operator_grant_audit_id"],
                        product_id=PRODUCT_ID,
                        native_contract_sha256=hashlib.sha256(contract_bytes).hexdigest(),
                        purchase_symbol=offer["symbol"], public_purchase_key=offer["offer_key"],
                        representation="zero-padded big-endian public purchase identifier; not a retail protected key"))
    prerequisite = None
    if include_taken_king:
        if projection_path is None:
            raise ValueError("the independent prerequisite projection contract is required")
        ttk_grant = qualified_grant(database, user_id, now, TAKEN_KING_LABEL)
        projection_bytes = Path(projection_path).read_bytes()
        ttk_offer = taken_king_definition(json.loads(projection_bytes))
        document["entitlements"].append(configuration_entry(ttk_grant, ttk_offer))
        prerequisite = dict(grant=ttk_grant, product_id=TAKEN_KING_PRODUCT_ID,
                            product_source="https://store.playstation.com/en-us/product/" + TAKEN_KING_PRODUCT_ID + "/",
                            native_purchase=ttk_offer,
                            source_contract_sha256=hashlib.sha256(projection_bytes).hexdigest())
        document["provenance"]["prerequisite"] = prerequisite
    output_file = Path(output_file)
    if output_file.exists() or output_file.is_symlink():
        raise ValueError("the copied profile's local entitlement file must be new")
    encoded = (json.dumps(document, indent=2) + "\n").encode()
    output_file.parent.mkdir(parents=True, exist_ok=True)
    with output_file.open("xb") as stream:
        stream.write(encoded)
    output_file.chmod(0o600)
    report = dict(format_version=1, fixture="provider-backed local AppContent configuration",
                grant=grant, native_contract_sha256=hashlib.sha256(contract_bytes).hexdigest(),
                native_purchase=offer, sdk_status=0,
                buffer_representation="16 bytes, zero-padded big-endian uint32 purchase identifier",
                retail_protected_key_recovered=False, license_or_rif_created=False,
                game_server_cache_written=False, payload_created=False,
                config_size=len(encoded), config_sha256=hashlib.sha256(encoded).hexdigest(),
                profile_opt_in="UserDir/local_entitlements.json in the copied test profile only")
    if prerequisite is not None:
        report["prerequisite"] = prerequisite
        report["entitlement_count"] = 2
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--provider-db", type=Path, required=True)
    parser.add_argument("--user-id", type=int, required=True)
    parser.add_argument("--native-contract", type=Path, required=True)
    parser.add_argument("--output-file", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--include-taken-king", action="store_true")
    parser.add_argument("--offer-projection-contract", type=Path)
    args = parser.parse_args()
    if args.report.exists():
        parser.error("the report path must be new")
    report = prepare(args.provider_db, args.user_id, args.native_contract, args.output_file,
                     include_taken_king=args.include_taken_king,
                     projection_path=args.offer_projection_contract)
    args.report.write_text(json.dumps(report, indent=2) + "\n")
    print("Prepared audited provider-backed AppContent snapshot; no RIF, payload or cache write")


if __name__ == "__main__":
    main()
