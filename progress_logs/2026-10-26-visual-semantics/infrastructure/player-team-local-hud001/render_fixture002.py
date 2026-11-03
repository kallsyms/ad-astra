"""Apply retained P17 cold-entry hooks to current sources in private outputs."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


REPO = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))
import visual_semantics_probe


def replace_once(text, before, after):
    if text.count(before) != 1:
        raise ValueError("current source differs at the reviewed hook: " + before[:100])
    return text.replace(before, after, 1)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=False)
    inputs = []

    def read(path):
        data = path.read_bytes()
        inputs.append(dict(path=str(path.relative_to(REPO)), bytes=len(data),
                           sha256=hashlib.sha256(data).hexdigest()))
        return data.decode()

    def patch(name, replacements):
        text = read(REPO / "v2/internal/bap" / name)
        for before, after in replacements:
            text = replace_once(text, before, after)
        (args.output / name).write_text(text)

    patch("server.go", [(visual_semantics_probe.REGISTRY_ORIGINAL,
                         visual_semantics_probe.REGISTRY_FIXTURE)])
    patch("activity_resource_state.go", [
        ("activity.ActivityIndex = definition.Global.ActivityIndex",
         "activity.ActivityIndex = visualAnomalySelectedActivityIndex(selection, definition.Global.ActivityIndex)")])
    patch("generated_responses.go", [
        ("UnlockFlags:  activityAvailabilityFlags(now),",
         "UnlockFlags:  visualAnomalyPolicyFlags(activityAvailabilityFlags(now)),")])
    patch("activity_global_definition.go", [
        ("\tcopy(s.ActivityIdentifier[:], d.ActivityIdentifier)",
         "\tvisualAnomalyGlobal(d, &s)\n\tcopy(s.ActivityIdentifier[:], d.ActivityIdentifier)"),
        ("\treturn d, nil\n}", "\tvisualAnomalyClockPolicy(selection, &d)\n\treturn d, nil\n}")])
    patch("destination_sensors.go", [
        ("\tregistry := fmt.Sprintf(\"%08x\", layout.Registry)",
         "\tvisualAnomalyLayout(scene, &layout)\n\tregistry := fmt.Sprintf(\"%08x\", layout.Registry)")])
    patch("activity_admission.go", [
        ("authority := initialPlayerSensorState(key)", "authority := visualAnomalyAdmissionPlayer(key, layout)"),
        ("missionPlayerState{initialPlayerSensorState(character)}", "missionPlayerState{visualAnomalyAdmissionPlayer(character, layout)}")])
    patch("selected_account_core.go", [
        ("\tcore.Startup, err = newDestinationStartup(core)",
         "\tif err := visualAnomalyCore(core); err != nil {\n\t\treturn nil, err\n\t}\n\tcore.Startup, err = newDestinationStartup(core)"),
        ("if admitted != nil && admitted.Startup != nil && admitted.Role == SelectedAccountPrimaryStream {",
         "if admitted != nil && (admitted.Startup != nil || visualAnomalyPublicationKind(admitted) != \"\") && admitted.Role == SelectedAccountPrimaryStream {"),
        ("\t\t\tkind := admitted.Catalog\n\t\t\tif admitted.Story != nil {",
         "\t\t\tkind := admitted.Catalog\n\t\t\tif fixtureKind := visualAnomalyPublicationKind(admitted); fixtureKind != \"\" {\n\t\t\t\tkind = fixtureKind\n\t\t\t}\n\t\t\tif admitted.Story != nil {")])

    for name in ["visual_semantics_anomaly_fixture.go", "visual_semantics_anomaly_fixture_test.go"]:
        (args.output / name).write_text(read(HERE / "retained-p17" / (name + ".txt")))
    (args.output / "visual_semantics_local_team_fixture.go").write_text(read(HERE / "local_team_fixture001.go.txt"))
    (args.output / "visual_semantics_local_team_fixture_test.go").write_text(read(HERE / "local_team_fixture001_test.go.txt"))
    testdata = args.output / "testdata"
    testdata.mkdir()
    (testdata / "local-team-p17-native-c06.json").write_text(read(HERE / "p17-native-c06-fixture002.json"))
    read(Path(__file__))

    template = read(REPO / "tools/visual_semantics_probe.go.tmpl")
    template = replace_once(template, '\tcase "objective":', '''\tcase "player":
        var player PlayerSensorState
        if err := visualProbeDecode(blob, &player); err != nil {
            return nil, err
        }
        return missionPlayerState{player}, nil
    case "objective":''')
    template = replace_once(template,
        "func (fixture *visualProbeFixture) apply(request visualSemanticsProbeRequest) (any, error) {",
        "func (fixture *visualProbeFixture) apply(request visualSemanticsProbeRequest) (any, error) {\n"
        "\tif err := localTeamRequest(request); err != nil {\n\t\treturn nil, err\n\t}")
    template = replace_once(template,
        '\tcontextRecord := map[string]any{"session_id": session.id',
        '\tif err := localTeamScope(session, core, request.Domain == "player" && request.Action != "inspect", false); err != nil {\n'
        '\t\tsession.mu.Unlock()\n\t\treturn nil, err\n\t}\n'
        '\tcontextRecord := map[string]any{"session_id": session.id')
    template = replace_once(template,
        "\tcommand.PublicationGuard = visualProbePublicationGuard{Baseline: baseline}",
        "\tcommand.PublicationGuard, err = localTeamPublicationGuard(request, baseline, currentJSON, command.State)\n"
        "\tif err != nil {\n\t\treturn nil, err\n\t}")
    digest = hashlib.sha256(json.dumps(inputs, sort_keys=True).encode()).hexdigest()
    template = template.replace("REQUEST_PATH_LITERAL", json.dumps("/run/probe/request-local-team001.json"))
    template = template.replace("RECEIPT_PATH_LITERAL", json.dumps("/run/probe/receipts-local-team001.jsonl"))
    template = template.replace("SOURCE_DIGEST_LITERAL", json.dumps(digest))
    (args.output / "visual_semantics_probe_fixture.go").write_text(template)
    (args.output / "render-inputs002.json").write_text(json.dumps(dict(
        source_digest=digest, inputs=inputs, private_only=True,
        retained_constructor="P17 exact cold Anomaly128/Salvage96; no ordinary PvP claim",
        no_production_mutation=True, no_runtime_started=True), indent=2) + "\n")
    print(json.dumps(dict(status="private render only", source_digest=digest, files=len(list(args.output.glob("*.go"))))))


if __name__ == "__main__":
    main()
