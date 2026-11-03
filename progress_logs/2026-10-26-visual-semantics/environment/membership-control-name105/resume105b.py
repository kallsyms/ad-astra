"""Resume unchanged105b checks after its serialization-log basename typo.

Both actual pre/post helper commands already exited0. Preserve their output
and the failed runner; compare the exact outputs and run only pending checks.
"""
import hashlib
import json

import run105b as RUN


def main():
    RUN.inputs("before")
    after = RUN.inputs("after")
    old = (RUN.EVIDENCE / "serialize-before105b.log").read_bytes()
    new = (RUN.EVIDENCE / "serialize-after105b.log").read_bytes()
    assert old == new
    cases = [json.loads(line) for line in new.splitlines()]
    assert len(cases) == 4
    for row in cases:
        assert len(bytes.fromhex(row["wire_hex"])) == 12
        assert row["wire_hex"] == row["reencoded_hex"]
        assert "Counter" in row["legacy_json"] and "Unknown04" not in row["legacy_json"]
    comparison = dict(status="byte-exact pre/post wire and legacy JSON", cases=cases,
        before_and_after_sha256=hashlib.sha256(new).hexdigest(),
        scope="Actual old/new package methods with identical literal legacy JSON; unchanged completed outputs reused after runner-only path correction.")
    serialized = RUN.EVIDENCE / "serialization105b.json"
    serialized.write_text(json.dumps(comparison, indent=2) + "\n")
    checks = [RUN.execute("reconnect-tests", after,
        ["go", "test", "-p", "2", "./v2/internal/bap", "-count=1", "-json", "-run",
         "^(TestActivityReconnectReusesOnlyClosedAdmission|TestMissionReconnectPublishesWithoutWorldHeartbeat|TestCheckpointQueenCapturedAcquisitionStates|TestLairGlobalRegistrationSurvivesAdmissionFailureAndLocalTravel)$"])]
    checks.append(RUN.execute("staticcheck", after,
        ["go", "run", "-p", "2", "honnef.co/go/tools/cmd/staticcheck@v0.8.1", "./v2/internal/bap"]))
    RUN.inputs("before")
    RUN.inputs("after")
    result = dict(status="PASS", checks=checks,
        serialization_sha256=hashlib.sha256(serialized.read_bytes()).hexdigest(),
        serialization_output_sha256=hashlib.sha256(new).hexdigest(),
        exact_source_manifests_unchanged=True, no_runtime_or_new_mirrored_name_tests=True,
        failures_preserved=["105 compile identified two additional existing test callers; fixed mechanically in105b.",
                            "105b runner read105 log basename after both105b serialization commands succeeded; this continuation corrects metadata paths only."],
        validation_limit="Qualified pure101 plus exact five-file field/caller/test rename. Other current drafts excluded; no full current-tree suite/runtime claim.")
    output = RUN.EVIDENCE / "validation105b.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(), status="PASS")), flush=True)


if __name__ == "__main__":
    main()
