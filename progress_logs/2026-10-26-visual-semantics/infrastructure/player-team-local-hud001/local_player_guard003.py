"""Read only the selected local player datum and its exact received F12 alias."""

POOL = 0x01A1D720
POOL_FIELDS = (0, 8, 12, 16, 24, 28, 32, 48)


def pointer(value, size=4):
    if value & 3 or not 0x10000 <= value < 0xC0000000 or value + size >= 0xC0000000:
        raise RuntimeError("local player binding has an invalid pointer extent")
    return value


def local_player_binding(client, player, metadata, character):
    """Reproduce the qualified selector and00136a3c datum construction; never call it."""
    singleton, inputs = client.read_many([("read32", 0x01897C44), ("read32", 0x01B294F0)])
    if singleton != 0x01AB9D7C or client.read("read32", singleton) != 0x013E7CF0:
        raise RuntimeError("local player selector implementation differs")
    if client.read("read32", 0x013E7CF0 + 0x98) != 0x01853EC8 or client.read("read32", 0x01853EC8) != 0x002FBA10:
        raise RuntimeError("local player selector callback differs")
    pointer(inputs, 0xD0)
    selected = client.read("read32", inputs + 0xCC)
    if selected == 0xFFFFFFFF or selected & 0xFFFF:
        raise RuntimeError("native selected local player is not ordinal0")
    pool_addresses = [POOL + offset for offset in POOL_FIELDS]
    words = client.read_many([("read32", address) for address in pool_addresses])
    manager, players, stride, capacity, generation_offset, generation_stride, generation_mask, flags = words
    if stride != 0x1B0 or not 1 <= capacity <= 20:
        raise RuntimeError("local player datum pool shape differs")
    pointer(players, capacity * stride)
    pointer(manager, 12)
    bitmap_owner = pointer(client.read("read32", manager + 8), 12)
    bitmap = pointer(client.read("read32", bitmap_owner + 8))
    bitmap_word = client.read("read32", bitmap)
    if not bitmap_word & 1:
        raise RuntimeError("selected native player ordinal0 is inactive")
    if metadata["index"] != 0 or metadata["row_address"] != players:
        raise RuntimeError("resolved metadata is not the actual selected local player")

    #00136a3c uses the native datum-pool generation word and flags. A slot
    # number alone cannot qualify the full handle stored at F12+130.
    generation_address = pointer((players + generation_offset) & 0xFFFFFFFF)
    generation_word = client.read("read32", generation_address)
    generation = generation_word & generation_mask
    if flags & 0x40000000:
        expected_handle = 0x80000000 | ((generation << 27) & 0x38000000) | ((flags << 13) & 0x07FFE000)
    else:
        expected_handle = ((generation << 23) & 0x7F800000) | ((flags << 13) & 0x007FE000)
    expected_handle &= 0xFFFFFFFF

    resource = pointer(player["resource_address"], 0x27C)
    handle = player["resource_handle"]
    checks = [("read64", players + 0x18), ("read32", players + 0x50),
              ("read32", players + 0x54), ("read32", resource + 0x130),
              ("read32", resource + 0x13C), ("read32", resource + 0x140),
              ("read64", resource + 0x180)]
    observed = client.read_many(checks)
    expected = [int(character, 16), handle, metadata["guardian"], expected_handle,
                handle, 0x180, int(character, 16)]
    if observed != expected:
        raise RuntimeError("selected native player handle, ownership or self-provider changed")
    if int(metadata["source_handle"], 16) != handle or int(metadata["nested_handle"], 16) != handle or metadata["nested_offset"] != 0x180:
        raise RuntimeError("metadata resolver does not use the owned F12 provider")
    authority_address = resource + 0x144 + 0x45
    getter_address = metadata["resolved_source"] + 9
    if authority_address != getter_address:
        raise RuntimeError("local Team getter and received authority do not alias")

    # The enclosing P17 reader repeats this whole binding after the complete
    # cache/model observation. Also bracket this individual read itself.
    if client.read_many([("read32", address) for address in pool_addresses]) != words or client.read_many(checks) != observed:
        raise RuntimeError("local player datum allocation changed during qualification")
    if client.read_many([("read32", 0x01897C44), ("read32", 0x01B294F0),
                         ("read32", inputs + 0xCC), ("read32", manager + 8),
                         ("read32", bitmap_owner + 8), ("read32", bitmap),
                         ("read32", generation_address)]) != [singleton, inputs, selected, bitmap_owner, bitmap, bitmap_word, generation_word]:
        raise RuntimeError("local selection, active mask or generation changed during qualification")
    return dict(singleton=singleton, inputs=inputs, selected_input=selected,
                pool_fields=list(POOL_FIELDS), pool_words=words, manager=manager,
                bitmap_owner=bitmap_owner, bitmap=bitmap, bitmap_word=bitmap_word,
                generation_address=generation_address, generation_word=generation_word,
                generation_stride=generation_stride, full_player_handle=expected_handle,
                player_resource_handle=handle, player_resource=resource,
                exact_binding=observed, authority_Team_address=authority_address,
                getter_Team_address=getter_address)
