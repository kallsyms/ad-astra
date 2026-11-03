"""Reproduce the closed009 pre-treatment stop without replaying any request."""

from collections import Counter
import hashlib
import json
from pathlib import Path


HERE = Path(__file__).resolve().parent
ACTUAL = HERE / "actual009"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    block = json.loads((ACTUAL / "block004.json").read_text())
    closure = json.loads((ACTUAL / "closure133.json").read_text())
    assert block["status"] == "stopped" and block["writes"] == []
    assert block["last_accepted_step"] == 0 and not block["uncertain"]
    assert block["sampler_restarts"] == 2
    assert closure["field_writes"] == 0 and closure["capture_only"]
    samples, failures = [], []
    for path in sorted(ACTUAL.glob("samples-*.jsonl")):
        for line in path.read_text().splitlines():
            row = json.loads(line)
            if row["status"] == "sample":
                samples.append(row)
            else:
                failures.append(dict(file=path.name, **row))
    resumes = [json.loads(path.read_text())
               for path in sorted(ACTUAL.glob("resume-*.json"))]
    assert len(samples) == 29 and len(resumes) == 2
    assert len(failures) == 3
    identities, flags = set(), Counter()
    for row in samples + resumes:
        assert row["process"] == [49, 182036647]
        assert row["guardian"] == 1190887424
        assert row["authority"]["Generation"] == 1
        assert row["authority"]["MemberSelection"] == [0, 0, 0, 0]
        assert row["authority"]["DesiredMemberCounts"] == [1]
        members = row["member_positions"]["targets"]
        contents = row["selected_member_content"]
        assert len(members) == len(contents) == 1
        member, content = members[0], contents[0]
        assert content["actual_template"] == "810964df"
        assert content["selected_template_matches"]
        target = content["target"]
        identities.add((member["member_token"], member["actor_handle"],
                        member["owner"], member["entity_address"],
                        target["unit_handle"], target["unit"], target["definition"]))
        if row in samples:
            flags[member["entity_flags"]] += 1
    assert len(identities) == 1
    assert flags == {"0009e020": 27, "0009c020": 2}
    paths = sorted(path for path in ACTUAL.iterdir() if path.is_file())
    result = dict(
        status="closed_pre_treatment_reader_stop",
        candidate_field=62,
        current_status="inconclusive_unchanged",
        native=[49, 182036647],
        guardian=1190887424,
        field_writes=0,
        capture_only=True,
        measured_A_hold_completed=False,
        wizard_allocated=False,
        accepted_samples=len(samples),
        fresh_full_binding_resumes=len(resumes),
        stable_identity=list(identities.pop()),
        observed_entity_flags=dict(flags),
        failures=failures,
        source_diagnosis=[
            "current_target initial lifetime check combines flags whitelist with full owner equality.",
            "Its final coherence check combines flags/owner/resource-handle tuple equality with resolved-address equality.",
            "The Candidate reader also compares the complete returned target dict at its final bracket, including the content backing address.",
            "Accepted originals show 9e020/9c020 flag transitions under the same actor, entity owner, resource handle, backing address and template.",
        ],
        limits=[
            "Failed reads serialize exception text only, not the rejected tuple. The exact differing failure field is unavailable.",
            "No claim that owner changed, compaction occurred, or unlisted flags were present at a refusal.",
            "The visible close Knight does not establish a Wizard endpoint or CandidateSet visual effect.",
            "In-life assist restoration was not verified; native and both containers terminated. See closure133.",
        ],
        archive=json.loads((HERE / "archive134.json").read_text()),
        input_pins=[dict(path=path.relative_to(HERE).as_posix(),
                         bytes=path.stat().st_size, sha256=digest(path)) for path in paths],
    )
    path = HERE / "result135.json"
    path.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(path=str(path), sha256=digest(path),
                         samples=len(samples), field_writes=0)))


if __name__ == "__main__":
    main()
