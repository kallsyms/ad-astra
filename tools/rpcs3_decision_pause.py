"""Bounded emulator pauses while a controller model decides its next input.

Periodically resume briefly so the live network session can exchange traffic.
This is opt-in test assistance, not a stability dwell or unmodified real-time
play. Every pause/resume is recorded separately from controller inputs.
"""
from contextlib import contextmanager
import json
import threading
import time


@contextmanager
def thinking_pause(remote, path, enabled=False, pause_seconds=7, pump_seconds=0.4):
    if not enabled:
        yield
        return
    stop = threading.Event()
    errors = []
    with path.open("a", buffering=1) as log:
        def transition(command):
            started = time.time()
            result = remote.ctl(command)
            log.write(json.dumps(dict(command=command, started_at=started,
                                      ended_at=time.time(), receipt=json.loads(result.stdout))) + "\n")

        def pump():
            try:
                while not stop.wait(pause_seconds):
                    transition("resume")
                    if stop.wait(pump_seconds):
                        return
                    transition("pause")
            except BaseException as exc:
                errors.append(exc)
                stop.set()

        # The caller checks running gameplay immediately before this context.
        # Control commands are idempotent and independently verify PINE state.
        worker = None
        try:
            transition("pause")
            worker = threading.Thread(target=pump, name="rpcs3-decision-pause", daemon=True)
            worker.start()
            yield
        finally:
            stop.set()
            if worker is not None:
                worker.join()  # Remote calls have their own finite timeout.
            transition("resume")
        if errors:
            raise RuntimeError("emulator pause watchdog failed") from errors[0]
