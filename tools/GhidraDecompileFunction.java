// Dump decompiler output for one or more functions by entry/address.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraDecompileFunction.java \
//   0x0051bdf4 0x00a33b50

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileOptions;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.AddressSet;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;
import ghidra.program.model.listing.Function;
import ghidra.program.model.symbol.SourceType;

public class GhidraDecompileFunction extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraDecompileFunction.java 0xADDRESS [0xADDRESS...]");
            return;
        }

        DecompInterface decompiler = new DecompInterface();
        DecompileOptions options = new DecompileOptions();
        decompiler.setOptions(options);
        decompiler.openProgram(currentProgram);

        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        for (String arg : args) {
            Address address = parseAddress(space, arg);
            Function function = getFunctionContaining(address);
            if (function == null) {
                function = createFunction(address, null);
                if (function == null) {
                    AddressSet body = new AddressSet(address, address);
                    function = currentProgram.getFunctionManager().createFunction(
                        "tmp_" + address,
                        address,
                        body,
                        SourceType.ANALYSIS
                    );
                }
                if (function == null) {
                    println("no_function " + address);
                    continue;
                }
                println("created_function " + function.getName() + " @ " + function.getEntryPoint());
            }

            println("function " + function.getName() + " @ " + function.getEntryPoint());
            DecompileResults results = decompiler.decompileFunction(function, 60, monitor);
            if (!results.decompileCompleted()) {
                println("decompile_failed " + results.getErrorMessage());
                continue;
            }
            println(results.getDecompiledFunction().getC());
        }
    }

    private Address parseAddress(AddressSpace space, String text) throws Exception {
        String value = text.trim().toLowerCase();
        if (value.startsWith("0x")) {
            value = value.substring(2);
        }
        return space.getAddress(value);
    }
}
