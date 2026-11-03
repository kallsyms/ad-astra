# Director category evidence, 2026-10-27

Seven of the nine named values have an independently decoded original client
C2A selection and a same-run original visible witness. Five belong to this audit;
City and Hangar belong to explicitly older serving revisions. This is a proposed
observational mapping for root review, with no category-only causality claim.

The [nine-row manifest](director-type-evidence-map-001.json) preserves the exact
canonical presentation case IDs, frozen source IDs, original trace paths and
hashes, raw selection bytes, response frames, original PNG paths and hashes, and
source/fixture limitations. The eight small decoder outputs are in
[director-type-evidence-001](director-type-evidence-001/). No original capture,
canonical result, production source, fixture, or runtime was changed.

| Named value | Native category | Original selection | Same-run visible witness | Scope |
| --- | --- | --- | --- | --- |
| Story | `648999f4` / 1686739444 | P08 sequence frame184, hash `b9fccac3`, response187 | Restoration Level2 Story/Normal card, ordinary arrival | Current audit |
| Social | `5ec025c8` / 1589650888 | Cold Tower A1 frame142, hash `df283afb`, response145 | Tower preview, Tower Plaza fixed view | Current audit |
| Strike | `f502dd07` / 4110605575 | P08 F11 frame130, hash `020bca3c`, response133 | Fallen S.A.B.E.R. Level36 Normal card, initial Shore | Current audit |
| StrikePlaylist | `ac34f818` / 2889152536 | None found in reviewed originals | No paired native/visible witness | Gap |
| Nightfall | `224e8c03` / 575572995 | None found in reviewed originals | No paired native/visible witness | Gap |
| Cinematic | `4d78882e` / 1299744814 | CityF frame177, hash `6eaf0959`, response180 | Two letterboxed movie PNGs plus native Started/Retired sequence | Historical 2026-10-02 |
| HangarCinematic | `833234ad` / 2201105581 | Completed-Cayde exit frame387, hash `0f0a84cb`, response391 | Cayde/Amanda Hangar movie PNG, automatic movie lifecycle | Historical 2026-10-11 |
| Patrol | `d07bb2d7` / 3497767639 | P07 mask018 frame190, hash `4990ddce`, response193 | Patrol the Moon card, Moon/Warsat HUD | Current audit |
| MoonRaid | `31ef6850` / 837773392 | Crota A1 frame216, hash `6d7cc3bc`, response219 | Crota's End normal card, Council checkpoint landing | Current audit |

Each selection is actual client C2A subtype4, with inner protobuf varint fields
1=ActivityHash and 2=ActivityType. The existing protobuf parser consumes the full
outer and inner payloads. Every listed response is the subsequent same-connection,
same-context C2B with status prefix `00c8`. A response alone is transport support;
the original image and native activity lifecycle provide the visible association.
All nine values and the parent field remain in the classification lane.

Important limits:

- ActivityHash varies with the category. These observations establish a scoped
  category/activity association, not the effect of changing ActivityType alone.
- Several current cards are partially covered by a tutorial panel. The manifest
  records the readable title/difficulty and links same-run world originals.
- CityF's compiled Guardian-to-City substitution never matched an actual request.
  The menu label said A Guardian Rises, while the actual first selection was City.
  The movie images show film presentation without a readable City title.
- Hangar's `hangar-current1.png` is the film witness. `hangar-progress2.png` is
  already Orbit. The earlier normal-composition build receipt was not a live
  witness and is not used as one.
- HangarCinematic and MoonRaid being absent from a common activityPlayerEvent
  entry switch limits that route; it does not invalidate either native category.
- The source parser accepts other nonzero uint32 categories. The nine named
  constants are not a closed numeric native enum.

The suspected actor Nightfall menu detour was independently decoded as ordinary
Strike: frame504, hash `020bca3c`, category `f502dd07`, response507. No Nightfall or
playlist selector occurs in that closed trace. The older Nightfall focused review
explicitly states `native_variant_acceptance:false`. Catalog entries, filenames,
source tests, and card hover without the matching selection do not close either
gap. This bounded review covered eight original traces and targeted receipts; it
does not assert that every repository or NAS capture lacks those values.

The next possible reuse candidates are SABER Nightfall node72 (`b70aca6c`) and
playlist children280 (`cc45a218`) or319 (`96f423a5`), with the already-used SABER
scenario/assets. These are source identities only. The current source registers
the aliases, but neither a legal unlocked native preview nor the parent playlist
selection/child-resolution route is qualified on the owned stopped fixture. The
startup category's `nightfall_enabled=false` is an authored input, not a proven
launch-availability gate. No launch, type-only substitution, unlock bypass, or
whole mission replay is proposed from those facts. A future bounded trial first
needs a valid ordinary Director card and its actual native selection; if the UI
refuses or selects another category, preserve that boundary and stop.

The owned row3 runtime remains stopped. Root154's normalized independent receipt
hash was updated in its separate acceptance companion; sealed clock originals
remain unchanged.
