"""Recheck closed064 original wire/native joins; preserve the visual gap."""

import argparse
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys


def digest(path):
    hasher = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            hasher.update(chunk)
    return hasher.hexdigest()


def pin(path):
    return dict(path=str(path), bytes=path.stat().st_size, sha256=digest(path))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--observers", type=Path, required=True)
    parser.add_argument("--ram", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path[:0] = [str(args.tools), str(args.observers / "actors/squad-placement-visible005"),
                   str(args.observers / "actors/ai-objective-reference003")]
    from call_visible104 import applied, expected_native, seed_ready
    from call_reference009 import written_frame
    from decode_placement006 import RecordDecoder
    from read_placement006 import COMMON

    root = args.root
    directory = args.ram / "observations/placement-actual110"
    block = json.loads((directory / "block006.json").read_text())
    proof = json.loads((root / "evidence/proof096.json").read_text())
    binding = json.loads(Path(proof["binding_file"]).read_text())
    assert block["status"] == "completed" and block["last_accepted_step"] == 7
    assert not block["uncertain"] and block["sampler_restarts"] == 0
    assert [write["step"] for write in block["writes"]] == list(range(1, 8))
    assert len(block["legs"]) == 3

    samples = []
    sample_rows = set()
    for name in block["sampler_parts"]:
        for line in Path(name).read_text().splitlines():
            row = json.loads(line)
            if row.get("status") == "sample":
                assert row["process"] == binding["process"]
                assert row["guardian"] == binding["guardian"]
                assert COMMON.authority(bytes.fromhex(row["authority_raw_hex"])) == row["authority"]
                assert row["writes"] == row["guest_calls"] == 0
                samples.append(row)
                sample_rows.add(json.dumps(row, sort_keys=True))
    assert samples
    decoder = RecordDecoder(proof["native_elf"])
    writes = []
    actual_frames = []
    for saved in block["writes"]:
        step = saved["step"]
        frame = written_frame(proof, saved["receipt"])
        assert frame == saved["frame"]
        decoded = decoder.decode(frame["record"])
        assert decoded == saved["decoded"]
        expected = expected_native(binding["captured_authority"], step)
        assert decoded["generation"] == expected["Generation"]
        assert decoded["seed"] == expected["SpawnSeed"]
        assert decoded["counts"] == expected["DesiredMemberCounts"]
        assert decoded["AIObjective"] == expected["AIObjective"]
        assert decoded["selector"] == expected["Unknown68"]
        assert decoded["attachment"] == expected["ObjectiveAttachment"]
        assert decoded["placement_present"]
        assert decoded["placement_source"] == expected["PlacementSource"]
        observations = [row for row in samples if row["start_unix"] >= frame["frame_ts"]
                        and applied(row, expected)]
        assert observations
        first = min(observations, key=lambda row: row["start_unix"])
        writes.append(dict(step=step, frame_order=frame["frame_order"],
                           context=frame["context"], epoch=frame["epoch"], sequence=frame["sequence"],
                           frame_unix=frame["frame_ts"], whole_body_sha256=frame["body_sha256"],
                           decoded=decoded, native_sample_start=first["start_unix"],
                           native_sample_end=first["end_unix"],
                           sampled_application_bound_seconds=[first["start_unix"] - frame["frame_ts"],
                                                              first["end_unix"] - frame["frame_ts"]]))
        actual_frames.append(dict(step=step, **frame))

    legs = []
    for leg in block["legs"]:
        index = leg["leg"]
        row = leg["first_sample"]
        assert json.dumps(row, sort_keys=True) in sample_rows
        assert applied(row, expected_native(binding["captured_authority"], 2 * index + 2))
        assert row["member_positions"]["member_count"] == 1
        assert not row["member_positions"]["unresolved"]
        member = leg["first"]["member"]
        assert member == row["member_positions"]["targets"][0]
        distance = math.dist(member["position"], leg["first"]["predicted_region"]["position"])
        assert distance == leg["first"]["reporting_distance"] and distance < 0.1
        prior = expected_native(binding["captured_authority"], 2 * index + 1)
        allocation_time = writes[2 * index + 1]["frame_unix"]
        assert any(applied(candidate, prior) and candidate["member_positions"]["member_count"] == 0
                   and candidate["end_unix"] < allocation_time for candidate in samples)
        for held in leg["hold"]:
            assert json.dumps(held, sort_keys=True) in sample_rows
            assert applied(held, expected_native(binding["captured_authority"], 2 * index + 2))
        legs.append(dict(leg=index, generation=row["authority"]["Generation"],
                         placement_source=row["authority"]["PlacementSource"],
                         seed=row["authority"]["SpawnSeed"], member=member,
                         source_predicted_region=leg["first"]["predicted_region"],
                         first_position_distance_metres=distance,
                         first_sample_window_after_allocation_seconds=[row["start_unix"] - allocation_time,
                                                                       row["end_unix"] - allocation_time],
                         earlier_uninitialized_samples=len(leg["earlier_unqualified_positions"]),
                         held_samples=len(leg["hold"]),
                         images=[dict(path=image["path"], sha256=image["sha256"],
                                      capture_unix=[image["capture_start_unix"], image["capture_end_unix"]],
                                      before_sample_unix=[image["before"]["start_unix"], image["before"]["end_unix"]],
                                      after_sample_unix=[image["after"]["start_unix"], image["after"]["end_unix"]],
                                      before_geometry=image["before_geometry"], after_geometry=image["after_geometry"])
                                 for image in leg["images"]]))
        for image in leg["images"]:
            assert pin(Path(image["path"]))["sha256"] == image["sha256"]
            for observation in (image["before"], image["after"]):
                assert json.dumps(observation, sort_keys=True) in sample_rows
                assert applied(observation, expected_native(binding["captured_authority"], 2 * index + 2))
                actual = observation["member_positions"]["targets"]
                assert len(actual) == observation["member_positions"]["member_count"] == 1
                assert all(actual[0][key] == member[key] for key in ("member_token", "actor_handle", "owner", "entity_address"))
            assert image["before"]["end_unix"] <= image["capture_start_unix"]
            assert image["after"]["start_unix"] >= image["capture_end_unix"]
    assert seed_ready(block["legs"][1]["first_sample"])
    assert math.dist(legs[0]["member"]["position"], legs[1]["member"]["position"]) > 60
    assert math.dist(legs[1]["member"]["position"], legs[2]["member"]["position"]) > 46
    assert applied(block["restored"], expected_native(binding["captured_authority"], 7))

    frames_path = root / "evidence/actual-wire129.json"
    if frames_path.exists():
        assert json.loads(frames_path.read_text()) == actual_frames
    else:
        with frames_path.open("x") as stream:
            json.dump(actual_frames, stream, indent=2)
            stream.write("\n")
    video = directory / "continuous.mkv"
    video_metadata = json.loads(subprocess.check_output([
        "ffprobe", "-v", "error", "-show_entries", "format=duration,size:stream=codec_name,nb_frames,width,height",
        "-of", "json", str(video)], text=True))
    result = dict(
        id="actors-placement-visible-native129", status="native_spatial_comparison_and_owned_image_brackets_complete",
        owner_fields=[50, 52], native_read_samples=len(samples), writes=writes, legs=legs,
        native_restore=dict(authority=block["restored"]["authority"],
                            cached_generation=block["restored"]["cached_generation"],
                            observed_member_count=block["restored"]["member_positions"]["member_count"],
                            limit="Semantic authority restored with new generation5. The first restore sample has one member; original cohort identity/count settlement is not claimed."),
        visual_result="Originals show rendered Dreg companions: leg0 at10s/final, leg1 at3s/6s, leg2 at6s/10s/final. Full-owned member/camera brackets are independently retained for attribution review. First-position versus later AI travel is separate; no inventory/status changed before root review.",
        confounds=["Generation2/3/4 deliberately changes for each fresh allocation; every retiring zero cohort is observed before its allocation.",
                   "All three legs use count1 and attachment-1 synthetic setup; held AIObjective22 and selector6 do not receive independent grades.",
                   "First spatially initialized coherent owned-member sample is bounded, not the exact creation instant or a decoded navpoint vector.",
                   "PlacementSource own24/seed0 to donor27/seed0 changes only donor among selection inputs with required fresh generation. Seed0 to2 is tested only within the same actual donor27 ordered eligible list, also with required fresh generation.",
                   "No CandidateSet, initial74, policy, safe-floor, universal alive, AI walking or full original-cohort restoration claim."],
        video=pin(video), video_metadata=video_metadata,
        pins=[pin(root / "evidence/proof096.json"), pin(Path(proof["binding_file"])),
              pin(root / "evidence/prepared096.json"), pin(root / "evidence/fresh127.json"),
              pin(directory / "block006.json"), pin(directory / "samples-0.jsonl"),
              pin(root / "evidence/vitality-scale091.json"), pin(root / "evidence/vitality-restore100.json"),
              pin(root / "evidence/closed130.json"), pin(Path(proof["trace_path"])), pin(frames_path)]
    )
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(output=str(args.output), sha256=digest(args.output), samples=len(samples),
                         actual_whole_F1_writes=len(writes), legs=len(legs), visual_grade_pending_root=True)))


if __name__ == "__main__":
    main()
