// Read-only evidence extraction for the October 3 SignOn semantic pass.
// Run with the existing PS3 1.24 project; see the accompanying evidence.json.
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Instruction;

public class ReadSignOnEvidence extends GhidraScript {
    @Override
    public void run() throws Exception {
        println("PROGRAM_SHA256 " + currentProgram.getExecutableSHA256());
        long[][] ranges = {
            {0x0028cf30, 0x0028cf78}, // Constructor's absent-vector fallback.
            {0x0028db24, 0x0028db44}, // Optional float32 copy.
            {0x00340f50, 0x00340f8c}, // Successful-SignOn vector getter.
            {0x0048fe50, 0x0048fe78}, // Network-profile vector assignment.
            {0x00344730, 0x003447b8}, // Session telemetry assignment.
            {0x0028e158, 0x0028e178}, // Content wrapper's uint64/uint32 headers.
            {0x0053510c, 0x00535158}, // Header 1 into eight-byte config request.
            {0x00535374, 0x005353c0}, // Same token in timed config refresh.
            {0x0035af6c, 0x0035afa8}, // Header 2 accessor.
            {0x004904a8, 0x00490558}, // Header 2 participates in cache invalidation.
            {0x00340ed8, 0x00340f08}, // Runtime silo's low 12 config bits.
            {0x0028e4a8, 0x0028e4bc}, // Root-10 array accessor.
            {0x008c81f8, 0x008c8230}  // Client-config packet names.
        };
        for (long[] range : ranges) {
            println("RANGE " + toAddr(range[0]) + " " + toAddr(range[1]));
            for (long pc = range[0]; pc < range[1]; pc += 4) {
                disassemble(toAddr(pc));
                Instruction instruction = getInstructionAt(toAddr(pc));
                println(toAddr(pc) + " " + instruction);
            }
        }
    }
}
