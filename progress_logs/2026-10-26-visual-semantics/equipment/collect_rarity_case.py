#!/usr/bin/env python3
"""Collect the separate, fixed-inventory uncommon/rare/legendary observation."""

from pathlib import Path

import collect_type_case as collector


collector.CASE = Path("/run/evidence/cases/eq-rarity-labels-002")
collector.KEYS = {
    "60000019d4484597": 36375,
    "60000019d457b337": 35047,
    "60000019d457b338": 34929,
    "60000019d457b339": 34861,
}
collector.SCREENS = [
    "376-rarity-labels-primary-hover/002-wait.png",
    "378-rarity-labels-Shingen-hover/002-wait.png",
    "379-rarity-labels-Problem-hover/002-wait.png",
    "380-rarity-labels-Unwilling-hover/002-wait.png",
    "381-rarity-labels-Shingen-return/002-wait.png",
]
collector.EXPECTED_GRANTS = 3
collector.CONN_INDEX = 3
collector.OUTPUT_NAME = "rarity-evidence.json"
collector.LIMITS = [
    "Installed definition identity and native rarity text/color agree observationally; definitions co-vary.",
    "The three Go dismantle tier names have separate policy consumers. No dismantle yield or policy predicate is proved by these tooltips.",
    "All grants precede the fixed baseline and are unearned. No mutable TierType wire scalar is asserted.",
]


if __name__ == "__main__":
    collector.main()
