"""Finite ordinary fire dose and comparison invariants; no native writes."""
import math
import time

HEAVY_ROUNDS = 33  # Successful008: magazine49 ->16.
PRIMARY_TICKS = 120  # Disclosed four native seconds, not inferred008 ammo.


def segment(observe, hold, clear, record, *, slot, cap, rounds=None, ticks=None,
            monotonic=time.monotonic, sleep=time.sleep):
    first = observe()
    deadline = monotonic() + cap
    previous = first
    held = False
    refreshed = None
    try:
        while True:
            if monotonic() >= deadline:
                raise RuntimeError("ordinary native dose did not finish within wall bound")
            if refreshed is not None and monotonic() - refreshed > .9:
                raise RuntimeError("controller refresh gap exceeded the finite hold")
            hold()
            refreshed = monotonic()
            held = True
            sleep(.03)
            current = observe()
            if (current["clock_identity"] != first["clock_identity"]
                    or current["bindings"] != first["bindings"] or current["slot"] != slot):
                raise RuntimeError("clock, weapon binding or active slot changed during dose")
            if current["tick"] < previous["tick"] or current["loaded"] > previous["loaded"]:
                raise RuntimeError("native tick reset or magazine refill during dose")
            used = first["loaded"] - current["loaded"]
            elapsed = current["tick"] - first["tick"]
            record(dict(status="dose_sample", slot=slot, rounds=used, ticks=elapsed))
            previous = current
            if (rounds is not None and used >= rounds) or (ticks is not None and elapsed >= ticks):
                break
        if elapsed <= 0 or used <= 0:
            raise RuntimeError("positive native elapsed and actual ordinary ammo dose required")
        if rounds is not None and not rounds <= used <= rounds + 1:
            raise RuntimeError("heavy dose overshot by more than one round")
        if ticks is not None and not ticks <= elapsed <= ticks + 6:
            raise RuntimeError("primary dose overshot by more than six native ticks")
        wall = current["clock_time"] - first["clock_time"]
        if not math.isfinite(wall) or wall <= 0:
            raise RuntimeError("advancing measured fire wall time required")
        return dict(slot=slot, rounds=used, ticks=elapsed, wall_seconds=wall,
                    pacing_hz=elapsed / wall, clock_identity=first["clock_identity"],
                    first_tick=first["tick"], last_tick=current["tick"])
    finally:
        if held:
            clear()


def comparable(reference, candidate):
    for name in ("heavy", "primary"):
        a, b = reference[name], candidate[name]
        if a["clock_identity"] != b["clock_identity"]:
            raise RuntimeError("comparison native clock changed")
        if abs(a["rounds"] - b["rounds"]) > 1:
            raise RuntimeError("comparison ammo dose differs by more than one round")
        for key in ("ticks", "pacing_hz"):
            if not a[key] > 0 or not .9 <= b[key] / a[key] <= 1.1:
                raise RuntimeError("comparison native elapsed or pacing differs by more than 10%")
