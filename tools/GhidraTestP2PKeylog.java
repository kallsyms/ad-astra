// Execute the generated logger in Ghidra's PPC64 p-code emulator with synthetic
// keys and mocked LV2 file syscalls. No game boot or real key material required.
// analyzeHeadless ... -readOnly -noanalysis -process EBOOT.scetool-decrypted-from-rap.elf \
//   -scriptPath tools -postScript GhidraTestP2PKeylog.java LOGGER.bin
import ghidra.app.script.GhidraScript;
import ghidra.app.emulator.EmulatorHelper;
import java.math.BigInteger;
import java.nio.ByteBuffer;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

public class GhidraTestP2PKeylog extends GhidraScript {
    static final long CAVE = 0x010d8ec0L, HOOK = 0x00b55a40L;
    static final long SP = 0x03008000L, SESSION = 0x03010000L, ID = 0x03014003L;
    static final long TICKS = 0x123456789abcdef0L;
    EmulatorHelper emu;

    void reg(String name, long value) {
        if (name.equals("cr")) {
            for (int i = 0; i < 8; ++i) reg("cr" + i, (value >>> (28 - 4*i)) & 15);
        } else emu.writeRegister(name, BigInteger.valueOf(value));
    }
    long reg(String name) {
        if (name.equals("cr")) {
            long result = 0;
            for (int i = 0; i < 8; ++i) result = (result << 4) | reg("cr" + i);
            return result;
        }
        return emu.readRegister(name).longValue();
    }
    void memory(long at, byte[] data) throws Exception { emu.writeMemory(toAddr(at), data); }
    byte[] memory(long at, int size) throws Exception { return emu.readMemory(toAddr(at), size); }
    void u32(long at, int value) throws Exception { memory(at, ByteBuffer.allocate(4).putInt(value).array()); }
    void u64(long at, long value) throws Exception { memory(at, ByteBuffer.allocate(8).putLong(value).array()); }
    void check(boolean ok, String message) throws Exception {
        if (!ok) throw new Exception(message);
    }
    byte[] pattern(int start, int size) {
        byte[] result = new byte[size];
        for (int i = 0; i < size; ++i) result[i] = (byte)(start + i);
        return result;
    }

    void trial(byte[] code, int failure) throws Exception {
        emu = new EmulatorHelper(currentProgram);
        try {
            memory(CAVE, code);
            memory(SP - 0x400, new byte[0x1000]);
            memory(SESSION, new byte[0x2000]);
            memory(ID, pattern(1, 8));
            memory(SP + 0xa8, pattern(17, 16));
            memory(SP + 0xf8, pattern(33, 16));
            memory(SESSION + 0x10, pattern(49, 24));
            u32(SESSION + 0x30, 24);
            u32(SP + 0xa4, 24);
            u64(SP + 0x200, 0x00b565c8L);
            for (int r = 0; r < 32; ++r) reg("r" + r, 0x1122334400000000L + r);
            reg("r1", SP); reg("r16", SESSION); reg("r29", ID);
            reg("lr", 0x12345678); reg("ctr", 0x13572468);
            reg("xer", 0x15); reg("xer_so", 0); reg("cr", 0x87654321L);
            // Execute the actual scratch-slot instruction installed over a NOP.
            u32(0x00b554b8L, 0xfba10098);
            reg("pc", 0x00b554b8L);
            check(emu.step(monitor), emu.getLastError());
            check(ByteBuffer.wrap(memory(SP + 0x98, 8)).getLong() == ID, "ID scratch hook");
            long[] before = new long[32];
            for (int r = 0; r < 32; ++r) before[r] = reg("r" + r);
            byte[] parent = memory(SP, 0x300);
            byte[] sessionBefore = memory(SESSION, 0x2000);
            int delta = (int)(CAVE - HOOK);
            u32(HOOK, 0x48000000 | (delta & 0x03fffffc));
            reg("pc", HOOK);
            int calls = 0;
            boolean wrote = false;
            for (int steps = 0; reg("pc") != HOOK + 4; ++steps) {
                check(steps < 2000, "logger did not return");
                long pc = reg("pc");
                int instruction = ByteBuffer.wrap(memory(pc, 4)).getInt();
                if (instruction == 0x7c6c42e6) {
                    // A deterministic timebase replaces the emulator's missing userop.
                    reg("r3", TICKS); reg("pc", pc + 4); continue;
                }
                if (instruction != 0x44000002) {
                    check(emu.step(monitor), "step at " + Long.toHexString(pc) + ": " + emu.getLastError());
                    continue;
                }
                int syscall = (int)reg("r11");
                ++calls;
                long result = 0;
                if (syscall == 801) {
                    byte[] path = memory(reg("r3"), 96);
                    int end = 0; while (path[end] != 0) ++end;
                    check(new String(path, 0, end, java.nio.charset.StandardCharsets.US_ASCII)
                        .equals("/dev_hdd1/d1-p2p-keys.bin"), "file path");
                    check(reg("r4") == 02101 && reg("r6") == 0600, "append flags/mode");
                    check(reg("r7") == 0 && reg("r8") == 0, "open optional arguments");
                    if (failure == 801) result = 0x80010006L;
                    else u32(reg("r5"), 7);
                } else if (syscall == 803) {
                    check(reg("r3") == 7 && reg("r5") == 112, "write FD/length");
                    byte[] record = memory(reg("r4"), 112);
                    ByteBuffer b = ByteBuffer.wrap(record);
                    check(new String(record, 0, 8, java.nio.charset.StandardCharsets.US_ASCII).equals("D1PKLOG1"), "magic");
                    check(b.getInt(8) == 112 && b.getInt(12) == SESSION, "header");
                    check(b.getLong(16) == TICKS && b.getLong(24) == 0xb565c8, "ticks/caller");
                    check(Arrays.equals(Arrays.copyOfRange(record, 32, 40), pattern(1, 8)), "security ID");
                    check(Arrays.equals(Arrays.copyOfRange(record, 40, 56), pattern(17, 16)), "security key");
                    check(Arrays.equals(Arrays.copyOfRange(record, 56, 72), pattern(33, 16)), "cipher key");
                    check(b.getInt(72) == 24 && b.getInt(108) == 24, "key lengths");
                    check(Arrays.equals(Arrays.copyOfRange(record, 76, 100), pattern(49, 24)), "HMAC key");
                    check(Arrays.equals(Arrays.copyOfRange(record, 100, 108), new byte[8]), "HMAC padding");
                    if (failure == 803) result = 0x8001002bL;
                    else { u64(reg("r6"), 112); wrote = true; }
                } else {
                    check(syscall == 804 && reg("r3") == 7, "close FD/syscall");
                }
                // Stress preservation beyond the actual syscall clobber set.
                for (int r = 0; r <= 12; ++r) if (r != 1) reg("r" + r, 0x55550000L + r);
                reg("lr", 0x55555555); reg("ctr", 0); reg("xer", 0); reg("cr", 0);
                reg("r3", result); reg("pc", pc + 4);
            }
            check(calls == (failure == 801 ? 1 : 3), "unexpected syscall count");
            check(wrote == (failure == 0), "write status");
            for (int r = 0; r < 32; ++r)
                check(reg("r" + r) == (r == 3 ? 1 : before[r]), "clobbered r" + r);
            check(reg("lr") == 0x12345678 && reg("ctr") == 0x13572468, "LR/CTR preservation");
            check(reg("xer") == 0x15 && reg("cr") == 0x87654321L, "XER/CR preservation");
            check(Arrays.equals(parent, memory(SP, 0x300)), "parent frame modified");
            check(Arrays.equals(sessionBefore, memory(SESSION, 0x2000)), "session modified");
            println("PASS P2P logger failure=" + failure + " syscall_count=" + calls);
        } finally { emu.dispose(); }
    }

    public void run() throws Exception {
        byte[] code = Files.readAllBytes(Path.of(getScriptArgs()[0]));
        check(code.length == 0x300, "unexpected logger size");
        trial(code, 0); trial(code, 801); trial(code, 803);
    }
}
