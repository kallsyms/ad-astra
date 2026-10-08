"""Read-only, same-lifetime component resolution for bounded player assists.

Only the native resource handle is retained. Each observation resolves compaction
and checks the process, executable, both player-owner caches and full generations.
No memory writes or emulator controls live in this module.
"""
from pathlib import Path
import struct
import sys
import time


class AssistSuspended(RuntimeError):
    """Pre-write observation unavailable: retain deadline and perform no writes."""


class AssistReadRace(RuntimeError):
    """The same guarded owner had a torn transform observation; no write made."""


def process_identity():
    from rpcs3ctl import read_pid
    if sys.platform != 'linux':
        raise RuntimeError('custom Linux RPCS3 required')
    pid = read_pid()
    if not pid or Path(f'/proc/{pid}/comm').read_text().strip() != 'rpcs3':
        raise RuntimeError('tracked RPCS3 process required')
    # starttime distinguishes PID reuse; comm can contain spaces/parentheses.
    fields = Path(f'/proc/{pid}/stat').read_text().rsplit(')', 1)[1].split()
    return pid, int(fields[19])


def resolve_component(client, handle):
    u = lambda address: client.read('read32', address)
    if not isinstance(handle, int) or not 0 <= handle < 0xffffffff:
        raise RuntimeError('invalid resource handle')
    root = u(0x01896D50)
    if not 0x10000 <= root < 0x70000000:
        raise RuntimeError('invalid resource root')
    tables = u(root)
    if not 0x10000 <= tables < 0x70000000:
        raise RuntimeError('invalid resource table')
    table = tables+((handle >> 13) & 0x3ff)*64
    data, size, mask = client.read_many([('read32', table+i) for i in (0x10, 0x30, 0x34)])
    if not 0x60000000 <= data < 0x68000000 or not 0 < size <= 1 << 20:
        raise RuntimeError('invalid component resource pool')
    slot = data+(handle & 0x1fff)*size
    if not 0x60000000 <= slot < 0x68000000-12:
        raise RuntimeError('component resource slot outside arena')
    component = (slot-(u(slot+8) & mask)) & 0xffffffff
    if not 0x60000000 <= component < 0x68000000-0x20 or component % 16:
        raise RuntimeError('component outside observed arena')
    if u(component+0x14) != handle:
        raise RuntimeError('component resource generation changed')
    return component


def camera_mode(client):
    from rpcs3_memory import pose_snapshot
    camera = pose_snapshot(client)
    if camera['player_index'] != 0:
        raise RuntimeError('only local player slot zero has been validated')
    return camera['camera_mode']


def player_snapshot(client, expected_owner=None):
    from rpcs3_memory import actor_snapshot, pose_snapshot, referenced_player_transform
    camera = pose_snapshot(client)
    if camera['player_index'] == 0 and camera['camera_mode'] == 0:
        raise AssistSuspended('following camera; writes suspended')
    if camera['player_index'] != 0 or camera['camera_mode'] != 4:
        raise RuntimeError('unsupported player camera/lifetime')
    player = client.read('read32', 0x01B28210)
    # No social-camera fallback: both full owner handles must agree.
    address = referenced_player_transform(client, player)
    owner = client.read('read32', address-0x90+0xC)
    if expected_owner is not None and owner != expected_owner:
        raise RuntimeError('player lifetime changed')

    def recheck():
        if client.read('read32', 0x01B28210) != player:
            raise RuntimeError('player table changed')
        try:
            current = referenced_player_transform(client, player)
        except RuntimeError as exc:
            # Q: a previously validated owner can compact between the actor
            # read and this recheck. One strict read-only resolution may prove
            # the same owner again; never accept the failed observation itself.
            if str(exc) != 'player entity references do not agree':
                raise
            current = referenced_player_transform(client, player)
            if client.read('read32', 0x01B28210) != player:
                raise RuntimeError('player table changed') from exc
            if client.read('read32', current-0x90+0xC) != owner:
                raise RuntimeError('player lifetime changed') from exc
            # Restart the entire observation, including PID/start/UUID,
            # camera, full owner and component guards in OwnedComponentProbe.
            raise AssistReadRace('same-owner player reference recheck raced') from exc
        if client.read('read32', current-0x90+0xC) != owner:
            raise RuntimeError('player lifetime changed')
        return current

    try:
        actor = actor_snapshot(client, address)
    except RuntimeError as exc:
        # A super can switch to the following camera between the mode check
        # above and actor_snapshot. Suspend without returning a writable state;
        # the next observation must pass every first-person ownership guard.
        if str(exc) == 'transform does not match the following camera owner':
            recheck()
            if camera_mode(client) == 0:
                raise AssistSuspended('camera changed during observation; writes suspended') from exc
            raise
        # I's measured approach hit this exact read-only head/root mismatch.
        # It can be a torn snapshot or temporarily unsettled pose; neither
        # permits a write. Do not retry other transform/schema/camera failures.
        if str(exc) != "transform does not match the local player's root":
            raise
        recheck()  # Both caches and the entity generation must still agree.
        raise AssistReadRace(str(exc)) from exc
    if recheck() != address:
        raise AssistReadRace('same-owner entity table moved during observation')
    return actor, owner


class OwnedComponentProbe:
    def __init__(self, client, initial, definition, schema, offsets):
        self.client = client
        self.identity = process_identity()
        self.owner, self.uuid = initial['owner'], initial['uuid']
        if (self.identity[0] != initial['pid'] or self.owner in (0, 0xffffffff)
                or self.uuid != 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'):
            raise RuntimeError('initial emulator/player lifetime changed')
        self.definition, self.schema, self.offsets = definition, schema, tuple(offsets)
        self.handle = client.read('read32', initial['component']+0x14)
        if resolve_component(client, self.handle) != initial['component']:
            raise RuntimeError('initial component moved; inspect again')
        # Bind only after a successful, fully guarded first-person observation.
        self._bound = False
        self.read()
        self._bound = True

    def read(self):
        # At most three50ms waits. Every attempt repeats process/executable,
        # owner, generation, camera and resource validation. No write is retried.
        for attempt in range(4):
            try:
                state = self._read_once()
                state['read_attempts'] = attempt+1
                return state
            except AssistReadRace:
                if attempt == 3:
                    raise
                time.sleep(.05)

    def _read_once(self):
        client = self.client
        if process_identity() != self.identity:
            raise RuntimeError('emulator lifetime changed')
        if (client.query_string('uuid') != self.uuid
                or client.query_string('id') != 'NPUB31202'
                or client.query_string('game-version') != '01.24'):
            raise RuntimeError('executable changed')
        status = client.status()['status']
        if status == 'paused':
            raise AssistSuspended('emulator paused')
        if status != 'running':
            raise RuntimeError('emulator not running')
        mode = camera_mode(client)
        if mode == 0:
            # Super can transiently disagree in its two actor caches. Keep the
            # original owner/handle, and validate them only when mode4 returns.
            raise AssistSuspended('following camera; writes suspended')
        if mode != 4:
            raise RuntimeError('unsupported player camera/lifetime')
        from rpcs3_memory import PlayerReferenceDisagreement
        try:
            actor, owner = player_snapshot(client, self.owner)
        except PlayerReferenceDisagreement as exc:
            # AA: either reference resolution can race compaction/camera
            # transitions. This observation cannot authorize any write. Only
            # an already-bound owner still present in one full handle may wait;
            # initial discovery and a wholly different lifetime remain fatal.
            if not self._bound:
                raise
            if self.owner not in (exc.first, exc.second):
                raise RuntimeError('player lifetime changed') from exc
            raise AssistSuspended('player reference caches disagree; writes suspended') from exc
        if owner != self.owner or actor['uuid'] != self.uuid:
            raise RuntimeError('player lifetime changed')
        component = resolve_component(client, self.handle)
        offsets = (0, 8, 0x14, 0x1c, *self.offsets)
        words = client.read_many([('read32', component+i) for i in offsets])
        if words[:4] != [self.definition, self.schema, self.handle, self.owner]:
            raise RuntimeError('component ownership/schema changed')
        # Recheck the sampled actor camera too: a transition may race the
        # initial mode observation. It never permits a write.
        if actor['camera']['camera_mode'] == 0:
            raise AssistSuspended('following camera; writes suspended')
        if actor['camera']['camera_mode'] != 4:
            raise RuntimeError('first-person camera required')
        return dict(uuid=self.uuid, pid=self.identity[0], owner=self.owner,
                    component=component, resource_handle=self.handle, actor=actor,
                    limits=[struct.unpack('>f', struct.pack('>I', w))[0] for w in words[4:]])

    def guard(self, state):
        current = self.read()
        if (current['component'], current['resource_handle']) != (state['component'], self.handle):
            raise RuntimeError('component moved before write')
        return current
