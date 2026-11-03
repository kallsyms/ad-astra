#!/usr/bin/env python3
"""Derive one fixed Index contrast from the retained root181 private fixture."""
import hashlib
import json
from pathlib import Path

OWN = Path(__file__).resolve().parent
SOURCE = OWN.parent / "re-world-stats-006"
REPO = OWN.parents[3]


def replace_once(text, before, after):
    assert text.count(before) == 1, before[:100]
    return text.replace(before, after)


def main():
    output = OWN / "private"
    output.mkdir(exist_ok=True)
    manifest = OWN.parent / "starter-creation011/current-production-manifest011.json"
    source_digest = hashlib.sha256(manifest.read_bytes()).hexdigest()
    production = json.loads(manifest.read_text())["files"]
    for name in ("server.go", "stored_metadata.go"):
        path = REPO / "v2/internal/bap" / name
        assert hashlib.sha256(path.read_bytes()).hexdigest() == production[str(path.relative_to(REPO))]["sha256"]
    inputs, outputs = {}, {}
    for source in sorted(SOURCE.glob("*.go.tmpl")):
        if not source.name.startswith("visual_attack_"):
            continue
        original = source.read_text()
        inputs[str(source.relative_to(REPO))] = hashlib.sha256(original.encode()).hexdigest()
        text = (original.replace("visualAttack", "visualStatIndex")
                .replace("VisualAttack", "VisualStatIndex")
                .replace("eq-world-attack-native-001", "eq-native-stat-index-012")
                .replace("equipment-attack-phase", "equipment-stat-index-phase")
                .replace("attack-shanks-", "stat-index-shanks-")
                .replace("RawAttack", "RawIndex").replace("raw_attack", "raw_index")
                .replace("Attack trial", "Index trial")
                .replace("visual_attack_world.body", "visual_stat_index_world.body")
                .replace("visual_attack_context.json", "visual_stat_index_context.json")
                .replace("8a8ce6db209e5031da2ffca949c9f7946e10ee23c82d2299c8b215ae79c97c7d",
                         "c4bc30b8948270a1ab9ee0138daa3bb085445222181dbbfb9cdd69aa45a038a1"))
        text = text.replace("REQUEST_PATH_LITERAL", json.dumps("/run/server/stat-index012/request.json"))
        text = text.replace("RECEIPT_PATH_LITERAL", json.dumps("/run/evidence/stat-index012/encounter-publications.jsonl"))
        text = text.replace("SOURCE_DIGEST_LITERAL", json.dumps(source_digest))
        if source.name == "visual_attack_fixture.go.tmpl":
            text = replace_once(text, 'map[string]int32{"A": 5, "B": 100, "A2": 5}',
                                'map[string]int32{"A": 11, "B": -1, "A2": 11}')
            text = replace_once(text, "after[0].Value = probe.request.RawIndex // Exact baseline index 11 was validated above.",
                                "// The exact source vector above contains one Attack index. The\n"
                                "\t// diagnostic Value100 is held across all three fixture lifetimes.\n"
                                "\tattackEntries := 0\n\tfor _, stat := range before {\n"
                                "\t\tif stat.Index == 11 { attackEntries++ }\n\t}\n"
                                "\tif attackEntries != 1 { return nil, fmt.Errorf(\"Index trial requires unique Attack index11\") }\n"
                                "\tafter[0].Index = int8(probe.request.RawIndex) // Whitelisted before conversion.\n"
                                "\tafter[0].Value = 100")
        if source.name == "visual_attack_fixture_test.go.tmpl":
            text = text.replace('"A", 5', '"A", 11')
            text = text.replace('"raw_index":5', '"raw_index":11')
            before = '\t\t{"unknown field",'
            text = replace_once(text, before,
                                '\t\t{"unsigned alias of empty", `{"case_id":"eq-native-stat-index-012","leg":"B","raw_index":255,"deadline_unix_milli":2000}`},\n'
                                '\t\t{"unsigned alias of Attack", `{"case_id":"eq-native-stat-index-012","leg":"A","raw_index":267,"deadline_unix_milli":2000}`},\n' + before)
            text = replace_once(text, '"sibling stat", "duplicate Primary"', '"sibling stat", "duplicate Index", "duplicate Primary"')
            text = replace_once(text, '\t\t\tcase "duplicate Primary":', '\t\t\tcase "duplicate Index":\n\t\t\t\tstats[13][1].Index = 11\n\t\t\tcase "duplicate Primary":')
            start = text.index("func visualStatIndexValueSpan(")
            stop = text.index("\ntype visualStatIndexOriginalContext", start)
            text = text[:start] + '''func visualStatIndexValueSpan(t *testing.T, body []byte) (int, int, int32, int32) {
	t.Helper()
	r := newBubbleReader(body)
	roots, err := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
	if err != nil { t.Fatal(err) }
	r.Position = roots[3].Start + 1
	fields, err := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
	if err != nil || !fields[13].Present { t.Fatalf("missing Primary vector: %v", err) }
	r.Position = fields[13].Start + 1
	if !r.bit() { t.Fatal("missing first stat Index") }
	start := r.Position
	index := int32(r.u(8)) - 128
	stop := r.Position
	if !r.bit() { t.Fatal("missing first stat Value") }
	value := int32(uint32(r.u(32)) ^ 0x80000000)
	if r.err != nil { t.Fatal(r.err) }
	return start, stop, index, value
}
''' + text[stop:]
            text = replace_once(text, '{{"A", 11}, {"B", 100}, {"A2", 5}}', '{{"A", 11}, {"B", -1}, {"A2", 11}}')
            text = text.replace('_, _, got := visualStatIndexValueSpan(t, out)', '_, _, got, heldValue := visualStatIndexValueSpan(t, out)')
            text = text.replace('if got != leg.value {', 'if got != leg.value || heldValue != 100 {')
            text = text.replace('start, stop, _ := visualStatIndexValueSpan', 'start, stop, _, _ := visualStatIndexValueSpan')
            text = text.replace('stop-start != 32', 'stop-start != 8').replace('controlled 32-bit scalar', 'controlled 8-bit Index')
            text = text.replace('VISUAL_ATTACK_BODY', 'VISUAL_STAT_INDEX_BODY')
        if source.name == "visual_attack_encounter_fixture_test.go.tmpl":
            text = text.replace('RawIndex: 5', 'RawIndex: 11').replace('"A", 5', '"A", 11')
            text = text.replace('changed.Leg, changed.RawIndex = "B", 100', 'changed.Leg, changed.RawIndex = "B", -1')
        name = source.name.replace("visual_attack_", "visual_stat_index_")
        destination = output / name
        destination.write_text(text)
        outputs[name] = hashlib.sha256(text.encode()).hexdigest()

    world = (REPO / "v2/internal/bap/stored_metadata.go").read_text()
    world = replace_once(world, "\tvar stats SchemaBitWriter\n", "\tpreparedVisualStatIndex, err := visualStatIndexTrial.prepare(c, items, talents, weaponStats)\n\tif err != nil { return nil, err }\n\tvar stats SchemaBitWriter\n")
    world = replace_once(world, "\treturn body, nil\n}", "\tif err := preparedVisualStatIndex.recordBuilderOutput(body); err != nil {\n\t\treturn nil, fmt.Errorf(\"Index trial builder journal: %w\", err)\n\t}\n\treturn body, nil\n}")
    (output / "stored_metadata.go.tmpl").write_text(world)
    server = (REPO / "v2/internal/bap/server.go").read_text()
    server = replace_once(server, "func NewRegistry() *Registry {\n\treturn &Registry{\n\t\tsessions:  make(map[string]*Session),\n\t\tstartedAt: time.Now(),\n\t}\n}", "func NewRegistry() *Registry {\n\tregistry := &Registry{\n\t\tsessions: make(map[string]*Session),\n\t\tstartedAt: time.Now(),\n\t}\n\tstartVisualSemanticsProbe(registry)\n\treturn registry\n}")
    (output / "server.go.tmpl").write_text(server)
    (OWN / "derivation012.json").write_text(json.dumps({"source_manifest_sha256": source_digest, "retained_inputs": inputs,
        "derived_outputs_before_gofmt": outputs, "scope": "Fixed heldValue100 with Index11/-1/11; original owner, full vectors, talents and source-bound cold encounter guards retained. No production edit or runtime."}, indent=2) + "\n")


if __name__ == "__main__":
    main()
