// Trace PS3 code references through OPD descriptors into vtable/data entries.
//
// The PS3 ABI stores function pointers as OPD descriptor addresses rather than
// raw code addresses.  For a small virtual such as `return 2`, many unrelated
// classes can share the same code body while retaining distinct descriptors.
// This script prints both reference levels and any references to the resulting
// vtable entry, which commonly identifies constructors that install it.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools \
//   -postScript GhidraTraceOpdVtables.java 0x00025ad8

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;
import ghidra.program.model.listing.Function;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;

public class GhidraTraceOpdVtables extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraTraceOpdVtables.java 0xCODE [0xCODE...]");
            return;
        }

        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        for (String arg : args) {
            Address code = parseAddress(space, arg);
            println("code " + code + " func=" + functionName(code));

            ReferenceIterator descriptorRefs =
                currentProgram.getReferenceManager().getReferencesTo(code);
            while (descriptorRefs.hasNext()) {
                Reference descriptorRef = descriptorRefs.next();
                Address descriptor = descriptorRef.getFromAddress();
                if (!descriptorRef.getReferenceType().isData()) {
                    continue;
                }
                println("  descriptor " + descriptor);

                ReferenceIterator entryRefs =
                    currentProgram.getReferenceManager().getReferencesTo(descriptor);
                while (entryRefs.hasNext()) {
                    Reference entryRef = entryRefs.next();
                    Address entry = entryRef.getFromAddress();
                    println("    entry " + entry + " type=" + entryRef.getReferenceType());

                    ReferenceIterator installers =
                        currentProgram.getReferenceManager().getReferencesTo(entry);
                    while (installers.hasNext()) {
                        Reference installer = installers.next();
                        Address from = installer.getFromAddress();
                        println(
                            "      entry_ref " + from +
                            " type=" + installer.getReferenceType() +
                            " func=" + functionName(from)
                        );
                    }
                }
            }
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
