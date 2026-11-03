#!/usr/bin/env python3
"""Use the singleton Hash field axis in the qualified Lair host batch."""
import run_lair_player_reference as common

common.OUT = common.ROOT / "probe/hash-filter001"
common.BINARY = "89d31013c15e7bebd7df8c7e9be532a277477d83031bb40f8d483858592ad90a"

if __name__ == "__main__":
    common.main(hash_trial=True)
