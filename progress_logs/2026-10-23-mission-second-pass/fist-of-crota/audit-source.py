"""Recheck ordinary204 prerequisites and the bounded ending-delay discriminator.

Run on a3950x. Existing source, banks and PCM are reused without decoding again.
No repository/package/game bytes are changed.
"""

import hashlib
import json
from pathlib import Path
import re
import struct
import sys
import wave
import xml.etree.ElementTree as ET


OLD = Path("/mnt/nas/srv/tmp/d1-story-av-20261022/assets/fist-of-crota")
OUT = Path("/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/fist-of-crota")
SOURCE = Path("/tmp/d1-mission-second-pass-20261023/fist-of-crota/source")
TAGS = Path("/home/nickgregory/d1-population-rollout-shared-20261017/verified-source")
sys.path.insert(0, str(SOURCE / "tools"))
from package_trigger_volumes import parse_volumes


def save(name, value):
    (OUT / name).write_text(json.dumps(value, indent=2) + "\n")


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


tags = {path.name[:8]: path for path in TAGS.iterdir() if path.is_file()}
encounter = json.loads((OLD / "full-source-encounter.json").read_text())
registries = {"9b9740c7", "da7309d3", "b94fb2d7", "478ee338", "02136f70"}
controllers = {
    (row["key"], row["variant"], row["index"]): row
    for row in encounter["controllers"]
    if row["key"] in registries and row["variant"] == 5
}
rows, sources = [], {}


def retain(tag):
    path = tags[tag]
    raw = path.read_bytes()
    sources[tag] = dict(filename=path.name, sha256=digest(raw), size=len(raw), raw_hex=raw.hex())
    return raw


for key, controller in sorted(controllers.items()):
    raw = retain(controller["config_tag"])
    initializer = controller["descriptor_offset"]
    count, pointer = struct.unpack_from(">II", raw, initializer + 0x4C)
    mode = raw[initializer + 0x54]
    offset = initializer + 0x60 + pointer
    assert offset + count * 8 <= len(raw)
    refs = [raw[offset + i * 8:offset + (i + 1) * 8].hex() for i in range(count)]
    resource = raw[initializer + 0x44:initializer + 0x48].hex()
    if resource in tags:
        retain(resource)
    rows.append(dict(
        key="%s:%d:%d" % key, name=controller["name"], config=controller["config_tag"],
        initializer=initializer, raw_count_pointer_mode=raw[initializer + 0x4C:initializer + 0x55].hex(),
        count=count, pointer=pointer, mode=mode, prerequisite_offset=offset,
        prerequisites=refs, resource=resource,
    ))

save("sequence-source-audit.json", dict(
    layout_source="progress_logs/2026-10-22-story-av-pass/eye-of-a-gate-lord/native-f5/contract.json",
    rows=rows, sources=sources,
))
volume_raw = retain("80cc05f0")
save("prerequisite-volumes.json", dict(
    source=sources["80cc05f0"], volumes=parse_volumes(volume_raw),
    limits=["Global map-1 geometry; no native activation callback or safe player landing inferred."],
))

bubble_raw = retain("80cc034e")
predicate = dict(
    key="da7309d3:55:10", name="hive_shore", component="80800859",
    source=sources["80cc034e"], initializer=328,
    reference_offset=364, raw_reference=bubble_raw[364:372].hex(),
    map_offset=372, map_bubble=struct.unpack_from(">i", bubble_raw, 372)[0],
    uses=["Bonzo choice2", "Bonzo choice4 (no verified bank path)", "ending speech prerequisite"],
    limits=["Typed bubble identity does not establish the native truth predicate or its transition time."],
)
save("conditional-predicate-source.json", predicate)

by_key = {row["key"]: row for row in rows}


def valid_warning(reference):
    return reference == by_key["da7309d3:5:2"]["prerequisites"]


assert len(rows) == 15
assert valid_warning(["da7309d33a000009"])
assert by_key["da7309d3:5:2"]["mode"] == 2
assert by_key["da7309d3:5:5"]["prerequisites"] == ["da7309d33a000009"]
assert predicate["map_bubble"] == 15
controls = dict(
    status="passed", scope="Independent raw source identity controls, no candidate policy changes.",
    correct_warning_reference_accepted=valid_warning(["da7309d33a000009"]),
    similarly_named_transition_index8_rejected=not valid_warning(["da7309d33a000008"]),
    hive_shore_name_does_not_override_explicit_map15=(predicate["map_bubble"] != 11),
    old_count_offset_rejected=(by_key["da7309d3:5:2"]["pointer"] != by_key["da7309d3:5:2"]["count"]),
    limits=["These controls qualify source identity, not native predicate evaluation or playback."],
)
assert all(value for value in controls.values() if isinstance(value, bool))
save("source-identity-controls.json", controls)

audio = OLD / "mission-audio"
xml = re.sub(r"<\?xml.*?\?>", "", (audio / "banks/all-fixed.xml").read_text())
tree = ET.fromstring("<root>" + xml + "</root>")
actions = [obj for obj in tree.iter("object") if obj.attrib.get("name") == "CAkActionPlay"
           and any(field.attrib.get("name") == "ulID" and field.attrib.get("value") == "916119767"
                   for field in obj.iter("field"))]
assert len(actions) == 1
action = actions[0]
property_counts = [int(field.attrib["value"]) for field in action.iter("field")
                   if field.attrib.get("name") == "cProps"]
assert property_counts == [0, 0]
bank = (audio / "banks/80cbe29b.bnk").read_bytes()
pcm_path = audio / "wav/600879504.wav"
with wave.open(str(pcm_path)) as pcm:
    assert pcm.getsampwidth() == 2 and pcm.getnchannels() == 1
    rate = pcm.getframerate()
    raw = pcm.readframes(pcm.getnframes())
    samples = struct.unpack("<" + "h" * (len(raw) // 2), raw)
    first = next(index / rate for index, sample in enumerate(samples) if abs(sample) > 300)
save("ending-timing-discriminator.json", dict(
    observations=[
        dict(recording="MpdMuswhCN4", qualification="Solo level24 original2014; selection menu missing.",
             last_visible_sardon_seconds=602.5, first_absent_sardon_seconds=603.0,
             unchanged_qualified_vo_onset_seconds=611.683, gap_seconds=[8.683, 9.183]),
        dict(recording="zEhQK8G1PeE", qualification="Three-player harder run; order only, not ordinary204 exact population.",
             last_visible_sardon_seconds=366.0, first_absent_sardon_seconds=366.5,
             unchanged_qualified_vo_onset_seconds=374.770, gap_seconds=[8.270, 8.770]),
    ],
    sequence=dict(resource="80cc05f6", native_trigger_delay_seconds=[1, 1],
                  provenance="Unchanged mission-bundle.json.gz controller da7309d3:5:3."),
    bank=dict(tag="80cbe29b", sha256=digest(bank), action="369ae0d7",
              raw_offset=1261, raw_hex=bank[1261:1284].hex(), property_counts=property_counts,
              action_xml=ET.tostring(action, encoding="unicode")),
    waveform=dict(path=str(pcm_path), sha256=digest(pcm_path.read_bytes()),
                  sample_rate=rate, first_absolute_pcm_above_300_seconds=first),
    decision="Retain current terminal-earned best-effort cue; do not fit a server timer.",
    limits=["Video death bounds are sampled observations, not an original server terminal capture.",
            "Missing activation join may include native sequencing, a queue or another owner.",
            "No delay in this direct Play action does not establish absence elsewhere.",
            "Living Acolytes after death reject a generic add-clear gate, not every possible native owner."],
))
print("15 F5 controllers, exact prerequisites, predicate identity and bounded ending discriminator verified")
