# Search symbols and functions by case-insensitive name text through PyGhidra.

needles = [arg.lower() for arg in getScriptArgs()]
if not needles:
    print("usage: ghidra_search_symbols.py NEEDLE [NEEDLE...]")


def matches(text):
    lower = text.lower()
    return any(needle in lower for needle in needles)


seen = set()
symbols = currentProgram.getSymbolTable().getAllSymbols(True)
for symbol in symbols:
    text = "%s %s %s" % (
        symbol.getName(True),
        symbol.getAddress(),
        symbol.getSymbolType(),
    )
    if matches(text) and text not in seen:
        seen.add(text)
        print("symbol %s" % text)

functions = currentProgram.getFunctionManager().getFunctions(True)
for function in functions:
    text = "%s %s" % (function.getName(True), function.getEntryPoint())
    if matches(text) and text not in seen:
        seen.add(text)
        print("function %s" % text)
