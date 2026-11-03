"""Derive the existing P17 reader with fixed-entry and local-Team guards."""
import hashlib
import json
from pathlib import Path


HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]


def replace_once(text, before, after):
    assert text.count(before) == 1, before[:100]
    return text.replace(before, after, 1)


def main():
    source = BASE / "presentation/P17-read-entry-team001.py"
    text = source.read_text()
    text = replace_once(text, 'from rpcs3_sensor_catalog import catalog',
                        'from rpcs3_sensor_catalog import catalog\nfrom local_player_guard003 import local_player_binding')
    text = replace_once(text, 'or matches[0]["initial_pending"]:',
                        'or matches[0]["initial_pending"] or matches[0]["update_pending"]:')
    text = replace_once(text, '    first_catalog = catalog(client)',
                        '    local_source = json.loads(args.local_source.read_text())\n'
                        '    for window in local_source["spans"]:\n'
                        '        if raw(client, int(window["start"], 16), window["bytes"]).hex() != window["raw_hex"]:\n'
                        '            raise RuntimeError("local Team source differs: " + window["role"])\n'
                        '    first_catalog = catalog(client)')
    text = replace_once(text,
                        'struct.unpack_from(">b", player_raw, 0x45)[0] != 16:',
                        'struct.unpack_from(">b", player_raw, 0x45)[0] != args.expected_team:')
    text = replace_once(text, '    if metadata_team != 16:',
                        '    if metadata_team != args.expected_team:')
    text = replace_once(text,
                        '    team_source = json.loads(args.team_source.read_text())',
                        '    local_binding = local_player_binding(client, player, metadata, args.character)\n'
                        '    team_source = json.loads(args.team_source.read_text())')
    text = replace_once(text,
                        '    last_catalog = catalog(client)',
                        '    if local_player_binding(client, player, metadata, args.character) != local_binding:\n'
                        '        raise RuntimeError("local player full allocation or Team-byte alias changed during observation")\n'
                        '    last_catalog = catalog(client)')
    text = replace_once(text,
                        '            "actual_local_metadata_Team": metadata_team,',
                        '            "actual_local_metadata_Team": metadata_team,\n'
                        '            "local_player_binding": local_binding,\n'
                        '            "local_source_sha256": hashlib.sha256(args.local_source.read_bytes()).hexdigest(),')
    text = replace_once(text,
                        '    parser.add_argument("--phase", type=int, choices=(3, 7), required=True)',
                        '    parser.add_argument("--phase", type=int, choices=(3,), required=True)\n'
                        '    parser.add_argument("--expected-team", type=int, choices=(16, 17), required=True)\n'
                        '    parser.add_argument("--local-source", type=Path, default=Path("/run/source/local-team-native-source003.json"))')
    destination = HERE / "read_local_team003.py"
    destination.write_text(text)
    receipt = dict(source=str(source), source_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),
                   destination=str(destination), sha256=hashlib.sha256(destination.read_bytes()).hexdigest(),
                   changes=["explicit expected local Team16/17", "current selected full-player datum and exact byte-alias fence at both ends",
                            "native setter/selector/generation/dirty source fingerprints", "both pending flags refused", "Playing only"],
                   unchanged="P17 configuration/entry definition/HUD model/CUI readback and process/catalog/full received authority fencing",
                   no_live_reads=True)
    (HERE / "reader-derivation003.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt))


if __name__ == "__main__":
    main()
