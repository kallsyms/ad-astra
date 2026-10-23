# Audio-informed autonomous mission repair — October 22 (UTC)

This work integrates the October21 package-audio matching experiment into the
actual mission repair workflow. Work began on October21 in the local timezone.
The user requested a full mission trial from a deliberately incomplete/wrong
script, followed by autonomous improvement across all14 ordinary strikes.

## Acceptance and scope

1. A runnable evidence/feedback interface joins audio observations, package
   controller candidates, video events and executable candidate outputs.
2. A controlled GPT-6.1-Sol repair trial starts from the same damaged mission
   with/without audio evidence. The worker reviews the entire mission; executable
   capture coverage and independent full-flow checks retain their own limits.
3. The reviewed workflow is dispatched across every ordinary Director strike.
   Workers must implement supported improvements, run meaningful offline checks,
   and report remaining ambiguity, including a justified no-change outcome.
4. Integration checks preserve existing capture-backed behavior, gameplay gates,
   retry/checkpoint semantics, shared helpers and variant separation.

No RPCS3 validation, commit or push is part of this request. Earlier accepted
native behavior remains useful evidence, not a new pass for these edits.
Audio matches establish observed media/time support, not automatic server
trigger identity. A missing match does not prove a cue is unused. Models must
not compensate for client-owned audio timing with invented server delays.

## Coordination

See [coordination.json](coordination.json) for ownership and current status.
Shared worker lanes: feedback harness, controlled mission trial, package audio,
and strike source inventory. Strike implementation starts after the canary
result has been reviewed. Main agent coordinates and reviews integration.

The working tree contains substantial earlier uncommitted research. This pass
must preserve it. Bulk media, decoded game audio, package data and build trees
remain ignored and remote; durable reports contain compact provenance/results.

## Completed result

See the [integration synthesis](synthesis.md) for the full canary outcome,
per-strike changes and workflow lessons. All 14 ordinary strikes were reviewed;
11 received production repairs, with 18 new narrative controller bindings plus
existing-trigger and Devil’s Lair music/cleanup corrections. Three evidence-led
no-change outcomes retain explicit gaps rather than inventing timing policy.

The final copied code passes Go tests and pinned staticcheck; the broad Python
suite passes with documented optional skips. [Validation](integration/README.md)
pins the exact source and results. This pass did not run RPCS3, commit or push.
