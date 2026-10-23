# Ambient-to-mission allocation supplement

Root's integration25 run exposed a boundary missing from the accepted Eye
cohort: the Citadel public constructor can already own ambient generation1.
`RetainWorld` treated any existing generation as a surviving mission occurrence,
so initial mission demand retained ambient generation1 instead of taking over
with generation2. The unchanged captured-client lifetime regression failed for
both the original and replacement reporters. The earlier cold, survivor and
whole-write tests did not cover this ambient collision.

The narrow shared correction changes `newPublicMissionCohort` and its one
projection call site. Positive retained-world demand starts a mission occurrence
when the prepared generation, actual core authority and current public scene's
authority all equal that scene's tracked original ambient generation. Distinct
mission generations remain retained. Omitted public controllers preserve the
existing cold-start policy; zero demand does not start a cohort.

The actual Session/core is passed separately from the isolated command
preparation, whose `PublicWorld` remains nil. The helper takes Session.mu then
PublicWorld.mu, with no Session lock held by its call site. It requires the
actual selected current-world core, initialized committed Current, an existing
scene and the exact scene owner. A requested/new/foreign scene is insufficient.
The existing whole-write guard still validates final publication and replacement
ownership. No Eye mission script, population counts, audio policy or scoring
artifact changed.

Focused tests use actual admission and selected writes for initial takeover,
same-world/replacement retention, failed-write cache isolation and identical
frozen retry bytes. Negative cases cover missing Current, uninitialized scene,
foreign world claim and stale prepared generation. The original native-client
report fixture `TestPublicPopulationMissionGenerationSurvivesNativeTerminal`
is unchanged, including its generation2 remaining demand and sparse terminal.
This is protocol/lifecycle evidence, not a new retail audiovisual trial.

The before/after/full Eye-public cohort logs and exact results are pinned by
[validation](validation.json), [source hashes](source-hashes.json) and the
supplement artifact manifest. The original accepted21-source/55-artifact
receipts, immutable audio ledger and verified source archive are preserved.
