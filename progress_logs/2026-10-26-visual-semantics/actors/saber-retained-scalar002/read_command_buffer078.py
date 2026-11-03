"""Read the source-derived SABER argument buffer and dispatch mask, without calls.

0020f858/00155d90 select a registered provider by the definition's key.
001d8e5c tests its two mask bits. 001de520 locates the incoming authority.
The exact actor/controller/lifetime checks remain the caller's guard function.
"""
import time

from read_scalar002 import IncoherentRead, stable_actor

ABSENT = 0xFFFFFFFF
AUTHORITY_BYTES = 0x908
NAME = 0xED8750E2


def pointer(value, size, upper=0x70000000):
    if value % 4 or not 0x10000 <= value <= upper - size:
        raise RuntimeError("dispatch typed pointer outside its bounded address space")
    return value


def words(client, address, count):
    pointer(address, count * 4)
    values = client.read_many([("read32", address + index * 4) for index in range(count)])
    if len(values) != count:
        raise RuntimeError("incomplete dispatch typed read")
    return values


class CommandBufferReader:
    def __init__(self, client, resolve, guard, registry_binding, expected=None):
        self.client, self.resolve, self.guard = client, resolve, guard
        self.registry_binding = registry_binding
        self.expected = expected
        self.diagnostic = {}

    def targets(self, actor):
        client, saved = self.client, self.registry_binding
        index = client.read("read16", 0x01A1DEC0)
        header = words(client, 0x01917100, 3)
        if index != saved["index"] or header != saved["header"]:
            raise RuntimeError("dispatch activity registry changed")
        location = pointer(0x01917100 + header[0] + index * header[2] + 0x30, 4)
        registry = pointer(client.read("read32", location), 0x510)
        count = client.read("read32", registry + 4)
        if count != saved["count"] or not 0 < count <= 64:
            raise RuntimeError("dispatch registry key count changed")

        definition_handle, definition_offset, _ = actor["resource_prefix"]
        if not 0 <= definition_offset < 1 << 20:
            raise RuntimeError("dispatch definition offset exceeds the controller bound")
        # The definition is file-backed, unlike the following runtime heaps.
        # Keep the resolver's address bound for this exact reference only.
        definition = pointer(self.resolve(client, definition_handle) + definition_offset,
                             0x30, upper=0x80000000)
        reference_key = client.read("read32", definition + 0x24)
        mask_index = client.read("read32", definition + 0x2C)
        self.diagnostic["definition_reference"] = dict(address=definition, key=reference_key,
                                                        mask_index=mask_index)
        if not 0 <= mask_index < 128:
            # 0020f954 has another fallback resolver. Its input contract is
            # outside this bounded direct-index observation; never guess it.
            raise RuntimeError("dispatch mask index needs the unqualified fallback")
        matches = []
        # Discover once before publication. Timed observations reread only
        # that exact captured row, with the current count and binding fences.
        if self.expected is None:
            indices = range(count)
        else:
            key_index = self.expected["provider_key_index"]
            if not 0 <= key_index < count:
                raise RuntimeError("captured provider row exceeds current registry")
            indices = (key_index,)
        for key_index in indices:
            key_row = words(client, registry + 8 + key_index * 20, 5)
            if key_row[2] == reference_key:
                matches.append((key_index, key_row[3]))
        if len(matches) != 1 or matches[0][1] == ABSENT:
            raise RuntimeError("definition provider key is missing or ambiguous")
        key_index, provider_handle = matches[0]
        self.diagnostic["provider"] = dict(key_index=key_index, handle=provider_handle)
        provider = pointer(self.resolve(client, provider_handle), 0x860)

        sensor = actor["sensor_address"]
        authority_size, relative = words(client, sensor + 0x24, 2)
        authority_index = client.read("read16", sensor + 0x2C)
        self.diagnostic["authority_location"] = dict(size=authority_size, relative=relative,
                                                      registry_index=authority_index)
        if authority_size != AUTHORITY_BYTES or not 0 < authority_index <= 1024:
            raise RuntimeError("incoming authority size or registry index changed")
        # 001de520 uses the namespace carried by this exact bound sensor.
        # It need not equal the selected namespace used by provider lookup.
        authority_location = pointer(0x01917100 + header[0] +
                                     authority_index * header[2] + 0x30, 4)
        authority_registry = pointer(client.read("read32", authority_location), 0x510)
        authority = pointer(authority_registry + relative, AUTHORITY_BYTES)
        logical = dict(definition_handle=definition_handle, definition_offset=definition_offset,
                       reference_key=reference_key, mask_index=mask_index, provider_key_index=key_index,
                       provider_handle=provider_handle, authority_size=authority_size,
                       authority_relative=relative, authority_registry_index=authority_index)
        if self.expected is not None and logical != self.expected:
            raise RuntimeError("dispatch logical binding changed")
        return dict(logical=logical, registry=registry, registry_location=location,
                    authority_registry=authority_registry,
                    authority_registry_location=authority_location,
                    definition=definition, provider=provider, authority=authority,
                    resource=pointer(actor["resource_address"], 0xA04), sensor=sensor)

    def values(self, targets, actor):
        client, authority = self.client, targets["authority"]
        generation = client.read("read32", authority)
        enum04 = client.read("read8", authority + 4)
        enum05 = client.read("read8", authority + 5)
        enabled = client.read("read8", authority + 6)
        route_marker = client.read("read32", authority + 0x2C)
        applied_marker = client.read("read32", targets["resource"] + 0xA00)
        if route_marker > 0x7FFFFFFF or applied_marker > 0x7FFFFFFF:
            raise RuntimeError("native route marker exceeds its31-bit schema")
        row = words(client, authority + 0x5C, 6)
        self.diagnostic["raw_incoming"] = dict(address=authority, generation=generation,
                                                 enum04=enum04, enum05=enum05,
                                                 enabled=enabled, count_name_vector=row)
        if generation != actor["generation"] or enabled != 1:
            raise RuntimeError("incoming authority does not own the enabled actor generation")
        if row[:2] != [1, NAME] or row[2] not in (0, 0x3F800000) or row[3:] != [0, 0, 0]:
            raise RuntimeError("incoming authority is not the exact held zero/one argument")
        bit_index = targets["logical"]["mask_index"]
        bit = 1 << (bit_index & 31)
        word_offset = (bit_index >> 5) * 4
        first = client.read("read32", targets["provider"] + 0x844 + word_offset)
        second = client.read("read32", targets["provider"] + 0x850 + word_offset)
        return dict(generation=generation, enum04=enum04, enum05=enum05, enabled=enabled,
                    route_update_marker=route_marker, applied_route_marker=applied_marker,
                    count=row[0], name=row[1], vector_words=row[2:],
                    mask_index=bit_index, mask_bit=bit,
                    mask844_word=first, mask850_word=second,
                    mask844_set=bool(first & bit), mask850_set=bool(second & bit),
                    dispatch_gate=bool(first & bit) and not bool(second & bit))

    @staticmethod
    def signature(value):
        # Other provider bits belong to other entries. Record their words,
        # but do not require unrelated background bits to stay unchanged.
        return {key: item for key, item in value.items()
                if key not in ("mask844_word", "mask850_word")}

    def read(self):
        started = time.time()
        self.diagnostic = {}
        before_actor = self.guard()
        before = self.targets(before_actor)
        first = self.values(before, before_actor)
        self.diagnostic["first_value"] = first
        after_actor = self.guard()
        if stable_actor(before_actor) != stable_actor(after_actor):
            raise RuntimeError("dispatch actor ownership changed")
        after = self.targets(after_actor)
        if before != after:
            raise IncoherentRead("dispatch storage moved within the read bracket")
        last = self.values(after, after_actor)
        self.diagnostic["last_value"] = last
        if self.signature(first) != self.signature(last):
            raise IncoherentRead("incoming argument or target mask changed within the read bracket")
        if self.expected is None:
            self.expected = before["logical"]
        return dict(read_start_unix=started, read_end_unix=time.time(),
                    logical=before["logical"], addresses={key: before[key] for key in
                        ("registry", "definition", "provider", "authority", "resource", "sensor",
                         "authority_registry", "authority_registry_location")},
                    value=first, final_mask_words=[last["mask844_word"], last["mask850_word"]])


def sample_with_dispatch(scalar_reader, dispatch_reader):
    before = dispatch_reader.read()
    sample = scalar_reader.read()
    after = dispatch_reader.read()
    if (before["logical"] != after["logical"] or
            CommandBufferReader.signature(before["value"]) !=
            CommandBufferReader.signature(after["value"])):
        error = IncoherentRead("incoming argument or target mask changed across the scalar read")
        error.dispatch_brackets = dict(before=before, after=after)
        raise error
    sample.update(incoming_before=before, incoming=after)
    return sample


def require_dispatch_baseline(sample):
    bracket = sample.get("incoming", {})
    incoming = bracket.get("value", {})
    if incoming.get("vector_words") != [0, 0, 0, 0] or incoming.get("dispatch_gate") is not True:
        raise RuntimeError("fresh incoming zero and true native dispatch gate required before mutation")
    marker = incoming.get("route_update_marker")
    if (not isinstance(marker, int) or not 0 < marker <= 0x7FFFFFFF or
            incoming.get("applied_route_marker") != marker):
        raise RuntimeError("fresh nonzero route marker must match the native applied cache")
    now = time.time()
    if any(not isinstance(end, (int, float)) or not 0 <= now - end <= .5
           for end in (sample.get("read_end_unix"), bracket.get("read_end_unix"))):
        raise RuntimeError("incoming zero or native dispatch gate observation is stale")
