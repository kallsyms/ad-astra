# Dump instructions and containing function names for PS3 EBOOT reverse-engineering.
#
# Example:
# analyzeHeadless .d1/ghidra-headless destiny -readOnly -process EBOOT.elf \
#   -scriptPath tools -postScript ghidra_dump_range.py 0x006a8bf8 0x006a9050

def parse_address(text):
    value = text.strip().lower()
    if value.startswith("0x"):
        value = value[2:]
    return currentProgram.getAddressFactory().getDefaultAddressSpace().getAddress(value)


def function_name(addr):
    func = getFunctionContaining(addr)
    if func is None:
        return "<none>"
    return "%s @ %s" % (func.getName(), func.getEntryPoint())


def operand_text(instr):
    # Ghidra 12 removed the no-argument overload.  Join each operand so this
    # script remains usable on projects created by older Ghidra releases too.
    return ", ".join(
        str(instr.getDefaultOperandRepresentationList(i))
        for i in range(instr.getNumOperands())
    )


def dump_range(start, end):
    listing = currentProgram.getListing()
    print("range %s..%s" % (start, end))
    print("start_func %s" % function_name(start))
    print("end_func %s" % function_name(end))

    instr = listing.getInstructionAt(start)
    if instr is None:
        instr = listing.getInstructionAfter(start)
    count = 0
    while instr is not None and instr.getAddress().compareTo(end) < 0 and count < 1000:
        addr = instr.getAddress()
        func = function_name(addr)
        refs_from = list(getReferencesFrom(addr))
        ref_text = ""
        if refs_from:
            parts = []
            for ref in refs_from[:8]:
                parts.append("%s:%s" % (ref.getReferenceType(), ref.getToAddress()))
            ref_text = " refs_from=[%s]" % ", ".join(parts)
        print("  %s  %-10s %-32s func=%s%s" % (addr, instr.getMnemonicString(), operand_text(instr), func, ref_text))
        instr = instr.getNext()
        count += 1

    print("instruction_count_shown %d" % count)


args = getScriptArgs()
if len(args) < 2:
    print("usage: ghidra_dump_range.py 0xSTART 0xEND [0xSTART 0xEND...]")

for i in range(0, len(args) - 1, 2):
    dump_range(parse_address(args[i]), parse_address(args[i + 1]))
