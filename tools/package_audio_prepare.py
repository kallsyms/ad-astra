#!/usr/bin/env python3
"""Verify, extract and decode the payload cohort requested by an audio bundle.

Run where the full manifest-selected packages are installed. Bulk media, full
bank XML and decoder output belong in ignored scratch. The extractor and its
compression libraries are copied into owned scratch to isolate mutable caches.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import wave
import xml.etree.ElementTree as ET

import package_audio_bundle as bundle
from verify_package_tag_blocks import verify


def bank_summary(xml_path):
    document = xml_path.read_text()
    document = document.replace('<?xml version="1.0" encoding="utf-8"?>', "")
    roots = ET.fromstring("<banks>" + document + "</banks>")
    result = []
    for bank in roots:
        objects = []
        for node in bank.findall(".//list[@name='listLoadedItem']/object"):
            identifier = node.find("field[@name='ulID']")
            fields = [dict(field.attrib) for field in node.iter("field")
                      if field.get("type") in ("tid", "sid", "d64")
                      or field.get("name", "").startswith(("eAction", "eSync", "eEntry", "eGroup", "uGroup", "ulState"))]
            objects.append(dict(type=node.get("name"),
                                id=identifier.get("value") if identifier is not None else None,
                                fields=fields))
        anomalies = [dict(node.attrib) for node in bank.iter()
                     if node.tag in ("error", "skip") or node.get("type") in ("skip", "error")]
        result.append(dict(bank=dict(bank.attrib), objects=objects, parser_anomalies=anomalies))
    return result


def prepare(args):
    selected = json.loads(args.bundle.read_text())
    requested = selected["requested_payload_tags"]
    manifest = json.loads(args.manifest_report.read_text())
    packages = args.packages.resolve(strict=True)
    if {path.name for path in packages.glob("*.pkg")} != {row["filename"] for row in manifest["registrations"]}:
        raise ValueError("package view differs from manifest registration receipt")
    output = args.output_dir.resolve()
    output.mkdir(parents=True, exist_ok=False)
    integrity = dict(manifest_sha256=manifest["manifest_sha256"], **verify(packages, requested))
    (output / "integrity.json").write_text(json.dumps(integrity, indent=2) + "\n")
    if integrity["issues"]:
        raise ValueError("compressed-block verification failed")
    extractor = output / "extractor"
    extractor.mkdir()
    executable = extractor / args.tag_meta.name
    shutil.copy2(args.tag_meta, executable)
    for pattern in ("*.so", "*.so.*", "*.dll", "*.dylib"):
        for path in args.library_dir.glob(pattern):
            shutil.copy2(path, extractor / path.name)
    tags_dir = output / "tags"
    tags_dir.mkdir()
    environment = dict(os.environ)
    environment["LD_LIBRARY_PATH"] = str(extractor)
    with (output / "extract.log").open("w") as log:
        completed = subprocess.run([
            str(executable), str(packages), "-v", "d1_ttk", "-p", "ps3",
            "--extract-dir", str(tags_dir), *["0x" + tag for tag in requested]],
            cwd=extractor, env=environment, stdout=log, stderr=log)
    if completed.returncode:
        raise ValueError("payload extraction failed; inspect extract.log")
    tags = bundle.tag_index([tags_dir])
    absent = sorted(set(requested) - set(tags))
    if absent:
        raise ValueError(f"requested payloads absent after extraction: {absent}")
    inventory = [bundle.payload_info(tag, tags) for tag in sorted(tags)]
    (output / "payload-inventory.json").write_text(json.dumps(inventory, indent=2) + "\n")
    banks, media, wavs = output / "banks", output / "media", output / "wav"
    for directory in (banks, media, wavs):
        directory.mkdir()
    decode = []
    bank_paths = []
    for row in inventory:
        source = tags[row["tag"]][1]
        if row["magic"] == b"BKHD".hex():
            target = banks / (row["tag"] + ".bnk")
            shutil.copy2(source, target)
            bank_paths.append(target)
        elif row["magic"] == b"RIFX".hex():
            name = str(int(row["reference"], 16))
            target = media / (name + ".wem")
            if target.exists() and bundle.file_sha256(target) != row["sha256"]:
                raise ValueError(f"different payloads share media ID {name}; scope variants separately")
            shutil.copy2(source, target)
            wav_path = wavs / (name + ".wav")
            result = subprocess.run([str(args.vgmstream.resolve(strict=True)), "-i", "-o", str(wav_path), str(target)],
                                    capture_output=True, text=True)
            decoded = dict(media_tag=row["tag"], media_id=row["reference"], reference=wav_path.name,
                           status=result.returncode, metadata=result.stdout, error=result.stderr)
            if result.returncode == 0:
                with wave.open(str(wav_path)) as pcm:
                    decoded.update(sample_rate=pcm.getframerate(), channels=pcm.getnchannels(),
                                   sample_width=pcm.getsampwidth(), samples=pcm.getnframes(),
                                   duration_seconds=pcm.getnframes() / pcm.getframerate())
                decoded["sha256"] = bundle.file_sha256(wav_path)
            decode.append(decoded)
    (output / "decode.json").write_text(json.dumps(decode, indent=2) + "\n")
    if bank_paths and args.wwiser:
        with (output / "wwiser.log").open("w") as log:
            parsed = subprocess.run([
                args.python, str(args.wwiser.resolve(strict=True)), "-d", "xml", "-dn", str(banks / "banks"),
                *[str(path) for path in bank_paths]], cwd=output, stdout=log, stderr=log)
        xml_path = banks / "banks.xml"
        if parsed.returncode or not xml_path.exists():
            raise ValueError("bank parsing failed; inspect wwiser.log")
        summary = bank_summary(xml_path)
        (output / "bank-summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    receipt = dict(
        format_version=1, bundle_sha256=bundle.file_sha256(args.bundle),
        manifest_sha256=manifest["manifest_sha256"],
        manifest_report_sha256=bundle.file_sha256(args.manifest_report),
        extractor_sha256=bundle.file_sha256(executable),
        decoder_sha256=bundle.file_sha256(args.vgmstream), requested_tags=requested,
        banks=len(bank_paths), media=len(decode), decoded=sum(row["status"] == 0 for row in decode),
        payload_inventory_sha256=bundle.file_sha256(output / "payload-inventory.json"),
        decode_report_sha256=bundle.file_sha256(output / "decode.json"),
        limits=bundle.LIMITS)
    (output / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({key: receipt[key] for key in ("banks", "media", "decoded")}))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bundle", type=Path, required=True)
    parser.add_argument("--packages", type=Path, required=True)
    parser.add_argument("--manifest-report", type=Path, required=True)
    parser.add_argument("--tag-meta", type=Path, required=True)
    parser.add_argument("--library-dir", type=Path, required=True)
    parser.add_argument("--vgmstream", type=Path, required=True)
    parser.add_argument("--wwiser", type=Path)
    parser.add_argument("--python", default="python3")
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    try:
        prepare(args)
    except (OSError, ValueError, KeyError, TypeError, ET.ParseError, wave.Error) as error:
        parser.exit(2, f"error: {error}\n")


if __name__ == "__main__":
    main()
