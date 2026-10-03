# Embedded payload layouts

The September 2026 payload audit replaced the large production Go byte/hex/base64
templates with field-based encoders. Historical values remain in named default
factories; understanding their layout does not establish that their gameplay
policy is correct for arbitrary characters or activities.

## Native schema records

`internal/bapwire/schema.go` serializes the retail 1.24 descriptors exported by
`tools/generate_selected_schema.py`. Numbered `SchemaFields` entries identify
actual descriptor fields. Scalars retain the native encoded bias; they are not
arbitrary subdivisions of the old bitstream. Optional fields, nested objects,
fixed/counted arrays, and runtime-selected schemas are represented explicitly.
Repeated array defaults and sparse exceptions replace repeated bit patterns.

Ghidra evidence: scalar writer `00e44988`, MSB reader `00bef0dc`, dynamic type 34
writer `00e45604`, and dynamic type 41 writer `00e458d0`. Relevant descriptor
roots include runtime item `80801732` at `0115b300`, selected character
`80801714` at `011d7d7c`, account `808018c7` at `011e3bd8`, and world character
`808017fd` at `01161f3c`. The shared metadata contains structure, not player data.

| Former payload | Bytes | Current representation |
| --- | ---: | --- |
| Initial quest progression | 5630 | Resource parents/children and native schema records |
| Initial quest character | 87 | Same |
| Rahool decryption | 4657 | Same |
| Xander quest acceptance | 4573 | Same |
| Sterling item received | 518 | Same |
| Sterling container claim | 530 | Same |
| Quest step `98B9` to `98BA` | 4596 | Same |
| Legacy Black Garden runtime and cluster items | 155 each | Native runtime-item records |
| Legacy vault item/account/selected-character | 155 / 249 / 238 | Native schema records |
| Deltas global activity state | 195 | Schema `80800b8f`, including dynamic schema fields |
| Xander membership | 1701 | Presence bit and schema `808009ed` |
| Xander pre-selector sensor update | 62 | Sensor records with clocks and nested schemas |
| Guardian admission sense update | 43 | Linked C06 sense records |
| Patrol authority fingerprint | 33 + 4 | Account selector, presence bit, schema `80800c56` |

Defaults live in `internal/bap/*_defaults.go` and
`v2/internal/bap/*_defaults.go`. Resource envelopes use the shared resource codec.

Membership materialization is visible through `00271618` → `00271494`, with
`018ded98` → `01aab720` selecting descriptor `808009ed` at `0118983c`. The native
object is 20536 bytes: 20 group slots with stride `0x250` and 40 member slots
with stride `0xd8`. The serialized leading bit is retained without inventing a
meaning for it.

The 62-byte sensor message contains Eris squad state (`80800357`, clock 63),
Eververse state (`808005d9`, clock 525), and authority state (`808008d0`, clock
13438), under outer clock 13437. The three-bit sense prefix remains explicitly
unknown; inspecting constructor `002785e4` did not recover its meaning. The
43-byte C06 record uses schema `80802c30`, namespace `4786c0e0`, family 12,
index 5, sequence 1. The authority fingerprint's historical body/trailer split
cuts through its schema; it is generated as one stream before that split.

## Peer transport

`internal/worldwire` implements the native codecs; `internal/peerprofile`
constructs messages from current host advertisements and per-attempt state.
Historical Tower/Venus/remote-host profile constructors and the extended third
packet with its stale endpoint have been removed.

QoS consumer `00b47ed4` reads the outer fields. Publication follows
`008ac710` → `0093eb5c`, then `0011cdc4` → `0012226c` → `00b3c200` →
`00b47d24`. Native `0093eb5c` encodes the activity header and kind-2 union;
`008ab4a8` encodes shared peer state. `008a9f08` encodes the player-set
summary, including three biased 11-bit values, a 19-bit difficulty code, and
counted player entries. Unknown names refer to native object offsets.

The former raw 96-bit tail is **three float32 values** at `1ac/1b0/1b4`:
constructor `008aa468` copies them from configuration `38/3c/40`, and consumer
`00944e90` separately normalizes them using `008ac0a0/008ac0f8/008ac150`.
Their individual meanings remain unknown; they are not established coordinates.
The trimmed arrays at `174/188` are the party-size histogram and join capacity
by party size. `19c/1a0` are occupied/available player slots. Unpartitioned
capacity follows `0091b894`: min(remaining groups, free players / party size).
Partitioned/team branches need separate policy inputs before use.

Native `00903600` constructs join requests with the destination session ID
from `008f6740`, a separate operation ID, and current joining membership.
The server initiator now uses the live BAP client record for that destination,
fresh operation IDs, and its own host address. A headless server contributes no
locally controlled player rows. `worldhost.Identity.PublishAdvertisement`
publishes owned activity and population state; unpublished hosts have zero
capacity. BAP publication/lifecycle integration is still required by R1.

Compatibility checksum/build defaults `be72/c953` are supported 1.24 values.
`0093e380` computes the checksum using version and string getters;
`008970e8` takes both build words from `000b99b4` and supplies protocol 5.
The runtime getter storage is not initialized in the static image, so these
values are not independently recomputed. `UnknownActivity00=90e7330801f4d000`
is an unresolved configuration value, not a host ID or transaction ID.

Registrations `008c8ab4` and `008cbc04` establish control kinds and native sizes;
packet headers contain native object size, not encoded byte length. The parser
validates complete linked packets, native sizes, bounds, and padding before
mutating attempt state. Historical compact responses are **connect-refuse**
(kind 6, reason 2) and **join-refuse** (kind 13, reason 4), not acceptance.
Matching refusal is terminal for the attempt; packet ordinal is not a response
trigger. Application replication beyond these controls remains incomplete.

See [transport generation evidence and handoff](../progress_logs/2026-09-26-peer-transport-generation.md).

## SignOn and application challenges

The 544-byte SignOn content configuration is a protobuf envelope containing a
530-byte tagged stream. Native `0028f254` reads LE32 signature `0x123456` and
LE32 tags through terminator zero; `00126f50` → `00e12590` dispatches their
types. Strings have varint lengths. Tags `0x33b`, `0xe8331`, `0x65`, `0x64`,
and `0x66` carry the upload host, eight endpoints, manifest GUID, manifest path,
and content base URL. Other tags retain their IDs as unknown field names in
`internal/signon/content_config.go`. Configuring a URL/path now updates the
string field; the old byte patch incorrectly treated its length as BE32.

The historical 248-byte SignOn ticket is no longer a runtime dependency.
September 26 RE followed native `0028d9ec` past its register-save thunk into
`0028d9f4`: it copies the authentication blob with its supplied length and does
not decode retail ticket internals. Shared SignOn now transports the supplied
local bearer unchanged in success field 4, which C19 echoes in field 1.
Verified RPCN and explicitly insecure local HTTP sessions both issue fresh
32-byte random bearers; DB ownership/expiry and SHA256 hashes supply local
authentication semantics. The sealed retail ticket was removed, not assigned
invented plaintext fields. See `notes/capture-replacement-plan.md` for provenance.

The BAP preface's 120 bytes are sixty PRNG uint16 samples, established by
`008c75bc–008c75f4`. The response decoder checks its length and copies it into
temporary storage; the consumer discards it after successful status. Both server
preface paths now generate fresh typed random padding, without capture reads.

Generated summary/profile responses share native `80801941`. Typed serializers
now name the account identity, result, sequence and clock, preserve bounded
parameter vectors with native-offset Unknown names, and use live DB/session
values. Unknown parameter semantics and the exact RE attempts are in the shared
ledger; their static defaults are inferred from the hardware corpus.

Both application challenges use `ApplicationMemoryChallenge`: protobuf kind,
nonce, nested parameters, and memory range. The 29-byte v2 request selects
address `0x51e720`, length 384. The legacy 84-byte encrypted record was
authenticated and decrypted using its historical capture context:
`captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`, frame 3822.
It selects address `0x18511c`, length 11775. Typed plaintext plus shared
PKCS#7/AES-CBC/MAC framing reproduces the encrypted record exactly; historical
cryptographic values remain cryptographic values.

## Unlock catalog and audit boundary

The 9768-byte normalized unlock catalog is now 1628
`{PublicHash, RuntimeID}` records, generated from the active investment row
`80a5f249`. Source slots are BE32 hash, BE16 ID, and zero reserved BE16, at
row offset `0x51d0`, count at `0x51c0`. The generator still verifies source
identity and reserved fields. Ghidra `00c5b068` (case 3) walks the source
mapping at eight-byte strides and uses its runtime ID to populate merged state.
This is catalog data rather than a wire payload.

The final production-Go audit checked concatenated hex literals, base64
strings, and byte-array literals across `cmd/`, `internal/`, and `v2/`.
All original payload candidates of at least 32 bytes were addressed, as were
the 29-byte challenge and duplicated templates. Remaining matches are digest
strings and cryptographic keys, not unstructured message templates. Independent
capture fixtures in tests and durable capture files remain evidence.

One-off comparisons checked every replacement against the pre-edit bytes;
their temporary snapshot tests were removed. See
`progress_logs/2026-09-21-embedded-payload-reconstruction.md` for validation.

## SignOn metadata update (September 28, 2026)

The remaining success field 9/root field 10 base64 blobs are now typed fields;
content configuration has a typed protobuf envelope around its existing tagged
stream. `notes/signon.md` records native offsets and unresolved meanings. Root
field 14 is an observed IPv4 address and is derived from the HTTP socket peer,
not copied from a retail response. Shared clock normalization and token envelope
material now have one owner; the duplicate v2 SignOn adapter was removed.
