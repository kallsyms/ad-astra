"""Conservative tick-rate bounds from the actual PINE read intervals."""
import math


def qualified_clock_window(first, second):
    a, b = first["native_clock"], second["native_clock"]
    for key in ("pointer", "hz", "seconds_per_tick_word"):
        if a[key] != b[key]:
            raise RuntimeError("native clock lifetime or conversion changed")
    start_a, end_a = a["read_interval_unix"]
    start_b, end_b = b["read_interval_unix"]
    values = (start_a, end_a, start_b, end_b)
    if (not all(math.isfinite(value) for value in values)
            or not start_a <= end_a < start_b <= end_b):
        raise RuntimeError("ordered nonoverlapping native tick reads required")
    ticks = b["tick"] - a["tick"]
    if ticks <= 0:
        raise RuntimeError("advancing native tick required")
    lower = ticks / (end_b - start_a)
    upper = ticks / (start_b - end_a)
    # Simulation speed is measured, not a Toggle semantic threshold. A fresh
    # Shield-zero control and matched native dose qualify the comparison.
    if upper / lower > 1.05:
        raise RuntimeError("native tick read intervals leave more than 5% rate uncertainty")
    midpoint = ticks / ((start_b + end_b - start_a - end_a) / 2)
    return dict(ticks=ticks, lower_hz=lower, upper_hz=upper, midpoint_hz=midpoint,
                first_read=[start_a, end_a], second_read=[start_b, end_b])
