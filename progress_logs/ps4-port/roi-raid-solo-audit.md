# 2026-12-02 — normal Wrath soloability and server cardinality audit

Retail normal Wrath has published solo completions. Six clients remain a useful
full-fireteam regression cohort; they are not a qualified minimum. The requested
acceptance is now an actual solo normal playthrough through every encounter,
rewards and return, with earned prefixes retained. A segmented implementation
trial must be described as segmented rather than continuous or flawless.

## Primary retail evidence and its limits

- [Vosik the Archpriest, Solo Wrath (Part 1/2)](https://www.youtube.com/watch?v=R4GHzfjkc5w),
  published 2020-08-16: the indexed author description says the full recording
  was split because of PS4 rendering length. It credits entrance strategies,
  Choleric-based Vosik, the Titan Siege part technique, and cannon/Titan Aksis
  techniques. This is the user-supplied recording. Only its published description
  was recovered in this audit; exact frames, timing and Part 2 are not yet
  independently inspected. Splitting an upload does not itself establish an
  encounter-spliced run or prove continuity.
- [Aksis Bake, Solo Wrath (FULL RAID)](https://www.youtube.com/watch?v=xZ1WcNwLuy0),
  published 2020-01-11: the author's indexed description explicitly identifies
  normal 370, encounter splicing and a Vosik account switch for Choleric Dragon.
  It supplies separate primary corroboration for normal encounter solos, not
  an uninterrupted one-character run or a heroic-mode result.
- [Bungie's ScaRdrow interview](https://www.bungie.net/7/en/News/article/45413),
  2016-11-02, independently confirms solo Aksis. The first-person account
  describes collecting all three bombs, overcoming Charge Lockout using
  Sunsinger, moving between real back stuns and tight final-stand damage. The
  embedded original video is `ZaHhGWmldgk`. This is stronger evidence than a
  standard six-person role guide for whether the encounter requires three
  distinct players.
- [Esoterickk, Solo Aksis Phase 1](https://www.youtube.com/watch?v=nBo67Rvukz8)
  has an indexed first-person cannon technique description. Its last-shot
  handling is a native technique to investigate, not permission for a server
  to skip charge lockout, invent a pickup or mark an unmatched impact.

Direct YouTube page/frame retrieval and bounded epyc2 `yt-dlp` attempts did not
complete. The hung owned extractors were stopped. No audiovisual inspection is
claimed from the indexed descriptions. No D2 universal-cannon explanation is
transplanted into this installed D1 build.

## Cardinality correction

The earlier JS required at least three living native admissions before preparing
any empowerment assignment. The BAP assignment parser and publication commit
also required exactly three targets/bindings. These were reconstructed server
restrictions, not installed holder/filter cardinality. They made genuine solo
and duo Aksis impossible even if every physical mechanic were reproduced.

The corrected policy selects `min(3, eligible current lives)`, with zero
eligible lives preparing nothing. A full roster still selects three distinct
owners. The sorted deterministic selection and joint primed/boost assignment
remain disclosed reconstruction: the original encounter script is unavailable.
Retail solo evidence justifies removing the minimum, not claiming the original
selection RNG or all two-player cases have been observed natively.

Every revision remains frozen to the exact distinct character, life, admission
and authenticated participant. The same source-bound F12 guards, actual paired
F33:200/F24:54 and F33:201/F24:55 publication, all-recipient whole-write ACK,
lost-life cleanup and accepted native back1932 remain mandatory. A partial
subset of a larger prepared assignment cannot commit. Three sequential back
stuns and three matching-element charge impacts remain three genuine actions;
they are not three required people. No synthetic participant is introduced.

## One-client goals and remaining native boundaries

| Normal goal | One-client status in this server |
| --- | --- |
| Admission, four Foundry contacts, station107, personal query and one quarter | Individually observed through ordinary native play with supplied access/gear and disclosed vitality assistance. The original AI-on earned quarter is retained. |
| All three Foundry generators and first Vosik defeat | No minimum-player check. Twelve genuine station quarters, lane defence, real charge creation/ownership/impacts and damage/terminal are still required. Only one quarter has been earned. Forced-endpoint/no-AI asset observations are separate diagnostics. |
| Vosik normal | No hard minimum-three-person gate. Nine shield impacts in authored lane/batch policy, monitor destruction, damage, actual room lock and fresh personal survival remain. Retail Choleric technique must be inspected and reproduced; source monitor/room queries do not manufacture the missing charge/door producers. |
| Siege Engine | No hard two- or six-person gate. Three distinct real parts, source carry/exhaustion, unique ownership and matching accepted sockets remain. Ordinary timed transport or the retail part technique requires genuine native evidence. Current missing opening/captain/rig/part-allocation projections remain implementation gaps. |
| Aksis containment | No minimum-player gate. Actual 2/3/7 distinct targets, matching cannon/charge provenance, consumption and the separate chest shot remain. Common pickup/charged-impact provenance is incomplete. |
| Aksis final | Corrected to one through three distinct empowered lives. Every actual impact, native back use, boss damage/terminal and personal refuge sample remains mandatory. No solo native final encounter has yet been reached. |
| Results, rewards, quest credit and return | Must follow the genuine terminal transaction. No diagnostic completion, earned checkpoint, reward or quest credit is supplied. |

Other reviewed numbers are object counts, not participant minima: three Foundry
stations; three Siege parts; three elemental lanes; containment 2/3/7 targets;
three Aksis shield hits/stuns; maximum six admitted players. They remain intact.

The 30-second cannon Charge Lockout is still guide-derived server policy. Its
native origin, native workaround and reset/life semantics require qualification
before translating the retail technique into accepted gameplay. In particular,
the current durable lockout is not cleared merely by a fresh player observation;
Sunsinger reset parity is therefore an open server boundary, not a reason to
call retail solo impossible. Native self-resurrection must also be distinguished
from the ordinary solo party-wipe/checkpoint lifecycle. Siege exhaustion remains
source-derived ten seconds; no carrier bypass is waived.

This audit does not turn authored source assets or reducer fixtures into a raid
pass. Full-fireteam regression remains necessary alongside the solo objective.

The later primary [Titan part tutorial](https://www.youtube.com/watch?v=10qY1Nn8HRk)
by Crotas Cake (2023-06-13) gives a concrete Sunbreaker alternative: Suncharge or
Scorched Earth, a real last-hammer/pickup overlap, transport with the part
holstered, then weapon swap to expose the part and resume the native ten-second
carry slowdown. Exact frames have not been inspected here. This requires
source-qualified subclass/perk and actual native inventory transitions. In
particular, the current server's receipt-plus-ten-seconds Siege carry deadline
must not be assumed to reproduce a holstered-part timer. No deadline is waived
from a guide alone; the actual held/holstered ownership and timer boundary needs
qualification. The separate `titan_preflight` lane owns the class/loadout source
preparation and alternative retail technique audit.

## Offline validation

On the exact four changed Go/JS/test files in the approved `roi-raid` worktree:

- Full `TestROIRaid` BAP/game cohort: PASS, 13.492s / 8.134s.
- Empowerment, actual writer/retry, stun withdrawal and permission lifecycle
  cohort with `-race -count=5`: PASS, BAP24.380s / game29.915s.
- Pinned staticcheck v0.8.1 BAP/game: PASS; Go formatting and scoped diff review
  pass. The checks add no native solo Aksis claim.

New tests exercise exact one-, two- and six-player parties, cold F12 publication,
the actual failing final writer, frozen retry, both native effect pairs and
duplicate acknowledgement. Reducer tests preserve three separate back uses
with one genuine selected life, full-party three-owner behavior and rejection
of partial/expanded frozen recipient lists. Existing four-recipient and
lost/replaced-life controls remain unchanged and pass.
