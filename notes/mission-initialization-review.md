# Restoration and Warmind initialization review

Read-only review on September17,2026. Both candidates have a complete package
roster for their selected private scene, but reset/default initialization is
not a reconstructed encounter state. Evidence uses hardware June16 frames3640
and58400 and the current embedded scenario catalogs.

| Scene | Package | Native initial | Candidate scope |
| --- | ---: | ---: | --- |
| Restoration Dock, state d3ee6535 |96 =33 local+63 global|100|96 defaults plus explicitly retained resident globals|
| Warmind Terrestrial, state bec55037 |120 =53 local+67 global|124|replace53 locals, preserve71 others|

Both native snapshots contain every selected package sensor and the same four
extra resident globals:51f665ba:33:30,6071a5f0:17:17,bdf3e29c:17:26 and
bdf3e29c:17:30. Each has a global definition elsewhere in the same scenario.
The catalogs have no conflicting schema/name definitions for global keys
across their22 scenes. This supports scoped residency, not initializing every
neighboring scene's local placements.

## State that constructor resets remove

Restoration north2 squad7556a7bb:1:5 initially has906 bits in frame3640.
Authoritative schema8080071e field0 references AI objective7556a7bb:3:0.
The entry activation at3670 is only35 bits: fields0..11 are absent; fields12/13
become decoded8/8. It cannot restore the missing AI-objective reference after
a constructor reset. South1 receives the same short activation. A next typed
annotation needs the named squad/objective binding and validated squad
arguments/activation state; the enabled entry trigger alone is insufficient.

Warmind guards01 squad85639451:1:20 initially references AI objective
85639451:3:2 in the same field0. Initial squad records are890–922 bits.
The terminal85639451:4:47 starts with generation1, enabled=true and two dynamic
argument records (703 bits including sensed data). The Fallen tap4:48 has651
bits, and basement door4:0 has580. Both constructor and triggers modes reset
all these local records. Neither mode supplies an object annotation. Authored
names do not recover those arguments, transforms or lifecycle generations.

## Bounds of a live A/B

Keep captured initialization as the playable baseline. Use a fresh mission
launch for each Warmind mode; its transition guard prevents repetition within
that session, but it is not a persisted first-visit/lifetime guarantee across
reconnects. The helper rejects missing package locals and preserves every
nonlocal payload, order and42-bit header. It does not generate the entire scene.

Record separate outcomes: initialization queue clears; the named trigger
incident arrives; the mission emits its encounter activation; squads report
active state; actors actually spawn; and the terminal interaction succeeds.
Constructor mode may establish only roster/schema initialization. Triggers
mode adds exactly pt_fallen_guards_spawn01/02. If it produces incidents but no
enemies, inspect the missing squad references/arguments before blaming roster
coverage. This is not an all-zero-wire experiment: reset invokes the client's
schema constructor, whose defaults include biased enums and null references.

Restoration's helper is not wired into admission. A future trial must preserve
all current63 scene globals plus the four resident globals, not merely supply
the four extras. Otherwise ongoing objectives/sequences/timers get reset.
Frame3640 also carries an inline ownership map; the helper emits an ownership-
free stream. Keep live ownership/epoch/sequence handling separate when wiring
it, and do not treat dropping that map as part of the generation comparison.
A retained record must come from the same owned mission instance and lifetime.

The package catalogs establish keys, names, global placement and schema pairs.
Scene/object-list metadata is retained in JSON, but the runtime sensor struct
has no placement identity or lifetime token. The current candidates therefore
remain first-entry probes; they do not prove correct revisit restoration.
