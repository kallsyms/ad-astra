# Typed object initialization arguments — September 18, 2026

Extended the package-driven sensor initializer's object annotation with an
optional source reference and up to three typed dynamic arguments. Supported
schemas are80802140 (enum, object-filter reference, signed integer, boolean)
and8080279a (three signed-integer/signed-integer/float triples). Unknown field
semantics retain field numbers. Invalid references, conflicting argument
schemas, oversized vectors and nonfinite floats fail before emitting a record.
Existing annotations with no arguments keep their previous wire encoding.

The native comparison tests use June16 embedded primary scene58400's Warmind
terminal47, door update58520/85 and Restoration closure3403/107. They match
all authoritative bits, including biasing and dynamic schema selectors. The
terminal's native sensed suffix is present and explicitly absent from generated
state; generated initialization does not pretend to have observed an interaction.

This is an encoder building block, not an inferred fresh-state policy. No
local-initialization mode or default mission behavior changed. The terminal
binding can be resolved by its package-global name
`obj_placement_m2_o3a._object_filter`, but those names alone do not choose the
argument values or lifecycle generations. Live object-initialization comparison
remains pending the captured mission baseline and scoped encounter experiment.

Validation: focused native-authority and invalid-annotation tests, full BAP
suite and staticcheck for the BAP package passed. Existing Tower annotation
comparisons still pass.
