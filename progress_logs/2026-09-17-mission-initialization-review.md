# Generated mission initialization review, 2026-09-17

Read current root code without editing mission/runtime files or controlling
emulators. Parsed June16 native sensor frames with analyze_story_sensors and
compared exact key/family/index sets against both embedded scenario catalogs.
Restoration3640 matches96 package keys plus four globals; Warmind58400 matches
120 package keys plus the same four. Decoded the north2 initial squad and its
entry activation with schema8080071e; the short delta does not contain the
initial AI-objective reference. Warmind terminal initial state separately has
enabled=true and two dynamic args, all removed by constructor-only reset.

Sent both mission owners concrete A/B interpretation and missing-annotation
findings. Current source-of-truth guidance is notes/mission-initialization-review.md;
compact non-secret evidence is mission-initialization-20260917-evidence/
roster-and-state.json. No claim of generated playable mission or lifecycle
retention follows from roster completeness. No implementation edits made.
