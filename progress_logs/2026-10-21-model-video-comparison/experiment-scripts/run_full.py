"""Sequential chunk continuity per model/video, with independent lanes in parallel."""
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path
import argparse
import fcntl
import gzip
import json
import shutil
import time
import run_trials as trials


def archive_attempt(tag):
    logs = trials.ROOT/'runs'/tag
    attempt = 1
    while (logs/f'attempt-{attempt:02d}').exists():
        attempt += 1
    destination = logs/f'attempt-{attempt:02d}'
    destination.mkdir()
    for path in list(logs.iterdir()):
        if path != destination and not path.name.startswith('attempt-'):
            shutil.move(str(path), destination/path.name)
    workspace = trials.WORK/'jobs'/tag
    if workspace.exists():
        shutil.move(str(workspace), destination/'workspace')
    return destination


def explicit_rate_limit(logs):
    path = logs/'events.jsonl.gz'
    if not path.exists():
        return False
    for line in gzip.open(path, 'rt'):
        try:
            message = json.loads(line)
        except json.JSONDecodeError:
            continue
        if message.get('type') == 'error' or message.get('is_error'):
            text = json.dumps(message).lower()
            if 'rate limit' in text or 'too many requests' in text or '429' in text:
                return True
    return False


def run_lane(model, mission):
    # Separate launchers can fill available capacity without duplicating a lane.
    lock_path = trials.ROOT/f'full-{model}-{mission}.lock'
    with lock_path.open('a') as lock:
        fcntl.flock(lock.fileno(), fcntl.LOCK_EX)
        return run_locked_lane(model, mission)


def run_locked_lane(model, mission):
    count = 15 if mission == 'guardian' else 12
    for chunk in range(count):
        tag = f'{model}-{mission}-{chunk:02d}-full-combined'
        logs = trials.ROOT/'runs'/tag
        for attempt in range(3):
            if shutil.disk_usage(trials.ROOT).free < 150*1024*1024:
                return {'model': model, 'mission': mission, 'blocked': 'local disk below 150 MiB', 'chunk': chunk}
            if (logs/'receipt.json').exists():
                receipt = json.loads((logs/'receipt.json').read_text())
                if receipt.get('valid'):
                    break
                if explicit_rate_limit(logs):
                    return {'model': model, 'mission': mission, 'blocked': 'explicit rate limit', 'chunk': chunk}
                archive_attempt(tag)
            _, receipt = trials.run_one(model, mission, chunk, 'full')
            if isinstance(receipt, str) or receipt.get('valid'):
                break
            if explicit_rate_limit(logs):
                return {'model': model, 'mission': mission, 'blocked': 'explicit rate limit', 'chunk': chunk}
            time.sleep(20)
        else:
            return {'model': model, 'mission': mission, 'blocked': 'three unsuccessful attempts', 'chunk': chunk}
    return {'model': model, 'mission': mission, 'complete_chunks': count}


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--models', nargs='+', default=list(trials.MODELS))
    parser.add_argument('--missions', nargs='+', default=['guardian', 'spire'])
    parser.add_argument('--workers', type=int, default=6)
    args = parser.parse_args()
    outcomes = []
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = [pool.submit(run_lane, model, mission) for model in args.models for mission in args.missions]
        for future in as_completed(futures):
            result = future.result()
            outcomes.append(result)
            print('LANE', json.dumps(result), flush=True)
            (trials.ROOT/('full-lane-status-'+'-'.join(args.models)+'.json')).write_text(json.dumps(outcomes, indent=2)+'\n')
