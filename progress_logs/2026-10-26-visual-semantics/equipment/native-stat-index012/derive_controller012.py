#!/usr/bin/env python3
"""Bind the retained one-round controller to the owned012 host and fixed phases."""
from pathlib import Path

OWN = Path(__file__).resolve().parent
SOURCE = OWN.parent / "re-world-stats-006"


def once(text, old, new):
    assert text.count(old) == 1, old[:100]
    return text.replace(old, new)


def main():
    text = (SOURCE / "run_attack_A005_visible.py").read_text()
    start = text.index("ROOT = Path(")
    stop = text.index("\n\ndef require_A_source", start)
    text = text[:start] + '''ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001")
CASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004/subject/stat-index012")
SOURCE_HOST = ROOT / "server/stat-index012/source"
SOURCE_GUEST = "/run/server/stat-index012/source"
NATIVE = "/run/evidence/stat-index012"
CLIENT = "d1-equipment-publicslots004-subject"
CLIENT_ID = "1971b641bfa94a3a562105233aa39086c467c3bec481cdda512c51d82d5040cf"
EXEC = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "PYTHONPATH=/run/server/stat-index012/source:/run/tools",
        "-e", "XDG_CONFIG_HOME=/run/client", "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT]
CONTROL = "/run/tools/rpcs3ctl.py"
PROOF_SHA = "f3ef61a1216b3e17c183103dae956ba6491a225d698e85cfd53e2992847cc2ab"
''' + text[stop:]
    start = text.index("def require_A_source(")
    stop = text.index("\n\ndef require_nonlethal_hit", start)
    text = text[:start] + '''def require_index_source(row, guardian, phase):
    raw = (SOURCE_HOST / "producer-native-proof013.json").read_bytes()
    if hashlib.sha256(raw).hexdigest() != PROOF_SHA:
        raise RuntimeError("qualified producer proof differs")
    expected = [dict(index=index, value=value) for index, value in json.loads(raw)["outputs"][phase]["primary_pairs"]]
    world = row["world_source"]
    if (row["player_owner"] != guardian or row["item_runtime_key"] != "60000019d4484597"
            or row["weapon_snapshot"]["active_slot"] != 0
            or not world["world_and_assembled_vectors_equal"]
            or world["world_primary_stats"] != expected
            or world["assembled_primary_stats"] != expected
            or (row["provider_output_words"][8] >> 8) & 255 != 1):
        raise RuntimeError("exact active Marshal Index/source/guardian differs")
    ratings = (world["materialized_attack_rating"], row["item_rating"], row["provider_rating"])
    if any(not math.isfinite(value) or value < 0 for value in ratings):
        raise RuntimeError("invalid source-qualified rating observation")
    if phase in ("A", "A2") and ratings != (20.0, 20.0, 20.0):
        raise RuntimeError("held Index11/Value100 does not match the prior qualified rating")
    # The empty-entry phase's derived ratings are observations, not guessed
    # fallback semantics. All original ownership/component/native read guards
    # remain in the unchanged source readers.
    primary = row["weapon_snapshot"]["weapons"][0]
    if primary["loaded"] < 1 or primary["definition"] != "80a6a09d":
        raise RuntimeError("no qualified ordinary Primary round")
    return primary
''' + text[stop:]
    text = once(text, '    parser.add_argument("--pid", required=True, type=int)',
                '    parser.add_argument("--phase", required=True, choices=("A", "B", "A2"))\n    parser.add_argument("--pid", required=True, type=int)')
    text = once(text, '    output = PHASE / "calibration"',
                '    record = json.loads(subprocess.check_output(["docker", "inspect", CLIENT]))[0]\n'
                '    if record["Id"] != CLIENT_ID or not record["State"]["Running"]:\n'
                '        raise RuntimeError("owned subject container lifetime differs")\n'
                '    PHASE = CASE / ("phase-" + args.phase)\n'
                '    output = PHASE / "calibration"')
    text = text.replace('guest = NATIVE + "/phase-A/calibration"', 'guest = NATIVE + "/phase-" + args.phase + "/calibration"')
    text = text.replace('B_ran=False,', 'phase=args.phase,')
    text = text.replace('require_A_source(before, args.guardian)', 'require_index_source(before, args.guardian, args.phase)')
    text = text.replace('require_A_source(immediate, args.guardian)', 'require_index_source(immediate, args.guardian, args.phase)')
    text = text.replace('require_A_source(after, args.guardian)', 'require_index_source(after, args.guardian, args.phase)')
    text = text.replace('NATIVE + "/source/', 'SOURCE_GUEST + "/')
    text = text.replace('str(ROOT.parent / "shared/tools")', 'str(SOURCE_HOST) + ":/tmp/d1-visual-semantics-20261026/source/tools"')
    text = once(text, 'str(CASE / "source/guard_original_attack_A.py")', 'str(SOURCE_HOST / "guard_original_index012.py")')
    text = once(text, '"--phase", str(PHASE)], "original-A-guard")', '"--phase", str(PHASE), "--leg", args.phase], "original-index-guard")')
    text = text.replace('str(CASE / "source/submit_attack_shanks_request.py")', 'str(SOURCE_HOST / "submit_index012_encounter.py")')
    text = once(text, 'action, "--session-id", args.session]', 'action, "--phase", args.phase, "--session-id", args.session]')
    text = text.replace('ordinary-A.mp4', 'ordinary-index.mp4')
    text = text.replace('refused_no_retry_no_B', 'refused_no_retry')
    text = text.replace('This is not the B activation receipt. ', '')
    text = once(text, '"""Capture the qualified foreground cue, then one ordinary A pulse; never B."""',
                '"""Capture one exact012phase and one ordinary round; no mutation retry."""')
    (OWN / "readers/run_index012_visible.py").write_text(text)

    text = (SOURCE / "submit_attack_shanks_request.py").read_text()
    text = once(text, 'from prepare_attack_lair_trial_002 import CASE, ROOT, EXTRA', '''ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001")
INPUTS = ROOT / "server/stat-index012"
EXTRA = INPUTS / "request.json"
CLIENT_CASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004/subject/stat-index012")
SERVER_CASE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/native-stat-index012/runtime012")''')
    text = once(text, '    parser.add_argument("--session-id", required=True)',
                '    parser.add_argument("--phase", required=True, choices=("A", "B", "A2"))\n    parser.add_argument("--session-id", required=True)')
    text = text.replace('(CASE / "active-inputs.json")', '(INPUTS / "active-phase.json")')
    text = text.replace('out = CASE / ("phase-" + phase)', 'out = CLIENT_CASE / ("phase-" + phase)\n    if phase != args.phase: raise RuntimeError("exact active phase differs")')
    text = text.replace('equipment-attack-phase.json', 'equipment-stat-index-phase.json')
    text = text.replace('"attack-shanks-"', '"stat-index-shanks-"')
    text = text.replace('journal = CASE.parent / "shanks-publications.jsonl"', 'journal = SERVER_CASE / "stat-index012/encounter-publications.jsonl"')
    (OWN / "readers/submit_index012_encounter.py").write_text(text)


if __name__ == "__main__":
    main()
