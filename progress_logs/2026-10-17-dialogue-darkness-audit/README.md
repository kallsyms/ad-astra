# Dialogue and Darkness Zone analysis — October 17

This pass reviews the implemented mission and strike inventory against D1
transcripts, contemporary guides, installed package bindings and the current
server. It changes no production behavior and runs no new RPCS3 trials. The
uncommitted population rollout remains intact.

## Main findings

**Explicit server sequence scheduling covers five gameplay kinds.**
Five of the 53 ordinary/special gameplay kinds have explicit family-5 sequence
commands in their serving paths: A Guardian Rises, Restoration, The Dark Within,
The Warmind and The Devils' Lair. The other 48 have no direct F5 start sites in
their activity projectors. Shared ambient/public-event playback, movies and
native AI/event playback are separate possibilities; this is not evidence that
48 activities are silent.

The five existing paths contain 94 active command declaration sites and 20 stop
sites. They include music, effects, argument updates and dialogue-name
candidates, not 94 spoken lines. Guardian's callers were checked for reachability.
There is no identified general speech queue handling priorities, interruptions,
subtitle completion or per-player heard-history. Ordered mission command
publication is not such a queue. See the [shared audit](shared/README.md).

**Darkness Zone presentation, respawn delay and checkpoint recovery must be
reconstructed separately.** The server has typed F34 `hard_wipe_globals`,
activity lifetime state, an installed 30-second darkness respawn variable and
checkpoint reconstruction. These are useful building blocks; none alone proves
that the client displays or applies the right restriction at a retail boundary.
Some early mission projectors already change F34 during gameplay, so claiming
that no relevant triggers are sent would be incorrect.

The per-activity reports identify guide-supported entry/exit stages and compare
them with current checkpoint eligibility. Exact volume boundaries, the F34/native
UI predicate and fireteam recovery remain separate evidence gaps. In particular,
server checkpoint support currently centers on verified solo death; its existence
does not establish full-party wipe behavior.

## Concrete follow-up targets

- Eight Earth/Moon stories have a guide-supported restricted encounter but no
  explicit checkpoint policy: Restoration, The Dark Within, The Warmind,
  The Dark Beyond, The World's Grave, The Sword of Crota, Chamber of Night and
  Shrine of Oryx. Guardian's tutorial requirement remains unresolved separately.
- A Kell Rising and Queen's Ransom likewise lack registered recovery policy;
  their guides identify restricted final-cave and Citadel segments respectively.
  Cayde's Stash has spawn/objective checkpoint handling without registration in
  the shared checkpoint mechanism. These are recovery capability gaps, not
  proof of a missing HUD effect.
- Existing policy can begin earlier than a guide's named Darkness boundary:
  Stranger's pre-conflux combat, Scourge's Kell's Guard encounter and Ruling
  House's earlier Servitor stage are examples. Do not turn every current
  checkpoint phase into a restriction-on event.
- Undying Mind offers an explicit retail off/on discriminator: restriction ends
  after the Divisive Oculator and resumes near the final-room Vex. Black Garden
  also has a guide-supported exit from the upper restriction before later
  scanning. These are useful alternatives to testing entry alone.
- Warmind's retained hardware contains an earlier music-controller argument
  stage absent from the current script. This is a supported music scheduling
  omission; it does not establish the timing or absence of a spoken line.

## Source and version constraints

The source audit covers selected wire families in the same 62 verified scenario
and world catalogs used for the population review. It records 33,648 distinct
catalog-scoped bindings, including 21,058 F5 rows and 653 dialogue-named
candidates. Shared resources and alternatives repeat across catalogs. These are
**not** counts of dialogue lines, missing cues or required starts. Another 1,145 non-null
referenced sequence resources are outside the previous verified extraction
cohort; their absence from that cache is not proof that the installed game lacks
them. See [source inventory](source-inventory/README.md).

Startup is also not uniform: `authoredStrikeBaseline` explicitly stops F5 only
in selected registries. Other declared dialogue registries can receive generic
reset with authority absent. Neither state establishes all automatic native
playback behavior. A useful implementation must join each intended beat to its
actual asset, controller, registration and producer before deciding what to send.

Existing native research establishes that an F5 start depends on a marker
change; rewriting only the timestamp does not establish a restart. Native
playback can seek or expire based on its authoritative start time. A future
scheduler must therefore handle checkpoint/reconnect age and replay deliberately,
not merely resend marker zero at every objective.

Retail references must match installed PS3 1.24. In particular, Bungie's
[August 27, 2015 update](https://www.bungie.net/7/en/News/article/13430/7_Bungie-Weekly-Update---08272015)
changed TTK Nightfalls so wipes no longer sent the fireteam to Orbit, and changed
the death timeout to 30 seconds. Generic wiki tables still describing the older
penalty cannot define our policy. D2 reprises, Rise of Iron and quest/Taken
alternatives are kept separate in the activity reports.

## Per-activity evidence

Each activity row includes source/code references, retail references, ordered
cue groups, Darkness entry/exit/retry questions and suggested follow-ups.

| Scope | Report |
| --- | --- |
| 13 Earth/Moon stories, including tutorial | [Analysis](earth-moon-story/README.md), [activity rows](earth-moon-story/activities.json) |
| 15 Venus/Mars/House of Wolves stories | [Analysis](venus-mars-story/README.md), [activity rows](venus-mars-story/activities.json) |
| 11 Taken King/special stories, plus cinematic appendix | [Analysis](ttk-special-story/README.md), [activity rows](ttk-special-story/activities.json) |
| 14 ordinary strikes, with variant caveats | [Analysis](strikes/README.md), [activity rows](strikes/activities.json) |
| Shared codecs, publication, native semantics and Crota reference | [Analysis](shared/README.md), [evidence](shared/findings.json) |
| Independent installed resource bindings | [Analysis](source-inventory/README.md), [counts/limits](source-inventory/source-summary.json) |

## Recommended implementation order

1. Recover the native Darkness/restricted-respawn predicate and its on/off
   inputs. Use an early captured mission with existing F34 transitions, then a
   later mission with a guide-supported clear/re-enter boundary. Do not rename
   opaque F34 fields from correlation alone.
2. Define shared restriction policy separately from checkpoint eligibility:
   activation, clearing, solo/all-party death, revive, retry, reentry, reconnect
   and difficulty. Fill missing recovery policies only after identifying the
   correct encounter boundary and spawn/reconstruction prerequisites.
3. Resolve selected dialogue sequences end to end—asset/producer/marker,
   registration and timing—then add a shared authored cue interface using the
   existing typed publication clock and durable outbox. Avoid a global guessed
   timer or a packet per transcript line.
4. Apply the per-mission ordered cue contracts, preserving movie/AI-driven
   content and version-specific alternatives. Unknown queue priority,
   interruption and heard-history should remain explicit until recovered.
5. Test actual cold initialization and serving projectors, duplicate/reordered
   events, stop/restart, publication delay, wipe/reconnect and late join. Test
   Darkness clearing during travel as well as entry. Later targeted native
   validation should inspect audio/subtitles and restriction/revive behavior;
   screenshots or emitted packet counts alone cannot prove those outcomes.

This is an analysis and implementation backlog, not a claim of complete retail
cue coverage or newly validated audio/restricted-respawn behavior.


## Coverage and validation

The four activity reports contain 59 unique rows: all 53 gameplay kinds plus six
cinematic activities. They organize 334 ordered narrative/event groups; these
are review anchors, not a count of spoken lines or a complete cue denominator.
Crota remains a shared-protocol reference appendix, and strike alternatives
remain separately qualified rather than counted as extra ordinary strikes.

All report JSON parses, all local Markdown links resolve, and the activity set
matches the serving inventory without duplicates or omissions. Source citations,
scoped package joins and recorded hashes were checked in the individual lanes
and independently reviewed. The 2,078 production files recorded before this pass
are unchanged. `git diff --check` passes. No Go tests or native trials were run
because this pass changed only research documentation and evidence inventories.
See [validation.json](validation.json). No commit or push was performed.
