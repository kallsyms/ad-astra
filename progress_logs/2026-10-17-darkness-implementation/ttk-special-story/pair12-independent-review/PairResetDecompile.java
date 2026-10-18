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

public class PairResetDecompile extends GhidraScript {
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

        for (long pc : new long[]{0xbef0d4L,0xbef900L,0xbef1e4L,0x9a746cL,0x9a7540L}) {
            Function reader = getFunctionAt(toAddr(pc));
            if (reader != null) reader.setNoReturn(false);
        }
        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        for (String arg : args) {
            Address address = parseAddress(space, arg);
            Function containing = getFunctionContaining(address);
            if (containing != null) {
                println("requested " + address + " existing_entry " + containing.getEntryPoint());
                address = containing.getEntryPoint();
            }
            // Analysis-only: ignore the ABI register-save call, which Ghidra
            // incorrectly classifies as nonreturning in this old project.
            for (int offset = 0; offset <= 16; offset += 4) {
                Address call = address.add(offset);
                int ins = currentProgram.getMemory().getInt(call);
                if ((ins & 0xfc000003) == 0x48000001) {
                    int disp = (ins & 0x03fffffc);
                    if ((disp & 0x02000000) != 0) disp |= 0xfc000000;
                    long target = call.getOffset() + disp;
                    if ((target >= 0xd98900L && target < 0xd98b74L) || (target >= 0x10a2150L && target < 0x10a21a8L)) {
                        clearListing(call, call.add(3));
                        currentProgram.getMemory().setBytes(call, new byte[]{0x60,0,0,0});
                        disassemble(call);
                    }
                }
            }
            Function function = getFunctionContaining(address);
            if (function != null) { removeFunction(function); function = null; }
            disassemble(address);
            if (function != null && !function.getEntryPoint().equals(address)) { removeFunction(function); disassemble(address); function = null; }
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
