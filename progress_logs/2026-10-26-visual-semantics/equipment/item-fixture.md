# Private reusable equipment fixture

Variant2 is a private source-copy addition beside the already qualified lock
adapter. It passed eleven focused tests and built with Go1.26.3,
GOMAXPROCS2/-p2. Exact source hashes, binary hash and build limits are recorded
in `item-build-002-result.json`; no production source, flag or API is changed.
This uses the last of the two production variant builds authorized by root.

`equipment_item` captures one exact selected-character item and its complete
materialized talents. It permits only typed ItemLevel, RequiredLevel,
QualityLevel and indexed XP scalar selectors, plus a logical StackCount
control. Grid/progression, acquired nodes, rolls and active ability triples are
held to their installed definition and are changed through actual native
operations. Existing declared node counts, roll limits and ability sources are
validated before a fixture write. A single compare-and-set transaction rejects
stale owner/item/talent state. DB commitment and completed ordinary inventory
publication have separate receipt flags.

Base-level mutation is restricted to the source-supported starter definitions
8e0e/8e17 and values1/2. Required level is bounded0..40; the first quality probe
is bounded to observed0..5; each XP scalar is bounded0..10,000,000. These are
fixture limits, not inferred retail domains or scales. Base/creation level is
distinct from Attack/Defense and Light. In particular335 is never accepted as
a starter base-level probe. Installed creation levels49/52 also show why
character level40 is not a universal item-base-level cap.

The logical quantity control changes both persisted StackCount and native
reference Meta0 in one transaction while preserving order/header/identity and
timestamps. It requires a source-qualified stackable definition and exact
consistent original quantities. This explicitly tests a shared quantity input;
it does not pretend the two storage copies were independently varied.

After an actual native purchase changes the captured talent state, restoration
requires its newly observed exact talent SHA. The fixture then restores the
captured complete baseline. Such restoration is disclosed diagnostic setup,
not an earned progression reversal. Native receipts remain preserved.

`equipment_operation` requires an exact current item SHA and invokes only the
existing owned EquipItem, TransferItem or SetQuestTrackedState operation. Its
FixtureGrant action creates a fresh source-qualified item through Store.GrantItem
as explicitly disclosed prerequisite assistance before a measured baseline.
It never swaps a definition and calls that a one-field causal result. A new
grant's existing API parameter named PowerLevel initializes creation level;
this local grant policy's mixed units remain under investigation. The fixture
caps such preparation at the source-observed creation-level range0..52 and
makes no Attack/Light equality claim.

All requests require the exact active main Session and selected character,
unique case IDs and a short explicit deadline. No HTTP endpoint exists.
Original source/request/receipt/body/screenshot evidence must agree before a
field receives any visual qualification. Offline tests qualify the fixture,
not gameplay semantics.
