// Find defined strings containing substrings and print direct/referenced xrefs.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraFindStringsXrefs.java \
//   "BAP ID %2d desc:%s" "51539.16.07.26.1808.v230"

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Data;
import ghidra.program.model.listing.DataIterator;
import ghidra.program.model.listing.Function;
import ghidra.program.model.symbol.Reference;

public class GhidraFindStringsXrefs extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindStringsXrefs.java SUBSTRING [SUBSTRING...]");
            return;
        }

        DataIterator iter = currentProgram.getListing().getDefinedData(true);
        while (iter.hasNext()) {
            Data data = iter.next();
            Object value = data.getValue();
            if (!(value instanceof String)) {
                continue;
            }
            String text = (String) value;
            for (String needle : args) {
                if (!text.contains(needle)) {
                    continue;
                }
                Address addr = data.getAddress();
                println("string " + quote(needle) + " addr=" + addr + " value=" + quote(text));
                printRefsTo("  ref_to_string", addr, 16);
            }
        }
    }

    private void printRefsTo(String prefix, Address addr, int limit) {
        int shown = 0;
        for (Reference ref : currentProgram.getReferenceManager().getReferencesTo(addr)) {
            Address from = ref.getFromAddress();
            println(prefix + " from=" + from + " type=" + ref.getReferenceType() + " func=" + functionName(from));
            printSecondOrderRefs(from, limit);
            shown++;
            if (shown >= limit) {
                break;
            }
        }
        if (shown == 0) {
            println(prefix + " <none>");
        }
    }

    private void printSecondOrderRefs(Address addr, int limit) {
        int shown = 0;
        for (Reference ref : currentProgram.getReferenceManager().getReferencesTo(addr)) {
            Address from = ref.getFromAddress();
            println("    ref_to_ref from=" + from + " type=" + ref.getReferenceType() + " func=" + functionName(from));
            shown++;
            if (shown >= limit) {
                break;
            }
        }
    }

    private String functionName(Address addr) {
        Function func = getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }

    private String quote(String text) {
        return "\"" + text.replace("\\", "\\\\").replace("\"", "\\\"") + "\"";
    }
}
