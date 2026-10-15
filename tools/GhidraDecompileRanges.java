// Decompile explicitly bounded PS3 functions without saving project changes.
//
// Use only with analyzeHeadless -readOnly -noanalysis. The script temporarily
// removes known GCC register-save trampoline calls from each prologue so the
// decompiler can follow the function body. It does not change a game ELF.
//
// Example:
// analyzeHeadless . destiny -readOnly -noanalysis -process EBOOT.1.24.elf \
//   -scriptPath tools -postScript GhidraDecompileRanges.java \
//   0x003a6e38 0x003a72a4 0x003a72a4 0x003a7dac

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSet;
import ghidra.program.model.listing.FlowOverride;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.symbol.SourceType;

import java.util.ArrayList;
import java.util.List;

public class GhidraDecompileRanges extends GhidraScript {
    private static final int MFLR_R0 = 0x7c0802a6;
    private static final int NOP = 0x60000000;

    @Override
    protected void run() throws Exception {
        if (!isRunningHeadless()) {
            throw new IllegalStateException("Use headless -readOnly -noanalysis");
        }
        String[] args = getScriptArgs();
        if (args.length == 0 || args.length % 2 != 0) {
            throw new IllegalArgumentException("Expected START END_EXCLUSIVE pairs");
        }
        println("program=" + currentProgram.getName() + " sha256=" +
            currentProgram.getExecutableSHA256());
        println("Temporary analysis normalization; discard project changes.");

        for (int i = 0; i < args.length; i += 2) {
            Address start = toAddr(Long.decode(args[i]));
            Address end = toAddr(Long.decode(args[i + 1]));
            if (end.compareTo(start) <= 0 ||
                (getInt(start) != MFLR_R0 && getInt(start.add(4)) != MFLR_R0)) {
                throw new IllegalArgumentException("Invalid function range at " + start);
            }
            decompileRange(start, end);
        }
    }

    private void decompileRange(Address start, Address end) throws Exception {
        AddressSet body = new AddressSet(start, end.subtract(1));
        currentProgram.getListing().clearCodeUnits(start, end.subtract(1), false);
        normalizeSaveCalls(start);

        List<Address> entries = new ArrayList<>();
        Function overlapping = getFunctionContaining(start);
        if (overlapping != null) {
            entries.add(overlapping.getEntryPoint());
        }
        for (Function function : currentProgram.getFunctionManager().getFunctions(start, true)) {
            if (function.getEntryPoint().compareTo(end) >= 0) {
                break;
            }
            entries.add(function.getEntryPoint());
        }
        for (Address entry : entries) {
            currentProgram.getFunctionManager().removeFunction(entry);
        }
        for (Address address = start; address.compareTo(end) < 0; address = address.add(4)) {
            disassemble(address);
        }
        Function function = currentProgram.getFunctionManager().createFunction(
            "inspect_" + start, start, body, SourceType.USER_DEFINED);
        if (function == null) {
            throw new IllegalStateException("Could not create analysis function at " + start);
        }
        function.setNoReturn(false);
        for (Instruction instruction : currentProgram.getListing().getInstructions(body, true)) {
            if (instruction.getFlowType().isCall()) {
                instruction.setFlowOverride(FlowOverride.NONE);
            }
        }

        DecompInterface decompiler = new DecompInterface();
        try {
            decompiler.openProgram(currentProgram);
            DecompileResults result = decompiler.decompileFunction(function, 60, monitor);
            println("FUNCTION " + start + " END " + end);
            println(result.decompileCompleted() ?
                result.getDecompiledFunction().getC() : result.getErrorMessage());
        }
        finally {
            decompiler.dispose();
        }
    }

    private void normalizeSaveCalls(Address start) throws Exception {
        for (int offset = 4; offset <= 12; offset += 4) {
            Address address = start.add(offset);
            int word = getInt(address);
            if ((word & 0xfc000003) != 0x48000001) {
                continue;
            }
            long displacement = ((word << 6) >> 6) & ~3;
            long target = address.getOffset() + displacement;
            boolean registerSave = target >= 0x00d989e0 && target <= 0x00d98c00;
            if (registerSave || target == 0x010a218c) {
                println(String.format("normalize %s old=%08x target=%08x", address, word, target));
                setInt(address, NOP);
            }
        }
    }
}
