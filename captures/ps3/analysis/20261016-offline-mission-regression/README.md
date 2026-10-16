# Offline mission regression evidence

These are offline-derived reports, not a new PS3 capture or gameplay acceptance.
No RPCS3 trial was performed for this pass.

- `mission-inventory.json`: actual registered script policies, launch aliases,
  known input bindings, syntactic prerequisites, source digests and unknowns.
- `mission-inventory.md`: readable coverage table and scope.
- `mission-inventory-receipt.json`: deterministic export checks and the exact
  50-mission primary roster.
- `exploration.json`: bounded real-runtime replay and perturbation results,
  original test provenance, observed effects, excluded cases and limits.
- `exploration-error-triage.json`: minimized invalid event histories and the
  independently checked adapter contracts that exclude them.

Raw synthetic test traces remain ignored. Recreate them using
`tools/collect_mission_domain_seeds.py`, then run
`v2/cmd/mission-state-explore`. See
`notes/offline-mission-exploration.md` for commands and interpretation, and
`notes/offline-mission-constraints.md` for independent evidence boundaries.

The source/trace fingerprints identify the input used for each report. A
completion command in synthetic replay is not proof of physical traversal,
client callbacks, persisted rewards or whole-mission feasibility. Existing
BAP/DB tests and preserved historical native evidence retain their own scope.
