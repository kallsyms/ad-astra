#!/usr/bin/env python3
"""One client-local native Actor-membership block; never start/stop RPCS3.

The owner prearms normal travel/activity, the shared private probe mount and
all existing evidence directories before exposing the player. This script
does not drive the controller, repair game state, or infer a visual effect.
"""
import argparse
import fcntl
import json
from pathlib import Path
import time

import observe118
import sequence118


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--config', required=True, type=Path)
    parser.add_argument('--output-dir', required=True, type=Path)
    args = parser.parse_args(argv)
    output = args.output_dir
    summary_path = output.with_name(output.name + '-summary.json')
    if summary_path.exists() or summary_path.is_symlink() or not summary_path.parent.is_dir():
        raise RuntimeError('independent exclusive summary path required before work')
    report = dict(start=time.time(), completed=False, observations=[], requests=[],
                  cleanup=dict(required=False, restored=False), scope='native target membership only')
    try:
        sequence118.require(output.is_dir() and not output.is_symlink() and not any(output.iterdir()),
                            'precreated empty owned output directory required')
        config = json.loads(args.config.read_text())
        sequence118.require(Path(config['native_dir']) == output,
                            'request and original native evidence directories must agree')
        # Before any file publication, exercise the exact fresh opaque-ID argv.
        observe118.argv(config, 'actor', output / 'argv-check-only.json')
        from read_recipient117 import main as read_native
        import request118
        deadline = time.monotonic() + 90
        with (Path(config['probe_dir']) / 'window.lock').open('a') as lock:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)

            def within_deadline():
                sequence118.require(time.monotonic() < deadline, 'absolute block deadline expired')

            def observe(label, state):
                stop = min(deadline, time.monotonic() + 3)
                for attempt in range(8):
                    within_deadline()
                    path = output / (label + '-attempt' + str(attempt) + '.json')
                    read_native(observe118.argv(config, state, path))
                    value = json.loads(path.read_text())
                    stamp = path.stat().st_mtime
                    report['observations'].append(dict(label=label, original=str(path),
                                                       qualified=value.get('qualified'), file_mtime=stamp))
                    try:
                        sequence118.check_native(value, state, stamp)
                    except RuntimeError as error:
                        # Only already-understood read-only dispatch/list races
                        # may settle. Foreign identity/type/source failures stop.
                        text = value.get('refusal', str(error))
                        retryable = text in (
                            'Council authority dispatch is pending',
                            'source or recipient changed during observation',
                            'source, allocation or linked recipient changed on recheck',
                            'actual holder recipient membership has not reached the requested state')
                        if not retryable or time.monotonic() >= stop or attempt == 7:
                            raise
                        time.sleep(min(0.10, max(0, stop - time.monotonic())))
                        continue
                    # Retain an exclusive byte-identical original alias for the
                    # sender; do not rewrite its time or original mtime.
                    alias = output / (label + '.json')
                    alias.hardlink_to(path)
                    return value, stamp
                raise RuntimeError('bounded read-only settle did not qualify')

            def request(label, action, field='', value=None):
                within_deadline()
                report['requests'].append(dict(label=label, action=action, field=field, value=value))
                return request118.send(label, config)

            def retain(label, sample):
                report.setdefault('applied', []).append(dict(label=label,
                    actor_entity=sample['native']['actor']['entity'],
                    recipients=sample['native']['recipients']))

            def cleanup(value):
                report['cleanup'] = value

            # Initial inspect is read-only and fixes the whole server context.
            request118.send('inspect', config)
            report['result'] = sequence118.execute(request, observe, retain, cleanup)
            report['completed'] = True
    except BaseException as error:
        report['refusal'] = repr(error)
    finally:
        report['end'] = time.time()
        with summary_path.open('x') as stream:
            json.dump(report, stream, indent=2)
            stream.write('\n')
    print(json.dumps(dict(completed=report['completed'], summary=str(summary_path))))
    return 0 if report['completed'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
