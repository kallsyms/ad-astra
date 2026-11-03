# Third-pass convergence assessment

The preceding source/tools/research work was committed as `321cf163`. This
rotated-reviewer pass revisits 39 missions, six film handoffs and 14 strikes.
The [coverage ledger](coordination.json) and activity decision records distinguish
stable behavior, unresolved evidence, documentation corrections and provisional
review mistakes. No new RPCS3 acceptance is claimed.

## Assessment

All 59 reviews are complete. The 220 decision records comprise 126 corroborated
and 89 unresolved decisions, plus five evidence/documentation corrections. Of
those five, two correct earlier source/capture provenance, two correct stale
current documentation, and one withdraws a current-review premise. See the
[coverage table](coverage.md) for the per-activity distribution.

The reviewed decisions are converging: no accepted production decision was
reversed in this pass, and no production or test code changed. This is a bounded
adversarial recheck of retained evidence, not a fresh independent set of retail
observations or proof of complete fidelity. Repeating an inference does not make
an unresolved trigger correct. Per-decision confidence and missing discriminators
remain in each report; the totals are not an accuracy score.

Examples that survived another reviewer:

- Guardian's quota-driven voice/music and individual Dock cohort producer.
- World's Grave's original startup activations, even though the older aggregate
  driver favors later dispatch because it skips startup.
- Restoration's music ending at the qualified boss terminal while support remains.
- Enemy of My Enemy's third-statue response 16 rather than 15.
- Last Rites' earned cloak replay through an explicit stop/start occurrence.
- Distinct pending-wipe retention, committed retry and published actor-life
  recovery across the strikes.

The older history includes rejected candidate drafts and corrections within a
pass. Those are recorded separately from accepted implementations changing back
and forth between passes. For example, Rising Tide's earlier rejected gate draft
is not a third-pass reversal. Likewise, reconfirming the second-pass correction
to Scourge's launched difficulty, Shrine's waveform clock interpretation or Last
Array's typed fields is not counted as a new discovery.

## New useful finding: Spire's filtered transport evidence

[Garden's Spire](gardens-spire/README.md) supplied the substantive new source/
capture finding. The old export retained 12 pilot authority rows; the lossless
scan retains 24. The omitted rows explicitly join pilots 32/36/34 to passenger
squads 16/29/30, with source enter/exit paths 117–122. The earlier milestone's
14-row baseline was a counting mistake; the independently checked result is
**12→24**. The attachment identities were unaffected.

The report-only Go inspector decoded all 1,942 selected original C06/C12 messages,
including 359 pilot records, without malformed inputs. A separate reviewer
reparsed every pilot authority and compared the original schema inputs and source
hashes. These are new extraction/analysis results from an existing capture, not
new native gameplay or a tested transport implementation.

A proposed implementation was deliberately deferred after independent review:

- Numeric field 6 equals 1 even before allocation. Its observed 2→1 transition
  does not establish a recoverable unload-complete contract.
- Distinct same-key S05 applications within one batch are not independent
  successful transport writes or task acknowledgements.
- The current publication snapshot retains the final same-key row. A proposed
  first-start plus sparse-route batch could lose the generation needed to
  qualify a passenger allocation. This is a source-derived candidate hazard,
  not a demonstrated failure in the current serving mission.
- Spire-specific prerequisite fields and persistence/capability migration still
  need qualification before switching from ground to passenger producers.

The [independent review](gardens-spire/independent-review.md) gives the exact
counterexamples and future acceptance conditions. The current passenger cohorts
are non-gating. No mandatory progression dependency was added, and no existing
mandatory mission deadlock is claimed.

## Another provenance correction: Wolves’ Gambit music

The final review traced mission cue 12 through component `80fe7bdc`, descriptor
`80fe7bed`, and bank `80fe7bef`. A prior report labeled it `816560f7`, which belongs
to the intro descriptor. Literal source reads show that the earlier audit code
actually loaded the correct `music-cue1-final` semantics and only hardcoded the
wrong label in its report. The branch/policy conclusions therefore remain
supported. This is a provenance correction, not a music implementation reversal.
The [Wolves review](wolves-gambit/README.md) preserves the exact chain and prior
report without rewriting history.

## Current documentation corrected

Three current notes now distinguish implementation from remaining uncertainty:

- Devil's Lair: music masks and alarm cleanup are implemented; alarm startup
  remains a missing producer.
- Garden's Spire: passenger bindings/path identities are now recovered, while
  complete transport execution/recovery remains unimplemented.
- Wolves' Gambit: the shared partial-pair checkpoint collector is accepted,
  rather than still under coordinator review.

The audit also caught its own provisional mistakes before changing production:
Devil's Lair alarm cleanup was initially mistaken for startup; Echo's initial
question incorrectly presumed that two already-produced cues were missing; an
A Kell Rising question initially used the wrong music family. These are review
premise corrections, not new retail gaps or production oscillations. Their
history is retained rather than silently turned into claimed improvements.

## What this suggests for subsequent passes

The remaining gains require new discriminators more than another identical
review. In particular, completeness checks should count all original records
before authority/generation filtering; preserve positive attachments and typed
nested fields; and report exactly which rows an exporter discards. The Spire
old-export subset comparison demonstrates why this matters. Also derive report
bank labels from the same parsed component/descriptor chain used for analysis,
and assert that the named bank matches the analyzed artifact; Wolves shows how
a correct computation can otherwise acquire misleading provenance.

Continue comparing actual event-relative writer output, not just aggregate audio
identity scores. Keep source eligibility, server activation, acoustic onset and
native playback ownership distinct. Reject unsupported reversals, but allow a
stronger original-input counterexample to overturn an accepted policy.

Known gaps remain concrete: mixed-faction Shadow Call attribution, Promethean's
Thrall count, Warmind's overlapping waves, transport/performance execution,
several local VO producers, and some music State/timing policies. Stable
uncertainty is still uncertainty; this pass does not count those as fixed.

Validation and exact counts are recorded in [comparison.json](comparison.json)
and [validation.json](validation.json). Unchanged code inherits the pinned
combined Go/build/staticcheck checks from the preceding integration; this pass
does not claim another full suite, PostgreSQL/UI or in-game run.
