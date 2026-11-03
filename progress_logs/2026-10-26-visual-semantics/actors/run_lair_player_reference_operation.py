#!/usr/bin/env python3
"""Select the fixed-owned-reference Operation axis in the existing host batch."""
import run_lair_player_reference as common

common.OUT = common.ROOT / "probe/player-reference-operation001"
common.BINARY = "034ea798a1eca206ac0755d90418115bcf809eb705004574d3db90b8ae5166d0"

if __name__ == "__main__":
    common.main(operation_trial=True)
