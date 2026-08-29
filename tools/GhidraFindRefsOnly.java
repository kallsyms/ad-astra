// Find Ghidra references without scanning program memory for raw address bytes.
//
// This is the low-I/O counterpart to GhidraFindRefs.java. It is useful when a
// large project is being opened read-only on a disk with little scratch space.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraFindRefsOnly.java \
//   0x011fbf24 0x011fbeb0

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;
import ghidra.program.model.listing.Function;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;

public class GhidraFindRefsOnly extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindRefsOnly.java 0xADDRESS [0xADDRESS...]");
            return;
        }

        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        for (String arg : args) {
            Address target = parseAddress(space, arg);
            ReferenceIterator refs = currentProgram.getReferenceManager().getReferencesTo(target);
            int count = 0;
            println("refs_to " + target);
            while (refs.hasNext() && count < 500) {
                Reference ref = refs.next();
                Address from = ref.getFromAddress();
                println(
                    "  " + from +
                    " type=" + ref.getReferenceType() +
                    " op=" + ref.getOperandIndex() +
                    " func=" + functionName(from)
                );
                count++;
            }
            println("refs_to_count_shown " + count);
        }
    }

    private Address parseAddress(AddressSpace space, String text) throws Exception {
        String value = text.trim().toLowerCase();
        if (value.startsWith("0x")) {
            value = value.substring(2);
        }
        return space.getAddress(value);
    }

    private String functionName(Address addr) {
        Function func = getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }
}
