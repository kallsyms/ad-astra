# 2026-08-11 Tower Versus Venus Load Comparison

## Scope

Compared the known-good solo Tower capture
`captures/ps3/traffic/20260608-231701/` with the Ishtar Collective launch in
`captures/ps3/traffic/20260728-122404/`. Cross-referenced the current Venus
worktree implementation, Bungie manifest rows, and the newly annotated
`EBOOT.1.24.elf` Ghidra database.

## Capture Findings

- Tower and Ishtar use the same main-BAP launch families and activity-service
  setup.
- The Tower and Ishtar primary selected-account joins both use a 238-byte kind
  `0x03` body.
- Their initial server bursts have the same response kinds and body sizes:
  `04/398`, `05/261`, `00/1536`, and `0b/7297`.
- The first Tower global/world/sensor update is `01/302`, `02/5`, `05/115`.
- The first Ishtar primary update is `01/342`, `02/5`, `05/339`, followed by
  substantially more authority, membership, and sensor traffic.
- Tower gold uses one activity BAP connection and has no external peer path.
- The Ishtar launch establishes primary, world, and mission-host activity BAP
  roles and proceeds through peer reservation, peer intro/probes, bdDTLS, and
  game/world UDP.

This supports a shared activity protocol with different activity data and
session topology, not a Tower-specific versus Venus-specific world-init
protocol.

## Activity Selector Resolution

Ran `tools/analyze_bap_activity_launches.py` over both decrypted captures and
decoded the two subtype-4 selector varints. Queried their corresponding rows in
the local Bungie manifest SQLite database.

- Tower: activity `0xdf283afb`, type `0x5ec025c8` (`Social`).
- Ishtar Collective: activity `0xcaa57e4b`, type `0x648999f4` (`Story`).

The second value is exactly `activityTypeHash`; it is not a slice-set value.

Checked the broader `20260616-161919` and `20260616-172247` launch captures.
Old Russia, Earth story, Moon story, and Ishtar selections all receive the
same normalized subtype-4 selection-state hash, `465a24eb`, despite carrying
different activity hashes. Tower receives `d3e69c9f`. The subtype-4 response
therefore behaves as a broad launch/session-class bootstrap rather than a
map- or slice-specific world-init structure.

## Ghidra Findings

Read the existing annotations and decompiled the relevant transition functions
from the live `destiny` Ghidra project without modifying the database.

- `BeginActivityWorldTransition` copies the requested activity descriptor into
  transition state.
- `ContinueProcessActivityWorldTransition` requires an active activity and an
  exact 40-byte active/requested identity match at completion.
- `ContinueWorldControllerInitialSliceSetLoad` reads the initial slice-set index
  from its state at `+0x04` and separately obtains a spawn/transition selector;
  the absent-spawn default is `0xffffffff`.
- `TransitionActivitySliceSet` validates the index against registered/allowed
  activity slice definitions.
- `InstantiateActivitySliceSet` resolves and instantiates local package bundle,
  facet, and sensor content and derives separate activity/map slice indices.
- The world-controller schemas separately name `desired-activity`, `activity`,
  and `initial-slice-set-status`.
- Newly recovered `ActivityDescriptor52` structure separates five bytes of
  client-local resolver state from a portable 40-byte activity identifier and
  its 32-bit hash. Desired-activity construction copies only the identifier
  and hash.

The exact decoded network field that populates the runtime selected slice index
remains unresolved. `global_activity_state`, `world_globals_state`, and derived
world-controller goal state remain the leading sources.

Inspected installed package metadata as an additional boundary check. Tower
uses the local `city_tower_default1` family with a `0x23f`-byte
`scenario_client`; the likely Ishtar family is `act_venus_m01_engineering`
with a `0xafe`-byte `scenario_client`. The public manifest also groups two
Ishtar activity hashes (normal and level-41 variants) into one activity
bundle. This supports a public-activity-selection layer resolving to an
underlying local scenario and activity-local slice catalog, rather than a
single universal destination integer.

## Server Audit

The Venus worktree's `last_destination=venus` path selects
`venus_20260728_mission` and a fixed family of capture-derived fixtures. The
server rewrites live tokens, endpoints, peer records, and sequencing but does
not yet generate arbitrary activity/slice state from a typed model.

The current result is sufficient for a known Ishtar path and produced the
transient rendered Venus world recorded at
`captures/rpcs3/venus/20260810-ishtar-venus-world-hud.png` in the Venus
worktree. It is not yet an arbitrary `{activity, slice_set, spawn}` mechanism.

## Durable Result

Added `notes/tower-vs-venus-world-load.md` as the current comparison and control
boundary. It records the common protocol, topology differences, exact launch
selector meanings, client-side activity/slice separation, present
manipulability, and the next differential runtime experiment.

## Addendum: Venus Local-Host Capture

The earlier comparison incorrectly implied that the July 28 Ishtar activity
completed a peer-introduction, bdDTLS, and gameplay-UDP path. Pcap review now
shows that it did not. This addendum preserves that earlier statement as run
history but supersedes it with the packet-level classification below.

Scanned every tracked `decrypted/decrypted_bap.jsonl`, decoded every subtype-4
activity selector, and matched the resulting hashes against
`DestinyActivityDefinition` in the local Bungie manifest. Two tracked launches
resolve to destination `0x1ee87f3b` (Ishtar Sink, Venus):

- `captures/ps3/traffic/20260728-122404/`, Ishtar Collective,
  activity `0xcaa57e4b`, launch frame order `13784`;
- `captures/ps3/traffic/20260730-222358/`, Eye of a Gate Lord,
  activity `0xcaa57e4e`, launch frame order `27788`.

Both use Story type `0x648999f4` and receive the same normalized subtype-4
selection-state hash `465a24eb`.

### July 28: remote-host assignment

Subtype-1 response frame order `14102` publishes peer `Pintor032920`, private
endpoint `192.168.1.100:3074`, and public endpoint
`190.71.97.172:3074`. At `12:30:59.978`, 109 ms after that response, the PS3
sends Demonware type `0x0d` to the public endpoint. The endpoint returns ICMP
type 3/code 3 (port unreachable); eight introductions are attempted over about
9.3 seconds. There is no peer `0x0c` echo, `0x28/0x29` exchange, bdDTLS
setup, or encrypted `0x06` stream. This makes the local client the outbound
joiner, not the world/activity host.

### July 30: local-host assignment

After the Eye of a Gate Lord launch, a secondary activity connection joins at
`23:23:57.609` and sends `client_identity_update` at `23:24:02.218`. Remote
`190.62.47.4:2375` then initiates the complete clear setup toward local
`192.168.1.195:3075`:

- remote `0x0d` at `23:24:07.505`, local `0x0c` at `23:24:07.522`;
- remote `0x28` at `23:24:07.705`, local `0x29` at `23:24:07.722`;
- remote bdDTLS `0x01` at `23:24:08.874`, local `0x02` at
  `23:24:08.890`;
- remote `0x03`, local `0x04`, then bidirectional encrypted `0x06` data.

That conversation contains 2,319 frames over about 214 seconds. The local
selected-account stream also emits `request_peer_reservation` kind `0x0c` at
frame order `28376`. Main subtype-1 frame order `29005` later publishes
`augustmc1963` with the same public IP, though the advertised and observed NAT
ports differ. The setup direction and sustained stream make this the clean
local-host Venus comparator.

### Common-structure comparison

Compared July 28 secondary activity connection `conn=3` against July 30
secondary connection `conn=15` from selected-account join:

- both initial bursts are `04/398`, `05/43`, `00/1536`, `0b/7297`,
  `01/195`, `02/5`, `05/339`;
- `05/43`, `00/1536`, and `02/5` are byte-identical;
- `01/195` differs at eight bytes;
- `0b/7297` differs at 28 bytes;
- the 160-byte server-added `join_result` tail differs at 24 bytes.

No selected-account kinds `0x08`, `0x09`, or `0x0a` occur in either path.
Host selection therefore rides values in the common host/session, membership,
global, and authority state rather than an entirely different packet family.
Ghidra independently exposes `activity-host` and
`matchmaking-host-selected` world-controller goal members, but their exact
BAP source bits remain unresolved.
