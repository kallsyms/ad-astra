"""Authored squad placement points/regions, separate from member-local transforms.

Region layout/consumer evidence: notes/winters-run-spawn-placement.md. The
remaining record fields are preserved without assigning spawn timing semantics.
These are candidate placement sources, not observed active actors or safe floors.
"""
import math
import struct

import package_sensor_catalog as package


def vector(blob, offset, count):
    values = list(struct.unpack_from(f">{count}f", blob, offset))
    if not all(math.isfinite(value) for value in values):
        raise ValueError("nonfinite squad placement geometry")
    return values


def unknown_words(blob, start, end, origin):
    return {f"unknown_{offset - origin:02x}": f"{package.word(blob, offset):08x}"
            for offset in range(start, end, 4)}


def placement_sources(blob):
    if package.word(blob, 0) != len(blob):
        raise ValueError("squad definition size mismatch")
    points = []
    for offset in package.array(blob, 0x24, 0x8080132b, 48):
        points.append(dict(
            offset=offset, position=vector(blob, offset, 3),
            rotation=vector(blob, offset + 0x10, 4),
            unknown_0c=f"{package.word(blob, offset + 0x0c):08x}",
            **unknown_words(blob, offset + 0x20, offset + 0x30, offset)))
    regions = []
    for offset in package.array(blob, 0x2c, 0x80801465, 144):
        position_radius = vector(blob, offset, 4)
        axis_extent = vector(blob, offset + 0x10, 4)
        if position_radius[3] < 0 or axis_extent[3] < 0:
            raise ValueError("negative squad placement region dimensions")
        regions.append(dict(
            offset=offset, position=position_radius[:3], radius=position_radius[3],
            axis=axis_extent[:3], extent=axis_extent[3],
            **unknown_words(blob, offset + 0x20, offset + 0x90, offset)))
    return dict(points=points, regions=regions,
                limits="Authored candidates; population demand, selection, external "
                       "placement overrides and activation must be resolved separately.")
