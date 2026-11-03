"""Reproduce the closed first-leg refusal from original whole writes and samples."""

import argparse
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys


def pin(path):
    return dict(path=str(path), bytes=path.stat().st_size,
                sha256=hashlib.sha256(path.read_bytes()).hexdigest())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--ram", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path[:0] = [str(args.tools), str(args.ram / "observers/actors/squad-placement-visible005"),
                   str(args.ram / "observers/actors/ai-objective-reference003")]
    from call_visible073 import applied, expected_native, owned_member, camera_relationship
    from call_reference009 import written_frame
    from decode_placement006 import RecordDecoder
    from read_placement006 import COMMON

    directory = args.ram / "observations/placement-actual100"
    block = json.loads((directory / "block006.json").read_text())
    proof = json.loads((args.root / "evidence/proof096.json").read_text())
    binding = json.loads(Path(proof["binding_file"]).read_text())
    assert block["status"] == "stopped" and block["last_accepted_step"] == 7
    assert block["error"] == "bounded ordinary camera turn did not face the known source neighborhood"
    assert not block["uncertain"] and len(block["legs"]) == 1
    assert [row["step"] for row in block["writes"]] == [1, 2, 7]
    samples = []
    for path in block["sampler_parts"]:
        for line in Path(path).read_text().splitlines():
            row = json.loads(line)
            if row.get("status") == "sample":
                assert row["process"] == binding["process"] and row["guardian"] == binding["guardian"]
                assert COMMON.authority(bytes.fromhex(row["authority_raw_hex"])) == row["authority"]
                assert row["writes"] == row["guest_calls"] == 0
                samples.append(row)
    retained = {json.dumps(row, sort_keys=True) for row in samples}
    decoder = RecordDecoder(proof["native_elf"])
    writes = []
    frames = []
    for saved in block["writes"]:
        step = saved["step"]
        frame = written_frame(proof, saved["receipt"])
        assert frame == saved["frame"]
        decoded = decoder.decode(frame["record"])
        assert decoded == saved["decoded"]
        state = expected_native(binding["captured_authority"], step)
        assert (decoded["generation"], decoded["seed"], decoded["counts"], decoded["AIObjective"],
                decoded["selector"], decoded["attachment"], decoded["placement_present"], decoded["placement_source"]) == (
                    state["Generation"], state["SpawnSeed"], state["DesiredMemberCounts"], state["AIObjective"],
                    state["Unknown68"], state["ObjectiveAttachment"], True, state["PlacementSource"])
        seen = [row for row in samples if row["start_unix"] >= frame["frame_ts"] and applied(row, state)]
        assert seen
        first = min(seen, key=lambda row: row["start_unix"])
        writes.append(dict(step=step, frame_order=frame["frame_order"], frame_unix=frame["frame_ts"],
                           epoch=frame["epoch"], sequence=frame["sequence"], decoded=decoded,
                           body_sha256=frame["body_sha256"],
                           first_applied_sample=[first["start_unix"], first["end_unix"]]))
        frames.append(dict(step=step, **frame))
    leg = block["legs"][0]
    first = leg["first_sample"]
    assert json.dumps(first, sort_keys=True) in retained
    assert applied(first, expected_native(binding["captured_authority"], 2))
    member = leg["first"]["member"]
    assert owned_member(first, member) == member
    distance = math.dist(member["position"], leg["first"]["predicted_region"]["position"])
    assert distance < 0.1
    images = []
    for image in leg["images"]:
        before, after = image["before"], image["after"]
        for row in (before, after):
            assert json.dumps(row, sort_keys=True) in retained
            assert applied(row, expected_native(binding["captured_authority"], 2))
        assert before["end_unix"] <= image["capture_start_unix"]
        assert after["start_unix"] >= image["capture_end_unix"]
        assert camera_relationship(before, owned_member(before, member)) == image["before_geometry"]
        assert camera_relationship(after, owned_member(after, member)) == image["after_geometry"]
        image_pin = pin(Path(image["path"]))
        assert image_pin["sha256"] == image["sha256"]
        images.append(dict(**image_pin, capture_unix=[image["capture_start_unix"], image["capture_end_unix"]],
                           before_member=image["before_geometry"]["member_position"],
                           after_member=image["after_geometry"]["member_position"],
                           visual_review="Wall/foliage/projectiles only; no attributable spawned model."))
    assert applied(block["cleanup_restored"], expected_native(binding["captured_authority"], 7))
    closure = json.loads((args.root / "evidence/closed101.json").read_text())
    assert all(row["state"]["Pid"] == 0 and not row["state"]["OOMKilled"] for row in closure["containers"])
    run = json.loads((args.root / "evidence/run100.json").read_text())
    assert all(row.get("returncode") == 0 for row in run["cleanup"])
    video = directory / "continuous.mkv"
    metadata = json.loads(subprocess.check_output(["ffprobe", "-v", "error", "-show_entries",
                                                  "format=duration,size", "-of", "json", str(video)], text=True))
    result = dict(id="actors-placement-visible-refusal102", status="closed_first_leg_visual_gap_held",
                  native_samples=len(samples), writes=writes, first_member=member,
                  first_position_distance_metres=distance, images=images,
                  video=pin(video), video_metadata=metadata,
                  refusal=block["error"], unexecuted_legs=["donor27/seed0", "donor27/seed2"],
                  restoration=block["cleanup_restored"]["authority"], positive_visual_grade=None,
                  limits=["Only own24/seed0 first allocation ran, with required fresh generation2.",
                          "No model attribution from native positions, radar or projectiles.",
                          "Camera-follow failure is a harness limit; no placement/seed failure inferred.",
                          "Semantic authority restored with generation5; original cohort identity/settled count not claimed.",
                          "Typed earned Current152 entry and100x vitality are disclosed setup, without checkpoint/progression claim."],
                  pins=[pin(Path(proof["binding_file"])), pin(args.root / "evidence/proof096.json"),
                        pin(directory / "block006.json"), *[pin(Path(path)) for path in block["sampler_parts"]],
                        pin(args.root / "evidence/vitality-scale091.json"), pin(args.root / "evidence/vitality-restore100.json"),
                        pin(args.root / "evidence/closed101.json"), pin(Path(proof["trace_path"]))])
    frames_path = args.root / "evidence/actual-wire102.json"
    with frames_path.open("x") as output:
        json.dump(frames, output, indent=2)
        output.write("\n")
    result["pins"].append(pin(frames_path))
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(samples=len(samples), actual_whole_writes=len(writes),
                         images=len(images), positive_visual_grade=None, result=pin(args.output))))


if __name__ == "__main__":
    main()
