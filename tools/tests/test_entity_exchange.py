import copy
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_bubble_roundtrip import verify_entity_exchange


def current(index, ordinal=0):
    return dict(kind=0x15, client=True, selector=0,
                authority=dict(current=dict(index=index, ordinal=ordinal)))


def message(kind, mask, *, source=None, epoch=None):
    event = dict(kind=kind, client=kind in (0x19, 0x20, 0x1A),
                 entity_mask=f"{mask:x}", mask_kind=5)
    if event["client"]:
        event["selector"] = 0
    if source is not None:
        event["source_slot"] = source
    if epoch is not None:
        event["epoch"] = epoch
    return event


class EntityExchangeTests(unittest.TestCase):
    def sequence(self, first=1, coalesced=False):
        events = [current(24), message(0x20, 1, source=3)]
        if coalesced:
            events += [message(0x19, 2, source=3), message(0x17, 3, epoch=first)]
        else:
            events += [message(0x17, 1, epoch=first),
                       message(0x19, 2, source=3), message(0x17, 2, epoch=first)]
        events += [current(16), message(0x1A, 3), message(0x18, 3, epoch=(first+1) % 256),
                   message(0x20, 4, source=2), message(0x17, 4, epoch=(first+2) % 256),
                   message(0x1A, 4), message(0x18, 4, epoch=(first+3) % 256)]
        return events

    def test_fragmented_coalesced_and_wrapped_epochs(self):
        for first in (1, 254, 255):
            for coalesced in (False, True):
                with self.subTest(first=first, coalesced=coalesced):
                    self.assertTrue(verify_entity_exchange(self.sequence(first, coalesced)))

    def test_duplicate_request_needs_no_new_claim(self):
        events = self.sequence()
        events.insert(3, message(0x20, 1, source=3))
        self.assertTrue(verify_entity_exchange(events))
        events.insert(4, message(0x17, 1, epoch=1))
        self.assertFalse(verify_entity_exchange(events))

    def test_late_fragment_uses_epoch_after_purge(self):
        events = self.sequence()
        events[3:5] = [current(16), message(0x1A, 1), message(0x18, 1, epoch=2),
                       message(0x19, 2, source=3), message(0x17, 2, epoch=2)]
        for event in events[8:]:
            if "epoch" in event:
                event["epoch"] += 1
        self.assertTrue(verify_entity_exchange(events))
        events[7]["epoch"] = 1
        self.assertFalse(verify_entity_exchange(events))

    def test_epoch_mask_source_and_selector_failures(self):
        for field, value, index in [("epoch", 0, 4), ("epoch", 3, 4),
                                    ("entity_mask", "8", 4), ("source_slot", 2, 3),
                                    ("selector", 1, 3), ("mask_kind", 4, 7)]:
            events = self.sequence()
            events[index][field] = value
            with self.subTest(field=field, value=value):
                self.assertFalse(verify_entity_exchange(events))

    def test_same_map_reentry_resets_claimed_bits_but_slice_change_does_not(self):
        events = self.sequence()
        events += [current(24), message(0x20, 1, source=3), message(0x17, 1, epoch=5)]
        self.assertTrue(verify_entity_exchange(events))
        for clear in (current(24, -1), current(-1)):
            trial = copy.deepcopy(events)
            trial += [clear, current(24), message(0x20, 1, source=3), message(0x17, 1, epoch=6)]
            self.assertTrue(verify_entity_exchange(trial))
        events += [current(25), message(0x20, 1, source=3), message(0x17, 1, epoch=6)]
        self.assertFalse(verify_entity_exchange(events))

    def test_overlapping_pending_sources_are_ambiguous(self):
        events = self.sequence()
        # Establish both source lifetimes, then leave the same new bit pending
        # in each. An S17 contains no source tag, so attribution is unproven.
        events += [current(24), message(0x20, 8, source=3), current(16),
                   message(0x20, 8, source=2), message(0x17, 8, epoch=5)]
        self.assertFalse(verify_entity_exchange(events))

    def scoped(self, events, admission=10):
        return [{**event, "admission_frame": admission, "admission_token": "owned"} for event in events]

    def test_same_admission_context_seeds_initial_selector_and_slot(self):
        events = self.scoped(self.sequence())
        self.assertFalse(verify_entity_exchange(events[1:]))
        self.assertTrue(verify_entity_exchange(events[1:], context=events[:1]))

    def test_context_claims_and_purges_do_not_count_as_new_observations(self):
        events = self.scoped(self.sequence())
        self.assertFalse(verify_entity_exchange(events[5:], context=events[:5]))
        self.assertFalse(verify_entity_exchange([events[-1]], context=events[:-1]))

    def test_foreign_admission_cannot_supply_context(self):
        events = self.scoped(self.sequence())
        for change in ({"admission_frame": 9}, {"admission_token": "foreign"}):
            context = [{**events[0], **change}]
            with self.subTest(change=change):
                self.assertFalse(verify_entity_exchange(events[1:], context=context))

    def test_context_preserves_epoch_and_departure_failures(self):
        events = self.scoped(self.sequence())
        events[4]["epoch"] = 0
        self.assertFalse(verify_entity_exchange(events[4:], context=events[:4]))
        events = self.scoped(self.sequence())
        departed = self.scoped([dict(kind=0x0E, client=True)])
        self.assertFalse(verify_entity_exchange(events[1:], context=events[:1] + departed))


if __name__ == "__main__":
    unittest.main()
