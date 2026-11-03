#!/usr/bin/env python3
"""Exact existing Moon reader with an explicit ordinary-empty predicate."""
import argparse
import json
import time
from pathlib import Path


def require_outside(reader, observation):
    native = observation['native']
    late = reader.capture_native_words(observation['coherence']['late_words'],
                                       native['configured_fixed'], observation['ticks_per_second'])
    for value in (native, late):
        if (value['raw_contact_mask'] != 0 or value['effective_contact_mask'] != 0
                or value['rate_selector'] != 0 or value['hold_reset'] != 0):
            raise RuntimeError('actual capture is not outside at empty rate0')
    if native['remaining_fixed'] != late['remaining_fixed']:
        raise RuntimeError('capture progressed across the zero-rate observation')


def main():
    # This is the unchanged qualified actor reader, staged privately beside us.
    import P09_count_capture_fullrange001 as reader
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ('qualification', 'binding', 'held-baseline', 'output'):
        parser.add_argument('--' + name, type=Path, required=True)
    parser.add_argument('--released-only', action='store_true', help='Read-only ordinary Ghost acknowledgement; no empty-contact assertion')
    args = parser.parse_args()
    if args.output.exists() or args.output.with_suffix('.refusal.json').exists():
        raise RuntimeError('preserve previous observation')
    qualification = json.loads(args.qualification.read_text())
    held = json.loads(args.held_baseline.read_text())
    entry = json.loads(args.binding.read_text())['entry']
    identity = tuple(qualification['process'])
    client = reader.PineClient(28012)
    observation = None
    admitted = False
    failure = None
    tail = None
    setup_pending = False
    try:
        if reader.process_identity() != identity or client.query_string('uuid') != reader.UUID:
            raise RuntimeError('owned process/executable changed')
        reader.verify_peer(28012, identity[0])
        admitted = True
        player, guardian = reader.player_snapshot(client, qualification['guardian'])
        director = client.read('read32', 0x01ABC8AC)
        if client.read('read32', director + 0x90) != 8:
            raise RuntimeError('not owned Moon Current8')
        for attempt in range(3):
            try:
                observation = reader.read_capture(
                    client, entry, held['component_handle'], int(held['target']['entity_handle'], 16),
                    held['target']['sensed_generation'], held['native']['configured_fixed'],
                    expected_reset=None if args.released_only else qualification['defense_reset_revision'],
                    expected_held=None if args.released_only else False, require_contact=args.released_only)
                break
            except (reader.CaptureObservationUnready, reader.CaptureReadRace) as error:
                # Preserve the discarded native sample before any revalidator
                # can itself reject/throw. No read failure authorizes input.
                with args.output.with_suffix('.discarded.jsonl').open('a') as stream:
                    stream.write(json.dumps(dict(stage='discarded-before-revalidation',attempt=attempt,
                        error=repr(error),sample=error.sample))+chr(10))
                after, owner = reader.player_snapshot(client, qualification['guardian'])
                retry_current = client.read('read32', client.read('read32', 0x01ABC8AC) + 0x90)
                retry_process = reader.process_identity()
                with args.output.with_suffix('.discarded.jsonl').open('a') as stream:
                    stream.write(json.dumps(dict(attempt=attempt,error=repr(error),sample=error.sample,
                        player=after,guardian=owner,current=retry_current,process=retry_process))+chr(10))
                if owner != guardian or retry_current != 8 or retry_process != identity or after.get('uuid') != reader.UUID:
                    raise
                if attempt == 2:
                    if not args.released_only:
                        raise
                    observation=error.sample
                    observation['ready']=False
                    setup_pending=True
                    break
                reader.verify_peer(28012, identity[0])
                time.sleep(.05)
        if args.released_only:
            if setup_pending:
                observation['ordinary_release_applied']=False
                observation['read_only_pending']=True
            else:
                applied=(observation['native']['reset_revision'],bool(observation['native']['hold_reset']))
                released=qualification['defense_reset_revision']
                if applied not in {(released-1,True),(released,False)}:
                    raise RuntimeError('ordinary Ghost returned an unrelated latch')
                observation['ordinary_release_applied']=applied==(released,False)
        else:
            require_outside(reader, observation)
        observation.update(process=list(identity), guardian=guardian, player=player,
                           actual_outside_zero_rate=not args.released_only,
                           limit='Capture pauses through ordinary empty contact; real event deadline continues. No writes or inferred UI polling.')
    except BaseException as error:
        failure = error
    finally:
        if admitted:
            try:
                after_player, after_guardian = reader.player_snapshot(client, qualification['guardian'])
                after_director = client.read('read32', 0x01ABC8AC)
                current = client.read('read32', after_director + 0x90)
                process = reader.process_identity()
                tail = dict(player=after_player, guardian=after_guardian, director=after_director,
                            current=current, process=process)
                if (after_player.get('uuid') != reader.UUID or after_guardian != qualification['guardian'] or current != 8
                        or process != identity or ('director' in locals() and after_director != director)):
                    raise RuntimeError('owned player/scene changed during empty observation')
                reader.verify_peer(28012, identity[0])
            except BaseException as error:
                tail = dict(observed=tail, error=repr(error))
                if failure is None:
                    failure = error
    if failure is not None:
        with args.output.with_suffix('.refusal.json').open('x') as stream:
            json.dump(dict(error=repr(failure), observation=observation, tail=tail,
                           reader_sample=getattr(failure, 'sample', None)), stream, indent=2)
            stream.write('\n')
        raise failure
    observation['tail'] = tail
    with args.output.open('x') as stream:
        json.dump(observation, stream, indent=2)
        stream.write('\n')
    print(json.dumps(dict(output=str(args.output),actual_outside_zero_rate=not args.released_only,ordinary_release_applied=observation.get('ordinary_release_applied'))))


if __name__ == '__main__':
    main()
