"""Read destination map names from a scenario's own Orbis English string bank."""

from pathlib import Path
import struct
import sys

from activity_index import array

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from client_error_catalog import decode_text


def english_names(container, english):
    hashes = array(container, 8, 0x80800070, 4)
    strings = array(english, 0x48, 0x8080033E, 16)
    parts = array(english, 8, 0x8080058C, 32)
    text = array(english, 0x38, 0x80800005, 1)
    names = {}
    for key, string in zip(hashes, strings, strict=True):
        delta, count = struct.unpack_from("<qQ", english, string)
        first = string + delta
        if count and (first not in parts or first + (count - 1) * 32 not in parts):
            raise ValueError("localized string refers outside its part table")
        chunks = []
        for part in range(first, first + 32 * count, 32):
            begin = part + 8 + struct.unpack_from("<q", english, part + 8)[0]
            length = struct.unpack_from("<H", english, part + 20)[0]
            shift = struct.unpack_from("<H", english, part + 24)[0]
            if begin < text.start or begin + length > text.stop:
                raise ValueError("localized string outside its text bank")
            chunks.append(decode_text(english[begin:begin + length], shift))
        names[struct.unpack_from("<I", container, key)[0]] = "".join(chunks)
    return names


def destination_names(scenario, destination, read_tag):
    def tag(data, at):
        return read_tag(struct.unpack_from("<I", data, at)[0])

    bank = tag(scenario, 0x28)
    names = english_names(bank, tag(bank, 0x18))
    maps = array(destination, 16, 0x8080410A, 4)
    map_tags = [struct.unpack_from("<I", destination, at)[0] for at in maps]
    directory = tag(destination, 8)
    if struct.unpack_from("<I", directory, 16) != struct.unpack_from("<I", scenario, 0x38):
        raise ValueError("destination and scenario belong to different maps")
    result = {}
    for at in array(directory, 24, 0x808006DB, 24):
        name_hash = struct.unpack_from("<I", directory, at + 8)[0]
        index = struct.unpack_from("<I", directory, at + 16)[0]
        if name_hash in names and index < len(map_tags):
            result[index, name_hash] = (names[name_hash], map_tags[index])
    return result
