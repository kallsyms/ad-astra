"""Join the three finite Index012 measurements; never controls the client."""

import hashlib
import json
from pathlib import Path
import sys


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001")
SERVER = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/native-stat-index012/runtime012/retry016")
CLIENT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004/subject/stat-index012/retry016")
SOURCE = ROOT / "server/stat-index012/source016"
sys.path[:0] = [str(SOURCE), "/tmp/d1-visual-semantics-20261026/source/tools"]
from guard_original_index012 import Reader, qualify
from canonical_decoder012 import canonical_decoder


def read(path):
    return json.loads(path.read_text())


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def feedback(trace, shot, schemas, native):
    found = []
    for line in trace.open():
        frame = json.loads(line)
        if (frame.get("direction") != "client_to_server" or frame.get("id") != 8
                or not -.3 <= frame["frame_ts"] - shot <= 4):
            continue
        body = bytes.fromhex(frame["payload_hex"])
        if len(body) < 21 or int.from_bytes(body[9:13], "big") != 6:
            continue
        assert len(body) <= 16384 and body[17:21] == bytes(4)
        bits = Reader(body[21:])
        prefix = bits.u(10)
        selected, count = [], 0
        while bits.u(1):
            count += 1
            assert count <= 64
            key, family, index = bits.u(32), bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1) == 1
            fields = native.read(bits, schemas[str(family)])
            sequence = bits.u(32)
            if (key, family, index) == (0x4c63792c, 2, 28):
                selected.append(dict(sequence=sequence, fields={str(i): fields[i] for i in (8, 9, 10)}))
        padding = bits.remaining()
        assert padding <= 7 and bits.u(padding) == 0
        if selected:
            found.append(dict(frame=frame["frame_order"], conn=frame["conn_index"],
                              seconds_after_shot=frame["frame_ts"] - shot,
                              whole_payload_sha256=hashlib.sha256(body).hexdigest(),
                              whole_payload_bytes=len(body), complete_batch_count=count,
                              zero_padding_bits=padding, prefix=prefix, selected_target=selected))
    assert found, "No complete selected-target feedback in the finite shot window"
    return found


def main():
    schemas = read(SERVER / "sense-schemas016.json")
    native = canonical_decoder()
    producer = read(SOURCE / "producer-native-proof013.json")
    phases, originals = {}, []
    for leg, visible in (("A", 66), ("B", 21), ("A2", 66)):
        directory = CLIENT / ("phase-" + leg) / "calibration"
        observation = read(directory / "observations.json")
        assert observation["native_nonlethal_single_round_observed"]
        assert observation["shot_pulses_submitted"] == 1 and observation["video_exit_code"] == 0
        owned = [read(directory / (name + ".json")) for name in ("owned-before", "owned-immediate", "owned-after")]
        before = read(directory / "target-final-before.json")
        after = [read(directory / ("target-after-" + str(i) + ".json")) for i in range(3)]
        vector = [dict(index=i, value=v) for i, v in producer["outputs"][leg]["primary_pairs"]]
        assert sum(row["index"] == 11 for row in vector) == (0 if leg == "B" else 1)
        for row in owned:
            assert row["player_owner"] == observation["guardian"]
            assert row["all_component_and_source_readbacks_held"]
            assert row["world_source"]["world_primary_stats"] == vector
            assert row["world_source"]["assembled_primary_stats"] == vector
            assert row["item_runtime_key"] == "60000019d4484597"
            assert row["weapon_snapshot"]["active_slot"] == 0
            assert row["weapon_adjustment_word"] == "00000000"
            assert row["weapon_configured_method_reference"][1] == 100
        ammo = [row["weapon_snapshot"]["weapons"][0] for row in owned]
        assert [row["loaded"] for row in ammo] == [22, 22, 21]
        assert all(row["reserve"] == 189 for row in ammo)
        assert all(row["weapon_owner"] == ammo[0]["weapon_owner"] and
                   row["state_handle"] == ammo[0]["state_handle"] for row in ammo)
        target = before["targets"]["28"]
        assert target["body"]["fractions"] == [1., 1., 1., 1.]
        for row in after:
            current = row["targets"]["28"]
            for key in ("owner", "fixed_actor_handle", "received_generation"):
                assert current[key] == target[key]
            assert current["received_generation"] == 1
            assert row["selected_provider"]["effective_target_rating"] == 8
            assert 10 <= row["selected_geometry"]["distance_m"] <= 18
        fractions = [row["targets"]["28"]["body"]["fractions"] for row in after]
        assert all(row == fractions[0] for row in fractions)
        expected_fraction = 0.8165327310562134 if leg == "B" else 0.4155730605125427
        assert fractions[0] == [expected_fraction, 1., expected_fraction, 1.]
        prefix = (directory / "original-prefix.jsonl").read_bytes()
        wire = qualify(prefix, owned[0], leg, producer, native)
        shots = feedback(SERVER / ("phase-" + leg) / "server/traces/decrypted_bap.jsonl",
                         observation["shot_submitted_at"], schemas, native)
        assist = CLIENT / ("phase-" + leg) / ("player-combined-" + ("A2-016" if leg == "A2" else "B016") + ".jsonl")
        assist_window = []
        if assist.exists():
            assist_window = [read_row for line in assist.open()
                             if (read_row := json.loads(line)).get("status") == "observed"
                             and abs(read_row["time"] - observation["shot_submitted_at"]) <= 2]
            assert assist_window and all(row["owner"] == observation["guardian"] and
                                         row["limits"] == [6500., 6500., 8500., 8500.]
                                         for row in assist_window)
        phases[leg] = dict(index=-1 if leg == "B" else 11, value=100,
                           native_pid=observation["pid"], guardian=observation["guardian"],
                           activity_session=observation["session"], target=target,
                           shot_at=observation["shot_submitted_at"],
                           actual_ratings=[[r["world_source"]["materialized_attack_rating"],
                                            r["item_rating"], r["provider_rating"]] for r in owned],
                           all16=vector, ammo=[{k:r[k] for k in ("loaded", "reserve", "weapon_owner", "state_handle")} for r in ammo],
                           before_range=before["selected_geometry"]["distance_m"],
                           after_ranges=[r["selected_geometry"]["distance_m"] for r in after],
                           all_three_after_body=fractions, visible_white_number=visible,
                           original_wire=wire, actual_selected_feedback=shots,
                           combined_assist_window_rows=len(assist_window), directory=str(directory))
        for name in ("pre-shot-view.png", "after-0.png"):
            path = directory / name
            originals.append(dict(phase=leg, path=str(path), sha256=digest(path), bytes=path.stat().st_size))
    result = dict(status="bounded_A_B_A2_measurements_and_originals_reviewed",
                  field="NativeStat.Index", source_id="sym_59512c22bbdc830d1c547b71",
                  owner_row="equipment declarations1610", phases=phases, selected_originals=originals,
                  limits=["Distinct server/admission/target lifetimes in preserved emulator25505; no same-actor in-place ABA claim.",
                          "A used refresh-only assistance. B/A2 used identical guarded100x+refresh. A2 restores A exactly under B assistance.",
                          "Only Index11 versus source-qualified empty entry-1 with Value100 and this Marshal/rating8 target/range is qualified.",
                          "Feedback fields are raw native codec values; no unproved float quantizer equivalence.",
                          "A015 missed shot/respawn/lost-allocation and setup refusals remain separate, unchanged evidence."])
    target_path = SERVER / "proof016.json"
    with target_path.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(path=str(target_path), sha256=digest(target_path), phases=list(phases), originals=originals)))


if __name__ == "__main__":
    main()
