# Fresh shared Tower preparation

Prepared after both owners confirmed their isolated games and servers stopped.
Environment owns the new server and row3 client; presentation owns row4 client.
Infrastructure has not started a game, server, or controller in this namespace.

The exact paths, addresses, binaries, per-client cache manifests and credentials
policy are in [the lease](shared-tower-lease.json). The new network is
`d1-visual-semantics-shared-tower-20261026`, subnet `172.30.236.0/24`; the server is
`.10`, STUN sources `.11/.12`, environment `.20`, presentation `.21`. Clients have
separate IPC/PINE28012, DISPLAY`:99`, private profiles and explicit distinct MACs.
Game, firmware, existing title license, tools and custom runtime mounts are
read-only. About132MB of qualified same-host caches were copied into independent
files, without changing old caches or copying full profiles.

The [merge receipt](shared-tower-merge-receipt.json) retains both input SHA256s,
every table's before/after count and the complete presentation ID/runtime map.
The fixtures reused all account/character/item keys, so presentation has a new
`presentation-shared` namespace and runtime key offset `0x100000000`. Both
characters retain their own exact level2/Light8 loadout,20items/talents,settings,
history,offers and progression. Presentation's disclosed access42/527 remains;
no new unlocks/completion or earned rewards were added. Source fixture labels
inside appearance JSON remain labels. Only actual identity references and the
existing fixture-runtime-key alias values are remapped. A fresh private local
service token is generated for presentation; its value is absent from receipts.

The narrow merger refuses any unexpected nonempty durable table. It retains
migration version/name identity once, with the environment application timestamps.
It omits only closed activity/login/key/session-sequence rows, for the explicit
reasons in the receipt. All durable rows match their expected namespace transform;
foreign keys, selected-character ownership, equipment/selected-item ownership,
global runtime uniqueness and SQLite integrity pass. Both source SHA256s still
match after preparation. The exact merged fixture is preserved read-only as
`server/initial-shared-fixture.sqlite` before ordinary gameplay can alter the DB.

[Typed projection checks](shared-tower-projections.json) used an isolated Go
overlay against an independent copy of the pinned `c3fa…` source archive, Go1.26.3,
`GOMAXPROCS=2` and `-p2`. Only a disposable `projection-check.sqlite` was opened.
Each actual P3 roster contains only its own selected character. Independent
bit-reader checks of the P0/P2 AccountCharacterLinks resolve distinct account and
selected-character keys. These are offline preparation checks, not native visual
proof. The helper is [retained here](check_shared_tower_projections.go.txt).

The first guarded merge attempt refused differing migration application timestamps
before creating an output. Comparing migration versions/names plus exact schemas
then allowed the same22migrations; application timestamps are not gameplay state.
The initial projection command refused the tools-only epyc2 `source` directory
because it has no go.mod; an independent native source archive extraction fixed
the build location without changing the frozen source. A Docker process inspection
initially omitted the required PID column and failed read-only; it was corrected
before namespace creation. No existing container/process was stopped or modified.

All new containers were handed off in `created` state. The
[preflight receipt](shared-tower-preflight.json) records configured IPv4/MAC and
read-only assets. Client preparation runs only Xvfb/window manager, checks display
readiness, imports Pillow/PyYAML, and runs standard discover/status. Owners start
the game through `/run/start-game.sh` and must qualify native account, character,
input, loading/world and shared peer behavior. Environment starts the server with
`docker start d1-visual-semantics-shared-tower-20261026-server`, then its own client;
presentation staggers its boot with environment. Set `DISPLAY=:99`,
`XDG_CONFIG_HOME=/run/client` and
`RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log` on control Docker execs.

The server uses ordinary `dcf251…` baseline code, `-shared-tower`, `-seed none`
and the existing insecure-local-auth source-IP test routing, not a new auth
mechanism. Assigned public RPCN identities remain distinct. Runtime`fe2b034…`
preserves custom PINE/GDB/pad/graphics patches. The game ELF uses
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The startup script atomically creates a new trace directory under `set -euo`; an
existing directory or failed preparation aborts before the server starts. Any
later restart requires a new trace label and stopped DB/evidence preservation.

The original isolated containers/profiles/caches/fixtures and evidence remain
available for restoration. No adapter or production diagnostic flag was added.

## HTTP fixture-routing follow-up

The first row3 SignOn returned503 before BAP. The baseline HTTP callback called
unscoped `IssueLocalLogin`; `CurrentAccount` correctly refuses a multi-account
store, while the original source-IP fixture bindings only scoped BAP. This was
not a public RPCN failure. Environment preserved the failed attempt and stopped
its new pair before preparing a minimal private adapter. Root reviewed the exact
four-file delta before validation/build. It scopes local HTTP login using the
actual socket peer and exactly the two existing leased IP/account bindings,
rejecting unknown/malformed peers and ignoring spoofed forwarding headers.
The verified-RPCN branch and production workspace remain unchanged.

[The build receipt](shared-http-build-receipt.json) records the four file hashes,
full source-manifest digest, exact commands and native log hashes. Five bounded
jobs passed: private real SignOn→AuthenticateLogin fixture checks; existing HTTP
SignOn/Demonware/manifest tests; fail-closed auth configuration; DB login/account
isolation/concurrent RPCN identity checks; and separate Go1.26.3 server build at
two CPUs. The immutable initial fixture SHA256 remained unchanged. Output
`server/bin/d1-v2-server-shared-http`, SHA256
`3d0414c4ec4507c91dcd63395b6ff1b2530fc2306f873ee361e7a4eff7131a75`,
does not replace the baseline binary. Environment owns the new guarded trace path,
launcher selection and bounded native retry. Infrastructure did not launch it.

## Combined Name/Team variant

Root reviewed the final nine-file private overlay (the preserved four HTTP
files plus five BAP control/fixture/hook/test files). Before compilation,
every before/after hash matched the reviewed consolidated receipt and the
remaining frozen source manifest. [The combined build receipt](shared-pair-build-receipt.json)
retains that delta and the separate output
`server/bin/d1-v2-server-shared-pair`, SHA256
`a6bfdb2df4cb93349df77f04a8dd9bbadcc40b9aedf2e04a346cf2ee0c4cc866`.

Private Pair controls passed in attempt001. Existing Tower checks then stopped
because the source archive omitted one tracked832-byte readiness fixture. Its
current bytes match HEAD, SHA256`df43345e23979fffe015458a0a19c3580ac78741bb086b1e0f8d8a3e71e19e4b`.
Only that fixture was copied; no test assertions or serving source changed.
Attempt002 records the unchanged-source controls pass by original log hash,
then the repeated failed suite and remaining suites all passed: Tower player,
public peer/participation/name handling; private HTTP pair; HTTP SignOn/auth;
fail-closed configuration; DB login/account isolation; and separate build.
Go1.26.3, two CPUs and native temporary/cache paths were used. The immutable
initial fixture remains unchanged. This verifies private code behavior, not
native Name/Team effects. Environment owns the guarded rollout and both owners
retain exclusive control of their clients.

The subsequent root-reviewed legacy-admission correction changes only the two
private control/test files. A normal Tower admission has no generated lease;
the corrected predicate validates its actual retained primary C03, current main
admission token/connection and service token, while generated routes retain
their lease checks. All other guards remain. [The v3 receipt](shared-pair-v3-build-receipt.json)
pins all nine reviewed file hashes, including the exact two updated hashes.
Fresh private Pair tests and existing Tower/peer/participation tests passed,
then separate `d1-v2-server-shared-pair-v3` built at two CPUs, SHA256
`4a6cc002e4c4334a06f4e2fe278a2b8f3319eaf9a80e5f72fb29d169d93a5577`.
The immutable fixture remains unchanged; unchanged HTTP/auth results from002
were retained. Environment received the result before its guarded run004 launch.
No native Name/Team effect is implied by this build validation.

October 31 evidence-path addendum: the standalone helper was renamed byte-for-byte from check_shared_tower_projections.go to check_shared_tower_projections.go.txt so Go package discovery excludes this retained evidence copy. The executed remote helper, source hash, commands and verification receipts are unchanged. See audit-go-helper-hygiene001.json.
