# Native peer connection and reliable channel

The retained peer transport implementation authenticates bdDTLS and generates bounded native
connection startup: control recovery, first reliable establishment, ACK history,
timeout close and same-admission reopen. Attached world modules and role-correct
world admission remain incomplete. This is separate from working client-to-client
shared Tower behavior. The former server-dial/remote-host diagnostic switches
and synthetic reservation advertisement were removed on October 3; transport
codecs and offline causal checks remain.

`worldwire.ConnectRequest` contains a **Generation** and **InitialSequence**,
not a pair of random transaction IDs. Native `008a0924` allocates generation as
`(managerCounter << 2) | (connectionCounter & 3)`, increments both counters,
and avoids `ffffffff`. Native `0089e8fc`/`0089e818` initialize the channel
sequence from a clock/rate calculation, masked to 30 bits. `008a0548` initializes
the remote receive window to the advertised initial sequence minus one.
These values are independent of bdDTLS transport packet sequence.

Native refusal consumer `0089a28c` closes on reasons 0/4/5, enters recovery
on 1/2/3/6, and does nothing for the unused wire value 7. Recovery `00899f64`
adjusts underlying transport/retry state without changing the accepted channel
state. Close `00941624` resets channel state to 2 and invalidates both channel
generations. A retired attempt cannot respond with its old generation; reopening
must allocate a fresh application attempt, potentially inside the same DTLS
association. The session owner now reopens a validated current peer using a
fresh manager/slot generation while keeping the retired attempt inert.

Response `00899dc0` validates the recipient generation/initial sequence and
installs the sender generation/sequence. First acceptance `0094154c` changes
state 3 to 4 and queues kind 7 through the reliable message queue `008d2604`.
Kind 7 has two 32-bit words (`008c9074` writer, `008c9134` reader). It is not
just a standalone control response; emitting one would skip the reliable layer.
The compact channel header reader/writer are `0089f930`/`0089eb94`; reliable
message writer is `008d179c`. Sequence reconstruction uses bounded modular
windows, not ordinary unsigned ordering.

The former outgoing headless JoinRequest was rejected structurally: validator
`00900a54` requires a joining peer to reference a valid player row. Zero valid
player references produces reason 21 (`15` hex); multiple references can
produce reason 9. The old Venus fixture supplied a captured player and passed
this gate. Copying that identity is not a generated solution. The playerless
constructor and its automatic emission have been removed. Diagnostic reservation
flags retain current-address transport/control startup only; neither originates
a fabricated world participant. The independent July28/July30 histories and
native00340930/00340648/00349ce0 branch support local-client host fallback through
Ready membership. The default no-peer Venus path is the next native acceptance
boundary; sustained server-owned world replication remains separate.

The first causal fixture in
`v2/internal/stun/testdata/retail-20260911-connections.json` covers four control
response targets, both roles in two neighborhoods of **one independent retail
run**. Earlier local requests initialize state; subsequent earlier incoming
messages drive the real handler. Targets never initialize generation. Four
plaintext outputs and complete encrypted packets match. Encrypted validation
selects session keys by authenticating the earlier local request, then encrypts
once; captured routing tag/transport sequence are explicit exogenous inputs.
Transport tag/sequence lifecycle is not inferred from those exogenous values.
No new runtime test has run for this correction.

The startup state audit generates reliable establishment/ACK targets
510/511 and 12946/12947 from preceding local requests and incoming responses.
The first ACK delay saturates at 2044 native clock units; the following unchanged
ACK head emits unavailable delay 1023. Neither needs a fitted dispatch clock. The audit uses abstract9900/10000ms
readings within this saturation equivalence class, not a reconstructed absolute
chronology consistent with the captured initial-sequence constructor.
These four targets also pass through the production session pump, comparing
its complete emitted sequence. The encrypted check covers ten total targets:
four control responses, four reliable/ACK packets, and request retries509/12945.
The retries use explicit pump clocks499/500ms; observed pcap intervals500.105ms
and499.837ms corroborate the recovered500ms policy, but are not native dispatch
clocks. Opposite-direction512/12948 have
unsaturated delay codes 16/17: pcap arrival time does not expose the actual
native dispatch clock, so complete causal byte equality remains unproven there.

Connected packets have discriminator 0, an outer-fragment bit, and the sender's
generation low two bits. Control uses discriminator 1. The initial connected
profile contains compact sequence/ACK state, two reliable streams (only for a
sequenced carrier), a fourth-module state bit, then optional application data.
Kind 7 is an 86-bit reliable record: six-bit kind, 16-bit native size 8, and two
32-bit generations. A final reliable fragment has an explicit bit length;
nonfinal fragments are 256 bits. Initial sequence allocation alone uses the
30-bit mask; the running counter crosses 2^30 normally.

Native receive commit `0089ff94` distinguishes holes (0), receipt at the head
(1), and later hole fills (2). Writer `0089eb94` chooses ACK compression from
this history. Fourth-module reader `00940fe0` returns status 2 when local and
remote world-module states differ. Owner `00943070` then skips later modules
and the application footer, processes ACK events and reliable deliveries, but
does not commit that carrier to receive history. This valid partial-module
transition differs from malformed earlier module data. Duplicate reliable
delivery must remain suppressed even though the carrier is not acknowledged.

The codec survey has 1,033 exact initial-profile round trips; later attached
world modules first prevent complete parsing at frame 970. That survey is
codec coverage, not state parity. No nonaggregate ACK-only target was found
among those complete packets; hole/out-of-order behavior currently has native
consumer evidence and behavior tests, not a capture-derived causal oracle.

Native defaults `00127100` supply initial sequence rate20, opening request
retry500ms, accepted request retry15s and establishment timeout6000ms. Clock
`00106618` is elapsed monotonic milliseconds; grace `0028a7a4` adds2×500ms.
The sequence constructor uses the low32-bit signed clock×rate product divided
by1000, then masks to30bits. Server-owned manager allocation and a per-session
slot counter are shared by incoming/outgoing constructors and reopen. Simultaneous
connections may have equal initial sequences; their generations differ.

The connection phases are opening(native3), establishing(4), established(5)
and closed(2), distinct from world join. Receiving kind7 only enters4. Native
`0094177c` enters5 when an outgoing carrier is acknowledged; events6/8 are
ACKed send records awaiting base retirement, not inbound deliveries. The initial
record profile therefore closes after elapsed time strictly greater than7000ms
unless its own carrier is ACKed. The native initial loss timeout9999ms is later;
a generic reliable retry scheduler is deliberately not implied by this bounded
implementation. Later records need their own queue/loss/fragment consumers.

`0089e9e4` requests header sends while the receive head exceeds the last ACK
written or greatest remote send base, or empty send-window agreement is pending.
`008a8138` imposes a10ms minimum send gap for the unattached profile; actual pump
frequency is independent. Repeated ACKs can be necessary until the peer retires
its carrier. A settled ACK-only exchange produces no continuous packet stream.
The first sent carrier retires only on a valid ACK within its generation/window.
General streams still need per-carrier base history and ordered retirement.

Timeout emits kind8 with recipient generation, sender generation and reason5.
`0089a43c` checks the addressed local generation after peer lookup, then closes
without an echo; it does not check the carried sender-generation word. Hard
refusals in phases3/4 close with notification reason3; phase5 ignores their
application close. All packets are decoded before state changes. The session
pump commits application preparation only after a successful write; failed
writes still consume their bdDTLS sequence to prevent nonce reuse. Admission
cancellation stops work, and a different owner context allocates a new transport.

`ConnectClosed.Reason` occupies five bits, but native reader `008c9290` accepts
only values0..13. The codec now rejects14..31 when writing or parsing. Parsing
rejects the whole linked packet before any earlier message can alter peer
state; [literal boundary and handler checks](../progress_logs/2026-10-26-visual-semantics/infrastructure/connect-closed-reason-bound001.json)
cover that distinction. This is a transport disposition code, with no recovered
localized error label or shared enum namespace inferred from the other refusal
messages.

Provenance, native excerpts and per-path pre-removal/current gaps are in
`captures/ps3/analysis/peer-parity-20260929/`. This corpus remains one independent
retail run, despite two neighborhoods/both directions.

The default no-peer Ishtar trial on September29 reached native auxiliary-world
attachment after the corrected membership Ready transitions, but remained in
flight and retried those attachments. It did not reach HUD or movement. The
decisive missing output was auxiliary S01/S02 plus ownership acquisition: the
server incorrectly waited for the primary stream's C25 heartbeat. Eighteen
auxiliary admissions in four independent retail runs have no C25 before these
outputs. The auxiliary C03 success now schedules initialization through the
existing admission-owned publisher. Its ownership S05 has no sensor records;
scene initialization remains a later boundary. Duplicate C03 and admission
retirement retain their idempotency/cancellation behavior.

The offline oracle issues the literal earlier service token through owned
entropy and restores only pre-target auxiliary admission state. Eleven of
twelve selected-account rows (including contexts) match across three runs;
one S01 differs by one second of external world-creation time, inside the
earlier handshake-to-C03 interval. Initial S04 metadata/clock origin and full
BAP encryption remain separate open comparisons. See
`progress_logs/2026-09-29-auxiliary-initial-publication.md` and
`captures/ps3/analysis/peer-parity-20260929/auxiliary-initialization-survey.json`.

The next stopped trial crossed that boundary: auxiliary globals/acquisition,
Current80 and C06 arrived. It then rejected the next auxiliary because its
foreign Current80 was mistaken for its own scene; Requested224 was the new
stream's authority. Independent retail Ishtar80→224 and Patrol56→48 histories
show the same overlapping source/target references. The shared selector now
uses retained peer ownership for claims, initialization, refresh, sensed scope
and story-world role binding. Foreign Current does not initialize the target's
committed scene. Real competing owners still fail; source clock/state remains
with its source stream.

This correction is not complete initialization parity. The causal handoff
diagnostic reports zero literal target matches. Authored placement scoping now
matches the17-key Ishtar and148-key Patrol preloads; committed Ishtar publishes
all89 keys. Fresh ambient sensed initialization makes all sixteen Ishtar player
records exact (16/17 target records overall), and Patrol has136/148 exact target
records. The occupied foreign player's sensed state, eleven other Patrol target
records, Ishtar's sequence-controller state, ordering and clocks remain unresolved.
Membership updates and cache observation locate the admitted identity rather
than overwriting group zero. Established player-sensor assignments take priority
over the bounded initial roster convention; they are not universally identical
to membership group indices. Fresh ambient +70 remains conservatively named
Unknown70 with the independent captured initialization value -1. Live C06 data
does not establish S05 UnknownFlag; its sensed block is omitted rather than
invented. This retains an existing client buffer but does not initialize a new
manager with that live state, an explicit remaining gap. Owner-zero and own-token
Requested updates share an input frame in both captures, so no token-specific
publication gate is inferred. No native trial has followed the ownership fix.
See `progress_logs/2026-09-29-auxiliary-owned-scenes.md`.

The subsequent placement audit resolved the extra-record composition:
preloads equal the authored global-placement sets exactly (Ishtar17, Patrol148),
while committed snapshots include their map-local placements. Source Ishtar
also returns to its98 global keys when its player's Current becomes foreign.
A copied admission-owned scene binding retains resident globals independently
of Current/Requested. Initial publication, preload, refresh and re-entry share
this scope; only an owned Current enables local placements. Deferred local keys
are not marked initialized. Earlier queued feedback remains authorized by the
retained scene owner, independently of publication eligibility. Generated key
sets now match both targets, but record equality remains16/17 and136/148 and
complete selected-account target equality remains0/2. See the compact native
proof in `captures/ps3/analysis/peer-parity-20260929/sensor-placement-native.txt`.

Ambient player lifetime follows connected membership, separately from service
reservation/admission eligibility. July30 frame19363 removes group0 from the
connected mask, emits an empty244-bit player authority, and only afterward emits
its disconnect reason; the reservation remains until a later row. A connected
roster transition now retires the departed instance's authority and sensed
metadata, preventing reuse on rejoin. Loading State2 alone does not retire it.
The bounded oracle starts after that packet's preceding membership row, so it
proves the empty record, not generation of the whole packet's departure event.

C06 observation ownership is recorded from the validated admission/slot, rather
than a character field inside the sensed buffer. The July28/July30 survey found
413/413 decoded ambient player observations carrying the admitted character,
but that correlation is not the authorization boundary. Earlier S05 authority
establishes restored observed ownership in offline reconstruction. The general
S05 sensed UnknownFlag/new-manager live-sense initialization gap remains open.
See `progress_logs/2026-09-29-ambient-player-lifetime.md`.
