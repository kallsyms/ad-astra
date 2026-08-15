# Find Ghidra references and raw BE32 address occurrences for PS3 EBOOT work.
#
# Run with:
# analyzeHeadless /path/to/project project_name -readOnly -process EBOOT.elf \
#   -scriptPath tools -postScript ghidra_find_refs.py 0x011fbf24 0x011fbeb0

from ghidra.program.model.address import Address


def parse_address(text):
    value = text.strip().lower()
    if value.startswith("0x"):
        value = value[2:]
    return currentProgram.getAddressFactory().getDefaultAddressSpace().getAddress(value)


def be32(addr):
    value = addr.getOffset() & 0xffffffff
    values = [
        (value >> 24) & 0xff,
        (value >> 16) & 0xff,
        (value >> 8) & 0xff,
        value & 0xff,
    ]
    # PyGhidra/JPype 1.5 requires values in Java's signed byte range.
    return [item if item < 0x80 else item - 0x100 for item in values]


def function_name(addr):
    func = getFunctionContaining(addr)
    if func is None:
        return "<none>"
    return "%s @ %s" % (func.getName(), func.getEntryPoint())


def print_references(target):
    refs = list(getReferencesTo(target))
    print("refs_to %s count=%d" % (target, len(refs)))
    for ref in refs[:200]:
        from_addr = ref.getFromAddress()
        print(
            "  %s type=%s op=%d func=%s"
            % (from_addr, ref.getReferenceType(), ref.getOperandIndex(), function_name(from_addr))
        )


def print_be32_hits(target):
    pattern = be32(target)
    memory = currentProgram.getMemory()
    hit = memory.findBytes(currentProgram.getMinAddress(), pattern, None, True, monitor)
    count = 0
    unsigned_pattern = [item & 0xff for item in pattern]
    print("be32_hits %s pattern=%02x%02x%02x%02x" % tuple([target] + unsigned_pattern))
    while hit is not None and count < 200:
        print("  %s func=%s" % (hit, function_name(hit)))
        count += 1
        next_addr = hit.add(1)
        hit = memory.findBytes(next_addr, pattern, None, True, monitor)
    print("be32_hits_count_shown %d" % count)


args = getScriptArgs()
if not args:
    print("usage: ghidra_find_refs.py 0xADDRESS [0xADDRESS...]")

for arg in args:
    target = parse_address(arg)
    print("target %s" % target)
    print_references(target)
    print_be32_hits(target)
