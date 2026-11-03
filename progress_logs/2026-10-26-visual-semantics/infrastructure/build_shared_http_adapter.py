#!/usr/bin/env python3
"""Bounded remote validation/build of the root-reviewed private pair adapter."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/shared-tower/trial-001")
SOURCE = Path("/tmp/d1-visual-semantics-20261026/shared-check-source")
GO = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go"
ALLOWED = {"v2/internal/app/server.go", "v2/internal/http/server.go",
           "v2/internal/app/environment_pair_login.go", "v2/internal/app/environment_pair_login_test.go"}
TEST_FIXTURES = {"captures/ps3/analysis/20260913-multiplayer/player-readiness.json":
                 "df43345e23979fffe015458a0a19c3580ac78741bb086b1e0f8d8a3e71e19e4b"}


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--combined-source-receipt", type=Path)
    parser.add_argument("--resume-combined", action="store_true")
    parser.add_argument("--build-label")
    parser.add_argument("--binary-name")
    parser.add_argument("--tower-only", action="store_true")
    args = parser.parse_args()
    combined = args.combined_source_receipt is not None
    assert not args.resume_combined or combined
    combined_label = "server/shared-pair-build-002" if args.resume_combined else "server/shared-pair-build-001"
    if args.build_label:
        assert combined and args.build_label.startswith("shared-pair-build-") and "/" not in args.build_label
        combined_label = "server/" + args.build_label
    output = ROOT / (combined_label if combined else "server/shared-http-build-001")
    output.mkdir(mode=0o700)
    baseline = json.loads(Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/baseline-manifest.json").read_text())
    old = {row["path"]: row["sha256"] for row in baseline["files"]}
    current = {str(path.relative_to(SOURCE)): digest(path)
               for path in SOURCE.rglob("*") if path.is_file()}
    supplemental_fixtures = {name: sha for name, sha in current.items() if name in TEST_FIXTURES}
    assert all(sha == TEST_FIXTURES[name] for name, sha in supplemental_fixtures.items()), "test fixture hash mismatch"
    current = {name: sha for name, sha in current.items() if name not in supplemental_fixtures}
    changes = [{"path": name, "baseline_sha256": old.get(name), "private_sha256": current.get(name)}
               for name in sorted(set(old) | set(current)) if old.get(name) != current.get(name)]
    if combined:
        reviewed = json.loads(args.combined_source_receipt.read_text())
        assert reviewed["baseline"] == baseline["source_digest"], "reviewed baseline differs"
        expected_delta = {row["file"]: row for row in reviewed["files"]}
        assert len(expected_delta) == 9, "expected exactly the nine root-reviewed files"
        assert {row["path"] for row in changes} == set(expected_delta), "unexpected combined source delta"
        for change in changes:
            expected_file = expected_delta[change["path"]]
            assert change["private_sha256"] == expected_file["after_sha256"], "reviewed private hash mismatch"
            assert change["baseline_sha256"] == expected_file["before_sha256"], "reviewed baseline hash mismatch"
    else:
        assert {row["path"] for row in changes} == ALLOWED, "unexpected source delta"
    fixture = ROOT / "server/initial-shared-fixture.sqlite"
    expected = "fc56c67fe53ab50756db628797a362516576c0cff0424a78650b597a3438b844"
    assert digest(fixture) == expected, "immutable test fixture mismatch"
    environment = dict(os.environ, GOMAXPROCS="2", GOCACHE="/home/nickgregory/.cache/go-build",
                       GOTMPDIR="/tmp/d1-visual-semantics-20261026/shared-check-tmp",
                       TMPDIR="/tmp/d1-visual-semantics-20261026/shared-check-tmp", SQLITE_TMPDIR="/tmp",
                       ENVIRONMENT_SHARED_FIXTURE_DB=str(fixture))
    binary = ROOT / ("server/bin/d1-v2-server-shared-pair" if combined else "server/bin/d1-v2-server-shared-http")
    if args.binary_name:
        assert combined and args.binary_name.startswith("d1-v2-server-shared-pair") and "/" not in args.binary_name
        binary = ROOT / "server/bin" / args.binary_name
    binary.parent.mkdir(exist_ok=True)
    jobs = [
        ("private-pair", [GO, "test", "-p", "2", "./v2/internal/app", "-run", "^TestEnvironmentPairSignOn", "-count=1"]),
        ("http-signon-auth", [GO, "test", "-p", "2", "./v2/internal/http", "-run", "Test(SignOn|DemonwareAuth|ContentManifestHandlerOnSignOnHost)", "-count=1"]),
        ("auth-configuration", [GO, "test", "-p", "2", "./v2/internal/app", "-run", "^TestAuthenticationConfigurationFailsClosed$", "-count=1"]),
        ("db-login-account-scope", [GO, "test", "-p", "2", "./v2/internal/db", "-run", "^Test(LoginIdentityPersistence|AccountViewsSelectIndependently|BoundInventoryCannotMutateAnotherAccount|ConcurrentFirstRPCNLoginKeepsOneIdentity)$", "-count=1"]),
        ("build", [GO, "build", "-p", "2", "-o", str(binary), "./v2/cmd/d1-v2-server"]),
    ]
    if combined:
        jobs[:0] = [
            ("private-pair-controls", [GO, "test", "-p", "2", "./v2/internal/bap", "-run", "^TestEnvironmentPair", "-count=1"]),
            ("tower-publication-peers", [GO, "test", "-p", "2", "./v2/internal/bap", "-run", "Test(TowerPlayer|TowerWorldHostReportsGuestSense|PublicPeer|StrikePublicPeer|InitialParticipation|ParticipationRejects|ParticipationNames|FireteamParticipation|SharedTowerPlayerBatch)", "-count=1"]),
        ]
    if args.tower_only:
        assert combined and not args.resume_combined
        jobs = [job for job in jobs if job[0] in {"private-pair-controls", "tower-publication-peers", "build"}]
    results = []
    if args.resume_combined:
        prior_path = ROOT / "server/shared-pair-build-001/receipt.json"
        prior = json.loads(prior_path.read_text())
        assert prior["source_delta"] == changes, "source changed since successful private controls test"
        completed = next(job for job in prior["jobs"] if job["name"] == "private-pair-controls")
        assert completed["exit_code"] == 0 and digest(Path(completed["log"])) == completed["log_sha256"]
        results.append({**completed, "reused_from": str(prior_path)})
        jobs = [job for job in jobs if job[0] != "private-pair-controls"]
    for name, command in jobs:
        started = time.monotonic()
        log = output / (name + ".log")
        with log.open("xb") as stream:
            result = subprocess.run(command, cwd=SOURCE, env=environment, stdout=stream, stderr=subprocess.STDOUT)
        results.append({"name": name, "command": command, "exit_code": result.returncode,
                        "elapsed_seconds": round(time.monotonic() - started, 3),
                        "log": str(log), "log_sha256": digest(log)})
        if result.returncode != 0:
            break
    receipt = {"source": str(SOURCE), "baseline_digest": baseline["source_digest"], "source_delta": changes,
               "private_source_manifest_digest": hashlib.sha256(json.dumps(current, sort_keys=True).encode()).hexdigest(),
               "supplemental_test_fixtures": supplemental_fixtures,
               "fixture_input_sha256": expected, "fixture_unchanged": digest(fixture) == expected,
               "toolchain": subprocess.check_output([GO, "version"], text=True).strip(),
               "GOMAXPROCS": 2, "jobs": results,
               "passed": len(results) == len(jobs) + int(args.resume_combined) and all(row["exit_code"] == 0 for row in results),
               "binary": str(binary), "binary_sha256": digest(binary) if binary.exists() else None,
               "scope": "private pair HTTP source-IP test routing only; no native login/gameplay acceptance"}
    if combined:
        receipt["scope"] = "root-reviewed private HTTP+Name/Team-only variant; no native effect acceptance"
        receipt["reviewed_source_receipt"] = {"path": str(args.combined_source_receipt), "sha256": digest(args.combined_source_receipt)}
    if args.tower_only:
        receipt["unchanged_http_auth_checks"] = "Previously passed shared-pair-build-002; four app/http file hashes remain unchanged. This pass targets the two changed private BAP files, existing Tower/peer checks and separate build."
    (output / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"passed": receipt["passed"], "jobs": [{k: row[k] for k in ["name", "exit_code", "elapsed_seconds"]} for row in results],
                      "binary_sha256": receipt["binary_sha256"], "receipt": str(output / "receipt.json")}))
    raise SystemExit(0 if receipt["passed"] else 1)


if __name__ == "__main__":
    main()
