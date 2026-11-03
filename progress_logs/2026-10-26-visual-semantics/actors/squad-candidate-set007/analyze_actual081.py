"""Recompute the closed CandidateSet block from originals; no runtime access."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def identity(member):
    return {key: member[key] for key in (
        "member_token", "actor_handle", "owner", "entity_address")}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--ram", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path[:0] = [str(args.tools), str(args.root),
                   str(args.ram / "observers/actors/ai-objective-reference003")]
    from decode_candidate004 import RecordDecoder
    from written_candidate004 import written_frame

    folder = args.ram / "observations/candidate-actual002"
    block_path = folder / "block004.json"
    proof_path = args.root / "evidence/proof077.json"
    binding_path = args.root / "evidence/native-binding077.json"
    block = json.loads(block_path.read_text())
    proof = json.loads(proof_path.read_text())
    binding = json.loads(binding_path.read_text())
    assert block["status"] == "completed" and not block["uncertain"]
    assert block["last_accepted_step"] == 3
    assert [row["step"] for row in block["writes"]] == [1, 2, 3]
    assert [row["step"] for row in block["legs"]] == [0, 2]

    states = {}
    for step in range(4):
        state = copy.deepcopy(binding["captured_authority"])
        if step == 1:
            state.update(Generation=2, DesiredMemberCounts=[0])
        elif step == 2:
            state.update(Generation=2, MemberSelection=[1, 0, 0, 0])
        elif step == 3:
            state["Generation"] = 3
        states[step] = state

    def sample_guard(sample, step, *, applied=True):
        assert sample.get("qualified", sample.get("status") == "sample")
        assert sample["process"] == binding["process"]
        assert sample["guardian"] == binding["guardian"]
        assert sample["authority"] == states[step]
        assert sample["writes"] == sample["guest_calls"] == 0
        if applied:
            assert sample["generation_applied"]

    inputs = {str(path): sha(path) for path in (
        block_path, proof_path, binding_path,
        args.root / "evidence/closure080.json",
        args.root / "evidence/view078-reviewed.json",
        Path(proof["trace_path"]), Path(proof["native_elf"]),
    )}
    raw_counts = {step: 0 for step in states}
    raw_count = 0
    ticks = []
    for part in block["sampler_parts"]:
        path = Path(part)
        inputs[str(path)] = sha(path)
        for line in path.read_text().splitlines():
            sample = json.loads(line)
            assert sample["status"] == "sample", sample
            matches = [step for step, state in states.items()
                       if sample["authority"] == state]
            assert len(matches) == 1
            sample_guard(sample, matches[0], applied=False)
            raw_counts[matches[0]] += 1
            raw_count += 1
            ticks.append(sample["tick"])
    assert ticks[-1] > ticks[0]

    decoder = RecordDecoder(proof["native_elf"])
    wire = []
    for write in block["writes"]:
        step = write["step"]
        receipt = write["receipt"]
        request_path = folder / (receipt["case_id"] + ".request.json")
        receipt_path = folder / (receipt["case_id"] + ".receipt.json")
        assert sha(request_path) == receipt["request_sha256"]
        request = json.loads(request_path.read_text())
        assert all(receipt["request"].get(key) == value for key, value in request.items())
        # Go's diagnostic receipt spells out these unused pointer fields;
        # the original request bytes remain pinned by their independent hash.
        extras = {"setup_state": None, "parameters": None}
        if step == 3:
            extras.update(field="", value=None)
        assert {key: value for key, value in receipt["request"].items()
                if key not in request} == extras
        assert json.loads(receipt_path.read_text()) == receipt
        assert receipt["status"] == "written"
        assert receipt["source_digest"] == proof["source_digest"]
        assert receipt["binary_sha256"] == proof["binary_sha256"]
        inputs.update({str(request_path): sha(request_path),
                       str(receipt_path): sha(receipt_path)})
        frame = written_frame(proof, receipt)
        assert frame == write["frame"]
        decoded = decoder.decode(frame["record"])
        assert decoded == write["decoded"]
        wanted = states[step]
        assert decoded["member_selection"] == wanted["MemberSelection"]
        assert decoded["generation"] == wanted["Generation"]
        assert decoded["counts"] == wanted["DesiredMemberCounts"]
        assert decoded["seed"] == wanted["SpawnSeed"]
        assert decoded["AIObjective"] == wanted["AIObjective"]
        assert decoded["selector"] == wanted["Unknown68"] == 8
        assert decoded["attachment"] == wanted["ObjectiveAttachment"] == 5
        assert frame["frame_ts"] * 1000 <= receipt["result"]["write_deadline_unix_milli"]
        wire.append(dict(
            step=step, frame_order=frame["frame_order"],
            frame_ts=frame["frame_ts"], context=frame["context"],
            epoch=frame["epoch"], sequence=frame["sequence"],
            whole_envelope_sha256=hashlib.sha256(
                bytes.fromhex(frame["whole_envelope_hex"])).hexdigest(),
            body_sha256=frame["body_sha256"],
            record_bits=decoded["consumed_bits"],
            record_sha256=hashlib.sha256(
                bytes.fromhex(frame["record"]["payload_hex"])).hexdigest(),
            selection=decoded["member_selection"],
            generation=decoded["generation"], counts=decoded["counts"],
            seed=decoded["seed"], selector=decoded["selector"],
            attachment=decoded["attachment"],
        ))

    legs = []
    for leg in block["legs"]:
        step = leg["step"]
        member = identity(leg["member"])
        for sample in leg["hold"]:
            sample_guard(sample, step)
            assert sample["member_positions"]["member_count"] == 1
            targets = sample["member_positions"]["targets"]
            assert len(targets) == 1 and identity(targets[0]) == member
            content = sample["selected_member_content"]
            assert len(content) == 1
            assert content[0]["actual_template"] == leg["template"]
            assert content[0]["selected_template_matches"]
            assert content[0]["owner"] == member["owner"]
        originals = []
        for image in leg["images"]:
            path = Path(image["path"])
            assert sha(path) == image["sha256"]
            for side in ("before", "after"):
                sample_guard(image[side], step)
                assert identity(image[side]["member_positions"]["targets"][0]) == member
            assert image["before"]["end_unix"] <= image["capture_start_unix"]
            assert image["capture_end_unix"] <= image["after"]["start_unix"]
            inputs[str(path)] = sha(path)
            originals.append(dict(path=str(path), sha256=sha(path),
                                  capture_start_unix=image["capture_start_unix"],
                                  capture_end_unix=image["capture_end_unix"],
                                  before_geometry=image["before_geometry"],
                                  after_geometry=image["after_geometry"]))
        assert len(originals) == 4
        duration = leg["images"][-1]["after"]["end_unix"] - leg["hold"][0]["start_unix"]
        assert duration >= 12
        legs.append(dict(step=step, template=leg["template"], member=member,
                         hold_samples=len(leg["hold"]), sampled_seconds=duration,
                         first_position=leg["member"]["position"], originals=originals))
    assert legs[0]["member"] != legs[1]["member"]
    sample_guard(block["retired"], 1)
    assert block["retired"]["member_positions"]["member_count"] == 0
    sample_guard(block["first_B"], 2)
    sample_guard(block["restored"], 3)
    closure = json.loads((args.root / "evidence/closure080.json").read_text())
    assert closure["vitality_restore"]["returncode"] == 0
    assert closure["final_vitality"]["state"]["owner"] == binding["guardian"]
    assert closure["final_vitality"]["state"]["limits"] == [65.0, 65.0, 85.0, 85.0]
    status_wrapper = json.loads(closure["control_status"]["stdout"])
    status = json.loads(status_wrapper["stdout"])
    assert status["processes"] == [] and status["tracked_pid"] is None
    for name in ("d1-actors-crota-candidate007-client", "d1-actors-crota-candidate007-server"):
        state = closure[name]["State"]
        assert state["Status"] == "exited" and state["Pid"] == 0
        assert not state["Running"] and not state["OOMKilled"]

    report = dict(
        status="native_and_whole_wire_reproduced_visual_obligation_unresolved",
        inputs=inputs, raw_sample_count=raw_count, samples_by_step=raw_counts,
        process=binding["process"], guardian=binding["guardian"],
        tick_first=ticks[0], tick_last=ticks[-1], wire=wire, legs=legs,
        first_B=dict(start_unix=block["first_B"]["start_unix"],
                     end_unix=block["first_B"]["end_unix"],
                     members=block["first_B"]["member_positions"]["targets"],
                     content=block["first_B"]["selected_member_content"]),
        restored=dict(start_unix=block["restored"]["start_unix"],
                      end_unix=block["restored"]["end_unix"],
                      content=block["restored"]["selected_member_content"]),
        closure=dict(native_processes=[], tracked_pid=None,
                     vitality_limits=[65.0, 65.0, 85.0, 85.0],
                     original_audio_sha256=closure["audio_restored_sha256"]),
        visual_limit="The setup Knight is visibly attributable in original078. Measured originals are architecturally occluded; no attributable rendered Wizard or model-change visual grade.",
        restoration_limit="Captured semantic authority plus fresh generation3; no original cohort, position, AI-state or immediate rendered reversal claim.",
    )
    args.output.write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps(dict(status=report["status"], raw_samples=raw_count,
                          hold_samples=[leg["hold_samples"] for leg in legs],
                          output=str(args.output), sha256=sha(args.output))))


if __name__ == "__main__":
    main()
