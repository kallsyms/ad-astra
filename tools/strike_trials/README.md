# Isolated strike validation hosts

The October 8 strike campaign uses one independent game/server pair on each
host. These are disposable validation accounts and must not be confused with
other running D1 services. The workspace on each host is
`/home/nickgregory/d1-strikes-20261008`; its contents are local state, not durable
repository evidence.

| Setting | a3950x | a7950x |
| --- | --- | --- |
| Docker network | `d1-strikes-20261008` | `d1-strikes-20261008` |
| Subnet | `172.29.108.0/24` | `172.29.109.0/24` |
| Server | `172.29.108.10` | `172.29.109.10` |
| STUN/alternate | `.11` / `.12` | `.11` / `.12` |
| Client | `172.29.108.21` | `172.29.109.21` |
| Runtime image | `d1-tower-runtime:20260913` | `d1-rpcs3-runtime-validation:20260811` |

The third host, `epyc2`, uses `172.29.110.0/24` with the same `.10` server,
`.11` / `.12` STUN and `.21` client assignments. Its AMD setup is described
below. Game sign-on still requires an independent owned RPCN identity.

Both NVIDIA hosts use container names `d1-strikes-client-20261008` and
`d1-strikes-server-20261008`, labeled `d1.trial=strikes-20261008`. The client
runs its own Xvfb display `:99`, PINE socket `/tmp/rpcs3.sock` (port 28012),
mutable configuration overlay, process tracking under `/run/.d1`, and 16 GiB
memory limit. PINE sockets are inside the container, so equal names/ports do
not conflict across hosts. HTTP/BAP/world ports are isolated on the Docker
network; no host ports are published.

Read the [RPCS3 control skill](../../.agents/skills/rpcs3-control/SKILL.md) and
[world-driving workflow](../../notes/rpcs3-world-driving.md) before operating a
trial. Use one controller process per client. Research and server changes are
separate from the Luna visual driver's screenshot/pad-only role.

## Controls and lifecycle

For the NVIDIA hosts, set `trial_host` to either host. Their boot examples use
`/root/.config/rpcs3`; epyc2 uses `/run/.config/rpcs3` as described below.
Inspect before taking control:

```sh
trial_host=a3950x
ssh "$trial_host" 'docker exec d1-strikes-client-20261008 python3 /run/tools/rpcs3ctl.py status'
ssh "$trial_host" 'docker exec d1-strikes-client-20261008 python3 /run/tools/rpcs3ctl.py network'
ssh "$trial_host" 'docker logs --tail 30 d1-strikes-server-20261008'
```

Start the server first, then the client shell and the game:

```sh
ssh "$trial_host" 'docker start d1-strikes-server-20261008 d1-strikes-client-20261008'
ssh "$trial_host" 'docker exec d1-strikes-client-20261008 python3 /run/tools/rpcs3ctl.py start --boot-path /root/.config/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 20 --log /run/shots/rpcs3-boot.log'
```

The initial PINE metadata can report `shutdown` during LLVM compilation. Wait
for `running` and a visible title screen. Both PPU and SPU must use LLVM.
The accepted client patch provenance is
[`EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`](../../progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
Do not boot the many diagnostic EBOOT variants present in historical installs.

Use the existing menu helper to reach orbit:

```sh
python3 tools/rpcs3_tower_setup.py \
  --host "$trial_host" --container d1-strikes-client-20261008 \
  --from-screen title --stop-at-orbit \
  --trace .d1/runlogs/strike-trial/trace.jsonl \
  --output-dir .d1/runlogs/strike-trial/title-to-orbit
```

The output directory must be new. `--trace` is only consumed when the helper
continues into the Tower; orbit-only operation verifies menu screenshots.
For screenshots and bounded input:

```sh
ssh "$trial_host" 'docker exec d1-strikes-client-20261008 python3 /run/tools/rpcs3ctl.py screenshot --full-screen /run/shots/current.png'
ssh "$trial_host" 'docker exec d1-strikes-client-20261008 python3 /run/tools/rpcs3ctl.py pad press cross --duration 0.12'
```

Host-visible evidence lives in `client/shots/` and `server/traces/`. The current
server SQLite DB is `server/server.sqlite`; `server/baseline.sqlite` preserves
the source trial before full destination unlocks. `server/unlocked-account-setup.json`
records the separate offline account preparation. Stop the server before
replacing/editing a disposable database. Do not copy live SQLite files without
SQLite's backup API, including the auth database's WAL.

For an explicitly authorized fully unlocked disposable account, prepare a new
independent DB with the installed expansion offers. The exact native slots are
222 (The Dark Below), 223 (House of Wolves), and 248 (The Taken King), each
enabled with packed value3. Enabling TTK alone does not enable House of Wolves;
the ordinary Shadow Thief card still displays its expansion requirement when
slot223 remains2. The retained mapping is
[`account-expansion-offer-join.json`](../../captures/ps3/analysis/20261008-strike-inventory/account-expansion-offer-join.json).

```sh
python3 tools/strike_trials/prepare_expansion_offers.py \
  --source SOURCE.sqlite --output NEW-unlocked.sqlite \
  --account generated-destination --receipt NEW-setup.json \
  --require-clean-runtime
```

This helper uses SQLite backup, requires a complete trusted offer baseline,
and changes only those three offer entries on the named account. It verifies
all other table contents, other accounts, integrity and foreign keys. The clean
runtime option additionally requires empty activity state for a reusable
baseline. Preserve the original DB and setup receipt; stop the owned server
before installing the new copy, then sign in afresh to publish the normal
account snapshot. This test setup does not establish platform license ownership
or satisfy unrelated Director prerequisites.

Sunless288, Shield291 and SABER285 also require an owned **incomplete** unlock
quest. Their native Director state3 flags are computed from inventory objectives,
so a high-level character with all expansion offers can still see grey icons.
The independently retained mappings are raw39066/objective`c78202db` (Sunless),
raw39060/`511bba1c` (Shield), and raw39069/`c1527dc3` (SABER), in
[`director-quest-unlocks.json`](../../captures/ps3/analysis/20261008-strike-inventory/director-quest-unlocks.json).
For the authorized disposable fixture, stop its server and emulator, preserve a
consistent SQLite backup, and run the setup command on an independent copy:

```sh
go build -o .d1/bin/d1-strike-quest-setup ./v2/cmd/d1-strike-quest-setup
.d1/bin/d1-strike-quest-setup -db NEW-unlocked.sqlite \
  -account ACCOUNT -character CHARACTER -kind 39069 > NEW-quest-setup.json
```

Use the corresponding kind for each strike being tested. The command calls the
existing `GrantItem` and `ApplyQuestProgress` APIs with objective value0. It
rejects unrelated kinds, foreign owners, ambiguous items and existing nonzero
progress; repeated setup retains the same item. Compare the copy with its backup:
existing character/progression, equipment, inventory items and reward rows must
remain unchanged, with only the new item, its selected-reference bookkeeping and
zero-valued quest state/receipt added. Verify integrity and foreign keys, then
sign in afresh and inspect the ordinary Director card. This preparation grants
no quest completion, XP, reward or global availability override.

Ordinary Chalice335 has a separate authored questline-stage prerequisite.
Use the same command with `-kind 39320` on a stopped disposable copy to grant
the incomplete Blighted Chalice step and explicitly prepare At the Gates
stage400 in selected native-value slot119. The
[`installed binding`](../../captures/ps3/analysis/20261009-chalice-director-binding/binding.json)
joins the ordered step to that scalar; owning the item alone does not establish
the questline value. The helper accepts only the untouched value0 or its
idempotent starting value400, retains objective`b3d4c628` at0, and refuses an
advanced or conflicting stage. It preserves all other native values, flags,
history and offers. Normal item allocation and selected-reference bookkeeping
still occur. This is disclosed test starting progression, not proof of a
retail-earned quest transaction or native card availability; Level36 and the
unnamed flag1590 also occur in the installed predicate. Fresh sign-in and the
actual Chalice36 card/selection remain required.

Server and auth binaries are mounted from `bin/` as a directory. A stopped
server can be updated by atomically installing new binaries in that directory;
record their hashes and source revision before restart. Current helper scripts
are mounted read-only from `tools/`; update this copy when changing automation.
The server startup assigns both STUN IP aliases inside its own network namespace
on every start, so a container restart preserves the intended NAT-test setup.

Teardown affects only these named containers:

```sh
ssh "$trial_host" 'docker exec d1-strikes-client-20261008 python3 /run/tools/rpcs3ctl.py pad clear --all'
ssh "$trial_host" 'docker exec d1-strikes-client-20261008 python3 /run/tools/rpcs3ctl.py stop --kill'
ssh "$trial_host" 'docker stop d1-strikes-client-20261008 d1-strikes-server-20261008'
```

## Recreating a profile

Reuse the matching custom binary and installed game/firmware tree read-only.
Create new upper/work directories and do not reuse a previous trial's writable
layer. Copy the required account/RPCN configuration privately; never put its
credentials, tokens, private keys, or databases in tracked evidence. Concurrent
clients must use distinct owned RPCN identities: reusing one profile on both
hosts disconnected the first client with Buffalo. The October 8 profiles use
separate identities mapped to their respective disposable local accounts.

These runtime images have two easily missed requirements:

- The older a7950x image defaults to `/bin/true`; explicitly set its container
  entrypoint to `/bin/bash` when passing the launch script.
- NVIDIA device access alone does not register Vulkan. Copy the host's
  `nvidia_icd.json` into the container's `/etc/vulkan/icd.d/`, retain NVIDIA
  graphics capabilities, and verify the RPCS3 log identifies the intended GPU
  and `Renderer: Vulkan`. A silent fallback to OpenGL can fail before game boot.

Disable the welcome dialog in the new profile's
`GuiConfigs/CurrentSettings.ini` with
`[main_window]` / `infoBoxEnabledWelcome=false`. Retain normal game rendering.
A copy of same-host CPU caches from the same custom build and accepted EBOOT
avoids repeating long first-start compilation; preserve the historical source
cache. Keep cache files local and never treat their presence as gameplay proof.

Each strike needs a new evidence directory, its selected activity/build/account
state, recorded assists, actual combat/interactions, server progression, rewards,
and a settled end state. Starting a client or reaching orbit is environment
validation only.

## AMD host setup

On `epyc2`, the October 8 setup found an EPYC 7532 (32 cores / 64 threads),
503 GiB RAM, and an AMD device `1002:7551` with 32 GiB VRAM. The `amdgpu`
render node is `/dev/dri/renderD128`; `/dev/dri/card0` belongs to the separate
ASPEED display adapter. Docker enumeration identifies the intended GPU as
`AMD Radeon Graphics (RADV GFX1201)` using Mesa 25.2.8 and Vulkan 1.4.318.

[`Dockerfile.amd`](Dockerfile.amd) combines Ubuntu 24.04 Mesa with the custom
runtime's Qt, FFmpeg, SDL, OpenCV and required support libraries. It does not
replace the custom RPCS3 executable. Build with an empty context so private
game files, profiles and databases are never sent to Docker's build context:

```sh
docker build -t d1-rpcs3-runtime-amd:20261008 - < tools/strike_trials/Dockerfile.amd
```

The setup retains the custom executable SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a` and the
accepted EBOOT patch manifest linked above. Copy the installed game package
view and firmware read-only from an authorized source. Keep private license
material and a new RPCN identity under the new ignored profile; copying an
active client's RPCN credentials will disconnect that client. Do not copy
another host's CPU caches to this EPYC host.

The AMD profile is `client/profile`, mounted at `/run/.config/rpcs3`. Its game
and firmware are nested read-only mounts. This avoids the overlay mount used
by the older NVIDIA profiles and requires no privileged container or
`SYS_ADMIN` capability. The client runs as the host user, with the render
device's group added explicitly. After preparing the private profile and the
isolated Docker network, create it with:

```sh
trial_base=/home/nickgregory/d1-strikes-20261008
render_node=/dev/dri/renderD128
# Pre-create nested mount parents as the host user. RPCS3 writes game/$locks
# beside the read-only title directory; Docker-created root-owned parents fail.
mkdir -p "$trial_base/client/profile/dev_hdd0/game/NPUB31202" \
  "$trial_base/client/profile/dev_flash"
docker create \
  --name d1-strikes-client-20261008 --label d1.trial=strikes-20261008 \
  --network d1-strikes-20261008 --ip 172.29.110.21 \
  --user "$(id -u):$(id -g)" --group-add "$(stat -c %g "$render_node")" \
  --device "$render_node" --cap-drop ALL --security-opt no-new-privileges \
  --memory 16g --shm-size 2g --pids-limit 8192 \
  --ulimit nofile=65536:65536 --ulimit stack=67108864:67108864 \
  -e HOME=/run -e XDG_CONFIG_HOME=/run/.config \
  -e RPCS3_RUNTIME_LOG=/run/.config/rpcs3/RPCS3.log \
  -e VK_DRIVER_FILES=/usr/share/vulkan/icd.d/radeon_icd.json \
  -v "$trial_base/client:/run" \
  -v "$trial_base/client/profile:/run/.config/rpcs3" \
  -v "$trial_base/game/dev_flash:/run/.config/rpcs3/dev_flash:ro" \
  -v "$trial_base/game/dev_hdd0/game/NPUB31202:/run/.config/rpcs3/dev_hdd0/game/NPUB31202:ro" \
  -v "$trial_base/runtime/rpcs3:/run/rpcs3:ro" \
  -v "$trial_base/tools:/run/tools:ro" \
  d1-rpcs3-runtime-amd:20261008 /run/tools/strike_trials/launch_amd_client.sh
```

[`launch_amd_client.sh`](launch_amd_client.sh) starts Xvfb and the window
manager, then records Vulkan enumeration in `client/shots/vulkan-summary.txt`.
On container restart it removes a stale socket/lock only for its isolated
display, after checking that the display is unreachable and no Xvfb process
is alive. A retained lock can otherwise collide with a reused container PID.
Pin `Video: Vulkan: Adapter` to the measured AMD name and retain LLVM for both
PPU and SPU. Check the executable and Qt platform plugin with `ldd`; resolve
every missing dependency before boot. The explicit Radeon ICD excludes the
software renderer from enumeration. Use `rpcs3ctl.py` for boot, PINE,
screenshots and input, with the accepted ELF beneath `/run/.config/rpcs3`.
The explicit `RPCS3_RUNTIME_LOG` selects this custom build's observed profile
log for guarded `/proc` discovery. Existing cache-path defaults remain for
older hosts. On an already running container, pass
`docker exec -e RPCS3_RUNTIME_LOG=/run/.config/rpcs3/RPCS3.log` to the helper;
exporting it only inside the launcher does not change later exec environments.

The server uses the same isolated endpoints as the other hosts. Provision its
own SQLite database with the backup API, preserve account/inventory/reward
data, and reset only disposable runtime sessions/events before a fresh trial.
Its STUN address helper requires `NET_ADMIN` inside that server container;
the client needs no capabilities. Keep source/binary hashes, LLVM settings,
device permissions, Vulkan output and actual smoke results in a compact setup
artifact. Vulkan enumeration alone does not prove game rendering or sign-on.

## Verified epyc2 Will menus

For the clean single-Titan fixture at1280×720/30FPS, the verified menu scripts
are [Titan to orbit](../input_examples/epyc2_titan_orbit.d1script),
[destination reveals to Solar](../input_examples/epyc2_orbit_reveals_open_director.d1script)
and [centered Solar to ordinary Will300](../input_examples/epyc2_solar_select_will_of_crota.d1script).
Review the visible start state for each: character-select cursor centered,
Venus revealed popup, then Solar cursor over Tower. The final script stops at
the genuine level16 Will launch panel for screenshot/title validation. It does
not press Launch or claim activity admission/completion.

Copy the script into the owned client and run `rpcs3ctl.py script <path>` using
the profile-log override documented above. These timing and cursor baselines
are specific to this fixture; a different cursor start must be corrected before
replay. Successful gameplay travel uses the separate guarded Will route JSONs.
