#!/usr/bin/env python3
"""Associate per-activity routing DTOs with the shared typed squad writer."""

import datetime
import hashlib
import json
from pathlib import Path
import re
import shlex
import subprocess


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
BASE = "v2/internal/bap/"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def field_lines(text):
    body = text.split("type SquadSensorState struct {", 1)[1].split("\n}", 1)[0]
    fields = []
    for line in body.splitlines():
        line = line.strip()
        if not line or line.startswith("//"):
            continue
        declaration = re.fullmatch(r"(\w+(?:,\s*\w+)*)\s+(.+)", line)
        assert declaration, line
        names, field_type = declaration.groups()
        fields.extend((name.strip(), " ".join(field_type.split())) for name in names.split(","))
    return fields


def main():
    inventory = ROOT / "inventory"
    symbols = [json.loads(line) for line in (inventory / "go-symbols.jsonl").read_text().splitlines()]
    source = {(row["location"]["file"], row.get("owner"), row["name"]): row for row in symbols}
    known = {row["case_id"] for row in map(json.loads, (inventory / "master-cases.jsonl").read_text().splitlines())}
    selector = "actors::go.bap.SquadSensorState.Unknown68"
    attachment = "actors::go.bap.SquadSensorState.ObjectiveAttachment"
    counts = "actors::go.bap.SquadSensorState.DesiredMemberCounts"
    assert all(case in known for case in [selector, attachment, counts])
    specs = [
        ("a_kell_rising_population.go", "aKellRisingFixedActor", 41, False),
        ("cerberus_vae_iii_population.go", "cerberusFixedActor", 111, False),
        ("dark_beyond_population.go", "darkBeyondFixedActor", 64, False),
        ("dust_palace_population.go", "dustPalaceFlayer", 91, False),
        ("fallen_saber_population.go", "fallenSaberPopulation", 82, True),
        ("fist_of_crota_population.go", "fistOfCrotaFixedActor", 67, False),
        ("regicide.go", "regicideActorDefinition", None, False),
        ("shadow_thief_population.go", "shadowFixedActor", 94, False),
        ("shrine_oryx_population.go", "shrineOryxFixedActor", 36, False),
        ("summoning_pits_population.go", "summoningPitsSquad", 89, True),
        ("sword_crota_population.go", "swordCrotaFixedActor", 65, False),
        ("the_wakening_population.go", "wakeningFixedActor", 156, False),
        ("undying_mind_population.go", "undyingMindFixedActor", 148, True),
        ("will_of_crota_population.go", "willOfCrotaPopulation", 93, True),
        ("nexus_approach.go", "nexusApproachGroup", 63, True),
        ("crotas_end_abyss.go", "crotasEndAbyssRoute", 98, False),
    ]
    files = {BASE + name for name, *_ in specs} | {
        BASE + "mission_population.go", BASE + "regicide_population.go",
    }
    hashes = {file: sha(Path(file).read_bytes()) for file in sorted(files)}
    frozen = {row["path"]: row["sha256"] for row in json.loads((inventory / "go-file-coverage.json").read_text())}
    assert all(hashes[file] == frozen[file] for file in files), "Review source delta before proposing"
    # Current named comments changed in the native target file. Verify exact
    # field declarations and the entire write-method suffix independently.
    squad_file = BASE + "squad_sensor_state.go"
    remote_code = f"from pathlib import Path; print((Path('/tmp/d1-visual-semantics-20261026/source')/{squad_file!r}).read_text(),end='')"
    original = subprocess.run(["ssh", "a3950x", "python3 -c " + shlex.quote(remote_code)],
                              text=True, capture_output=True, check=True).stdout
    current = Path(squad_file).read_text()
    marker = "func (s SquadSensorState) write(w *SchemaBitWriter) error {"
    assert current.split(marker, 1)[1] == original.split(marker, 1)[1], "Native writer changed"
    assert field_lines(current) == field_lines(original), "Squad field declaration changed"
    comparison = {
        "file": squad_file, "frozen_sha256": sha(original.encode()), "current_sha256": sha(current.encode()),
        "ordered_field_names_types_tags_equal_ignoring_comments_and_grouped_declaration_format": True,
        "native_write_method_and_remaining_file_byte_identical": True,
        "write_suffix_sha256": sha(current.split(marker, 1)[1].encode()),
        "policy": "Frozen AST IDs retained; current comment/line changes do not create new fields or results.",
    }
    hashes[squad_file] = sha(current.encode())
    rows = []
    for filename, owner, line, has_counts in specs:
        file = BASE + filename
        lower = owner == "crotasEndAbyssRoute"
        fields = [("selector" if lower else "Selector", selector),
                  ("attachment" if lower else "Attachment", attachment)]
        if has_counts:
            fields.append(("Counts", counts))
        for field, target in fields:
            symbol = source[(file, owner, field)]
            if target == selector:
                reason = "Exact route selector is copied to missionSquadDefinition.Selector, then missionRoutedSquadState writes SquadSensorState.Unknown68. It selects an authored hash-table slot, independently of the AI policy attachment row. Per-activity numeric selections are content, not additional enum meanings."
            elif target == attachment:
                reason = "Exact route attachment is copied to missionSquadDefinition.Attachment, then missionRoutedSquadState writes SquadSensorState.ObjectiveAttachment. This is the authored AI policy row, not the selector/hash-table slot; apparent numeric alignment is not equivalence."
            else:
                reason = "Finite reconstructed per-member demand vector reaches missionSquadCommands and the same DesiredMemberCounts native writer. Retirement/recovery may instead pass a zero vector. Authored candidate-array lengths do not determine these quantities, and zero demand alone does not prove existing actors retired."
            if lower:
                reason = reason.replace("is copied to missionSquadDefinition.Selector, then missionRoutedSquadState writes", "is copied directly by crotasEndAbyssFinaleSquad to")
                reason = reason.replace("is copied to missionSquadDefinition.Attachment, then missionRoutedSquadState writes", "is copied directly by crotasEndAbyssFinaleSquad to")
            evidence = [file + (":" + str(line) if line else ":160-172 definition"),
                        BASE + "mission_population.go:34-39 exact field mapping;63-86 validation and squad state construction",
                        squad_file + ":SquadSensorState.write actual native optional field encoder"]
            if filename == "regicide.go":
                evidence.append(BASE + "regicide_population.go:91-106 exact typed actor route copy")
            rows.append({
                "proposal_id": "infra-population-route-" + symbol["id"].removeprefix("sym_"),
                "source_id": symbol["id"], "location": symbol["location"], "symbol": owner + "." + field,
                "review_owner": "actors", "proposed_classification": "lane",
                "semantic_case_ids": [target], "proposal_kind": "exact-population-route-to-native-field",
                "reason": reason, "source_evidence": evidence, "source_sha256": hashes,
                "target_source_comparison": comparison,
                "review_status": "pending-root-acceptance", "dynamic_status": None,
                "limits": ["Source forwarding association only; no native effect, route, category or encounter promotion.",
                           "Existing F1 quota/generation witnesses remain in their exact fixture/category scope.",
                           "No experiment per content selector, cohort or reconstructed count policy."],
            })
    assert len(rows) == 37 and len({row["source_id"] for row in rows}) == 37
    path = inventory / "case-definition-gaps/population-route-source-proposals.jsonl"
    path.write_text("".join(json.dumps(row, separators=(",", ":")) + "\n" for row in rows))
    summary = {"generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "source_rows": 37, "forwarding_files_equal_frozen": len(files),
               "native_target_comparison": comparison, "proposals": str(path),
               "dynamic_status_change": False}
    (ROOT / "infrastructure/population-route-source-review-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
