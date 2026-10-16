# Native paired mission launch order with synthetic identities

`native-request-order.json` retains the native ordering, field presence,
framing and lengths of the leader's C03 and C0c from the failed October 15
ordinary Director launch. It also lists the surrounding request/response
timestamps, selected-account kinds and hashes of the original payloads.

Every account, character, hardware, opaque identity, service token, connection
nonce, client tag and profile opaque64 value in the two replayable payloads is
synthetic. Equal source scalar identities map consistently to equal synthetic
values. Correlation is synthetic too. Small profile flags/int32 values and
the native trailing scalar fields retain their original values and presence.
The surrounding events contain hashes and framing metadata only; no credential
or response security envelope is included.

The source is the private ignored paired trial summarized in
`progress_logs/2026-10-15-fireteam-bubble-validation.md`, using server revision
`8e42d0795f3ad8587dd7fece3acfba6b67a3f96d`. The source trace snapshot's SHA256
and byte length, plus the complete original host trace's SHA256, are recorded
separately in the JSON. The two source payload hashes were also checked directly
against the complete original host trace. This artifact supports the ordering and request
schema shape with synthetic identities. It is not a captured authenticated
exchange and proves no successful native mission admission, follower-before-
reservation behavior or bubble transition. In the original trial, the host
disconnects on C0c before a follower mission C03 or mission C15 occurs.

`candidate9-bare-guest-request-order.json` is a separate October 16 native
ordering fixture from the first corrected campaign launch. The native leader
was account `pair-follower` after a normal Tower host migration; the guest was
`pair-leader`. Guest connection 8 sent C03 frame 2375 without preceding outer
C06/AppAuth on that connection. Its later auxiliary connection 10 sent outer
C06/AppAuth frame 2582, then C03 frame 2591. Here outer C06/AppAuth is distinct
from selected-account C06/Sense, whose host-primary word 2 rejection at
frame 2574 ended the launch.

The fixture includes synthetic leader/guest primary C03, guest auxiliary C03
and host C0c reservation payloads, plus 25 surrounding events with hashes and
framing metadata. All four request identities and opaque profile fields are
mapped consistently; AppAuth's 4,111-byte credential body is entirely excluded.
Candidate binary and selected-source manifest hashes, original slice hash and
request timestamps are recorded in the JSON. Native small scalar fields,
optional presence, field order and lengths remain unchanged. The guest never
reported Current56, so this fixture proves the observed request order and
schema shape only; it does not establish successful co-op gameplay.

`candidate10-bare-auxiliary-request-order.json` retains the next native
auxiliary-room sequence: host auxiliary C03 frame 1451, its C0c reservation
frame 1534 and guest auxiliary C03 frame 1555. The guest connection has no
preceding outer C06/AppAuth. Three synthetic payloads and six metadata events
retain native order/framing while replacing every identity, opaque profile
field, nonce, tag, correlation and service/outer token. Independent parsing
verified exact full40 reservation/guest identity agreement and the shared outer
token. The host rendered and moved in the Steppes, but this guest auxiliary
join was rejected and the guest never reported Current56. Binary, source
manifest and original private slice hashes are recorded in the JSON; this
fixture proves the observed wire sequence, not successful co-op admission.
