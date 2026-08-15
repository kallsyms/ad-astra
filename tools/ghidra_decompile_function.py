# Decompile one or more functions through PyGhidra headless mode.
#
# PS3 function references commonly point at an OPD descriptor rather than the
# code body.  When an input address names an .opd function, resolve its first
# big-endian word before asking the decompiler for the containing function.

from ghidra.app.decompiler import DecompInterface, DecompileOptions


def parse_address(text):
    value = text.strip().lower()
    if value.startswith("0x"):
        value = value[2:]
    return currentProgram.getAddressFactory().getDefaultAddressSpace().getAddress(value)


def resolve_opd(address):
    function = getFunctionContaining(address)
    # The PS3 analyzer can leave an actual code function with an `.opd.` name.
    # Only treat the address as a descriptor when there is no instruction at
    # the requested address.
    if (
        function is None
        or not function.getName().startswith(".opd.")
        or currentProgram.getListing().getInstructionAt(address) is not None
    ):
        return address

    target = currentProgram.getMemory().getInt(address) & 0xffffffff
    return currentProgram.getAddressFactory().getDefaultAddressSpace().getAddress(
        "%x" % target
    )


decompiler = DecompInterface()
decompiler.setOptions(DecompileOptions())
decompiler.openProgram(currentProgram)

for arg in getScriptArgs():
    requested = parse_address(arg)
    address = resolve_opd(requested)
    function = getFunctionContaining(address)
    if function is None:
        print("no_function requested=%s resolved=%s" % (requested, address))
        continue

    print(
        "function %s @ %s requested=%s resolved=%s"
        % (function.getName(), function.getEntryPoint(), requested, address)
    )
    result = decompiler.decompileFunction(function, 60, monitor)
    if not result.decompileCompleted():
        print("decompile_failed %s" % result.getErrorMessage())
        continue
    print(result.getDecompiledFunction().getC())
