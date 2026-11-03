#!/usr/bin/env python3
"""Classify every declaration in the bounded identity source review scope."""

import collections
import hashlib
import json
from pathlib import Path


OUTPUT = Path(__file__).parent
ROOT = OUTPUT.parents[2]
inventory_path = OUTPUT / "inventory.json"
inventory = json.loads(inventory_path.read_text())
declarations = [json.loads(line) for line in (OUTPUT / "ast-scope.jsonl").read_text().splitlines()]
candidate_path = OUTPUT.parent / "inventory/identity-candidates.jsonl"
candidates = [json.loads(line) for line in candidate_path.read_text().splitlines()]
tail_path = OUTPUT.parent / "inventory/identity-tail-review.jsonl"
tail_assignments = [json.loads(line) for line in tail_path.read_text().splitlines()]
by_id = {row["id"]: row for row in declarations}
by_id.update({row["id"]: row for row in candidates})
incoming_path = OUTPUT.parent / "inventory/remaining-identity-review.jsonl"
incoming = [json.loads(line) for line in incoming_path.read_text().splitlines()] if incoming_path.exists() else []
for row in incoming:
    declaration = row["declaration"]
    by_id[declaration["id"]] = declaration
for row in map(json.loads, (OUTPUT / "ast-tail-scope.jsonl").read_text().splitlines()):
    by_id[row["id"]] = row
declarations = sorted(by_id.values(), key=lambda row: (row["location"]["file"], row["location"]["line"], row["id"]))
(OUTPUT / "ast-scope.jsonl").write_text("".join(json.dumps(row) + "\n" for row in declarations))
semantic_rows = {row["id"]: row for row in inventory["rows"]}


def semantic(name):
    return "identity." + name


field_map = {}


def fields(path, owner, mapping):
    for name, target in mapping.items():
        field_map[(path, owner, name)] = semantic(target)


fields("internal/bapwire/appearance.go", "Appearance", {
    name: "appearance." + name for name in (
        "Face", "HairIndex", "FeatureIndex", "DecalIndex", "SkinColor", "LipColor", "EyeColor",
        "DecalColor", "Personality", "HelmetMode",
    )
})
for array in ("HairColor", "FeatureColor"):
    field_map[("internal/bapwire/appearance.go", "Appearance", array)] = [
        semantic("appearance." + array + "[" + str(index) + "]") for index in range(3)
    ]
fields("v2/internal/db/store.go", "Account", {
    "ID": "key.account", "DisplayName": "name.account", "ParentKeyHex": "key.account",
    "SelectedCharacterID": "selection",
})
fields("v2/internal/db/store.go", "Character", {
    "ID": "key.character", "AccountID": "key.account", "RuntimeKeyHex": "key.character",
    "Class": "class", "Race": "race", "Gender": "gender", "Level": "level", "Light": "light", "Power": "power",
})
fields("v2/internal/db/store.go", "CreateCharacterInput", {
    "AccountID": "key.account", "Class": "class", "Race": "race", "Gender": "gender",
})
fields("v2/internal/bap/generated.go", "CreateCharacterRequest", {
    "Class": "class", "Race": "race", "Gender": "gender", "RawBody": "create.identity",
})
fields("v2/internal/identity/client.go", "RPCNLink", {"OnlineID": "name.account"})
fields("v2/internal/identity/client.go", "Character", {"Level": "level"})
fields("v2/internal/identity/client.go", "CharacterBase", {
    "RaceHash": "import.racehash", "MembershipID": "key.account", "CharacterID": "key.character",
    "ClassType": "import.class", "GenderType": "import.gender", "PowerLevel": "light",
})
fields("internal/bapwire/resource_lifecycle.go", "AccountCharacterLinks", {
    "AccountKey": "key.account", "SelectedCharacter": "selection",
})
fields("internal/bapwire/resource_lifecycle.go", "CharacterDisplay", {
    "LevelFraction": "display.fraction", "GrimoireScore": "display.grimoire",
})
fields("internal/bapwire/resource_lifecycle.go", "CharacterLevelDisplay", {"Level": "level", "Light": "light"})
fields("internal/bapwire/resource_lifecycle.go", "CompactCharacterActivity", {
    "CharacterKey": "key.character", "Class": "public.class",
})
fields("internal/bapwire/generated_profile.go", "GeneratedProfileResponse", {"AccountKey": "key.account"})
fields("v2/internal/bap/resource_state.go", "AccountInvestmentState", {
    "Key": "key.account", "CharacterKeys": "roster.membership", "CharacterCapacity": "roster.capacity",
    "SelectedCharacter": "selection",
})
fields("v2/internal/bap/player_sensor_state.go", "PlayerSensorState", {
    "Level": "sensor.level", "CharacterKey": "key.character",
})
fields("v2/internal/db/account_identity.go", "repairAccountIdentitiesTx.identity", {
    "id": "key.account", "original": "key.account", "key": "key.account",
})
fields("v2/internal/bap/server.go", "Session", {
    "localOnlineName": "name.account", "authenticatedAccountID": "key.account",
    "createdCharacterID": "key.character", "characterResourceKeys": "key.character",
})
fields("v2/internal/bap/server.go", "Server", {"LocalAccountBindings": "key.account"})
fields("internal/bapwire/generated.go", "SelectCharacterRequest", {"CharacterKey": "selection"})
fields("v2/internal/bap/selected_account_join.go", "SelectedAccountJoinIdentity", {
    "AccountKey": "key.account", "CharacterKey": "key.character",
})
fields("v2/internal/bap/selected_account_core.go", "selectedAccountCore", {"PlayerCharacterKey": "key.character"})
fields("v2/internal/bap/mission_progression_baseline.go", "missionWorldLevelKey", {
    "parent": "key.account", "character": "key.character",
})

enum_map = {row["symbol"].split(".")[-1]: row["id"] for row in inventory["rows"] if row["kind"] == "enum_value"}
for row in inventory["rows"]:
    for historical in row.get("historical_symbols", []):
        enum_map[historical.split(".")[-1]] = row["id"]
operation_map = {row["symbol"]: row["id"] for row in inventory["rows"] if row["kind"] == "protocol_operation"}
container_targets = {
    ("v2/internal/db/store.go", "", "MaxCharactersPerAccount"): [semantic("roster.capacity")],
    ("v2/internal/db/store.go", "CreatedCharacter", "Character"): [semantic("operation.CreateCharacter")],
    ("v2/internal/db/store.go", "CreatedCharacter", "Items"): [semantic("operation.CreateCharacter")],
    ("v2/internal/bap/mission_progression_baseline.go", "", "missionWorldLevelKey"): [semantic("level")],
    ("v2/internal/db/store.go", "Character", "AppearanceJSON"): [semantic("appearance." + leaf) for leaf in (
        "Face", "HairIndex", "FeatureIndex", "DecalIndex", "SkinColor", "LipColor", "EyeColor",
        "HairColor[0]", "HairColor[1]", "HairColor[2]", "FeatureColor[0]", "FeatureColor[1]", "FeatureColor[2]",
        "DecalColor", "Personality", "HelmetMode")],
    ("v2/internal/bap/resource_state.go", "CharacterInvestmentState", "Appearance"): [row["id"] for row in inventory["rows"] if row["id"].startswith("identity.appearance.")],
    ("v2/internal/identity/client.go", "CharacterBase", "Customization"): [row["id"] for row in inventory["rows"] if row["id"].startswith("identity.appearance.")],
    ("internal/bapwire/resource_lifecycle.go", "CharacterLevelDisplay", "Display"): [semantic("display.fraction"), semantic("display.grimoire")],
    ("internal/bapwire/resource_lifecycle.go", "CompactCharacterActivity", "Display"): [semantic("level"), semantic("light"), semantic("display.fraction"), semantic("display.grimoire")],
}


def classify(declaration):
    path = declaration["location"]["file"]
    owner, name = declaration["owner"], declaration["name"]
    key = (path, owner, name)
    if path == "v2/internal/bap/activity_availability.go":
        return "cross_owner", "presentation", "Source-reviewed Director P05 availability alias: Flag -> RuntimeUnlockFlag.ID; now >= From changes Status1 to2. Presentation accepted exact handoff; no fresh schedule proof claimed", []
    if key == ("v2/internal/bap/packets.go", "IdentityLookupStatus", "ParentKeys"):
        return "connection_identity_metadata", "identity", "Structural account lookup keys; numeric identity has no independent visual meaning. Visible selected-account child fields are separate; no native response-to-avatar join claimed", []
    if key == ("v2/internal/bap/generated.go", "", "GeneratedTokenSettingsWrite"):
        return "owned_operation", "identity/presentation", "Thin C02bd settings selector. Helmet preference operation is joined to original native settings receipt; other settings retain presentation consumer witnesses", [semantic("appearance.HelmetMode")]
    if key in field_map:
        targets = field_map[key]
        if not isinstance(targets, list):
            targets = [targets]
        return "owned_semantic", "identity", "Named identity/display leaf or its source representation; path witness remains pending", targets
    if path == "v2/internal/investment/character.go" and name in enum_map:
        return "owned_semantic", "identity", "Named enum value inventoried individually", [enum_map[name]]
    if path in ("internal/bapwire/generated.go", "v2/internal/bap/generated.go") and name in operation_map:
        return "owned_operation", "identity", "Named native character-menu operation; per-path dynamic witness required", [operation_map[name]]
    if key in container_targets:
        return "owned_container", "identity", "Container has no additional scalar semantics; all represented leaves retain separate path witnesses", container_targets[key]
    if declaration["kind"] in ("type_definition", "type_alias"):
        return "structural_type", "global", "Type/container declaration; named fields/enum constants separately classified, no additional scalar claim", []
    if name.startswith("Unknown") or name.startswith("unknown"):
        return "unknown_no_semantic_claim", "global", "Native-offset/unknown name explicitly makes no gameplay meaning claim; do not guess semantics from value", []
    if path.startswith("internal/signon/") or path.startswith("internal/peerprofile/"):
        return "cross_owner", "infrastructure", "SignOn/network session/build/transport metadata; no character-appearance selector", []
    if path == "internal/bapwire/resource_lifecycle.go":
        if name == "Emblem":
            return "cross_owner", "equipment", "Equipped emblem identity; presentation owns its menu placement", []
        return "cross_owner", "presentation", "Activity/join/roster/clan/social-name policy field; identity links explicit keys and display leaves above", []
    if path == "internal/worldwire/connection.go":
        return "cross_owner", "presentation/infrastructure", "Joining peer/player identity or transport handshake; native name layout and joining-player ID remain separately qualified", []
    if path == "internal/bapwire/generated_profile.go":
        return "cross_owner", "global progression/protocol", "Generated summary status/sequence/unlock table fields; AccountKey binding mapped above", []
    if path == "v2/internal/investment/character.go":
        if name.startswith("Membership"):
            return "api_only", "infrastructure", "Public API platform enumeration, no native PS3 appearance selector", []
        return "cross_owner", "equipment", "Item bucket/type/tier/state/stat/eligibility constant; playable identities and helmet constants mapped above", []
    if path == "v2/internal/investment/customization.go":
        return "content_catalog_structure", "identity/equipment", "All individual index/hash values retained in content-selector-index.jsonl; maps are lookup containers", []
    if path == "internal/bapwire/appearance.go":
        return "codec_structure", "identity", "Fixed234-bit length/30-byte container or transport padding, not an additional visual selector", []
    if path in ("v2/internal/db/appearance.go", "v2/internal/db/appearance_view.go"):
        return "storage_or_export_container", "identity", "Local anonymous JSON provenance/export fields; leaves are represented by appearance and Grimoire rows", []
    if path == "v2/internal/db/store.go":
        if owner in ("Account", "Character", "CreateCharacterInput"):
            return "storage_or_auth_metadata", "identity/infrastructure", "Timestamp, opaque bearer, progression or appearance JSON container; represented visible leaves are explicit above", []
        if owner in ("ActivitySession", "ActivitySessionInput", "DebugEvent"):
            return "cross_owner", "global runtime/protocol", "Session/debug transport and persistence metadata, not character appearance", []
        return "cross_owner", "equipment", "Item/grant/reference/equip persistence field or starter item template", []
    if path == "v2/internal/identity/client.go":
        if owner in ("Item", "TalentNode", "ItemObjective", "Progression", "Bucket", "Inventory", "Currency", "Dye") or owner.startswith("CharacterBase.PeerView"):
            return "cross_owner", "equipment", "Imported inventory/talent/stat/dye/progression field", []
        return "provider_or_auth_provenance", "infrastructure/identity", "Provider snapshot/auth/source metadata or imported RaceType unused by materialization; no extra visible selector", []
    if path == "v2/internal/bap/resource_state.go":
        if name in ("Items", "References", "NextItemOrder", "Talents"):
            return "cross_owner", "equipment", "Owned inventory/talent/reference container", []
        return "cross_owner", "global progression/presentation", "Investment history/progression/native arrays or participation initialization; no extra identity scalar", []
    if path == "v2/internal/bap/resource_lifecycle.go":
        return "cross_owner", "presentation", "Current activity and joinability session fields", []
    if path == "v2/internal/bap/player_sensor_state.go":
        if name == "Team":
            return "cross_owner", "presentation", "Player team display/grouping semantic", []
        return "cross_owner", "actors/global runtime", "Player lifecycle/core/content/reset/authority bookkeeping; Level and CharacterKey separately mapped", []
    if path == "v2/internal/bap/generated.go":
        return "cross_owner", "equipment/global protocol", "Generated operation tokens, reward/equip/vault request fields or framing metadata; creation leaves mapped", []
    if path == "internal/bapwire/generated.go":
        if owner in ("ChangeCharacterRequest", "SelectCharacterRequest"):
            return "opaque_request_tail", "identity", "Opaque trailing byte: native flow validates zero; no named gameplay semantics to infer", []
        return "cross_owner", "equipment", "Equip/vault operation or request field; character select/change operation and key mapped explicitly", []
    if path == "v2/internal/bap/character_change.go":
        return "codec_structure", "identity", "Local schema token triplet maps P0/P2/P4 cache invalidation; operation.ChangeCharacter owns native witness", [semantic("operation.ChangeCharacter")]
    if path == "v2/internal/bap/character_progressions.go":
        return "cross_owner", "equipment/global progression", "Initial XP/reputation slot vector; identity display fraction/rank reads its character-level slot", []
    if path == "v2/internal/bap/selected_account_join.go":
        return "connection_identity_metadata", "infrastructure/identity", "Connection/hardware IDs, client instance tag, correlation and bearer bind admission, not a character appearance value; account/character keys mapped", []
    if path.startswith("v2/internal/bap/selected_account_"):
        if path.endswith(("_envelope.go", "_heartbeat.go", "_telemetry.go")):
            return "runtime_or_transport_bookkeeping", "infrastructure", "Selected-account framing, optional telemetry schema, epoch/sequence or high-water report; no named visible identity selector", []
        if path.endswith("_refresh.go"):
            return "cross_owner", "environment", "Actual loaded map index and membership-revision report; not a replication epoch or character field", []
        return "runtime_publication_lifecycle", "global runtime/actors/presentation", "Admitted stream/core ownership, authoritative world publication, cache/receipt, scene and departure lifetime; not an additional player customization field", []
    if path == "v2/internal/bap/packets.go":
        return "cross_owner", "global protocol/presentation", "Packet ID/status/transport/session/director structure; explicit identity-key leaf mapped; social peer names owned by presentation", []
    if path == "v2/internal/bap/settings.go":
        return "codec_structure", "identity/presentation", "Account preference schema handle; helmet leaf already explicitly inventoried; other settings require named consumer review", []
    if path == "v2/internal/destinyapi/projection.go":
        return "cross_owner", "equipment", "Public inventory bucket/hash/item container; character fields are anonymous map keys separately traced in semantic rows", []
    if path == "v2/internal/bap/server.go":
        if any(fragment in name.lower() for fragment in ("tower", "fireteam", "publicpeer", "peername", "join", "participation", "director")):
            return "cross_owner", "presentation/infrastructure", "Shared/social peer or session lifecycle state; actual visible fields belong to corresponding typed codecs", []
        if any(fragment in name.lower() for fragment in ("guardian", "restoration", "bubble", "activity", "sensor")):
            return "cross_owner", "actors/global runtime", "Activity/player lifecycle and dispatch bookkeeping, not an additional appearance selector", []
        return "runtime_or_transport_bookkeeping", "infrastructure/global", "Synchronization, counters, transport, authentication, debug staging or publication cache; named identity bindings mapped above", []
    raise ValueError((path, owner, name))


classified = []
for declaration in declarations:
    disposition, owner, reason, targets = classify(declaration)
    for target in targets:
        assert target in semantic_rows, target
        semantic_rows[target].setdefault("ast_ids", []).append(declaration["id"])
    classified.append({
        "ast_id": declaration["id"], "location": declaration["location"],
        "symbol": declaration["owner"] + "." + declaration["name"] if declaration["owner"] else declaration["name"],
        "kind": declaration["kind"], "type": declaration.get("type"),
        "disposition": disposition, "review_owner": owner, "reason": reason,
        "semantic_ids": targets, "dynamic_status": "pending_path_witness" if targets else "not_a_fresh_visual_claim",
    })

# Per-encoding witnesses: a single DB edit never qualifies all aliases.
for row in inventory["rows"]:
    key = row["id"]
    if key.startswith("identity.appearance.") or key in ("identity.class", "identity.race", "identity.gender"):
        paths = ["native-create-C01f5", "database-reopen", "generated-roster-C00ce", "selected-investment-P4", "gameplay-world-P0", "cold-character-preview"]
        if key.startswith("identity.appearance."):
            paths.append("installed-roster-P3-update")
        if key in ("identity.class", "identity.race", "identity.gender"):
            paths.append("provider-import")
        if key == "identity.class":
            paths.append("public-compact-class-P2")
        if key == "identity.appearance.HelmetMode":
            paths.extend(["native-settings-C02bd", "installed-P4-sparse-update", "installed-P0-sparse-update", "first-login-before-selection", "new-character-inherits-preference"])
    elif key.startswith("identity.enum."):
        paths = ["each-supported-value-own-visible-witness"]
        if key == "identity.enum.ClassAny":
            paths = ["equipment-any-eligibility-Titan", "equipment-any-eligibility-Hunter", "equipment-any-eligibility-Warlock", "invalid-character-context-rejection-only"]
    elif key.startswith("identity.operation."):
        paths = ["actual-native-menu-request", "exact-generated-response", "persisted-ownership", "cold-reload"]
    elif key in ("identity.level", "identity.light"):
        paths = ["generated-roster", "selected-display", "world-build", "public-compact-display", "public-API-projection", "earned-change-publication"]
    else:
        paths = ["exact-source-or-wire-path-named-by-row"]
    row["path_witnesses"] = [{"id": key + ".path." + path, "path": path, "status": "not_run"} for path in paths]
    if row.get("dynamic_status") == "qualified_native_roster_geometry_A_B_A":
        for witness in row["path_witnesses"]:
            if witness["path"] in ("generated-roster-C00ce", "native-settings-C02bd", "each-supported-value-own-visible-witness"):
                witness["status"] = "qualified_roster_geometry_or_native_option_UI"
                witness["evidence"] = "helmet-mode/receipt.json"
            elif witness["path"] in ("selected-investment-P4", "gameplay-world-P0", "installed-P4-sparse-update", "installed-P0-sparse-update"):
                witness["status"] = "original_wire_publication_observed_native_geometry_consumer_unqualified"
                witness["evidence"] = "helmet-mode/receipt.json"
    elif row.get("dynamic_status") == "observed_native_roster_correspondence":
        for witness in row["path_witnesses"]:
            witness["status"] = "observational_roster_value_correspondence"
            witness["evidence"] = row["accepted_evidence"]
    if row.get("coordinator_status") == "verified-causal":
        for witness in row["path_witnesses"]:
            if key == "identity.display.effective_rank" and witness["path"] == "world-build":
                witness["status"] = "qualified_fullP0_difficulty_descriptor_A_B_A"
                witness["evidence"] = "effective-rank-case-receipt.json"
            elif key in ("identity.level", "identity.light") and witness["path"] == "generated-roster":
                witness["status"] = "qualified_stored_scalar_to_native_P3_label_A_B_A"
                witness["evidence"] = row["case_evidence"]
            elif key == "identity.display.grimoire":
                witness["status"] = "qualified_typed_score_to_native_Grimoire_tooltip_with_simultaneous_selected_world_publication"
                witness["evidence"] = row["case_evidence"]
            elif key.startswith("identity.appearance.") and witness["path"] == "installed-roster-P3-update" and key != "identity.appearance.HelmetMode":
                witness["status"] = "qualified_fullP3_roster_leaf_consumer"
                witness["evidence"] = row["coordinator_review"]
            elif key.startswith("identity.appearance.") and witness["path"] == "generated-roster-C00ce" and key != "identity.appearance.HelmetMode":
                witness["status"] = "baseline_original_fullP3_card_observed_treatment_via_same_card_resource_consumer"
                witness["evidence"] = row["coordinator_review"]
            elif key in ("identity.appearance.HelmetMode", "identity.enum.HelmetHideInSocial", "identity.enum.HelmetAlwaysOn") and witness["path"] in ("generated-roster-C00ce", "native-settings-C02bd", "each-supported-value-own-visible-witness"):
                witness["status"] = "qualified_roster_geometry_or_native_option_UI"
                witness["evidence"] = "helmet-mode/receipt.json"
    elif row.get("coordinator_status") == "verified-observational":
        for witness in row["path_witnesses"]:
            if witness["path"] == "each-supported-value-own-visible-witness":
                witness["status"] = "qualified_named_value_observational_correspondence"
                witness["evidence"] = row["coordinator_review"]
            elif key == "identity.enum.ClassAny" and witness["path"].startswith("equipment-any-eligibility-"):
                witness["status"] = "qualified_installed_item_native_equip_observation"
                witness["evidence"] = "class-any-cross-class-index.json"
            elif key == "identity.enum.ClassAny" and witness["path"] == "invalid-character-context-rejection-only":
                witness["status"] = "unsupported_context_not_required_for_item_eligibility_meaning"
            elif key in ("identity.class", "identity.race", "identity.gender"):
                if witness["path"] in ("native-create-C01f5", "database-reopen", "generated-roster-C00ce"):
                    witness["status"] = "reviewed_request_stored_field_to_named_roster_code_association"
                    witness["evidence"] = "identity-code-forwarding-proof.json"
                elif witness["path"] in ("selected-investment-P4", "gameplay-world-P0"):
                    witness["status"] = "original_same_encoding_publication_observed_distinct_body_consumer_unqualified"
                    witness["evidence"] = "identity-code-forwarding-proof.json"
            elif key == "identity.create.identity":
                witness["status"] = "reviewed_original_create_request_to_stored_and_roster_identity_association"
                witness["evidence"] = "identity-code-forwarding-proof.json"
            elif key == "identity.power":
                witness["status"] = "qualified_roster_negative_only_with_positive_Light_control"
                witness["evidence"] = "power-roster/receipt.json"
    if "ast_ids" in row:
        row["ast_ids"] = sorted(set(row["ast_ids"]))

counts = collections.Counter(row["disposition"] for row in classified)
reviewed_files = sorted({row["location"]["file"] for row in declarations})
for path in reviewed_files:
    inventory["source_sha256"][path] = hashlib.sha256((ROOT / path).read_bytes()).hexdigest()
receipt = {
    "global_ast_source": "a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/inventory/go-symbols.jsonl",
    "global_ast_scope": "All2022Go files;8599 production and6591 test declarations,15190 total; tests separate",
    "bounded_scope": "Full reviewed model/codec declarations plus every coordinator candidate, tail assignment and select/change handoff",
    "reviewed_source_files": len(reviewed_files),
    "bounded_declarations": len(classified),
    "every_declaration_classified": len(classified) == len(declarations),
    "counts": dict(counts),
    "unclassified": 0,
    "coordinator_candidates": len(candidates),
    "coordinator_candidates_classified": sum(row["id"] in by_id for row in candidates),
    "coordinator_candidate_sha256": hashlib.sha256(candidate_path.read_bytes()).hexdigest(),
    "coordinator_tail_assigned": len(tail_assignments),
    "coordinator_tail_classified": sum(row["id"] in by_id for row in tail_assignments),
    "coordinator_tail_sha256": hashlib.sha256(tail_path.read_bytes()).hexdigest(),
    "semantic_rows": len(inventory["rows"]),
    "semantic_rows_with_ast_bindings": sum(bool(row.get("ast_ids")) for row in inventory["rows"]),
    "function_derived_rows_without_ast_declaration": [row["id"] for row in inventory["rows"] if not row.get("ast_ids")],
    "path_witnesses": sum(len(row["path_witnesses"]) for row in inventory["rows"]),
    "scope_sha256": hashlib.sha256((OUTPUT / "ast-scope.jsonl").read_bytes()).hexdigest(),
    "native_trials": "See case receipts; this source reconciliation is not a visual trial count",
    "incoming_review_assigned": len(incoming),
    "incoming_review_classified": sum(row["declaration"]["id"] in by_id for row in incoming),
    "exclusion_rule": "Unknowns and structural types are explicitly retained, not implicitly verified; cross-owner fields need their owner's roster",
}
inventory["ast_reconciliation"] = receipt
inventory_path.write_text(json.dumps(inventory, indent=2) + "\n")
(OUTPUT / "ast-reconciliation.jsonl").write_text("".join(json.dumps(row) + "\n" for row in classified))
(OUTPUT / "ast-reconciliation-summary.json").write_text(json.dumps(receipt, indent=2) + "\n")
transfers = collections.defaultdict(list)
for row in classified:
    if row["disposition"] == "cross_owner":
        transfers[row["review_owner"]].append({"ast_id": row["ast_id"], "symbol": row["symbol"], "location": row["location"], "reason": row["reason"]})
(OUTPUT / "owner-transfers.json").write_text(json.dumps(dict(transfers), indent=2) + "\n")
print(json.dumps(receipt, indent=2))
