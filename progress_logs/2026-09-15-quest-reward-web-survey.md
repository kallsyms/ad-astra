# 2026-09-15: Broader quest reward web survey

User requested better wiki/reference coverage after the initial base-campaign
package reward catalog.

Found individual Fandom quest pages with vendor turn-in item names, a
DestinyGameWiki table of explicit non-repeatable Legendary Mark amounts, and
Gamer Guides / GRYOnline historical mission XP figures. Several search results
were D2, post-PS3 Year 3 content, or republished walkthroughs; these were not
used as current PS3 grant policy. Failed page fetches were sometimes recoverable
through indexed search excerpts; no page access controls were bypassed.

Recorded 31 compact reports in
`notes/generated/quest-reward-web-evidence.json`: 15 historical mission entries,
seven currency entries and nine quest-turn-in entries. All source links,
provenance and qualification are retained. This is a curated evidence file,
not generator input for the embedded runtime catalog. The readable comparison
and source assessment are in `notes/quest-reward-web-sources.md`.

Read the existing local final D1 manifest and active PS3 kind table to resolve
quest/step identities, check the presence of Marks declarations and identify
candidate vendor corroboration. Particularly useful: Fandom's final Taken King
weapon choice exactly matches the three items in Zavala category position 38.
Also found Legendary Murmur at Eris and Vestian Dynasty / Treasure Key offers
at their appropriate Reef vendors. These matches do not prove native eligibility
selectors. Multiple Royal Amethyst hashes remain unresolved.

Historical XP differs from the existing Dark Within hardware evidence; no
runtime amounts were overwritten. Older Dark Below reward timing differs from
the Year 2 ordered quest, so both versions are explicitly distinguished.

Validation: JSON syntax and report totals checked; all recorded quest and step
identities resolved in the active table, Marks-bearing steps were checked
against the public declaration, and the Zavala three-weapon set was compared
exactly to the vendor manifest. `git diff --check` passed. No production code,
server DB, emulator state or runtime reward policy changed; no game trial or
Go test run was needed for this research-only addition.
