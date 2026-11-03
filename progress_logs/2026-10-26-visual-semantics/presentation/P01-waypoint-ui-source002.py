"""Extend the prior fixed-window receipt for the immediate marker UI consumer."""

import importlib.util
from pathlib import Path


SOURCE = Path(
    "/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/"
    "P01-waypoint-source-followup001/source.py"
)
SPEC = importlib.util.spec_from_file_location("waypoint_windows001", SOURCE)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)
MODULE.OUTPUT = Path(
    "/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/"
    "P01-waypoint-ui-source002/native-windows.json"
)
MODULE.RANGES = [
    ("marker_record_projection", 0x0057B9C0, 0x20C),
    ("marker_record_collection", 0x0057BBD0, 0x3B0),
    ("periodic_marker_output", 0x00392F60, 0x3C),
    ("exact_marker_output_getter", 0x0039318C, 0x10),
    ("ui_marker_output_call", 0x008118E8, 0x60),
    ("ui_marker_array_consumer", 0x0081130C, 0x41C),
    ("ui_marker_array_consumer_entry", 0x00810DC8, 0x38),
    ("secondary_marker_output_call", 0x0081A670, 0x34),
    ("unjoined_waypoint_name", 0x013419AC, 0x20),
    ("unjoined_waypoint_name_initializer", 0x0081D890, 0x40),
    ("action_method_descriptors", 0x01367C00, 0x140),
    ("action_method_opds", 0x01885548, 0xB8),
]
MODULE.main()
