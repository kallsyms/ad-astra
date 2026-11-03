"""Retain the finite F12 authority Team to local HUD-perspective source join."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs


ROOT = Path.cwd()
HERE = Path(__file__).resolve().parent
BASE = ROOT / "progress_logs/2026-10-26-visual-semantics"
sys.path.insert(0, str(ROOT / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def pin(path):
    data = path.read_bytes()
    return {"path": str(path.relative_to(ROOT)), "bytes": len(data),
            "sha256": hashlib.sha256(data).hexdigest()}


def main():
    elf = ROOT / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_hash = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    client = ElfImageClient(elf, 0x10000)
    native = NativeSchemaReader(client)
    outer = native.layout(0x808022A5)[0][2]
    inner = native.layout(0x80800646)[0][2]
    assert (outer.object_offset, outer.nested_handle) == (0x3C, 0x80800646)
    assert (inner.object_offset, inner.type_id, inner.bit_width, inner.aux0) == (9, 3, 6, 3)
    assert not outer.has_presence and not inner.has_presence

    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)
    spans = []
    for role, start, end in [
        ("F12 Team comparison, full authority copy and change notification", 0x581D64, 0x581F90),
        ("Selected player Team getter", 0x13504C, 0x135088),
        ("Player-row source and nested resource-reference resolver", 0x158110, 0x1581E0),
        ("Native local-player selector", 0x136B68, 0x136BAC),
        ("F15 entry perspective builder including local selector and signed Team comparison", 0x3A5490, 0x3A5780),
        ("Team-change marks selected F15 authority dirty", 0xC0ED1C, 0xC0EDC0),
    ]:
        raw = client.data[start - client.address_delta:end - client.address_delta]
        instructions = [dict(address=f"{i.address:08x}", raw_hex=i.bytes.hex(),
                             mnemonic=i.mnemonic, operands=i.op_str)
                        for i in disassembler.disasm(raw, start)]
        assert len(instructions) * 4 == len(raw)
        spans.append(dict(role=role, start=f"{start:08x}", end_exclusive=f"{end:08x}",
                          bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest(),
                          raw_hex=raw.hex(), instructions=instructions))

    # Read only the three already qualified, closed P17 native observations.
    # Preserve their hashes and exact addresses, without copying bulk F15 state.
    remote = r'''
from pathlib import Path
import hashlib,json,struct
base=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001/attempt002/native')
out=[]
for name in ['A-01.json','B-01.json','A2-01.json']:
    p=base/name; raw=p.read_bytes(); d=json.loads(raw)
    meta=d['player_metadata']; player=d['primary_player']; authority=bytes.fromhex(d['F12_native_hex'])
    handle,offset=struct.unpack('>II',bytes.fromhex(d['F12_provider_pair_hex']))
    root=player['resource_address']
    out.append(dict(path=str(p),bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest(),
        process=[d['pid'],d['process_start_ticks']],player=player,metadata=meta,
        provider_handle=f'{handle:08x}',provider_offset=offset,
        native_Team=struct.unpack_from('>b',authority,0x45)[0],
        actual_local_metadata_Team=d['actual_local_metadata_Team'],
        authority_Team_address=root+d['F12_authority_cache_offset']+0x45,
        getter_Team_address=meta['resolved_source']+9,
        authority_cache_offset=d['F12_authority_cache_offset'],
        same_storage_address=(root+0x144+0x45==meta['resolved_source']+9),
        character_key=authority[0x3c:0x44].hex(),entry=d['entries']))
print(json.dumps(out))
'''
    result = subprocess.run(["ssh", "a3950x", "python3", "-"], input=remote,
                            text=True, capture_output=True, check=True)
    observations = json.loads(result.stdout)
    prior = json.loads((BASE / "presentation/P17-Entry-Team-wire-native-proof002.json").read_text())
    expected = {x["path"]: x["sha256"] for x in prior["selected_native"]}
    for row in observations:
        assert row["sha256"] == expected[row["path"]]
        assert row["provider_offset"] == 0x180 and row["authority_cache_offset"] == 0x144
        assert row["provider_handle"] == row["metadata"]["source_handle"]
        assert row["provider_handle"] == row["metadata"]["nested_handle"]
        assert row["same_storage_address"]
        assert row["native_Team"] == row["actual_local_metadata_Team"] == 16
        assert row["character_key"] == "2000000021f35ec8"
        assert row["metadata"]["index"] == 0

    inputs = [
        ROOT / "v2/internal/bap/player_sensor_state.go",
        ROOT / "tools/resolve_bap7b_descriptors.py",
        ROOT / "tools/offline_schema_record.py",
        BASE / "presentation/P17-entry-team-source002.json",
        BASE / "presentation/P17-Entry-Team-wire-native-proof002.json",
        BASE / "presentation/P17-Entry-Team-result002.json",
        BASE / "presentation/P17-read-entry-team001.py",
        BASE / "presentation/P15-read-config-prequalification003.py",
        BASE / "presentation/P06-team004-result.json",
        BASE / "actors/player-tokens-provider-source-correction003.json",
    ]
    output = dict(
        id="player-team-local-hud-source001", qualified_elf_sha256=elf_hash,
        patch_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        status="exact source and retained same-storage join; no new runtime or visual acceptance",
        case_id="presentation::PlayerSensorState.Team", source_id="sym_d74058205844689aad102bdb",
        owner_field_index=312, outer_descriptor=vars(outer), Team_descriptor=vars(inner),
        spans=spans, retained_observations=observations, inputs=[pin(p) for p in inputs],
        source_steps=[
            "808022a5 child2 at+3c is80800646; its Team at+9 is signed6-bit bias3, hence received authority+45.",
            "00581de0..df8 compares incoming signed Team+45 against old F12+189.00581e4c..58 copies the complete0x74-byte authority to F12+144.",
            "00158110 resolves selected native player-row+50, then source+13c handle/source+140 offset;0013504c returns signed byte+9 of that exact nested pointer.",
            "Closed P17 A/B/A2 actual player-row0 points to F12 handle18fa2007; nested self-handle18fa2007/offset180 makes getter+9 exactly equal F12+144+45. This is pointer/address equality, not two numerically equal Team caches.",
            "003a5524 selects the local player;003a556c calls0013504c on that row and retains Team at stack+80. In the entry CharacterKey0 branch,003a5710 sign-extends Entry.Team and003a5720..28 compares it against that retained local Team.",
            "After a Team change,00581f50..70 requires F12+130 !=-1 and nonzero signed Team difference, then calls00396210 and00c0ed1c.00c0ed1c resolves type15 and writes1 at resource+4584, exactly authority+4474 checked by003a54c0.",
        ],
        limits=[
            "P17 held local Team16; its causal result concerns Entry.Team16/17/16. It is not a new causal result for PlayerSensorState.Team.",
            "Preserve prior remote Tower0/1/0 inconclusive scope. This source join does not establish a global affinity/nameplate/hostility map, team panel equivalence, or all authored team values.",
            "The provider self-handle/180 offset is qualified for the retained selected recipient. Fresh runtime must independently requalify it and the local active-player selection; do not assume the same addresses or resource handles.",
            "HUD dirty propagation requires a valid F12+130 player handle. A future reader must qualify that handle and selected registry; no manual dirty-bit write or blind F15 republish is justified by this receipt.",
            "No current inventory, root ledger, master, production code or live emulator changes.",
        ],
    )
    path = HERE / "native-source001.json"
    path.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps(dict(status="PASS", spans=len(spans), original_native_records=len(observations),
                          same_storage_addresses=True, source_sha256=hashlib.sha256(path.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
