"""Seal the exact bounded variable-list and getter source for A guards."""
import export_inherited_output_source as export
from pathlib import Path
export.OUTPUT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/evidence/re-world-stats-006-scaling-overrides")
export.WINDOWS = (
 ("native-variable-lookup",0x213e58,0x213e9c),
 ("variable-receiver-get-set",0x156150,0x15617c),
 ("last-matching-variable",0x286404,0x286474),
 ("variable-list-allocation",0x3ad424,0x3ad548),
 ("variable-receiver-constructor",0x3ade0c,0x3ade40),
 ("variable-list-getter",0x57c174,0x57c184),
 ("scaling-override-hash-initialization",0x45d894,0x45d910),
 ("variable-receiver-vtable-data",0x13eca48,0x13eca70),
 ("variable-list-getter-opd-data",0x185d558,0x185d560),
)
if __name__ == "__main__":
 export.main()
