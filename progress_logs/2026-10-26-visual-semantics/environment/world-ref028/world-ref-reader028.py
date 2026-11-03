#!/usr/bin/env python3
"""Reuse the qualified026 reader for two exact owned, eligible WorldRefs."""
import copy
import importlib.util
from pathlib import Path
import struct

BUNDLE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('world_reader023_for_ref028', BUNDLE / 'world-clock-reader023.py')
base = importlib.util.module_from_spec(spec)
spec.loader.exec_module(base)


def world_snapshot(client, world_id, expected_period):
    discovery = base.world_candidates(client, int(world_id, 16))
    candidate = discovery['candidate']
    code = [0xA0630128, 0x546306B4, 0x7C630034, 0x5463DFFE, 0x68630001, 0x4E800020]
    base.require(candidate['predicate_ea'] == 0x00272C1C and candidate['predicate_first_16_words'][:6] == code,
                 'other world predicate is not the qualified native leaf')
    predicate_address = candidate['predicate_object'] + 0x128
    predicate_word = client.read('read16', predicate_address)
    base.require(predicate_word & 0x20 != 0, 'other world is not eligible for native WorldRef resolution')
    resource = base.resource_for_index(client, candidate['index'], base.load_summary().resolve)
    recipient = resource['candidate_recipient']
    unknown, word = client.read_many([('read8', recipient + 0x10), ('read32', recipient + 0x14)])
    period = struct.unpack('>f', word.to_bytes(4, 'big'))[0]
    allowed = expected_period if isinstance(expected_period, (tuple, list)) else (expected_period,)
    base.require(unknown == 1 and period in allowed, 'owned world native S02 differs from the prepared period')
    base.require(base.world_candidates(client, int(world_id, 16)) == discovery and
                 base.resource_for_index(client, candidate['index'], base.load_summary().resolve) == resource and
                 client.read('read16', predicate_address) == predicate_word and
                 client.read_many([('read8', recipient + 0x10), ('read32', recipient + 0x14)]) == [unknown, word],
                 'owned world registry/predicate/resource/period changed in the final bracket')
    return dict(discovery=discovery, resource=resource, native_world=recipient,
                native_unknown00=unknown, predicate_word=predicate_word)


def qualify_pair(client, alternate_world_id):
    partial = {}
    try:
        original, primary_binding = base.qualified_sample(client)
        partial['primary'] = original
        primary_id = original['world_id']
        base.require(alternate_world_id != primary_id and int(alternate_world_id, 16) != 0,
                     'two distinct source-qualified own WorldIDs required')
        alternate = world_snapshot(client, alternate_world_id, 100)
        partial['alternate'] = alternate
        base.require(alternate['discovery']['header'] == primary_binding['world_registry']['header'],
                     'world candidates do not share the same retained typed registry')
        # This is an expected binding for a future acknowledged selector. No
        # observation claims that the unmodified F15 already names this world.
        alternate_binding = copy.deepcopy(primary_binding)
        alternate_binding.update(world_id=alternate_world_id, world_registry=alternate['discovery'],
                                 generic_resource=alternate['resource'], native_world=alternate['native_world'],
                                 native_unknown00=alternate['native_unknown00'])
        final, _ = base.qualified_sample(client, primary_binding)
        base.require(final['world_id'] == primary_id and final['interval_milliseconds'] == 100,
                     'primary owner/binding changed during pair qualification')
        return dict(primary_id=primary_id, alternate_id=alternate_world_id,
                    primary_binding=primary_binding, alternate_binding=alternate_binding,
                    alternate_world=alternate)
    except Exception as error:
        if hasattr(error, 'partial'):
            partial['nested_refusal'] = error.partial
        raise base.ObservationRefused(str(error), partial) from error


def observe(client, pair, primary_period):
    partial = {}
    try:
        world = f"{client.read('read64', pair['primary_binding']['ticks_address'] + 8):016x}"
        partial['world_id'] = world
        base.require(world in (pair['primary_id'], pair['alternate_id']), 'F15 adopted a foreign or absent world reference')
        binding = pair['primary_binding'] if world == pair['primary_id'] else pair['alternate_binding']
        sample, _ = base.qualified_sample(client, binding)
        partial['selected'] = sample
        expected = primary_period if world == pair['primary_id'] else 100
        allowed = expected if isinstance(expected, (tuple, list)) else (expected,)
        base.require(sample['interval_milliseconds'] in allowed, 'selected world period differs from prepared authority')
        primary = world_snapshot(client, pair['primary_id'], primary_period)
        alternate = world_snapshot(client, pair['alternate_id'], 100)
        base.require(primary['discovery'] == pair['primary_binding']['world_registry'] and
                     primary['resource'] == pair['primary_binding']['generic_resource'] and
                     alternate == pair['alternate_world'], 'one of the two qualified world lifetimes changed')
        base.require(client.read('read64', binding['ticks_address'] + 8) == int(world, 16),
                     'F15 selector changed after the two-world checks')
        sample['two_owned_worlds_held'] = True
        return sample
    except Exception as error:
        if hasattr(error, "partial"):
            partial["nested_refusal"] = error.partial
        raise base.ObservationRefused(str(error), partial) from error
