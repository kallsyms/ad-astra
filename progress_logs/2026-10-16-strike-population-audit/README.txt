October 16, 2026: offline strike population coverage sample

Read findings.json for reviewed conclusions, summary.json for counts and scope,
and private-groups.csv for each authored controller's activation accounting.
private-groups.json adds candidate-definition hashes and category/tier lengths.
Those lengths are alternatives, not population counts.

Scope: ordinary Director Nexus, Summoning Pits, Cerberus Vae III and Sunless
Cell. No RPCS3 run, server deployment or population-policy change was made.
The measured revision is recorded in summary.json. Private scenario resource
groups 0/2 are counted separately from shared-world group1. Fixed actors are
joined back to their squad references rather than incorrectly counting their
zero dynamic demand as an omission. Disabled actors and zero-demand retirement
commands do not count as activations.

The denominator is all authored private squad controllers, including alternative
waves, quest populations, transports and helper entities. The numerator measures
positive demand/enabled fixed actors emitted by real production builders. This
does not prove natural event reachability, native allocation, correct population
size, timing or retail completeness. All 316 private rows are retained in the
runtime sensor catalogs. Only 149 are activated by the ordinary builders.

The ordinary builders and their effect dispatch were inspected against the four
mission scripts. The Sunless sword-quest builder was called separately to verify
that its three blademasters are implemented outside ordinary mode. No blanket
claim is made that all other unused controllers should be enabled together.

Source extraction:
  python3 extract_rosters.py --tools <current-repo-tools> --tags <raw-tags> \
    [--tags <additional-raw-tags> ...] > rosters.json

This reparses every declared scenario state, resource list, object placement,
sensor binding and supported candidate definition. It does not start from a
runtime-selected registry list. Conflicting used descriptor sources fail rather
than silently choosing a revision. The extraction completed all private
candidate definitions. The independent world extracts lack five Venus and 72
Mars candidate definitions; their complete sensor rosters remain usable and the
ambient constructor measurements use the actual production candidate catalogs.

Raw extracts already present on a3950x were read from:
  ~/d1-destination-core-20260926/strike-inventory-20261008
  ~/d1-strike-integration-20261008/dread-world-tags
  ~/d1-destination-core-20260926/tags
Current helper modules and the extractor were staged in a new isolated
~/d1-population-audit-20261016 directory. No existing trial was changed.
source-evidence.json preserves raw scenario/object hashes and scene identities.
The Cerberus runtime catalog has no scenario hash; its tag and scene entry/map/
state identities were compared instead. The other three scenario hashes match.

Generator probe:
  Temporarily copy generator_probe.go.txt to
  v2/internal/bap/zz_population_audit_test.go, then run:
  go test ./v2/internal/bap -run '^TestPopulationAuditExport$' -count=1 -v
  Parse the JSON after POPULATION_AUDIT_JSON into runtime.json.
  Remove the temporary Go test after collection.

The probe initializes the selected mission scenes, calls ordinary population
builders, and measures shared-world constructors with seed1/budget16. It was
removed from the test suite after the successful run. Its outputs are retained
in positive-commands.json and ambient-generator-probe.json.

Comparison:
  python3 progress_logs/2026-10-16-strike-population-audit/compare_populations.py \
    --input .d1/strike-population-audit-20261016

The ignored input directory retains the full independent rosters, runtime
output, extraction log and probe log. No game binaries are included here.

Validation:
  The one-off Go probe passed.
  Existing TestPublicWorldAuthoredRoutingInitializesEveryWorldScene and
  TestNexusPopulationResolvesAuthoredControllers both pass. The former only
  asserts successful construction and therefore does not detect empty ambient
  populations. No new permanent implementation-mirroring test was introduced.
  JSON/CSV structure, per-scene accounting totals, fixed-actor joins and source
  identity comparisons were checked; git diff --check passed.
