# Second strike reconstruction pass — October 22

Completed October 23: all fourteen ordinary strikes were reviewed, with four
new narration triggers and corrections to objective staging, music lifecycle,
retained populations and required-actor recovery. Read the
[synthesis](synthesis.md) for improvements, rejected hypotheses and remaining
gaps, and [final integration](integration-final/README.md) for validation.

Fresh Sol 6.1 workers revisit all 14 ordinary Director strikes after the combined
story pass. Scope includes enemy groups and wave timing, VO, music, and related
presentation. The goal is to measure whether another evidence-driven iteration
finds and repairs additional discrepancies, rather than merely confirming the
first pass or generating more tests.

The [coordination ledger](coordination.json) tracks individual acceptance.
The [worker contract](worker-contract.md) fixes the evidence, comparison and
ownership rules. No new RPCS3 trial, commit or push is part of this pass.
The baseline is the accepted, hash-pinned working tree from the
[completed story integration](../2026-10-22-story-av-pass/integration-final/README.md),
including the earlier strike changes; it is not Git HEAD alone.

Each result must distinguish newly corrected behavior, evidence that corroborates
existing behavior, previous uncertainty resolved without a code change, and
remaining uncertainty. Frozen before/after runtime output and discriminating
controls are required for claimed improvements. No-change is a valid result.
