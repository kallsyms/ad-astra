# Shared population audit — October 17, 2026

The activity checklist contains the exact 36 gameplay stories, fourteen ordinary
strike kinds, First Firewall, Shadow Call and Dread Patrol. The broader serving
registry retains four Taken strike kinds, four separate quest policies, Crota's
End normal/hard, City arrival and five quest cinematics. Patrol beacon missions
and the thirteen-site Earth/Moon/Mars Warsat lifecycle are active scripted
gameplay outside these mission definitions; they remain inventory-only here.

`activity-checklist.json` preserves every policy/node/catalog identity from the
October16 initialized registry. `activity-checklist.md` is the readable omission
checklist. The five activity lanes own mission timing, new cohorts and targeted
native boundaries; this lane owns shared source/probe tooling and ambient review.

The final independent extraction completed all **62 requested catalogs**: the
53 gameplay kinds above, four distinct Taken catalogs and five shared worlds.
`source-verification.json` records the signed manifest, block checks and source
cohort digests. `verified-source-receipt.json` is a compact compatibility alias.
`rosters-summary.json` retains scenario SHA256 values and each catalog's consumed
source-map digest. Source complete means supported scenario/resource/F1/F2
bindings and squad candidate definitions, not full entity/template/AI graphs,
original scripts or event reachability.

The first merged historical extraction exposed missing story resources and
conflicting Mars scenario revisions. `resource-preflight.json` is that initial,
superseded discovery record. `source-revision-rejections.json` preserves rejected
scenario hashes; they were not silently preferred. The completed extraction uses
only a fresh cohort from the October16 validated package view, whose signed
manifest SHA256 is
`71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
Seven typed dependency batches verified compressed-block SHA1 before extraction:
62 scenarios, 1,369 entries, 1,109 resource lists, 836 objects, 22,959 placed
resources, 22,959 target configurations and 6,336 squad definitions. The fresh
cohort contains 55,630 unique tags. Raw tags, complete source hashes and full
rosters remain ignored on the approved source host; compact per-group judgments
are durable in each lane.

The reusable tools are `tools/population_source_prepare.py` and
`tools/population_roster_audit.py` (`extract`, `probe`, `compare`), with usage in
`tools/README.md`. Preparation follows typed source dependencies, and extraction
reparses every authored state independently of normalized registry filters.
Actual placed configurations are scoped before decoding; unrelated configurations
that reuse registry IDs are not source inputs. Existing `public_world_catalog.py`
keeps its default behavior and accepts an optional catalog builder for this audit.

The probe runs real production scene initializers, authored Effects callbacks and
ambient constructors. Exact nodes keep quest/difficulty observations distinct.
It records source hashes, explicit request snapshots, positive demand, enabled
actors and routing tuples. Compare retains F1 and F2 rows, joins each fixed actor
to its authored parent squad, records catalog retention separately, and leaves
ambiguous scene positives unscoped. No capability sweep solves script state
reachability. Unsupported custom projectors remain unresolved until a lane's
scoped probe invokes their actual builders. Null-snapshot capability rejection is
not a missing gameplay-policy conclusion.

`ambient-summary.json` and `ambient-groups.json.gz` retain all 2,052 group1 source
rows across the five world catalogs: 1,811 F1 controllers and 241 fixed actors.
Of those, 487 F1 and 34 F2 rows are in authored private scenes, which require the
selected activity's ownership/admission review. All source rows are present in
the corresponding normalized world catalog; that presence does not establish
that a mission actually admits that world service. `ambient-review.md` records
the guide cross-check, unresolved eligibility candidates and overlap review.
The prior 53 reviewed ambient policies and their native evidence are preserved.
No additional shared population policy was enabled.

Checks completed:

- The generic production probe passed on the isolated epyc baseline; its updated
  routing smoke produced 46 positive observations (45 squad routing records) in
  1.83 seconds. No emulator, server socket or account DB was used.
- The reusable preparation CLI independently prepared First Firewall's 4,572
  tags with clean block checks. Re-extraction completed all 22 scenes/candidate
  definitions and matched the final full-cohort scenario hash, scenes, fixed
  parents, descriptors and candidates exactly.
- Four small Python regressions cover fixed-parent scene/alias separation,
  ambiguous positives, null denominators for missing source and consumed
  candidate-source conflicts. Python compilation, JSON/gzip accounting and
  `git diff --check` passed.

No new native acceptance is claimed by this shared audit. Shared eligibility was
unchanged, so no additional emulator reservation is needed for its tooling/docs.
Mission workers retain their own changed-boundary native checks. No processes
other than bounded owned offline source/probe commands were started here.

October17 tool review addendum: probe setup resolves output/environment/template
inputs before installing its test. Exclusive creation preserves any preexisting
path; a complete `finally` removes partial writes and handles an already removed
owned file. BAP/game production source and probe-template hashes are captured before and after the
run. Edits, additions, removals or an unreadable final source set fail the probe,
retain diagnostic output as explicitly unqualified, and omit exact source hash
claims. Seven new failure/stability regressions bring the focused audit tests to
eleven; they pass without invoking Go. The existing isolated real probe also
checks the stable-source receipt and absence of a leftover package-local test.
