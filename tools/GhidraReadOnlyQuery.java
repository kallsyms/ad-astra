// Bounded metadata, reference and decompiler queries. This script deliberately
// never creates functions, disassembles, renames, or modifies the program.
// analyzeHeadless PROJECT_DIRECTORY PROJECT -readOnly -noanalysis -process '*' \
//   -scriptPath tools -postScript GhidraReadOnlyQuery.java info

import com.google.gson.Gson;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileOptions;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.mem.MemoryBlock;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

public class GhidraReadOnlyQuery extends GhidraScript {
    private final Gson json = new Gson();

    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        String mode = args.length == 0 ? "info" : args[0];
        Map<String, Object> metadata = new LinkedHashMap<>();
        metadata.put("mode", mode);
        metadata.put("program", currentProgram.getName());
        metadata.put("executable_sha256", currentProgram.getExecutableSHA256());
        metadata.put("language", currentProgram.getLanguageID().toString());
        metadata.put("function_count", currentProgram.getFunctionManager().getFunctionCount());
        metadata.put("policy", "read-only query; no program mutation APIs");
        emit(metadata);
        if (mode.equals("info")) {
            return;
        }
        if (!mode.equals("refs") && !mode.equals("decompile")) {
            throw new IllegalArgumentException("mode must be info, refs, or decompile");
        }
        if (args.length < 2 || args.length > 17) {
            throw new IllegalArgumentException("supply between 1 and 16 addresses");
        }

        DecompInterface decompiler = null;
        try {
            if (mode.equals("decompile")) {
                decompiler = new DecompInterface();
                decompiler.setOptions(new DecompileOptions());
                if (!decompiler.openProgram(currentProgram)) {
                    throw new IllegalStateException("could not open decompiler for existing program");
                }
            }
            for (int index = 1; index < args.length; index++) {
                Address address = currentProgram.getAddressFactory().getDefaultAddressSpace()
                    .getAddress(args[index].replaceFirst("^0[xX]", ""));
                Map<String, Object> result = new LinkedHashMap<>();
                result.put("requested", address.toString());
                if (mode.equals("refs")) {
                    List<Map<String, Object>> references = new ArrayList<>();
                    ReferenceIterator iterator = currentProgram.getReferenceManager().getReferencesTo(address);
                    while (iterator.hasNext() && references.size() < 64) {
                        Reference reference = iterator.next();
                        Map<String, Object> item = new LinkedHashMap<>();
                        item.put("from", reference.getFromAddress().toString());
                        item.put("type", reference.getReferenceType().toString());
                        Function function = getFunctionContaining(reference.getFromAddress());
                        item.put("function", function == null ? null : function.getName());
                        references.add(item);
                    }
                    result.put("references", references);
                    result.put("truncated", iterator.hasNext());
                } else {
                    MemoryBlock block = currentProgram.getMemory().getBlock(address);
                    if (block != null && block.getName().equals(".opd")
                            && currentProgram.getListing().getInstructionAt(address) == null) {
                        long code = Integer.toUnsignedLong(currentProgram.getMemory().getInt(address));
                        address = currentProgram.getAddressFactory().getDefaultAddressSpace()
                            .getAddress(Long.toHexString(code));
                    }
                    result.put("resolved", address.toString());
                    Function function = getFunctionContaining(address);
                    if (function == null) {
                        result.put("status", "no_existing_function");
                    } else {
                        result.put("function", function.getName());
                        result.put("entry", function.getEntryPoint().toString());
                        DecompileResults output = decompiler.decompileFunction(function, 20, monitor);
                        result.put("status", output.decompileCompleted() ? "complete" : "incomplete");
                        if (output.decompileCompleted()) {
                            result.put("decompilation", output.getDecompiledFunction().getC());
                        } else {
                            result.put("error", output.getErrorMessage());
                        }
                    }
                }
                emit(result);
            }
        } finally {
            if (decompiler != null) {
                decompiler.dispose();
            }
        }
    }

    private void emit(Map<String, Object> value) {
        println("D1_READONLY " + json.toJson(value));
    }
}
