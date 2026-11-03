"""Export the exact damage-description and rating-scaling continuation."""

from pathlib import Path

import export_inherited_output_source as exporter


exporter.OUTPUT = Path(
    "/home/nickgregory/d1-visual-semantics-20261026/equipment/evidence/"
    "re-world-stats-006-damage-consumer"
)
exporter.WINDOWS = (
    ("concrete-target-impulse-handler", 0x436398, 0x43659C),
    ("damage-description-copy", 0x44CAB0, 0x44CD04),
    ("target-relative-description-inputs", 0x442210, 0x442330),
    ("paired-description-scaling", 0x45D128, 0x45D3A4),
    ("rating-selection-and-relative-bounds", 0x45C2A0, 0x45C64C),
    ("installed-level-scale-interpolation", 0x45CB90, 0x45CD14),
    ("scaling-resource-type-registration", 0x45C180, 0x45C1D4),
    ("registered-resource-manager-getter", 0x2086CC, 0x2086D8),
    ("registered-resource-by-type-resolution", 0x208D10, 0x208F40),
)


if __name__ == "__main__":
    exporter.main()
