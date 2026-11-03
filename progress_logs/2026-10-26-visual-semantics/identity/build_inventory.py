#!/usr/bin/env python3
"""Build this review's identity field roster without compiling the server."""

import hashlib
import json
import subprocess
from pathlib import Path


OUTPUT = Path(__file__).parent
ROOT = OUTPUT.parents[2]
ROWS = []
SOURCES = set()


def source(path, text):
    SOURCES.add(path)
    lines = (ROOT / path).read_text().splitlines()
    line = next(i for i, value in enumerate(lines, 1) if text in value)
    return {"file": path, "line": line, "match": text}


def add(key, symbol, value_type, meaning, locations, treatment, visible, **extra):
    ROWS.append({
        "id": "identity." + key,
        "kind": "field",
        "symbol": symbol,
        "type": value_type,
        "claimed_meaning": meaning,
        "source_locations": [source(*location) for location in locations],
        "aliases": [],
        "dynamic_status": "pending_qualified_native_witness",
        "experiment": {
            "control": "Qualified baseline with fixed key, gear, camera, scene, and lighting",
            "treatment": treatment,
            "reverted_control": "Restore the exact baseline and demonstrate original visible state",
            "visible_acceptance": visible,
            "required_evidence": [
                "Before/treatment/reverted screenshots or short bounded video",
                "Exact server source/binary hashes and isolated fixture mutation",
                "DB state and outgoing packet field bits joined to this character",
                "Liveness from bounded input response and continuing native traffic",
            ],
        },
        "limits": "An unchanged screenshot is inconclusive without qualified field sensitivity.",
        **extra,
    })


CHAR = "v2/internal/investment/character.go"
DB = "v2/internal/db/store.go"
GEN = "v2/internal/bap/generated.go"
APPEARANCE = "internal/bapwire/appearance.go"
LIFECYCLE = "internal/bapwire/resource_lifecycle.go"
PROJECTION = "v2/internal/destinyapi/projection.go"
STATE = "v2/internal/bap/resource_state.go"

identity_groups = [
    ("Class", [("ClassTitan", 0, "titan", 3655393761), ("ClassHunter", 1, "hunter", 671679327),
               ("ClassWarlock", 2, "warlock", 2271682572), ("ClassAny", 3, "any", 0)]),
    ("Race", [("RaceHuman", 0, "human", 3887404748), ("RaceAwoken", 1, "awoken", 2803282938),
              ("RaceExo", 2, "exo", 898834093)]),
    ("Gender", [("GenderMasculine", 0, "masculine", 3111576190),
                ("GenderFeminine", 1, "feminine", 2204441813)]),
]
for group, values in identity_groups:
    add(group.lower(), "db.Character." + group, "string / native biased u8",
        "Playable " + group.lower() + " identity, separate from the other two identity bytes",
        [(DB, group + " "), (GEN, "type CreateCharacterRequest"),
         ("v2/internal/bap/appearance.go", "func characterIdentity"),
         (PROJECTION, '"' + group.lower() + 'Type"')],
        "Every valid " + group.lower() + " code, independently restored between cases",
        "Roster label and native body/preview match the selected identity; selected/world identity bytes agree",
        aliases=["bap.CreateCharacterRequest." + group, "destinyapi.characterBase." + group.lower() + "Type"],
        scenarios=["creation", "roster", "orbit-preview", "world"],
        source_evidence=["notes/character-roster.md", "progress_logs/2026-09-14-character-creation.md",
                         "captures/rpcs3/analysis/20260911-db-roster/three-character-evidence.json"],
        limits="Do not infer native ordinal from a public hash name. Class changes need compatible gear and disclosed fixture changes.")
    for symbol, value, name, public_hash in values:
        playable = symbol != "ClassAny"
        add("enum." + symbol, "investment." + symbol, group + " uint8",
            name + " identity" if playable else "Any-class item eligibility; not a playable character",
            [(CHAR, "\t" + symbol)],
            "Decoded value " + str(value) + " / " + name,
            "Native label/body matches " + name if playable else "Installed ClassAny definition item permits actual native equip in Titan, Hunter and Warlock contexts",
            kind="enum_value", value={"decoded": value, "string": name, "public_hash": public_hash},
            scenarios=["creation", "roster", "orbit-preview"] if playable else ["installed-item-eligibility"],
            limits="ClassAny eligibility belongs to equipment. Native creation rejection is an unsupported-value control, not a visible character pass."
            if not playable else "Each enum value requires its own observation; previous combined screenshots are historical evidence only.")

representations = [
    ("create.identity", "bap.CreateCharacterRequest.{Race,Gender,Class}", GEN, "type CreateCharacterRequest",
     "three strings / presence+biased u8", "C01f5 prefix order race,gender,class at bits0,9,18; appearance begins27"),
    ("public.class", "bapwire.CompactCharacterActivity.Class", LIFECYCLE, "Class         *int8",
     "*int8", "Public compact activity class uses playable ordinal"),
    ("import.class", "identity.CharacterBase.ClassType", "v2/internal/identity/client.go", "ClassType     int",
     "int", "Imported public classType materializes native playable class"),
    ("import.racehash", "identity.CharacterBase.RaceHash", "v2/internal/identity/client.go", "RaceHash      uint32",
     "uint32 hash", "Import resolves race by RaceHash; RaceType is retained provenance but not used for import"),
    ("import.gender", "identity.CharacterBase.GenderType", "v2/internal/identity/client.go", "GenderType    int",
     "int", "Provider gender1 maps feminine; other values currently normalize masculine"),
]
for key, symbol, path, needle, value_type, meaning in representations:
    add(key, symbol, value_type, meaning, [(path, needle)],
        "Exercise this actual ingress or publication path with all supported values",
        "Expected identity after cold load; exact input and outgoing identity join the selected character",
        aliases=["identity.class", "identity.race", "identity.gender"],
        limits="Representation remains separately pending if another alias is observed. RaceHash0 fallback is human; unknown nonzero hash is rejected.")

appearance_fields = [
    ("Face", "int16", 16, "Face/head asset selector", None),
    ("HairIndex", "int8", 8, "Hair style or Exo head-attachment index", None),
    ("FeatureIndex", "int8", 8, "Public featureIndex value; native visual role unresolved", None),
    ("DecalIndex", "int8", 8, "Facial decal/marking index", None),
    ("SkinColor", "int16", 16, "Skin palette selector", None),
    ("LipColor", "int16", 16, "Lip palette selector", None),
    ("EyeColor", "int16", 16, "Eye palette selector", None),
]
for name in ("HairColor", "FeatureColor"):
    for channel in range(3):
        appearance_fields.append((name, "int16", 16, name + " palette channel " + str(channel), channel))
appearance_fields.extend([
    ("DecalColor", "int16", 16, "Decal palette selector", None),
    ("Personality", "uint32", 32, "Public personality customization value; native pose/behavior role unresolved", None),
    ("HelmetMode", "uint8", 2, "Helmet display mode shared with account settings", None),
])
offset = 0
for name, value_type, width, meaning, channel in appearance_fields:
    leaf = name + ("[" + str(channel) + "]" if channel is not None else "")
    treatment = "Two valid UI-generated race/gender-compatible selectors plus separate -1 unset case"
    visible = "Only the named visible face/hair/feature/decal/palette region changes and then restores"
    limits = "Asset/palette selector, not RGB; validity depends on race/gender and selected style. Signed endpoints are codec controls, not valid assets."
    if name in ("HairColor", "FeatureColor") and channel > 0:
        limits += " Public export supplies only channel0; material region for this additional native channel remains unproven."
    if name == "FeatureColor":
        meaning = "Public featureColor selector channel0; native visual role unresolved" if channel == 0 else "Additional native feature-color selector channel " + str(channel) + "; material region unresolved"
        limits += " Native creator Head Feature/Head Feature Color instead used HairIndex/HairColor[0]; the public Feature spelling is retained without assigning that visible control."
    if name == "Personality":
        treatment = "Two legitimate native personality hashes, after identifying a qualified consumer"
        visible = "Qualified idle/creation/preview pose or behavior follows only the personality field"
        limits = "Empty definition0x811c9dc5 is not a named personality. No consumer or sensitive scene currently qualified."
    if name == "HelmetMode":
        treatment = "Supported values1 and2; raw0/3 isolated unsupported diagnostics"
        visible = "Actual equipped helmet visibility matches mode in both social and combat contexts"
        limits = "Mode0/3 round-trip through codec but settings rejects them. Unrendered model/unequipped helmet is not sensitive."
    aliases = ["db.Character.AppearanceJSON.schema_8080181a_hex", "CharacterInvestmentState.Appearance",
               "WorldCharacterState.Investment.Appearance"]
    public_name = "wearHelmet" if name == "HelmetMode" else name[0].lower() + name[1:]
    if channel is None or channel == 0:
        aliases.append("destinyapi.characterBase.customization." + public_name)
    add("appearance." + leaf, "bapwire.Appearance." + leaf, value_type, meaning,
        [(APPEARANCE, "\t" + name + " "), ("v2/internal/db/import_appearance.go", "func importAppearance"),
         ("v2/internal/db/appearance_view.go", "func CharacterCustomization")], treatment, visible,
        aliases=aliases,
        wire={"schema": "8080181a", "start_bit": offset, "width": width,
              "bias": 32768 if value_type == "int16" else 128 if value_type == "int8" else 0,
              "presence": "No leaf presence; enclosing appearance may be absent"},
        scenarios=["creation", "roster-preview", "orbit-preview", "social-third-person", "combat-third-person", "cold-login"],
        source_evidence=["internal/bapwire/appearance_test.go", "captures/rpcs3/analysis/20260914-character-creation/appearance-wire.json"],
        limits=limits + " Creation, roster, selected and world paths, sparse preservation and foreign-character isolation remain distinct gates.")
    offset += width
assert offset == 234

for symbol, value, meaning in [
    ("HelmetOffInNonCombat", 1, "Native UI option Off in Non-Combat Zones; roster preview shows the bare face"),
    ("HelmetAlwaysOn", 2, "Native UI option Always On; roster preview shows the equipped helmet"),
]:
    stable_name = "HelmetHideInSocial" if symbol == "HelmetOffInNonCombat" else symbol
    add("enum." + stable_name, "investment." + symbol, "uint8", meaning,
        [(CHAR, symbol), ("v2/internal/bap/settings.go", "func settingsHelmetMode"),
         ("v2/internal/db/helmet.go", "func appearanceWithHelmet")],
        "Select native setting " + str(value) + "; retain account.5.1.1.8 and appearance final2 bits",
        "Mode text and actual helmet presentation agree in orbit/social/combat and survive Change Character/cold login",
        kind="enum_value", value=value,
        aliases=["bapwire.Appearance.HelmetMode", "account_preferences.helmet_mode", "settings.1.1.8", "customization.wearHelmet"],
        scenarios=["settings", "orbit", "social", "combat", "cold-login"],
        source_evidence=["progress_logs/2026-09-15-server-state-audit.md"],
        limits="Paired social/combat witness and equipped helmet required. Initial settings before selected row must persist without initializing an unkeyed character.")
    if symbol == "HelmetOffInNonCombat":
        ROWS[-1]["historical_symbols"] = ["investment.HelmetHideInSocial"]

display_fields = [
    ("level", "db.Character.Level", "int", DB, "Level           int", "Integer character level, valid1..40",
     "1,2,17,39,40; rejected0/41; fixed Light/equipment", "Roster, character screen and public level agree; real XP rank crossing updates integer",
     ["CharacterLevelDisplay.Level", "identity.Character.Level", "characterLevel", "baseCharacterLevel"],
     "Do not alter XP and level together to prove integer field. Activity/equipment gates have separate owners."),
    ("light", "db.Character.Light", "int", DB, "Light           int", "Owned integer Light used on cards and world",
     "0,5,42,200,201,300,335 with fixed level;336 import-cap control", "Roster, character screen and public Light agree; outgoing stat0/float Light agree",
     ["CharacterLevelDisplay.Light", "identity.CharacterBase.PowerLevel", "characterBase.powerLevel", "STAT_LIGHT"],
     "Equipment mutations recompute Light. API also recomputes equipped Light, so direct DB mutation alone may not control every projection."),
    ("power", "db.Character.Power", "int", DB, "Power           int", "Persisted compatibility alias synchronized with Light; no distinct visible consumer found",
     "Change power only; then Light-only sensitivity control", "Report whether any qualified visible consumer follows power independently",
     ["characters.power"], "Current display serializers read Light, not Power. No visible result cannot establish the guessed meaning."),
    ("display.fraction", "bapwire.CharacterDisplay.LevelFraction", "*float32", LIFECYCLE, "LevelFraction *float32", "Fractional progress within character rank",
     "Hold Level2/XP3210 and worldbuild fixed; independently change world or selected cache .563414633→.25→.563414633 through ordinary character reload", "World-cache contrast changes native LEVEL and Orbit progress bars; selected-only contrast leaves these same widgets unchanged in this context",
     ["storedLevelFraction", "80801923.0", "selected.root17.display", "world.root4"], "World-cache bars are qualified; selected-only route has a scoped negative with positive world sensitivity. EarnedXP, rank crossing, other selected consumers and build fractional level remain distinct."),
    ("display.fractional_level", "bap.projectStoredWorldMetadata fractional", "float32", "v2/internal/bap/stored_metadata.go", "fractional := float32(c.Level)", "Integer level plus progress fraction at80801855.1",
     "17.0,17.25,17.75 with display fraction independently controlled", "Qualified native progression/requirement consumer follows fractional level",
     ["buildMissionProgressionWorldBody.fractionalLevel"], "No direct numeric UI assumed. Roster build fraction currently initializes to integer level."),
    ("display.effective_rank", "bap.characterEffectiveRank", "float32", "v2/internal/bap/character_effective_rank.go", "func characterEffectiveRank", "Separate effective rank reconstructed from level and Light",
     "Same level40/Light300: effective rank40 vs50 then restored; Light200/201 separately", "First Firewall difficulty descriptor changes Impossible to Hard and back with ordinary level/fraction/Light fixed; activity admission is a separate unqualified gate",
     ["80801855.2"], "50 hardware tuples fit max(fractionalLevel, Light/5 through200;20+Light/10 above200). Exact rounding/crossover consumer unqualified."),
    ("display.grimoire", "bapwire.CharacterDisplay.GrimoireScore", "*int32", LIFECYCLE, "GrimoireScore *int32", "Nonnegative stored Grimoire score",
     "0,10,1234; negative input normalizes0", "Visible character/public card score follows value and restores",
     ["CharacterGrimoireScore", "progression_json.grimoire_score", "characterBase.grimoireScore"], "Explicit current score overrides imported source; missing score defaults0."),
    ("sensor.level", "bap.PlayerSensorState.Level", "float32", "v2/internal/bap/player_sensor_state.go", "Level                           float32", "Native player-state float; observed sensed values match world effective rank in two held-level contexts",
     "Identify a downstream authoritative consumer before an isolated sensor-field contrast; reuse existing original sensed/world pairs for source correspondence", "A qualified local/remote behavior must follow the sensor field independently of the separate world/display fields",
     ["80802619.+24"], "Native sensed53.5 at displayed40/Light335 differs from integer/fractional40 and matches world effective53.5; starterLight1 pair is40. Server initializers still use integer+XPfraction. No formula or downstream authority visual/combat proof follows."),
]
for key, symbol, value_type, path, needle, meaning, treatment, visible, aliases, limits in display_fields:
    add(key, symbol, value_type, meaning, [(path, needle)], treatment, visible, aliases=aliases, limits=limits,
        source_evidence=["notes/character-roster.md", "v2/testdata/research/ps3/analysis/20261015-sleeper/character-effective-rank.json"],
        scenarios=["roster", "character-screen", "public-card", "rank-gated-director", "world"])

add("name.account", "db.Account.DisplayName", "string", "Authenticated display name source/fallback for member and peer names",
    [(DB, "DisplayName         string"), ("v2/internal/bap/server.go", "session.localOnlineName = account.DisplayName")],
    "Distinct short ASCII names;16-unit edge; same-name separate-account control",
    "Join the actual account-name source to an independent remote observer member/peer label; record the self RPCN label separately and recheck after reconnect",
    aliases=["Session.localOnlineName", "identity.RPCNLink.OnlineID", "rpcnauth.Identity.OnlineID"],
    cross_owner="presentation owns ParticipationMember.DisplayName, clan, Director PeerName, JoiningPlayer.Name and actual menu/nameplate observation",
    limits="Authenticated RPCN identity may override stored name; record actual source. Never treat same display name as ownership.",
    scenarios=["orbit-fireteam", "shared-social", "remote-inspect", "reconnect"])

bindings = [
    ("key.account", "db.Account.ParentKeyHex", DB, "ParentKeyHex        string", "Unique owned membership key",
     "Two accounts with equal display names and different keys", "Each sees own roster and distinct correct remote avatar/inspect data",
     ["AccountCharacterLinks.AccountKey", "GeneratedProfileResponse.AccountKey", "IdentityLookupStatus.ParentKeys", "ParticipationMember.AccountKey"]),
    ("key.character", "db.Character.RuntimeKeyHex", DB, "RuntimeKeyHex   string", "Unique character row binding across roster/selected/world/player",
     "Sibling characters with same identity but distinct face/loadout/key; switch and cold load", "Selected preview/world belongs to chosen sibling; all packet/sensor keys agree",
     ["AccountCharacterLinks.SelectedCharacter", "CompactCharacterActivity.CharacterKey", "PlayerSensorState.CharacterKey", "characterBase.characterId"]),
    ("selection", "db.Account.SelectedCharacterID", DB, "SelectedCharacterID string", "Account-scoped current character selection",
     "SelectA thenB thenChange Character; second account unchanged", "Correct chosen avatar and no cross-account selection changes",
     ["AccountInvestmentState.SelectedCharacter", "SelectCharacterRequest.CharacterKey", "808018c7.3"]),
    ("roster.membership", "bap.AccountInvestmentState.CharacterKeys", STATE, "CharacterKeys     []uint64", "Owned roster membership list",
     "Empty,one,two,three characters; delete sibling; inspect later account snapshot", "Exact owned cards; later snapshot cannot restore captured/deleted card",
     ["BuildCharacterRoster.keys", "80801951 keyvector", "808018c7.1"]),
    ("roster.capacity", "bap.AccountInvestmentState.CharacterCapacity", STATE, "CharacterCapacity uint32", "Character creation capacity; policy3, wire keyvector10",
     "Zero through3 characters; fourth native creation attempt", "Create affordance agrees with3-character policy; fourth rejected without mutation",
     ["db.MaxCharactersPerAccount"]),
]
binding_types = {
    "key.account": "string hexadecimal uint64",
    "key.character": "string hexadecimal uint64",
    "selection": "string internal character ID",
    "roster.membership": "[]uint64",
    "roster.capacity": "uint32",
}
for key, symbol, path, needle, meaning, treatment, visible, aliases in bindings:
    add(key, symbol, binding_types[key], meaning, [(path, needle)], treatment, visible,
        aliases=aliases, scenarios=["roster", "selection", "cold-login", "independent-accounts"],
        limits="Visible effect is correct entity/card binding, not numeric key display. Requires actual requested lifecycle plus exact packet/state join.")

for name, value, meaning, treatment, visible in [
    ("SelectCharacter", 0x01F8, "Select/load the named owned character key",
     "Select siblingA thenB through native roster", "Chosen avatar/gear enters Orbit and exact C01f8 key matches selection"),
    ("ChangeCharacter", 0x01F9, "Invalidate current character caches and return to roster without deleting ownership",
     "Use native Change Character and select sibling/control again", "Roster returns, P0/P2/P4 current caches clear, stored characters/items remain owned"),
    ("CreateCharacter", 0x01F5, "Create native selected class/race/gender/appearance and starter state",
     "Finish native creation with recorded selections", "New owned card/character retains chosen appearance after cold reload"),
    ("CharacterRoster", 0x00CE, "Request generated current owned character cards",
     "Empty/one/two/three characters and later account snapshot", "Native list has exactly current owned cards and refreshes after creation/change"),
]:
    path = "internal/bapwire/generated.go" if name in ("SelectCharacter", "ChangeCharacter") else GEN
    add("operation." + name, "GeneratedToken" + name, "uint16 request token", meaning,
        [(path, "GeneratedToken" + name)], treatment, visible,
        kind="protocol_operation", value=value,
        aliases=["identity.selection", "identity.roster.membership", "identity.create.identity"],
        scenarios=["native-menus", "generated-response", "cache-invalidation", "cold-login"],
        limits="Operation code identifies an actual path, not an extra character-class enum. Opaque request Tail bytes have no recovered visible semantics.")

catalog_path = "v2/internal/investment/customization.json"
catalog = json.loads((ROOT / catalog_path).read_text())
SOURCES.add(catalog_path)
selector_count = 0
with (OUTPUT / "content-selector-index.jsonl").open("w") as stream:
    for collection in ("faces", "colors", "channels"):
        for index, public_hash in enumerate(catalog[collection]):
            record = {
                "id": "identity.content." + collection + "." + str(index),
                "native_index": index,
                "public_hash": public_hash,
                "source_pointer": catalog_path + "#/" + collection + "/" + str(index),
                "status": "content_id_inventory_only",
            }
            stream.write(json.dumps(record, separators=(",", ":")) + "\n")
            selector_count += 1
document = {
    "schema_version": 1,
    "owner": "visual_semantics_identity",
    "source_revision": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip(),
    "source_tree": "Shared main worktree with pre-existing uncommitted changes; hashes below bind reviewed source",
    "phase": "source_inventory_and_isolated_dynamic_verification",
    "row_count": len(ROWS),
    "enum_value_count": sum(row["kind"] == "enum_value" for row in ROWS),
    "rows": ROWS,
    "content_catalogs": {
        "customization.json": {
            "faces": len(catalog["faces"]), "colors": len(catalog["colors"]), "channels": len(catalog["channels"]),
            "scope": "Every asset hash/index inventoried separately; shared field semantics require runtime verification, not every content variant.",
            "individual_index": "progress_logs/2026-10-26-visual-semantics/identity/content-selector-index.jsonl",
            "individual_count": selector_count,
            "unset": "Public hash0x811c9dc5 maps native selector-1",
            "sources": catalog["sources"],
        },
    },
    "excluded_or_cross_owned": [
        {"symbols": ["ClanName", "ClanTag", "ParticipationMember.DisplayName", "DirectorActivityRequest.PeerName", "JoiningPlayer.Name", "PlayerSensorState.Team"], "owner": "presentation", "reason": "Social wire/menu mechanics; identity account-name source retained here"},
        {"symbols": ["Emblem", "equipped shader/armor/ship/vehicle/ghost", "subclass/talent/passive patterns", "ClassAny eligibility", "EquippedLight inputs"], "owner": "equipment", "reason": "Equipment/stat/talent input semantics; identity keeps output display projections"},
        {"symbols": ["signon.Options", "NetworkProfileVector.X/Y/Z", "peerprofile.Compatibility"], "owner": "infrastructure/global triage", "reason": "No named character appearance claim; network/profile/build metadata and unknown vector units"},
        {"symbols": ["db.Character.ID", "AccountID", "CreatedAt", "UpdatedAt", "AppearanceJSON", "ProgressionJSON", "identity.CharacterBase.RaceType"], "reason": "Storage/provenance containers or indirect ownership; exact visible leaf semantics/binding rows above. Imported RaceType is not materialized."},
        {"symbols": ["MembershipXbox=1", "MembershipPlayStation=2"], "reason": "Public API platform enumeration, no direct PS3 visual gameplay selector. PlayStation2 is current API projection."},
    ],
    "discrepancies": [
        {"source": "notes/bap-schema-bitstream.md Current Character-Select Schema Example", "claim": "field0 race; field1 role unknown; field3 level", "current_code": "field0 key; field1 race/gender/class; field3 history; field4 level/loadout", "status": "Existing stale-note contradiction; reconcile actual visible test before changing notes"},
        {"source": "notes/character-roster.md", "claim": "Earlier paragraph says cached stats0 and2 both Light", "current_code": "September15 update and roster.go use stat0 only; stat2 meaning unproven", "status": "Retain as explicit discrepancy; no alias proof"},
        {"source": "bap.characterEffectiveRank", "claim": "Effective-rank formula and boundary", "current_code": "Formula is sample-fit reconstruction, not fully recovered native consumer", "status": "Fixed40/50/40 native difficulty descriptor verified; formula200/201 boundary and admission remain unverified"},
    ],
    "trial_assignment": {"host": "a3950x", "slot": "A", "account_row": 1, "launch": "Core cases accepted by coordinator; private isolated lease active; infrastructure owns credentials"},
    "source_sha256": {path: hashlib.sha256((ROOT / path).read_bytes()).hexdigest() for path in sorted(SOURCES)},
    "validation": {"dynamic_trials": "See immutable case receipts and per-row reviewed scopes", "production_behavior_changes": 0,
                   "semantic_rename": "HelmetOffInNonCombat", "appearance_comment_receipt": "appearance-comments-provenance.json",
                   "no_alias_implicitly_verified": True},
    "supporting_cases": [{
        "id": "identity.fixture.primary_discovery",
        "canonical_owner": "equipment",
        "receipt": "primary-discovery-case-receipt.json",
        "source_ast_ids": ["sym_5a651b4de1828a1e5afa246a"],
        "source": "CharacterInvestmentState.History; InventoryDiscoveryFlag primary bucket1498876634 -> runtime2505 -> source615",
        "scope": "Native history1/3 primary-slot predicate and conditional screen-build observation; not all history entries or a direct rendering flag",
        "root_reviewed": True,
    }, {
        "id": "identity.observation.exo_head_feature_creator",
        "canonical_owner": "identity",
        "receipt": "native-creator-exo-spikes/receipt.json",
        "source": "Appearance.HairIndex and HairColor[0]; native Exo Head Feature/Head Feature Color controls",
        "scope": "Native creator endpoint association HairIndex6/HairColor[0]2145; FeatureIndex0/FeatureColor all unset. No isolated leaf contrast or Feature visual meaning.",
        "root_reviewed": True,
    }],
}
case_receipt = OUTPUT / "helmet-mode/receipt.json"
if case_receipt.exists():
    for entry in ROWS:
        if entry["id"] in ("identity.appearance.HelmetMode", "identity.enum.HelmetHideInSocial", "identity.enum.HelmetAlwaysOn"):
            entry["dynamic_status"] = "qualified_native_roster_geometry_A_B_A"
            entry["accepted_evidence"] = "helmet-mode/receipt.json"
            entry["qualified_consumers"] = ["native settings UI", "roster character-model helmet visibility"]
            entry["unqualified_consumers"] = ["in-world social/combat zone predicate", "bloom-affected character preview", "cold login"]
        if entry["id"] in ("identity.enum.ClassTitan", "identity.enum.RaceExo", "identity.enum.GenderMasculine"):
            entry["dynamic_status"] = "observed_native_roster_correspondence"
            entry["accepted_evidence"] = "canary-receipt.json"
    document["validation"].update({"dynamic_trials": "See exact case receipts", "native_semantic_contrasts": 1, "production_changes": "One evidenced rename; no value or behavior change"})
    document["efficiency_rule"] = "A qualified contrast may cover demonstrably identical aliases via explicit static field/consumer proof; path witnesses are not a mandate for182 full live trials. Distinct consumers/encodings retain their limits."
rename = OUTPUT / "helmet-rename-provenance.json"
if rename.exists():
    provenance = json.loads(rename.read_text())
    document["semantic_rename"] = {"receipt": str(rename), "old_symbol": provenance["old_symbol"],
                                   "new_symbol": provenance["new_symbol"], "value": 1,
                                   "historical_ast_id": provenance["historical_ast_id"]}
    for path, hashes in provenance["source_files"].items():
        document["source_sha256"][path] = hashes["after_sha256"]
hunter_receipt = OUTPUT / "hunter-human-creation-receipt.json"
if hunter_receipt.exists():
    for entry in ROWS:
        if entry["id"] in ("identity.enum.ClassHunter", "identity.enum.RaceHuman"):
            entry["dynamic_status"] = "observed_native_roster_correspondence"
            entry["accepted_evidence"] = hunter_receipt.name
            entry["qualified_consumers"] = ["Native creation request code and matching named cold roster label"]
            entry["unqualified_consumers"] = ["Isolated causal class/race selector change", "Every imported/public/peer consumer"]
        if entry["id"] == "identity.name.account":
            entry["limits"] += " Fresh self roster uses RPCN online ID while DB remains User_1; presentation owns a future remote-peer source-to-label witness."
warlock_receipt = OUTPUT / "warlock-awoken-creation-receipt.json"
if warlock_receipt.exists():
    for entry in ROWS:
        if entry["id"] in ("identity.enum.ClassWarlock", "identity.enum.RaceAwoken", "identity.enum.GenderFeminine"):
            entry["dynamic_status"] = "observed_native_roster_correspondence"
            entry["accepted_evidence"] = warlock_receipt.name
            entry["qualified_consumers"] = ["Named native creator selection joined to original C01f5 code"]
            entry["unqualified_consumers"] = ["Isolated causal class/race/gender selector change", "Every imported/public/peer consumer"]
skin_receipt = OUTPUT / "skin-roster/receipt.json"
if skin_receipt.exists():
    for entry in ROWS:
        if entry["id"] == "identity.appearance.SkinColor":
            entry["dynamic_status"] = "qualified_native_roster_palette_A_B_A"
            entry["accepted_evidence"] = "skin-roster/receipt.json"
            entry["qualified_consumers"] = ["Exact original fullP3 roster appearance leaf, Human masculine face584"]
            entry["unqualified_consumers"] = ["Every color asset", "Other races/sexes", "Import/API/peer wrappers"]
human_batch = OUTPUT / "human-roster-case-receipts.json"
if human_batch.exists():
    cases = {case["case_id"]: case for case in json.loads(human_batch.read_text())}
    for entry in ROWS:
        if entry["id"] not in cases:
            continue
        case = cases[entry["id"]]
        entry["dynamic_status"] = case["status"]
        entry["case_evidence"] = "human-roster-case-receipts.json#" + entry["id"]
        entry["qualified_consumers"] = (["Exact original fullP3 roster leaf in the disclosed Human fixture"]
                                         if not case["status"].startswith("inconclusive") else [])
        entry["native_trial_limit"] = case["observation"]
        entry["unqualified_consumers"] = ["Every other race/style/sex", "Import/API/peer wrappers"]
root_reviews = OUTPUT.parent / "inventory/root-result-reviews.jsonl"
identity_forwarding = OUTPUT / "identity-code-forwarding-proof.json"
if identity_forwarding.exists():
    for entry in ROWS:
        if entry["id"] in ("identity.class", "identity.race", "identity.gender", "identity.create.identity"):
            entry["shared_consumer_forwarding_proof"] = identity_forwarding.name
            entry["forwarding_scope"] = "Actual native request/stored fields forward to the already qualified named roster identity codes. This is observational naming correspondence, not isolated causality or distinct P2/import/peer/body visibility."
if root_reviews.exists():
    for line in root_reviews.read_text().splitlines():
        review = json.loads(line)
        if review.get("lane") != "identity":
            continue
        ids = {case.removeprefix("identity::") for case in review.get("case_ids", [])}
        for entry in ROWS:
            if entry["id"] not in ids:
                continue
            entry["coordinator_review"] = review["review_id"]
            entry["coordinator_status"] = review["status"]
            entry["coordinator_scope"] = review.get("acceptance_scope", review.get("scope", ""))
            if review["status"] == "verified-causal":
                entry["dynamic_status"] = "qualified_native_causal_in_reviewed_context"
            elif review["status"] == "verified-observational":
                entry["dynamic_status"] = "observed_native_correspondence_in_reviewed_context"
            elif review["status"] == "inconclusive":
                entry["dynamic_status"] = "inconclusive_context_or_sensitivity"
rank_receipt = OUTPUT / "effective-rank-case-receipt.json"
if rank_receipt.exists():
    for entry in ROWS:
        if entry["id"] != "identity.display.effective_rank":
            continue
        entry["case_evidence"] = rank_receipt.name
        entry["native_field_binding"] = {"schema": "80801855", "field": 2,
                                         "world_path": "808017fd.root3.2", "wire_width": 32,
                                         "wire_type": "IEEE754 float32", "case_value_bit": 396}
        entry["publication_source_locations"] = [
            source("v2/internal/bap/stored_metadata.go", "for _, value := range []float32{fractional, characterEffectiveRank"),
            source("v2/internal/bap/roster.go", "for _, value := range []float32{float32(c.Level), characterEffectiveRank"),
            source("v2/internal/bap/mission_progression_world.go", "for _, value := range []float32{fractionalLevel, characterEffectiveRank"),
        ]
        entry["publication_binding_limit"] = "The native float is emitted positionally, with no named Go float struct field. The typed census omits function declarations/positional vector elements. No unrelated PlayerSensorState.Level or int32 CharacterLevelDisplay field is assigned. Only the full-world difficulty consumer is qualified."
        entry["pending_subcases"] = ["Light-to-rank formula199/200/201 rounding/crossover", "Admission and combat-relative level", "Distinct roster/XP update consumers"]
        for location in entry["publication_source_locations"]:
            document["source_sha256"][location["file"]] = hashlib.sha256((ROOT / location["file"]).read_bytes()).hexdigest()
for key, receipt in {
    "identity.level": "level-roster/receipt.json",
    "identity.light": "light-roster/receipt.json",
    "identity.power": "power-roster/receipt.json",
    "identity.display.grimoire": "grimoire-display/receipt.json",
    "identity.display.fraction": "fraction-world/receipt.json",
}.items():
    if (OUTPUT / receipt).exists():
        entry = next(row for row in ROWS if row["id"] == key)
        entry["case_evidence"] = receipt
        if key == "identity.power":
            entry["source_read_site_review"] = "power-storage-source-review.json"
            entry["visible_role_limit"] = "Reviewed negative in a sensitive roster observer; not a visible-Power verification or a global absence claim. Source storage classification reviewed separately."
            if entry.get("coordinator_status") == "verified-observational":
                entry["dynamic_status"] = "qualified_roster_negative_with_positive_Light_sensitivity"
        elif key == "identity.display.grimoire":
            entry["native_field_binding"] = {"schema": "80801923", "field": 1, "width": 32, "bias": 2147483648,
                                             "selected_path": "80801714.root17.2.1", "world_path": "808017fd.root4.1"}
        elif key == "identity.display.fraction":
            entry["native_field_binding"] = {"schema": "80801923", "field": 0, "width": 32,
                                             "type": "IEEE754 float32", "selected_path": "80801714.root17.2.0",
                                             "world_path": "808017fd.root4.0"}
            entry["selected_route_evidence"] = "fraction-selected/receipt.json"
            entry["consumer_scope"] = "World cache causally changes the LEVEL tooltip and Orbit bar. Selected-only contrast leaves those widgets unchanged with fullworld held; no global selected-cache no-effect claim."
for entry in ROWS:
    if entry["id"].startswith(("identity.key.", "identity.operation.")) or entry["id"] in ("identity.selection", "identity.roster.membership", "identity.roster.capacity"):
        entry["case_evidence"] = "lifecycle-binding/receipt.json"
        entry["source_forwarding_proof"] = "lifecycle-binding-source-proof.json"
        entry["consumer_scope"] = "Existing canonical owned key/operation correspondences only. Capacity remains source/encoding-only; no global reconnect/creation/ownership-rejection policy claim."
    if entry["id"].startswith("identity.import."):
        entry["source_forwarding_proposal"] = "import-identity-source-forwarding.json"
        entry["forwarding_review_status"] = "Exact source association accepted in root-scope ledger; native import operation was not run"
    if entry["id"] == "identity.sensor.level":
        entry["source_followup"] = "player-sensor-level-native-source.json"
        entry["source_adjudication"] = "root-identity-player-sensed-level-source-001"
        entry["source_adjudication_scope"] = "Accepted source-only sensed/effective-rank correspondence and precise comment; no F12 visual promotion."
        entry["native_field_binding"] = {"schema": "80802619", "field": 1, "native_offset": "0x24",
                                         "state_schemas": ["808022a5", "80802c30"], "state_offset": "0x34",
                                         "type": "IEEE754 float32"}
        entry["result_limit"] = "Source/native-sensed correspondence only; no independent F12 visual consumer or automatic reuse of world difficulty causality."
    if entry["id"] in {case for group in json.loads((OUTPUT / "unresolved-native-consumers.json").read_text())["rows"] for case in group["case_ids"]}:
        entry["unqualified_consumer_review"] = "unresolved-native-consumers.json"
(OUTPUT / "inventory.json").write_text(json.dumps(document, indent=2) + "\n")
print(json.dumps({"rows": len(ROWS), "enum_values": document["enum_value_count"], "packed_appearance_leaves": len(appearance_fields), "content_ids": selector_count, "output": str(OUTPUT / "inventory.json")}))
