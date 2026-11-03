"""Private content-root bracket; flags and backing addresses are observations.

This retains the generic target reader's initial guards. Only a fully rejected
final coherence bracket can become CoherenceRace. No mixed sample is returned.
"""

from rpcs3_mission_target import STRIDE, UNIT_FLAGS, resolve_unit_resource


class CoherenceRace(RuntimeError):
    """Discard this complete read under the existing finite sampler budget."""


class ContentIdentityError(RuntimeError):
    """The exact owner, resource handle or definition did not qualify."""


def refused(error_type, message, diagnostic):
    error = error_type(message)
    error.diagnostic = diagnostic
    return error


def require_initial(owner, before, diagnostic):
    flags, actual_owner, _ = before
    if actual_owner != owner:
        raise refused(ContentIdentityError, "target full entity owner changed", diagnostic)
    if flags not in UNIT_FLAGS:
        raise refused(ContentIdentityError, "target initial flags unsupported", diagnostic)


def require_final(owner, definition, before, after, header, resolved, diagnostic):
    """Never classify an owner/handle/type failure as an ordinary race."""
    if header != [definition, owner]:
        raise refused(ContentIdentityError, "target definition or resource owner changed", diagnostic)
    if after[1] != owner:
        raise refused(ContentIdentityError, "target final full entity owner changed", diagnostic)
    if after[2] != before[2]:
        raise refused(ContentIdentityError, "target full content handle changed", diagnostic)
    if after[0] not in UNIT_FLAGS:
        raise refused(ContentIdentityError, "target final flags unsupported", diagnostic)
    if after[0] != before[0] or resolved[0] != resolved[1]:
        raise refused(CoherenceRace, "target final entity/resource coherence bracket changed", diagnostic)


def current_content(client, owner, definition, expected_entity):
    diagnostic = dict(owner=owner, definition=definition, expected_entity=expected_entity,
                      entity_before=None, entity_after=None, header_pair=None,
                      resolved_before=None, resolved_after=None)
    address = None

    def tuple_read():
        return client.read_many([("read32", address + offset) for offset in (4, 12, 0x3C)])

    try:
        table, stride = client.read_many([("read32", value)
                                         for value in (0x01A1D9E8, 0x01A1D9EC)])
        diagnostic["entity_table"] = [table, stride]
        if stride != STRIDE or not 0x60000000 <= table <= 0x68000000 - STRIDE * 8192:
            raise refused(ContentIdentityError, "unexpected entity table", diagnostic)
        if not isinstance(owner, int) or not 0 < owner < 0xFFFFFFFF:
            raise refused(ContentIdentityError, "invalid target owner", diagnostic)
        address = table + (owner & 8191) * stride
        diagnostic["entity_address"] = address
        if address != expected_entity:
            raise refused(ContentIdentityError, "selected member belongs to another entity", diagnostic)
        before = diagnostic["entity_before"] = tuple_read()
        require_initial(owner, before, diagnostic)
        unit = diagnostic["resolved_before"] = resolve_unit_resource(client, before[2])
        header = diagnostic["header_pair"] = client.read_many([
            ("read32", unit + 4), ("read32", unit + 0x3C)])
        after = diagnostic["entity_after"] = tuple_read()
        final_unit = diagnostic["resolved_after"] = resolve_unit_resource(client, before[2])
        require_final(owner, definition, before, after, header, [unit, final_unit], diagnostic)
        return dict(owner=owner, entity=address, unit=unit,
                    unit_handle=before[2], definition=definition)
    except Exception as error:
        # Preserve exact failed words without changing the original exception
        # type. A diagnostic reread cannot authorize this failed observation.
        if address is not None and diagnostic["entity_after"] is None:
            try:
                diagnostic["entity_after"] = tuple_read()
            except Exception as diagnostic_error:
                diagnostic["after_read_error"] = str(diagnostic_error)
        error.diagnostic = diagnostic
        raise


def require_same_content(before, after):
    diagnostic = dict(content_before=before, content_after=after)
    identity = ("owner", "entity", "unit_handle", "definition")
    if any(before[key] != after[key] for key in identity):
        raise refused(ContentIdentityError, "member content identity changed during observation", diagnostic)
    if before["unit"] != after["unit"]:
        raise refused(CoherenceRace, "member content backing changed during observation", diagnostic)
