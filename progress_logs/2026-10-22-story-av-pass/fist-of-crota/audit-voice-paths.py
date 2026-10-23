"""Bounded source audit for the four direct VO banks, independent of runtime.

Uses the existing raw-bank verifier and patched wwiser field locations. Music
membership is deliberately left unresolved; this is not a playback simulator.
Run on a3950x with the owned source/tools directory on PYTHONPATH.
"""
import copy
import hashlib
import json
import struct
import sys
from pathlib import Path

from wwise_music_semantics import bank_objects, xml_bank_roots

root = Path(sys.argv[1])
bundle_path = root / "mission-bundle-full-text.json"
xml_path = root / "mission-audio/banks/all-fixed.xml"
bundle = json.loads(bundle_path.read_text())
qualified = copy.deepcopy(bundle)
audits = []

for bank in xml_bank_roots(xml_path):
    bank_path = root / "mission-audio/banks" / bank.attrib["filename"]
    raw = bank_path.read_bytes()
    order, version, raw_objects = bank_objects(raw)
    objects = {}
    for obj in bank.findall(".//object"):
        identity = obj.find("field[@name='ulID']")
        if identity is not None:
            objects[int(identity.attrib["value"])] = obj

    def checked_word(obj, name, width=4):
        field = obj.find(f".//field[@name='{name}']")
        assert field is not None
        offset, value = int(field.attrib["offset"]), int(field.attrib["value"])
        identity = int(obj.find("field[@name='ulID']").attrib["value"])
        extent = raw_objects[identity]
        assert extent["offset"] <= offset < offset + width <= extent["end"]
        actual = struct.unpack_from(order + ("H" if width == 2 else "I"), raw, offset)[0]
        assert actual == value
        return value, offset

    for event_id, event in objects.items():
        if event.attrib["name"] != "CAkEvent":
            continue
        count, _ = checked_word(event, "ulActionListSize")
        assert count == 1
        action_id, action_offset = checked_word(event, "ulActionID")
        action = objects[action_id]
        assert action.attrib["name"] == "CAkActionPlay"
        action_type, _ = checked_word(action, "ulActionType", 2)
        assert action_type == 0x0403
        sound_id, target_offset = checked_word(action, "idExt")
        sound = objects[sound_id]
        assert sound.attrib["name"] == "CAkSound"
        media_id, source_offset = checked_word(sound, "sourceID")
        reference = f"{media_id}.wav"
        match = next(row for row in qualified["references"] if row["reference"] == reference)
        assert match["sha256"]
        event_hex = f"{event_id:08x}"
        assert event_hex in match["event_ids"]
        audit = dict(reference=reference, bank=bank_path.name, bank_sha256=hashlib.sha256(raw).hexdigest(),
                     primary_event=event_hex, play_action=f"{action_id:08x}", sound=f"{sound_id:08x}",
                     media_id=f"{media_id:08x}", raw_offsets=dict(action=action_offset,target=target_offset,source=source_offset))
        for controller in match["controllers"]:
            assert controller["event_id"] == event_hex and controller["descriptor"] in match["descriptors"]
            descriptor = next(row for row in bundle["descriptors"] if row["resource"] == controller["descriptor"])
            assert descriptor["event_id"] == event_hex and descriptor["bank_tag"] == bank_path.stem
            assert descriptor["bank"]["sha256"] == audit["bank_sha256"]
            controller.update(media_event_role_unresolved=False, media_event_path_verified=True,
                              native_audio_transition="start", media_event_path_provenance=audit)
        audits.append(audit)

assert len(audits) == 4
receipt = dict(format_version=1, bundle_sha256=hashlib.sha256(bundle_path.read_bytes()).hexdigest(),
               xml_sha256=hashlib.sha256(xml_path.read_bytes()).hexdigest(), paths=audits,
               limits=["Only direct primary Event→Play→Sound→sourceID is qualified.",
                       "Music retains unresolved action-role annotations and no audible/onset credit."])
(root / "voice-primary-paths.json").write_text(json.dumps(receipt, indent=2) + "\n")
qualified["voice_path_audit"] = receipt
(root / "mission-bundle-voice-qualified.json").write_text(json.dumps(qualified, indent=2) + "\n")

# Verify the separately reviewed Bonzo playlist membership used by argument
# feedback. Child IDs and source IDs are checked at their raw HIRC offsets;
# no soundbank traversal or State observation is inferred from candidate output.
music_path = root / "bonzo-music-semantics-scoped.json"
music_report = json.loads(music_path.read_text())
music_bank = (root / "mission-audio/banks/80cc0604.bnk").read_bytes()
order, _, raw_objects = bank_objects(music_bank)
assert hashlib.sha256(music_bank).hexdigest() == music_report["bank_sha256"]
music_objects = music_report["music_objects"]


def descendants(identity, seen=None):
    seen = set() if seen is None else seen
    if identity in seen:
        return set()
    seen.add(identity)
    extent = raw_objects[int(identity, 16)]
    media = set()
    for field in music_objects[identity]["fields"]:
        if field["name"] not in ("sourceID", "ulChildID"):
            continue
        value, offset = int(field["value"]), int(field["offset"])
        assert extent["offset"] <= offset < offset + 4 <= extent["end"]
        assert struct.unpack_from(order + "I", music_bank, offset)[0] == value
        if field["name"] == "sourceID":
            media.add(f"{value:08x}")
        else:
            media.update(descendants(f"{value:08x}", seen))
    return media


semantics = json.loads((root / "native-argument-semantics.json").read_text())
branches = []
for choice in semantics["choices"]:
    paths = choice["paths"]
    media = set()
    for path in paths:
        media.update(descendants(path["audio_node_id"]))
    assert media == set(choice["media_ids"])
    branches.append(dict(allowed_bit=choice["allowed_bit"], paths=paths, media_ids=sorted(media)))
ending = dict(container="26035299", media_ids=sorted(descendants("26035299")))
(root / "branch-media-audit.json").write_text(json.dumps(dict(
    format_version=1, bank_sha256=music_report["bank_sha256"],
    verified_report_sha256=hashlib.sha256(music_path.read_bytes()).hexdigest(),
    semantics_sha256=hashlib.sha256((root / "native-argument-semantics.json").read_bytes()).hexdigest(),
    branches=branches, secondary_ending=ending,
    limits=["Raw descendant membership is not proof of State, eligibility, played child or callback timing."]
), indent=2) + "\n")
