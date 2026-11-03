"""Full-CLI dual-fraction controls using canonical dynamic-row initialization."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys
import time


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--wrapper-controls", type=Path, required=True)
parser.add_argument("--reader", type=Path, required=True)
parser.add_argument("--writer", type=Path, required=True)
parser.add_argument("--definition", type=Path, required=True)
parser.add_argument("--mode", required=True)
parser.add_argument("--phase", required=True)
parser.add_argument("--receipt", type=Path)
parser.add_argument("--output", type=Path, required=True)
control = parser.parse_args()
reader, mode, output = str(control.reader), control.mode, str(control.output)

# Reuse the already-qualified process/PINE/native-owner fixture in a new Python
# process. Do not run its reader CLI; this successor invokes the complete writer
# CLI after adding the independently extracted definition/runtime bytes.
fixture = control.wrapper_controls.read_text()
assert fixture.count("reader, mode, output = sys.argv[1:]") == 1
fixture = fixture.replace("reader, mode, output = sys.argv[1:]", "# Supplied by successor controls.")
fixture = fixture.split("\nstart = int(Path(", 1)[0]
exec(compile(fixture, str(control.wrapper_controls), "exec"), globals())


def native_bytes(address, payload):
    padded = payload + bytes((-len(payload)) % 4)
    words(address, struct.unpack(">" + "I" * (len(padded) // 4), padded))


def word_float(value):
    return struct.unpack(">f", struct.pack(">I", value))[0]


def float_word(value):
    return struct.unpack(">I", struct.pack(">f", value))[0]


def resource_slot(handle, resolved, data):
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    bank = shifted & (((shifted & 0xFFFFFFFF) >> 18) | 0x3FF)
    table = 0x62010000 + bank * 64
    slot = data + (handle & 0x1FFF) * 16
    words(table + 0x10, [data])
    words(table + 0x30, [16, 0xFFFFFFFF])
    words(slot + 8, [(slot - resolved) & 0xFFFFFFFF])


template = control.definition.read_bytes()
assert len(template) == 7201
assert hashlib.sha256(template).hexdigest() == "4c5a062bf454c4325e94da85dba467b627e89e5ee9eb3173af7616a78e7b2f83"
asset = 0x67000000
native_bytes(asset, template)
native_bytes(component, template[0x50:0x784])
words(component + 0x14, [0x01234001])
words(component + 0x1C, [OWNER])
words(component + 0x20, [float_word(65), float_word(65)])
words(component + 0x98, [float_word(85), float_word(85)])
resource_slot(0x80A6A11F, asset, 0x66500000)
resource_slot(0x80ADC005, 0x65001000, 0x66600000)
words(hud + 0x250, [0x80ADC005, 0x00002002, 0x40, 0])
words(0x66100048, [(0x66100040 - (component - 0x40)) & 0xFFFFFFFF])
words(0x65001108, [0x01857F88, 0])
words(0x01857F88, [0x00437078, 0x01891798])
words(0x00437078, [0x7C0802A6, 0x3181FF90, 0x48961A4D, 0x48961A71, 0xF821FED1])

if control.receipt:
    previous = json.loads(control.receipt.read_text())
    state = previous.get("endpoint_after", previous.get("after", previous["expected"]))
    if mode in ("recover-quiet-prefix", "recover-quiet-foreign"):
        assert previous["phase"] == "restore" and previous["write_attempted"]
        state = previous["before"]
    for offset, value in zip((0x20, 0x24, 0x98, 0x9C), state["limits"]):
        words(component + offset, [float_word(value)])
    for index, value in enumerate(state["scalars"]):
        words(component + 0x4B0 + index * 4, [float_word(value)])

#44aea4 seeds both fractions from each definition pool+8, which is1 here.
recovery_addresses = [component + 0x504 + index * 0x28 for index in range(4)]
for address in recovery_addresses:
    words(address, [float_word(1.0)])
if control.receipt:
    for address, value in zip(recovery_addresses, state["recovery_fractions"]):
        words(address, [float_word(value)])

if control.phase == "health-A-observe" and mode != "stale-recovery":
    # Ordinary incoming447a2c/38 synchronizes both values before observation.
    for i in range(2):
        words(recovery_addresses[i], [memory[component + 0x4B0 + i * 4]])
if mode in ("restore-partial-first", "restore-partial-fraction", "restore-partial-foreign",
            "recover-quiet-prefix", "recover-quiet-foreign"):
    # Reconstruct the actually applied prefix of a failed ordinary PINE batch.
    stop = component + (0x98 if mode != "restore-partial-fraction" else 0x4B4)
    for kind, address, value in previous["writes"]:
        words(address, [value])
        if address == stop:
            break
    if mode in ("restore-partial-foreign", "recover-quiet-foreign"):
        words(component + 0x98, [float_word(9000)])

if mode == "extra-linked-component":
    words(component + 0x45C, [123])
elif mode == "bad-array-schema":
    words(component + 0x4A4, [0x80802C31])
elif mode == "bad-pool-flags":
    words(asset + 0x193C + 12, [0x05000000])
elif mode == "wrong-dispatch":
    words(0x01857F88, [0x0043707C])
elif mode == "foreign-limit-assist":
    words(component + 0x98, [float_word(8500), float_word(8500)])
elif mode == "previous-state-changed":
    words(component + 0x4B0, [float_word(0.125)])



# These exact native words are an independent source304 control, not a live flag write.
words(0x002E05A8, [0x887E0303])
words(0x002DD658, [0x98830303])
words(hud + 0x300, [1])
words(hud + 0x304, [1])
if mode.startswith("notified-"):
    words(component + 0x4B0, [float_word(0)])
    words(component + 0x4B4, [float_word(0.125)])
    if mode == "notified-no-flag":
        words(hud + 0x300, [0])
    elif mode == "notified-full-current":
        words(component + 0x4B0, [float_word(1), float_word(1)])
    elif mode == "notified-excluded-pool":
        words(component + 0x4B8, [float_word(0.5)])
    elif mode == "notified-foreign-limits":
        words(component + 0x98, [float_word(8500), float_word(8500)])
    elif mode == "notified-source-code":
        words(0x002E05A8, [0])


if mode == "pre-native-drift":
    words(component + 0x4B4, [float_word(0.3)])
elif mode == "a2-cannot-fit":
    words(component + 0x4B4, [float_word(0.6)])
    words(recovery_addresses[1], [float_word(0.6)])

if mode == "stale-recovery":
    words(recovery_addresses[1], [float_word(1.0)])
elif mode == "bad-recovery-schema":
    words(component + 0x4D4, [0x808028DF])
elif mode == "invalid-recovery":
    words(recovery_addresses[1], [0x7FC00000])



# Full-A cases inject independently expected native source values before the
# real full-CLI observer/writer runs; no guest process is accessed.
if mode.startswith("full-A-"):
    value = 0.9 if mode == "full-A-partial" else 1.0
    words(component + 0x4B0, [float_word(0), float_word(value)])
    words(recovery_addresses[0], [float_word(0)])
    words(recovery_addresses[1], [float_word(value)])
    if mode == "full-A-split":
        words(recovery_addresses[1], [float_word(0.5)])
    if mode == "full-A-foreign-limit":
        words(component + 0x98, [float_word(9000)])
if mode in ("full-A-no-refresh", "full-B-no-refresh"):
    words(hud + 0x300, [0])
if mode == "full-A-not-registered":
    words(hud + 0x304, [0])
if mode == "full-B-shield-recovered":
    words(component + 0x4B0, [float_word(0.2)])
    words(recovery_addresses[0], [float_word(0.2)])
if mode == "full-B-health-partial":
    words(component + 0x4B4, [float_word(0.9)])
    words(recovery_addresses[1], [float_word(0.9)])


def update_cache():
    shield_max = word_float(memory[component + 0x24])
    health_max = word_float(memory[component + 0x9C])
    shield_scalar = word_float(memory[component + 0x4B0])
    health_scalar = word_float(memory[component + 0x4B4])
    values = [health_max * health_scalar, health_max, shield_max * shield_scalar, shield_max]
    if mode in ("cache-equation-mismatch", "notified-cache-mismatch"):
        values[0] *= 0.9
    for offset, value in zip((0, 4, 12, 16), values):
        words(0x01AB6B30 + offset, [float_word(value)])


original_read_many = FakePine.read_many


def controlled_read_many(self, requests):
    addresses = [address for _, address in requests]
    if (mode == "prepare-slow" and getattr(self, "did_write", False)
            and not getattr(self, "slow_injected", False)):
        self.slow_injected = True
        time.sleep(0.3)
    if (mode == "restore-foreign-limits" and control.phase == "restore"
            and addresses == ([component + offset for offset in (0x20, 0x24, 0x98, 0x9C, 0x4B0, 0x4B4)] + recovery_addresses[:2])):
        words(component + 0x98, [float_word(8500), float_word(8500)])
        update_cache()
    if (mode == "notified-clear-before-write"
            and addresses == ([component + offset for offset in (0x20, 0x24, 0x98, 0x9C, 0x4B0, 0x4B4)] + recovery_addresses[:2])):
        words(hud + 0x300, [0])
    last_addresses = [component + offset for offset in (0x20, 0x24, 0x98, 0x9C, 0x4B0, 0x4B4)] + recovery_addresses[:2]
    if addresses == last_addresses and mode == "prewrite-recovery-drift":
        words(recovery_addresses[1], [float_word(0.2)])
    if addresses == last_addresses and mode == "restore-fraction-drift" and control.phase == "restore":
        words(component + 0x4B4, [float_word(0.3)])
        words(recovery_addresses[1], [float_word(0.3)])
        update_cache()
    if addresses == last_addresses and mode == "restore-invalid-recovery" and control.phase == "restore":
        words(recovery_addresses[1], [0x7FC00000])
    tuple_addresses = ([component + offset for offset in (0x20, 0x24, 0x98, 0x9C)]
                       + [component + offset for offset in (0x4B0, 0x4B4)]
                       + recovery_addresses[:2]
                       + [0x01AB6B30 + offset for offset in (0, 4, 12, 16)]
                       + recovery_addresses[:2]
                       + [component + offset for offset in (0x4B0, 0x4B4)]
                       + [component + offset for offset in (0x20, 0x24, 0x98, 0x9C)])
    if (not getattr(self, "did_write", False) and addresses == tuple_addresses
            and mode in ("prewrite-recovered-shield", "prewrite-full-health")):
        # Natural recovery occurs after the receipt and initial observe(),
        # before the current/cache tuple used to authorize this treatment.
        offset, value = (0x4B0, 0.2) if mode == "prewrite-recovered-shield" else (0x4B4, 1.0)
        words(component + offset, [float_word(value)])
        words(recovery_addresses[0 if offset == 0x4B0 else 1], [float_word(value)])
        update_cache()
    if (getattr(self, "did_write", False) and addresses == tuple_addresses
            and mode == "post-current-range"):
        before = word_float(memory[component + 0x4B4])
        result = original_read_many(self, requests)
        maximum = word_float(memory[component + 0x9C])
        result[8] = float_word(maximum * (before + 0.01))
        result[13] = result[15] = float_word(before + 0.02)
        words(component + 0x4B4, [float_word(before + 0.02)])
        words(recovery_addresses[1], [float_word(before + 0.02)])
        update_cache()
        return result
    result = original_read_many(self, requests)
    if getattr(self, "did_write", False) and addresses == tuple_addresses:
        if mode == "post-maximum-during-tuple":
            result[19] = float_word(8500)
            words(component + 0x9C, [float_word(8500)])
        elif mode == "post-owner-during-tuple":
            words(component + 0x1C, [OWNER + 1])
        elif mode == "post-cache-outside-range":
            result[8] = float_word(word_float(memory[component + 0x9C]) * 0.9)
    if (addresses == [0x01AB6B30 + offset for offset in (0, 4, 12, 16)]
            and not getattr(self, "notified_injected", False)
            and mode in ("notified-owner-during-bracket", "notified-state-during-bracket", "notified-flag-during-bracket")):
        self.notified_injected = True
        if mode == "notified-owner-during-bracket":
            words(component + 0x1C, [OWNER + 1])
        elif mode == "notified-state-during-bracket":
            words(component + 0x4B4, [float_word(0.3)])
            update_cache()
        else:
            words(hud + 0x300, [0])
    if (getattr(self, "did_write", False) and not getattr(self, "poll_injected", False)
            and addresses == [0x01AB6B30 + offset for offset in (0, 4, 12, 16)]
            and mode in ("owner-during-cache", "state-during-cache")):
        self.poll_injected = True
        if mode == "owner-during-cache":
            words(component + 0x1C, [OWNER + 1])
        else:
            words(component + 0x4B4, [float_word(0.2)])
            update_cache()
    return result


FakePine.read_many = controlled_read_many


def write_many(self, requests):
    self.did_write = True
    allowed = {component + offset for offset in (0x20, 0x24, 0x98, 0x9C, 0x4B0, 0x4B4)} | set(recovery_addresses[:2])
    for kind, address, value in requests:
        assert kind == "write32" and address in allowed
        words(address, [value])
        if ((control.phase == "health-B" and (
                mode == "partial-first-limit" and address == component + 0x98
                or mode == "partial-batch" and address == component + 0x4B4))
                or (control.phase == "restore" and mode == "partial-quiet-restore"
                    and address == component + 0x98)):
            raise IOError("injected failure inside the proposed batch")
    if mode == "recover-from-native-row" and control.phase == "health-B":
        # Independent44b1e8 behavior: use the recovery input, then publish both.
        value = min(1.0, word_float(memory[recovery_addresses[1]]) + 0.01)
        words(recovery_addresses[1], [float_word(value)])
        words(component + 0x4B4, [float_word(value)])
    elif mode == "post-recovery-diverged":
        words(recovery_addresses[1], [float_word(0.8)])
    if mode in ("native-scalar-drift", "post-native-regeneration"):
        words(component + 0x4B4, [float_word(0.2 if mode == "native-scalar-drift" else 0.26)])
    elif mode == "post-opposite-current":
        words(component + 0x4B0, [float_word(0.2)])
        words(recovery_addresses[0], [float_word(0.2)])
    elif mode == "post-excluded-pool":
        words(component + 0x4B8, [float_word(0.5)])
    if control.phase == "health-A-prepare" and mode.startswith("prepare-"):
        fractions = {
            "prepare-captured-regen": (0.0, 0.7604166865348816, 0.7604166865348816),
            "prepare-at-cap": (0.0, 0.8, 0.8),
            "prepare-excess": (0.0, 0.81, 0.81),
            "prepare-damage": (0.0, 0.74, 0.74),
            "prepare-split": (0.0, 0.76, 0.75),
            "prepare-shield": (0.01, 0.76, 0.76),
            "prepare-full": (0.0, 1.0, 1.0),
            "prepare-slow": (0.0, 0.76, 0.76),
        }
        if mode in fractions:
            shield, typed_health, recovery_health = fractions[mode]
            words(component + 0x4B0, [float_word(shield), float_word(typed_health)])
            words(recovery_addresses[0], [float_word(shield)])
            words(recovery_addresses[1], [float_word(recovery_health)])
        if mode == "prepare-foreign-limit":
            words(component + 0x98, [float_word(9000)])
        if mode == "prepare-owner-drift":
            words(component + 0x1C, [OWNER + 1])
    if mode not in ("prepared-cache-stale", "prepare-captured-regen"):
        update_cache()


FakePine.write_many = write_many
vitality.inspect = lambda client: {
    "pid": os.getpid(), "owner": OWNER + (mode == "bad-owner"),
    "component": component,
    "limits": [word_float(memory[component + offset]) for offset in (0x20, 0x24, 0x98, 0x9C)],
    "actor": {"address": 0x61000090},
}
update_cache()
if mode in ("observe-cache-stale", "full-A-cache-stale"):
    words(0x01AB6B30, [float_word(85), float_word(85)])
    words(0x01AB6B30 + 12, [float_word(65), float_word(65)])
start = int(Path(f"/proc/{os.getpid()}/stat").read_text().rsplit(")", 1)[1].split()[19])
if control.receipt:
    # A fresh OS process is deliberate; bind the synthesized prior receipt to
    # this mock native PID/start, while holding its owner/character/generation.
    if mode == "forged-original":
        previous["original"]["limits"] = [6500.0, 6500.0, 8500.0, 8500.0]
    if mode == "unqualified-previous":
        previous["status"] = "refused_or_incomplete"
    previous["lifetime"]["pid"] = os.getpid()
    previous["lifetime"]["start_ticks"] = start
    receipt = control.output.with_suffix(".input.json")
    receipt.write_text(json.dumps(previous))
else:
    receipt = None
sys.argv = [str(control.writer), "--reader", str(control.reader), "--pid", str(os.getpid()),
            "--start-ticks", str(start), "--owner", hex(OWNER), "--character", f"{CHARACTER:016x}",
            "--phase", control.phase, "--output", str(control.output)]
sys.argv.extend(["--notifier-timeout", "0.05"])
if receipt:
    sys.argv.extend(["--receipt", str(receipt)])
runpy.run_path(str(control.writer), run_name="__main__")
