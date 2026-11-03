"""Read an already full-owned typed member without guessing from whole flags.

Native141538/1410bc make0x10 deferred per-component work. It is not a life
predicate or a prerequisite for the common entity-row layout. All consumed
resource links and typed headers must remain coherent; no writes occur here.
"""
from rpcs3_mission_target import STRIDE, resolve_unit_resource

ENTITY_WHOLE_WORK_MASK = 0x4


class CoherenceRace(RuntimeError):
    """Discard this complete read under the existing finite sampler budget."""


class ContentIdentityError(RuntimeError):
    """The exact owner, resource handle or definition did not qualify."""


def refused(error_type, message, diagnostic):
    error = error_type(message)
    error.diagnostic = diagnostic
    return error


class ContentLinks:
    """Journal only reads consumed by the existing content-resource resolver."""

    def __init__(self, client):
        self.client = client
        self.calls = []

    def read(self, operation, address):
        if operation != 'read32':
            raise ValueError('content resolver must stay read-only32')
        value = self.client.read(operation, address)
        self.calls.append(dict(operations=[[operation, address]], values=[value]))
        return value

    def read_many(self, operations):
        if any(operation != 'read32' for operation, _ in operations):
            raise ValueError('content resolver must stay read-only32')
        values = self.client.read_many(operations)
        if len(values) != len(operations):
            raise RuntimeError('incomplete content resource links')
        self.calls.append(dict(operations=[list(row) for row in operations], values=list(values)))
        return values

    def recheck(self):
        first, changed = {}, []
        for call in self.calls:
            for (_, address), value in zip(call['operations'], call['values']):
                if address in first and first[address] != value:
                    changed.append(dict(address=address, before=first[address], after=value))
                first.setdefault(address, value)
        addresses = sorted(first)
        actual = self.client.read_many([('read32', address) for address in addresses]) if addresses else []
        if len(actual) != len(addresses):
            raise RuntimeError('incomplete final content resource links')
        final = dict(zip(addresses, actual))
        changed += [dict(address=address, before=first[address], after=final[address])
                    for address in addresses if first[address] != final[address]]
        return first, final, changed


def require_initial(owner, before, diagnostic):
    flags, actual_owner, _ = before
    if actual_owner != owner:
        raise refused(ContentIdentityError, 'target full entity owner changed', diagnostic)
    if flags & ENTITY_WHOLE_WORK_MASK:
        raise refused(ContentIdentityError, 'native whole-entity work branch pending', diagnostic)


def require_final(owner, definition, before, after, headers, resolved, diagnostic):
    # These failures must never be hidden by a simultaneous coherence change.
    if any(header != [definition, owner] for header in headers):
        raise refused(ContentIdentityError, 'target definition or resource owner changed', diagnostic)
    if after[1] != owner:
        raise refused(ContentIdentityError, 'target final full entity owner changed', diagnostic)
    if after[2] != before[2]:
        raise refused(ContentIdentityError, 'target full content handle changed', diagnostic)
    if after[0] & ENTITY_WHOLE_WORK_MASK:
        raise refused(ContentIdentityError, 'native whole-entity work branch pending', diagnostic)
    if after[0] != before[0] or resolved[0] != resolved[1]:
        raise refused(CoherenceRace, 'target final entity/resource coherence bracket changed', diagnostic)


def current_content(client, owner, definition, expected_entity):
    diagnostic = dict(owner=owner, definition=definition, expected_entity=expected_entity,
                      entity_before=None, entity_after=None, header_pair=None, header_after=None,
                      resolved_before=None, resolved_after=None, link_reads=[])
    address = None
    links = ContentLinks(client)

    def tuple_read():
        return client.read_many([('read32', address + offset) for offset in (4, 12, 0x3C)])

    try:
        table, stride = client.read_many([('read32', value) for value in (0x01A1D9E8, 0x01A1D9EC)])
        diagnostic['entity_table'] = [table, stride]
        if stride != STRIDE or not 0x60000000 <= table <= 0x68000000 - STRIDE * 8192:
            raise refused(ContentIdentityError, 'unexpected entity table', diagnostic)
        if not isinstance(owner, int) or not 0 < owner < 0xFFFFFFFF:
            raise refused(ContentIdentityError, 'invalid target owner', diagnostic)
        address = table + (owner & 8191) * stride
        diagnostic['entity_address'] = address
        if address != expected_entity:
            raise refused(ContentIdentityError, 'selected member belongs to another entity', diagnostic)
        before = diagnostic['entity_before'] = tuple_read()
        require_initial(owner, before, diagnostic)
        unit = diagnostic['resolved_before'] = resolve_unit_resource(links, before[2])
        header = diagnostic['header_pair'] = client.read_many([('read32', unit + 4), ('read32', unit + 0x3C)])
        declared = tuple(definition) if isinstance(definition, (tuple, list)) else (definition,)
        if header[0] not in declared or header[1] != owner:
            raise refused(ContentIdentityError, 'target definition or resource owner changed', diagnostic)
        selected_definition = diagnostic['selected_definition'] = header[0]
        final_unit = diagnostic['resolved_after'] = resolve_unit_resource(links, before[2])
        link_first, link_final, changed = links.recheck()
        diagnostic.update(link_reads=links.calls, link_first=link_first, link_final=link_final, link_drift=changed)
        final_table = client.read_many([('read32', value) for value in (0x01A1D9E8, 0x01A1D9EC)])
        diagnostic['entity_table_after'] = final_table
        header_after = diagnostic['header_after'] = client.read_many([
            ('read32', final_unit + 4), ('read32', final_unit + 0x3C)])
        after = diagnostic['entity_after'] = tuple_read()
        require_final(owner, selected_definition, before, after, [header, header_after], [unit, final_unit], diagnostic)
        if final_table != [table, stride] or changed:
            raise refused(CoherenceRace, 'content backing links changed during observation', diagnostic)
        return dict(owner=owner, entity=address, unit=unit, unit_handle=before[2], definition=selected_definition,
                    entity_flags=before[0], entity_table=[table, stride], content_links=link_first,
                    content_link_reads=links.calls, content_bracket=diagnostic,
                    limit='Full-owned content identity only; stable runtime flags do not establish life or arbitrary component validity.')
    except Exception as error:
        diagnostic['link_reads'] = links.calls
        if address is not None and diagnostic['entity_after'] is None:
            try:
                diagnostic['entity_after'] = tuple_read()
            except Exception as diagnostic_error:
                diagnostic['after_read_error'] = str(diagnostic_error)
        error.diagnostic = diagnostic
        raise


def require_same_content(before, after):
    diagnostic = dict(content_before=before, content_after=after)
    identity = ('owner', 'entity', 'unit_handle', 'definition')
    if any(before[key] != after[key] for key in identity):
        raise refused(ContentIdentityError, 'member content identity changed during observation', diagnostic)
    if any(before[key] != after[key] for key in ('unit', 'entity_flags', 'entity_table', 'content_links')):
        raise refused(CoherenceRace, 'member content backing/flags/links changed during observation', diagnostic)
