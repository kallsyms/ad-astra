"""Bracket one original and create an unreviewed Source70 view draft.

The controller owner must establish a measured safe player floor, identify the
neighborhood/model in the original, and then affirm the existing review fields.
Native coordinates do not create those assertions automatically.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--label", choices=("own", "glyph"), required=True)
    args = parser.parse_args()
    proof = json.loads(args.proof.read_text())
    binding = json.loads(Path(proof["binding_file"]).read_text())
    output = Path(proof["host_observation_directory"])
    prefix = "view291-" + args.label
    if (output / (prefix + "-draft.json")).exists():
        raise RuntimeError("preserve earlier view drafts; choose a fresh preparation directory")
    guest_directory = proof["container_observation_directory"].rstrip("/")
    environment = json.loads(Path(proof["environment_file"]).read_text())
    environment["PYTHONPATH"] = proof["observer_pythonpath"]
    guest = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        guest += ["-e", key + "=" + value]
    guest += [proof["client_container"]]

    def sample(suffix):
        name = prefix + "-" + suffix + ".json"
        subprocess.run(guest + ["python3", proof["observer_directory"] + "/read_source284.py", "sample",
            "--tools", binding["tools"], "--pid", str(binding["process"][0]), "--start", str(binding["process"][1]),
            "--guardian", str(binding["guardian"]), "--character", binding["character"],
            "--binding", proof["container_binding"], "--output", guest_directory + "/" + name],
            check=True, capture_output=True, timeout=12)
        row = json.loads((output / name).read_text())
        state = row["controllers"]["1"]
        if (not row.get("qualified") or not state["applied"] or state["generation"] != 1
                or state["source_words"] != [0x811C9DC5, 0xFF00FFFF]
                or row["chalice"]["entity_handle"] != binding["chalice_owner"]):
            raise RuntimeError("view draft lost the prepared generation1 SourceNULL chalice")
        return row

    before = sample("before")
    image = output / (prefix + "-original.png")
    subprocess.run(guest + ["python3", "/run/tools/rpcs3ctl.py", "screenshot",
        guest_directory + "/" + image.name, "--full-screen"], check=True, capture_output=True, timeout=5)
    after = sample("after")
    position = after["living"]["actor"]["position"]
    previous = before["living"]["actor"]["position"]
    if sum((end - start) ** 2 for start, end in zip(previous, position)) > .25:
        raise RuntimeError("player moved more than0.5m during the view bracket")
    result = dict(process=binding["process"], guardian=binding["guardian"], glyph_owner=binding["glyph_owner"],
                  chalice_owner=binding["chalice_owner"], position=position, angles=after["living"]["actor"]["angles"],
                  observed_unix=after["end_unix"], image=str(image), image_sha256=hashlib.sha256(image.read_bytes()).hexdigest(),
                  before=before, after=after, reviewed_neighborhood=False, measured_player_floor=False,
                  visible_baseline_chalice_reviewed=False,
                  review_limit="Draft only. Owner must review the original and reference measured safe-floor provenance before affirming these fields; no model/LOS inferred from native geometry.")
    (output / (prefix + "-draft.json")).write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
