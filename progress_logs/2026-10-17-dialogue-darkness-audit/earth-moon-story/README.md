# Earth/Moon story dialogue and Darkness audit — 2026-10-17

Analysis only for the 13 ordinary PS3 1.24 story selections below. No production
changes, builds, emulator runs or new audio observations. The adapted
[mission skill](../../../.agents/skills/implement-destiny-missions/SKILL.md)
workflow was limited to guide/transcript, source and package research.
[activities.json](activities.json) contains the ordered cue groups, exact code
anchors, current file hashes, explicit command sites and scoped package candidates.

Coverage: 13 activities, 13 D1 transcripts, 13 contemporary walkthroughs plus
one competing wiki boundary, 71 ordered cue groups, and 298 explicitly defined
selected-catalog candidates. These counts are inventory counts, not retail
completeness. The candidate subset is all F5 slots in each named mission sequence registry,
plus all F6/F34 slots; other audio-bearing events remain possible.
Independent raw source confirms all298 candidates are retained in selected
scene catalogs. Those catalogs contain public-event and patrol controllers too, so their
total F5 count is not a campaign dialogue denominator. Source revision and
script/audio dependency limits are preserved in the JSON. The independent
[all-family source inventory](../source-inventory/activities.json) and
[scoped binding inventory](../source-inventory/binding-inventory.json.gz) retain
raw object/config hashes, component offsets, sequence resource references,
durations and modes. Referenced resource bodies absent from that cohort remain
explicitly unresolved; duration is not a recovered dialogue deadline. `ffffffff`
is a null resource sentinel, excluded from unresolved non-null asset counts.
Outside this verified cache does not mean absent from the installed game.

| Activity / retail sources | Current cue scheduling | Explicit retail Darkness boundary | Current server checkpoint reset |
| --- | --- | --- | --- |
| A Guardian Rises ([transcript](https://www.ishtar-collective.net/transcripts/a-guardian-rises), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/the-tower/a-guardian-rises)) | F5 commands across Wall, weapon, Divide and ship stages; owned F6 opening/exit lifecycle | Unresolved; the guide’s dark Wall lighting is not restriction evidence | None registered; tutorial reset requirement unresolved |
| Restoration ([transcript](https://www.ishtar-collective.net/transcripts/restoration), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/restoration)) | Crash/network interactions, Dock/Archon and results have explicit F5 commands; opening spoken binding unresolved | Dock13 Hangar; guide describes restricted respawn, checkpoint return and teammate revive | None registered; ordinary personal respawn preserves earned clears |
| The Dark Within ([transcript](https://www.ishtar-collective.net/transcripts/the-dark-within), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/the-dark-within), [wiki](https://www.destinypedia.com/The_Dark_Within/Walkthrough)) | Startup batches several candidates; Ghost/door and interior triggers start/stop others | Prima: through opened gate. Wiki: at sealed door before deployment. Exact volume unresolved | None registered |
| The Warmind ([transcript](https://www.ishtar-collective.net/transcripts/the-warmind), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/the-warmind)) | Sparrow/amplifier, terminal, wave and results F5 commands; one supported earlier **music** stage omitted | Terrestrial Complex entrance; guide describes death reset to zone start | None registered; owned respawn resumes observations |
| The Last Array ([transcript](https://www.ishtar-collective.net/transcripts/the-last-array), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/the-last-array)) | Pickup/terminal/wave/finish gates exist; no direct F5 starts in activity effects | Terrestrial Complex interior before control station | Array `station` / `defense` |
| The Dark Beyond ([transcript](https://www.ishtar-collective.net/transcripts/the-dark-beyond), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/the-dark-beyond)) | F6 opening and dead-Guardian movies; no direct F5 starts in activity effects | Temple gate battle following the dead-Guardian scene | None registered |
| The World’s Grave ([transcript](https://www.ishtar-collective.net/transcripts/the-worlds-grave), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/the-worlds-grave)) | Separate Kranox/key, console and defense gates; no direct F5 starts | Circle of Bones and later Grave passage; off/on subdivision unresolved | None registered |
| The Sword of Crota ([transcript](https://www.ishtar-collective.net/transcripts/the-sword-of-crota), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/the-sword-of-crota)) | Banuk, actual relic and prince gates; no direct F5 starts | Descending into Gatehouse | None registered |
| Chamber of Night ([transcript](https://www.ishtar-collective.net/transcripts/chamber-of-night), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/chamber-of-night)) | Two crack scans and F6 Stranger contact; no direct F5 starts | Temple interior after Stranger contact | None registered |
| Shrine of Oryx ([transcript](https://www.ishtar-collective.net/transcripts/shrine-of-oryx), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/shrine-of-oryx)) | Baron, Ghost, Sardok and separate core gates; no direct F5 starts | Hall of Wisdom | None registered |
| Fist of Crota ([transcript](https://www.ishtar-collective.net/transcripts/fist-of-crota), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/expansion-i-dark-below/missions/fist-of-crota)) | Omnigul/Blade/Sardon progression; no direct F5 starts | Guide explicitly names only Grottos; Dark Burden is a separate debuff | Grotto `boss` |
| Siege of the Warmind ([transcript](https://www.ishtar-collective.net/transcripts/siege-of-the-warmind), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/expansion-i-dark-below/missions/siege-of-the-warmind)) | Hall, controls, Omnigul, defense and Ogre gates; no direct F5 starts | Seraphim Vault after Bunker door/corridor | Vault hall/control/console/intro/waves/boss |
| The Wakening ([transcript](https://www.ishtar-collective.net/transcripts/the-wakening), [guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/expansion-i-dark-below/missions/the-wakening)) | Temple/Grave/Chamber, Wakers and Soul stages; no direct F5 starts | Chamber of Night explicitly named; earlier restrictions unresolved | Temple, Grave and Chamber eligible phases |

The four registered checkpoint policies use a reconstructed **4-second solo
wipe countdown**. That is neither the guide’s respawn wait nor an established
Darkness activation duration. The shared arm checks independently verified solo
ownership; one dead party member cannot authorize it. The nine definitions with
no policy include Guardian, whose tutorial requirement remains unknown. For the
other eight, the retail restricted-zone recovery expectation lacks an explicit
server checkpoint policy. This does not prove native restriction/HUD absence.

The Wakening’s registered Temple/Grave eligibility begins earlier than the
opened guide’s explicit Chamber boundary. This needs comparison, not automatic
removal: a guide naming one zone does not establish that earlier segments are
unrestricted. The World’s Grave names two restricted segments without defining
their intervening off boundary. Every activity still lacks an independently
measured restriction-clear volume/tick in this audit.

F5 is an implemented sequence command, not a recovered general dialogue queue.
[Its typed state](../../../v2/internal/bap/sensor_commands.go#L5) carries Marker,
StartTick, Source and up to three arguments. Marker255 stops playback; the
[projector](../../../v2/internal/bap/mission_world_publication.go#L114) retains
StartTick on same-marker updates unless Restart is requested. That prevents
some refresh restarts but establishes no priority, voice-overlap, subtitle,
preemption, late-join or wipe/replay contract. F6 cinematic admission/retirement,
F40 performance and authored client/object patterns are separate paths.

The explicit F5 active-command/stop site counts are Guardian33/3,
Restoration13/4, DarkWithin16/8 and Warmind23/3. They include argument-only
updates and are not playback or spoken-line counts. Nine later mission effects
contain no direct F5 starts. Their transcript milestones therefore remain
unresolved bindings or client-automatic candidates, rather than proven missing
dialogue. In particular, batch-starting several `seq_d_` candidates on initial
readiness does not establish retail sequencing of their individual lines.

There is one narrower, independently supported **music** omission. Hardware
primary59104/73 stops `82945a01:5:15` and starts music23 with argument1 before
Warmind’s terminal interaction;59228/402 later changes argument3 while retaining
the activation tick. Current infiltration starts15, while terminal/wave1 first
starts23 with argument3. The earlier stop/start stage is absent. See
[current finding](../../../notes/mission-player-interaction-state.md#L243) and
[compact hardware evidence](../../mission-player-state-20260917-evidence/warmind-piperoom-terminal.json).
This does not establish missing spoken dialogue, audio silence, an exact
location predicate or a combat prerequisite.

F34 has a typed timer and two still-opaque booleans/enum. Restoration changes
its published values at warp-drive/Dock progression and clear/results; Warmind
changes them at infiltration and tap-clear/results. Guardian also publishes
F34, while DarkWithin’s direct effects only contain clear/results changes.
The exact per-activity values and source lines are in the JSON. They must not
be renamed as Darkness/revive flags without consumer evidence. Likewise,
global`11fec628` is a respawn-delay candidate, not a zone switch; the ordinary
`missionObjectiveVariables` initializer used here supplies objective arrays and
does not publish that key.

Focused backlog:

- Bind installed audio/subtitle assets and event/pattern consumers to each
  transcript milestone. Source confirms Shrine`917e8c7e`, Fist`da7309d3`,
  Siege`ef78ad7a` and Wakening`995fbd7f` have retained dialogue/music sequences
  with descriptive names (`seq_dialog_*`, `seq_bonzo_dialog_*`, `seq_music_*`).
  These naming variants are not omitted catalogs. Exact activation/asset
  bindings remain unresolved; absent dependent resources are not empty cues.
- Resolve DarkWithin’s competing door boundary and F34/player/lifetime/global
  transitions around entry, encounter clear, personal death and a true wipe.
- Compare the eight guide-supported recovery segments lacking an explicit
  server checkpoint policy; qualify client behavior before proposing a fix.
- Verify opening/landing ownership, optional tutorial delay cues, per-pickup
  LastArray remarks, boss-stage reactions, interruption, duplicate admission,
  retry, reconnect and late join with audio/subtitles in a later targeted trial.
- Keep D2 New Light/Shadowkeep, Taken/public-event alternatives, localization
  and distinct difficulty/quest aliases separate. The Ishtar recordings span
  2015–2016; they establish D1 ordering, not byte-exact installed asset identity.

Validation for this report is JSON parsing, 13 unique activities, source-anchor
and path checks, inventory-count reconciliation and diff review. No gameplay
or audio completeness claim is made.
