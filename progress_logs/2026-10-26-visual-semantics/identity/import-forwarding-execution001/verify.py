"""Independently decode synthetic importer publications using the native ELF."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    image = ElfImageClient(elf, 0x10000)
    assert sha(image.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    reader = NativeSchemaReader(image)
    classes = {"titan": 0, "hunter": 1, "warlock": 2}
    races = {"human": 0, "awoken": 1, "exo": 2}
    genders = {"masculine": 0, "feminine": 1}
    records = []
    for path in sorted((HERE / "witnesses").glob("*.json")):
        witness = json.loads(path.read_text())
        assert witness["reopenedEqual"]
        body = bytes.fromhex(witness["rosterCardHex"])
        bits = Bits(body)
        native = reader.read(bits, 0x80801954)
        consumed = bits.pos
        padding = len(body) * 8 - consumed
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        stored = witness["stored"]
        assert native[0]["present"] and native[0]["value"] == int(stored["runtime_key_hex"], 16)
        assert native[1]["present"]
        identity = native[1]["value"]
        assert all(field["present"] for field in identity)
        codes = [field["value"] - 128 for field in identity]
        assert codes == [races[stored["race"]], genders[stored["gender"]], classes[stored["class"]]]
        source = witness["input"]
        assert codes[2] == source["classType"]
        expected_race = {0: 0, 3887404748: 0, 2803282938: 1, 898834093: 2}[source["raceHash"]]
        assert codes[0] == expected_race
        assert codes[1] == (1 if source["genderType"] == 1 else 0)
        assert not native[2]["present"]  # Omitted customization is separately disclosed.
        records.append({
            "fixture": path.stem,
            "witness_sha256": sha(path.read_bytes()),
            "provider_JSON_sha256": sha(json.dumps(witness["providerJSON"], separators=(",", ":")).encode()),
            "stored_identity": {key: stored[key] for key in ("class", "race", "gender")},
            "native_race_gender_class": codes,
            "all_three_presence_bits": True,
            "native_consumed_bits": consumed,
            "zero_padding_bits": padding,
            "roster_card_sha256": sha(body),
            "native_record": native,
        })
    result = {"scope": "Actual provider JSON -> importer -> reopened DB -> current roster producer. Offline execution; no new client, frame, UI event or visual contrast.",
              "native_schema": "80801954.1 -> 808017fc", "native_elf_sha256": sha(image.data),
              "records": records, "limits": ["Existing native named picker/roster witnesses must be joined by exact ordinal in a separate root review.",
                                               "No remote compact/body/import-operation UI behavior is claimed.",
                                               "Appearance customization omitted; this receipt concerns only class/race/gender.",
                                               "Contradictory RaceType provenance does not override the recognized RaceHash."]}
    (HERE / "native-decode001.json").open("x").write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"fixtures": len(records), "native_prefixes": [r["native_race_gender_class"] for r in records],
                      "decode_sha256": sha((HERE / "native-decode001.json").read_bytes())}))


if __name__ == "__main__":
    main()
