# Routing the retained fixed Sepiks — September 20, 2026

This refreshes held candidate da5500f on top of the AA duplicate-prevention
fix: the fixed actor remains generation1, additional squad demand remains[0],
and only boss-stage squad fields12/13 receive(3,6). Guards, constructors,
holder ordering, counters and checkpoint policy are unchanged.

The controlling agent observed that AA's fixed Sepiks remained near
(-50.49004,-415.58456,23.66) through the guard/boss fight while the additional
dynamic Sepiks moved. Both were visually alive and took ordinary rifle damage.
This motivates testing authored boss routing; it does not establish that
routing alone controls movement or recovers the full retail boss program.

The [normalized package join](2026-09-20-sepiks-ai-routing.json) supplies the
exact candidate: AI80cb93a5 policy6 at0xa68 selects slot3 and
fe8501fa:42:102, whose single area is41:59 `fa_bossbattle_boss01`.
All27 comparable nonnegative native Warmind field12/13 pairs agree with their
package selector/policy relationship. The
[consumer audit](2026-09-20-sepiks-ai-routing.md) records fields+68/+6c copying
to squad runtime+348/+34c at20c978..20c98c;20c84c→199b58 attaches the squad to
the selected AI policy list. This acts on the squad, rather than requiring a
positive additional-member demand. Native Walker8813 also supplies squad
routing field12=1 alongside demand[0] and an enabled fixed actor.

The optional typed encoder preserves omitted fields, checks signed decoded
ranges(-1..62 and-1..30), and encodes native biased6/5-bit values. Exact
Warmind58490/58652/59104 authority fixtures verify every remaining bit after
removing only the deliberate initial AI reference/reset difference. Additional
tests verify the authored boss-area join, guard omission, range validation,
JSON round trip, fixed-actor bytes and zero dynamic demand. This change adds
no teleport cycle, reinforcement timer, threshold or movement guarantee.

No complete retail Sepiks command capture exists. Choosing this row at the
existing boss-stage event is explicit reconstruction; live behavior remains
pending. No live process, controller, server or helper was modified.

Restart limitation: `devilsCheckpointSession` is owned by the in-memory
activity instance and retains its operation, sensor owner, pending wire batch,
fresh player admission and timer. Its arm path requires the current primary
session, owned sensor slot and durable death/interruption. A clean server
restart cannot reconstruct that live handshake solely from the persisted game
state; there is no supported resume-old-checkpoint startup path. This patch
does not add one.

Validation used current rootff9d3d9 plus this independent patch in an isolated
a7950x RAM workspace. Full BAP passed15.832s and game passed1.905s. The first
full run identified only a missing normalized package fixture in that workspace;
after copying the committed receipt, both packages passed. No local Go build.
