# PS3 1.24 error-condition annotations

These family files are the source for `conditions` in
`../client_errors_124.json`. Regenerate that catalog with
`tools/client_error_catalog.py build` after editing them. Lookup and trace
commands need only the generated catalog, not local game files.

Each JSON file is an object keyed by a zero-padded numeric code (`0x068`). Its
value is a nonempty list of objects with:

- `meaning`: a bounded condition or an explicit unresolved question.
- `evidence`: native addresses, tables, and/or durable evidence references.
- `confidence`: `proven`, `inferred`, or `unresolved`.

The builder validates these fields and adds the contributing filename as
`source`. Several files may contribute to the same numeric code. A proven
local predicate does not prove the ultimate cause, every possible producer,
or runtime reachability. Explicit unresolved records must remain visible even
when another record for the same code proves its translation path.

`activity_slots.json` expands slot-state predicates across the four native
tables. `activity_specials.json` covers launch/matchmaking exceptions.
`controller.json` covers controller predicates and character-data results.
`session_public.json` covers replicated session reasons and public phases.
`direct.json` covers direct startup/content/transition paths.
`unresolved_dialogs.json` records remaining UI slots without recovered
producers. Authentication findings are in `auth.json`.

These files replace the first pass's single
`client_error_conditions_124.json`; do not restore its stale unresolved
placeholders over the deeper family findings. See `notes/client-error-codes.md`
for version provenance and links to the detailed investigations.
