// Run in the PS3 1.24 Ghidra project with -readOnly -noanalysis.
// This creates missing instruction listings in memory; it never edits bytes.
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Instruction;

public class ReadWorkaroundEvidence extends GhidraScript {
    @Override
    public void run() throws Exception {
        String expected = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8";
        if (!expected.equals(currentProgram.getExecutableSHA256())) {
            throw new IllegalStateException("Unexpected EBOOT: " + currentProgram.getExecutableSHA256());
        }
        println("sha256=" + expected);
        long[][] ranges = {
            {0x00272570, 0x00272628}, // Last-send clock gates idle C0f.
            {0x00272bc4, 0x00272c0c}, // C06 success updates the same clock.
            {0x00e4524c, 0x00e452d8}, // Type25 six-bit dispatch and reference resolution.
            {0x00e45664, 0x00e456cc}, // Type35 context-dependent schema selection.
        };
        for (long[] range : ranges) {
            for (long pc = range[0]; pc <= range[1]; pc += 4) {
                Address address = toAddr(pc);
                if (getInstructionAt(address) == null) {
                    disassemble(address);
                }
                Instruction instruction = getInstructionAt(address);
                if (instruction == null) {
                    throw new IllegalStateException("No instruction at " + address);
                }
                println(address + "  " + instruction);
            }
        }
    }
}
