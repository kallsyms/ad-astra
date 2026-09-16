# Quest and mission reward web references

Follow-up to [story-rewards.md](story-rewards.md), checked 2026-09-15.
The most useful sources found are **Fandom's individual quest pages** for
turn-in placement and named items, **DestinyGameWiki's Legendary Marks page**
for numerical quest currency awards, and **Gamer Guides' mission walkthroughs**
for original-campaign XP. Destinypedia is useful for identifying version changes.

The companion [evidence catalog](generated/quest-reward-web-evidence.json)
contains 31 reports: 15 historical mission XP entries, seven quest currency
entries and nine turn-in entries. Where applicable, it records current manifest
quest/step hashes, active compact kinds and vendor corroboration. These are secondary-source reports. Their subsequent runtime integration and
package-bound native vendor mappings are documented in
[quest-reward-execution.md](quest-reward-execution.md); historical XP remains an
explicit fallback wherever there is no stronger hardware evidence.

## Original campaign: actual XP figures

Gamer Guides gives explicit difficulty-dependent numbers. Its guide originated
in 2014, although pages display later update timestamps. The mission levels and
old token/vehicle rewards demonstrate that these sections describe the original
progression flow. A later page timestamp alone does not establish Year 2 rules.

| Mission | Normal XP | Heroic XP | Other advertised reward / source |
| --- | ---: | ---: | --- |
| Restoration | 1800 | 2200 | [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/earth/restoration) |
| The Dark Within | 1800 | 2200 | [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/earth/the-dark-within/destiny/guide) |
| The Warmind | 1800 | 2200 | [GRYOnline guide](https://www.gry-online.pl/poradniki/destiny/the-warmind/z811b13) |
| The Last Array | 1800 | 2200 | Heavy weapon upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/earth/the-last-array) |
| The Dark Beyond | 2000 | 2400 | Special weapon upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/moon/the-dark-beyond) |
| The World's Grave | 2000 | 2400 | [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/moon/the-worlds-grave) |
| Chamber of Night | 2000 | 2400 | Primary weapon upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/moon/chamber-of-night) |
| A Stranger's Call | 3000 | 3600 | Armor upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/venus/a-strangers-call) |
| Ishtar Collective | 3000 | 3600 | Armor upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/venus/ishtar-collective) |
| The Archive | 3000 | 3600 | [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/venus/the-archive) |
| Eye of a Gate Lord | 3000 | 3600 | Ship upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/venus/eye-of-a-gate-lord) |
| Exclusion Zone | 4000 | 4800 | Sparrow upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/mars/exclusion-zone) |
| The Garden's Spire | 4000 | 4800 | Armor upgrade; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/mars/the-gardens-spire) |
| The Buried City | 4000 | 4800 | [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/mars/the-buried-city) |
| The Black Garden | 4000 | 4800 | Mote of Light; [Guide](https://www.gamerguides.com/destiny/guide/walkthrough/mars/the-black-garden) |

Do not overwrite current capture-backed Dark Within completion XP with 1800:
our trace identifies 3500 completion XP separately from combat XP. The Warmind
+3700 selected-XP update remains an aggregate with unresolved composition.
Those are materially different observations, not grounds for inventing a
multiplier. See [mission-reconciliation.md](mission-reconciliation.md).
The guides also do not establish repeat-clear eligibility, level scaling or
all random post-mission drops.

## Taken King: numerical quest currency rewards

The wiki explicitly separates these from repeatable daily/weekly awards:

| Quest | Step | Legendary Marks |
| --- | --- | ---: |
| The Vanguard's Hand | 1, Dread Patrol | 25 |
| High-Value Targets | 1, Remnants of Darkness | 25 |
| Neverending Battle | 3, Vanguard Heroic Strikes | 25 |
| Neverending Battle | 5, Vanguard Nightfall Strikes | 25 |
| The Taken War: Earth | 1, Blighted Coven | 20 |
| The Taken War: Venus | 1, Paradox | 20 |
| The Taken War: Mars | 1, Tenebrous Tunnels | 20 |

Source: [Legendary Marks, non-repeatable quests](https://www.destinygamewiki.com/wiki/Legendary_Marks).
These seven step identities and their Marks display declarations match our
manifest. Their numerical values remain zero there; the amounts above come
from the wiki. The server awards these once when persisted step objectives complete; retail
packet timing for these seven steps remains unvalidated. Do not
interpret these as Marks on every replay of those missions or playlists.

[High-Value Targets](https://www.destinygamewiki.com/wiki/High-Value_Targets)
also identifies a heavy-weapon turn-in at Zavala.
[Neverending Battle](https://www.destinygamewiki.com/wiki/Neverending_Battle)
separates its three weapon upgrades across subsequent Ikora visits. This is
useful evidence for separating mission/counter completion from equipment claims.

## Named campaign turn-in rewards

**The Taken King**, final Tower visits:

- Step 15, Eris: a Ghost-shell choice, listing Verdant, Turquoise and Purple Spine.
- Step 16, Cayde: a class item; the page supplies Titan examples, not a full pool.
- Step 17, Zavala: choose An Answering Chord, Down and Doubt 00-0, or Apple of
  Discord; the page also lists the Tristesse shader.

Source: [The Taken King quest](https://destiny.fandom.com/wiki/The_Taken_King_(Quest)).
The exact three-weapon pool matches current Zavala vendor `1990950`, category
array position 38, with quantity one per offer. The quest's final step hash is
`3369699106`. This substantially strengthens the proposed quest-to-choice
association, but does not decode its eligibility selector or shader timing.

**House of Wolves**, useful vendor milestones:

- Step 13, Petra after The Ruling House: Judgment's Right Hand emblem.
- Step 14, Variks: Royal Amethyst.
- Step 18, Petra after Queen's Ransom: Vestian Dynasty, Royal Amethyst and Firm
  Decree emblem.
- Step 19, Variks: Treasure Key.

Source: [House of Wolves quest](https://destiny.fandom.com/wiki/House_of_Wolves_(Quest)).
The current manifest contains the corresponding quest steps, a Vestian Dynasty
reward offer at Petra and a Treasure Key offer at Variks. Several active items
share the name Royal Amethyst, so a name match cannot select the proper native
kind. The wiki adds useful names absent from some step display declarations;
that does not make every extra named item independently package-validated.

**The Dark Below**: current quest ends with Will of Crota and a final Eris
special-weapon turn-in. [Fandom](https://destiny.fandom.com/wiki/The_Dark_Below_(Quest))
and [Destinypedia](https://www.destinypedia.com/Quest) together identify the
campaign reward as Murmur. Our manifest has a quantity-one Legendary Murmur
(`2609120348`) offer in Eris category position 35. The subsequent package analysis bound this quest to Eris native event 7,
action 0, sale 16 (public API sale positions differ). Older [launch-era guidance](https://primagames.com/tips/how-unlock-will-crota-strike-destiny-dark-below)
places Murmur after The Wakening, before the separate strike-unlock quests.
Those flows must remain versioned.

**A Broken Will**: one of Arc Edge, Sol Edge or Void Edge; final material
selection distinguishes the elements. This is a choice, not three simultaneous
weapons. [Quest reference](https://www.destinygamewiki.com/wiki/A_Broken_Will).

## Source quality and next use

There is no complete, version-matched retail reward algorithm in these pages.
The best next implementation candidates are the named, manifest-corroborated
vendor choices and the one-time Marks awards above, followed by live validation
of the transaction boundaries. Historical campaign XP provides comparison
values, not replacements for newer hardware observations.

Use the [quest index](https://www.destinygamewiki.com/wiki/Quests) and
[exotic quest index](https://www.destinygamewiki.com/wiki/Exotic_Quests) for
further coverage. They mix Year 2 with Rise of Iron and later content; do not
import Year 3-only quests into the PS3 catalog. Fandom quest pages often link
their original Bungie item hash, which makes matching against our active table
much safer than identifying steps from names alone.
