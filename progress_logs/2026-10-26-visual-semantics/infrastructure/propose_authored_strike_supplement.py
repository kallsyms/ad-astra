#!/usr/bin/env python3
"""Record exact script feedback aliases without promoting native evidence."""

import datetime
import hashlib
import json
from pathlib import Path
import shlex
import subprocess


ROOT = Path("progress_logs/2026-10-26-visual-semantics")
NAS = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026"
SCRIPT = "v2/internal/game/scripts/authored_strike.js"
SOURCE_FILES = [
    SCRIPT,
    "v2/internal/bap/crotas_end_boss.go",
    "v2/internal/bap/authored_strike_input.go",
    "v2/internal/bap/authored_strike_actor_availability.go",
]


def remote_python(code, stdin=None):
    result = subprocess.run(
        ["ssh", "a3950x", "python3 -c " + shlex.quote(code)],
        input=stdin, text=True, capture_output=True, check=True,
    )
    return json.loads(result.stdout)


def main():
    current_hashes = {
        file: hashlib.sha256(Path(file).read_bytes()).hexdigest()
        for file in SOURCE_FILES
    }
    remote = remote_python(
        "import hashlib,json; from pathlib import Path; "
        f"files={SOURCE_FILES!r}; "
        "base=Path('/tmp/d1-visual-semantics-20261026/source'); "
        f"candidates=Path({NAS + '/infrastructure/authored-strike-source-candidates-001.json'!r}); "
        "print(json.dumps({'hashes':{f:hashlib.sha256((base/f).read_bytes()).hexdigest() for f in files},"
        "'candidates':json.loads(candidates.read_text()),"
        "'candidate_sha256':hashlib.sha256(candidates.read_bytes()).hexdigest()}))"
    )
    assert remote["hashes"] == current_hashes, "Current/frozen source mismatch"
    candidates = remote["candidates"]
    by_binding = {}
    for row in candidates:
        by_binding.setdefault(row["binding"], []).append(row)
    cases = {
        row["case_id"]: row
        for row in map(json.loads, (ROOT / "inventory/master-cases.jsonl").read_text().splitlines())
    }
    families = []

    def add(name, bindings, target, reason, evidence, limits):
        for binding in bindings:
            assert binding in by_binding, binding
        if target:
            assert target in cases, target
        groups = [row for binding in bindings for row in by_binding[binding]]
        families.append({
            "proposal_id": "infra-supplement-authored-strike-" + name,
            "namespace": "javascript_acorn_binding_candidate",
            "source_file": SCRIPT,
            "source_ids": sorted({row["id"] for row in groups}),
            "bindings": bindings,
            "proposed_classification": "source_alias" if target else "nonvisual_runtime_bookkeeping",
            "review_owner": "actors",
            "semantic_case_ids": [target] if target else [],
            "go_source_ids": cases[target]["ast_ids"] if target else [],
            "reason": reason,
            "source_evidence": evidence,
            "source_sha256": current_hashes,
            "evidence_kind": "source-review-only",
            "dynamic_status": None,
            "review_status": "pending-root-acceptance",
            "limits": limits + [
                "Exact listed binding groups only; other groups in this file remain pending.",
                "No visual promotion or new experiment per cached occurrence. Literal bounds/defaults are not named enum values.",
            ],
        })

    actor_evidence = [
        "v2/internal/bap/crotas_end_boss.go:68-88 actorVitalityData maps sparse native F2 fields8/9/10 to bodyVitality/shieldVitality/retired",
        "v2/internal/bap/authored_strike_input.go:148-247 committed record admission and actor/object event dispatch; 916-924 typed actor branch",
        SCRIPT + ":235-256 observeActor retains present values after matching authority generation and sequence",
    ]
    availability_evidence = [
        "v2/internal/bap/authored_strike_actor_availability.go:5-20 typed passive observation and exact eventData copy; 23-77 committed ownership/epoch qualification",
        SCRIPT + ":81-128 passive availability cache and explicitly qualified legacy-receipt fallback",
    ]
    add("body-feedback", ["event.bodyVitality", "actor.bodyVitality", "observation.bodyVitality", "proof.bodyVitality"],
        "actors::dynamic.actor.bodyVitality",
        "The ordinary feedback producer and passive availability producer both copy sensed native F2 field8. Script actor/observation caches retain sparse samples; proof reads either that availability cache or an explicitly reconstructed legacy-qualified receipt. This is received vitality feedback, distinct from the server's authority vitality writer.",
        actor_evidence + availability_evidence,
        ["The fallback's literal0 is reconstructed from a pre-existing qualified retirement receipt, not a new received sample. Intermediate vitality and terminal/death predicates keep their own qualification limits."])
    add("shield-feedback", ["event.shieldVitality", "actor.shieldVitality"],
        "actors::dynamic.actor.shieldVitality",
        "actorVitalityData copies present native F2 field9; observeActor retains the sparse shield sample. The local 0<sample<15 bound-witness predicate is derived from this feedback and does not add an authority shield control.",
        actor_evidence,
        ["Body evidence does not establish shield behavior; no shield visual result is asserted."])
    add("retirement-feedback", ["event.retired", "actor.retired", "observation.retired", "proof.retired"],
        "actors::dynamic.actor.retired",
        "Both typed event producers derive the Boolean from native F2 field10 after validation. Actor and passive caches carry that received lifetime observation; proof may reference a legacy-qualified reconstructed receipt. Retirement by itself is explicitly insufficient for death or kill credit.",
        actor_evidence + availability_evidence,
        ["No equality between retirement, death, kill credit or disappearance. Current terminal predicates remain separate policy caveats."])

    object_evidence = [
        "v2/internal/bap/authored_strike_input.go:924-965 ObjectState typed reader, matching demanded generation, parent and Interaction extraction",
        "v2/internal/bap/authored_strike_input.go:208-219 selected-character parent comparison and admitted player lookup",
        SCRIPT + ":258-309 observeObject validates/retains object feedback and computes interactionAccepted",
    ]
    for name, bindings, target, reason, limit in [
        ("object-presence", ["event.hasLiveEntity", "object.hasLiveEntity"], "ObjectSenseState.HasLiveEntity",
         "The event property copies ObjectSenseState.HasLiveEntity and the script normalizes that exact Boolean into its observation cache. hadLiveEntity is a separate derived historical witness, not an alias of the current sample.",
         "Absence alone does not establish bound death, destruction or interaction completion."),
        ("attachment-presence", ["event.hasParent", "object.hasParent"], "ObjectBoundEntitySenseState.HasParent",
         "authoredStrikeAttachmentParent returns the typed bound-entity parent feedback; the event and object cache carry HasParent after demand/observation guards. The selected-parent predicate is derived separately.",
         "A parent association does not prove carry ownership or successful deposit."),
        ("attachment-key", ["event.parentCharacterKey", "object.parentCharacterKey"], "ObjectBoundEntitySenseState.ParentCharacterKey",
         "The uint64 parent key is formatted as exactly16 hexadecimal digits before JavaScript dispatch, then retained as a string. This preserves the same identity without JavaScript number precision loss; parentIsSelectedCharacter is a distinct server comparison.",
         "No alias to actor/player registry indices or authority character selection."),
        ("interaction-active", ["event.interactionActive", "object.interactionActive"], "ObjectInteractionSenseState.Active",
         "Interaction() supplies the received Active Boolean. The script accepts it only with the observed revision matching the separately published authority revision. The authorityInteractionActive property instead comes from ObjectFilterArgument.Field3 and is not grouped here.",
         "Received active state is not generic interaction completion or permission."),
        ("interaction-revision", ["event.interactionRevision", "object.interactionRevision"], "ObjectInteractionSenseState.Revision",
         "Interaction() supplies the received Revision; observeObject retains it only under the matching authority revision guard. The authorityInteractionRevision property instead comes from ObjectFilterArgument.Field2 and is not grouped here.",
         "No alias to allocation generation, terminal serial, sequence or carryRevision."),
    ]:
        add(name, bindings, "actors::go.bap." + target, reason, object_evidence, [limit])

    bookkeeping = [
        "actor.killReported", "actor.requiresDeathWitness", "actor.allowsRetiredDeathWitness",
        "actor.destructionReported", "actor.destructionSequence", "actor.destructionCurrentLifetime",
        "actor.killTerminalSequence", "actor.boundWitness", "object.hadLiveEntity",
        "object.carryIdentity", "object.carryRevision", "object.interactionAccepted",
        "object.parentIsSelectedCharacter", "object.destructionReported", "object.terminalSerial",
        "object.destructionToken", "previous.hadLiveEntity",
    ]
    add("derived-lifetime-witnesses", bookkeeping, None,
        "These are resettable script-local caches or predicates over qualified event inputs: actor death-witness bookkeeping; carry identity/revision and prior-presence history; accepted interaction/selected-parent predicates; object destruction dedup/serial/token retention. They are not extra native fields or independent visible setters. Their authoritative inputs and lifecycle policy assumptions remain separately linked/open; excluding duplicate caches does not establish policy correctness.",
        [SCRIPT + ":44-79 observation restart clears actor witnesses", SCRIPT + ":129-175 carry revision/history derivation",
         SCRIPT + ":258-404 interaction, destruction and death-witness derivation/readers",
         "v2/internal/bap/authored_strike_input.go:208-219 server computes parentIsSelectedCharacter from the exact uint64 key"],
        ["Do not generalize retirement to death. Destruction/kill terminal provenance, carry recovery and interaction acceptance retain their consumer-specific caveats."])

    selected_ids = {sid for family in families for sid in family["source_ids"]}
    selected_groups = [row for row in candidates if row["id"] in selected_ids]
    detail = {
        "generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
        "source_sha256": current_hashes,
        "frozen_source_hashes_match": True,
        "candidate_input_sha256": remote["candidate_sha256"],
        "selected_groups": selected_groups,
        "unreviewed_group_ids": sorted(row["id"] for row in candidates if row["id"] not in selected_ids),
        "scope": "Only the selected37 binding expressions; complete304-group file candidate set retained and tail explicitly pending.",
    }
    detail_path = NAS + "/infrastructure/authored-strike-source-review-001.json"
    archive = remote_python(
        "import hashlib,json,sys; from pathlib import Path; "
        f"p=Path({detail_path!r}); data=sys.stdin.buffer.read(); "
        "p.write_bytes(data); print(json.dumps({'path':str(p),'bytes':len(data),'sha256':hashlib.sha256(data).hexdigest()}))",
        json.dumps(detail, indent=2) + "\n",
    )
    output = ROOT / "inventory/supplement-authored-strike-proposals-001.jsonl"
    output.write_text("".join(json.dumps(row, separators=(",", ":")) + "\n" for row in families))
    summary = {
        "generated_utc": detail["generated_utc"], "source_file": SCRIPT,
        "source_sha256": current_hashes, "frozen_source_hashes_match": True,
        "families": len(families), "binding_expressions": sum(len(row["bindings"]) for row in families),
        "selected_candidate_ids": len(selected_ids), "selected_occurrences": sum(len(row["occurrence_ids"]) for row in selected_groups),
        "total_file_candidate_ids": len(candidates), "unreviewed_candidate_ids": len(detail["unreviewed_group_ids"]),
        "proposal_file": str(output), "remote_detail": archive,
        "review_status": "pending-root-acceptance", "dynamic_status_change": False,
    }
    (ROOT / "infrastructure/authored-strike-source-review-001-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary))


if __name__ == "__main__":
    main()
