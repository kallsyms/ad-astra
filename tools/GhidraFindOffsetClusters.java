// Find functions that access several requested structure offsets through the
// same non-stack base register. This is useful when individual displacements
// are common throughout a large stripped binary.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools \
//   -postScript GhidraFindOffsetClusters.java 3 \
//   0x180 0x184 0x188 0x18c 0x1a0

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public class GhidraFindOffsetClusters extends GhidraScript {
    private static class Cluster {
        Function function;
        String base;
        Set<String> offsets = new LinkedHashSet<>();
        List<Instruction> instructions = new ArrayList<>();
    }

    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length < 2) {
            println("usage: GhidraFindOffsetClusters.java MIN_DISTINCT OFFSET [OFFSET...]");
            return;
        }

        int minimum = Integer.parseInt(args[0]);
        Map<String, String> wanted = new LinkedHashMap<>();
        for (int i = 1; i < args.length; i++) {
            long value = Long.decode(args[i]);
            String normalized = "0x" + Long.toHexString(value);
            wanted.put(normalized, normalized);
        }

        Pattern memoryOperand = Pattern.compile("(0x[0-9a-fA-F]+)\\((r[0-9]+)\\)");
        Map<String, Cluster> clusters = new LinkedHashMap<>();
        InstructionIterator iter = currentProgram.getListing().getInstructions(true);
        while (iter.hasNext()) {
            Instruction instruction = iter.next();
            Function function = getFunctionContaining(instruction.getAddress());
            if (function == null) {
                continue;
            }

            Matcher matcher = memoryOperand.matcher(instruction.toString());
            while (matcher.find()) {
                String offset;
                try {
                    offset = "0x" + Long.toHexString(Long.decode(matcher.group(1)));
                }
                catch (NumberFormatException error) {
                    continue;
                }
                String base = matcher.group(2);
                if (base.equals("r1") || !wanted.containsKey(offset)) {
                    continue;
                }

                String key = function.getEntryPoint() + ":" + base;
                Cluster cluster = clusters.get(key);
                if (cluster == null) {
                    cluster = new Cluster();
                    cluster.function = function;
                    cluster.base = base;
                    clusters.put(key, cluster);
                }
                cluster.offsets.add(offset);
                cluster.instructions.add(instruction);
            }
        }

        int count = 0;
        for (Cluster cluster : clusters.values()) {
            if (cluster.offsets.size() < minimum) {
                continue;
            }
            count++;
            println("");
            println("cluster func=" + cluster.function.getName() + " @ " +
                cluster.function.getEntryPoint() + " base=" + cluster.base +
                " offsets=" + cluster.offsets);
            for (Instruction instruction : cluster.instructions) {
                println("  " + instruction.getAddress() + " " + instruction);
            }
        }
        println("cluster_count=" + count);
    }
}
