// SPDX-License-Identifier: GPL-2.0-or-later
#include <algorithm>
#include <array>
#include <cstdint>
#include <cstdio>
#include <initializer_list>
#include <limits>
#include <semaphore>
#include <span>
#include <string_view>
#include <vector>

#include "core/emulator_settings.h"
#include "core/libraries/videoout/driver.h"
#include "video_core/amdgpu/liverpool.h"
#include "video_core/amdgpu/pm4_cmds.h"

namespace {

using AmdGpu::Liverpool;
using AmdGpu::PM4ItOpcode;
using AmdGpu::PM4Type3Header;

using PacketBuffer = std::vector<u32>;
using Descriptor = std::array<u32, 4>;

constexpr u32 DescriptorOffset = 0x40;
constexpr u32 FirstPsUserDataOffset = 0x0e;
constexpr Descriptor BufferDescriptor{0xed6c4000, 0x00040002, 0x00000100, 0x00804104};
constexpr Descriptor SamplerDescriptor{0x00000030, 0x00f00000, 0x0a503f80, 0x00000000};

struct RingSlot {
    std::array<u32, DescriptorOffset / sizeof(u32)> prefix{};
    Descriptor descriptor{};
};

struct DrawReceipt {
    Descriptor descriptor;
    u32 ce_count;
    u32 de_count;

    bool operator==(const DrawReceipt&) const = default;
};

std::vector<DrawReceipt> draws;

void Emit(PacketBuffer& commands, PM4ItOpcode opcode, std::initializer_list<u32> body) {
    commands.push_back(PM4Type3Header{opcode, u32(body.size() - 1)}.raw);
    commands.insert(commands.end(), body);
}

std::array<u32, 2> Address(const void* data) {
    const u64 address = reinterpret_cast<std::uintptr_t>(data);
    return {u32(address), u32(address >> 32)};
}

void EmitStage(PacketBuffer& ccb, const Descriptor& descriptor) {
    Emit(ccb, PM4ItOpcode::WriteConstRam,
         {0x300c, descriptor[0], descriptor[1], descriptor[2], descriptor[3]});
}

void EmitPublish(PacketBuffer& ccb, const RingSlot& slot, const Descriptor& descriptor) {
    EmitStage(ccb, descriptor);
    const auto [lo, hi] = Address(&slot.descriptor);
    Emit(ccb, PM4ItOpcode::DumpConstRam, {0x300c, u32(descriptor.size()), lo, hi});
    Emit(ccb, PM4ItOpcode::IncrementCeCounter, {0});
}

void EmitDraw(PacketBuffer& dcb, const RingSlot& slot, bool wait_for_ce = true) {
    const auto [lo, hi] = Address(&slot);
    Emit(dcb, PM4ItOpcode::SetShReg, {FirstPsUserDataOffset, lo, hi});
    if (wait_for_ce) {
        Emit(dcb, PM4ItOpcode::WaitOnCeCounter, {0});
    }
    Emit(dcb, PM4ItOpcode::DrawIndexAuto, {3, 2});
    if (wait_for_ce) {
        Emit(dcb, PM4ItOpcode::IncrementDeCounter, {0});
    }
}

void EmitIndirect(PacketBuffer& commands, PM4ItOpcode opcode, const PacketBuffer& target) {
    const auto [lo, hi] = Address(target.data());
    Emit(commands, opcode, {lo, hi, u32(target.size())});
}

struct GraphicsSubmit {
    std::span<const u32> dcb;
    std::span<const u32> ccb;
};

struct ComputeSubmit {
    u32 queue_id{};
    std::span<const u32> commands{};
};

void RunSubmits(Liverpool& gpu, std::initializer_list<GraphicsSubmit> submits,
                ComputeSubmit compute = {}) {
    // Queue the full batch before the GPU thread starts either FIFO.
    std::binary_semaphore start{0};
    gpu.SendCommand([&start] { start.acquire(); });
    for (const auto& submit : submits) {
        gpu.SubmitGfx(submit.dcb, submit.ccb);
    }
    if (!compute.commands.empty()) {
        gpu.SubmitAsc(compute.queue_id, compute.commands);
    }
    start.release();
    gpu.WaitGpuIdle();
}

bool CheckDraws(std::string_view name, std::initializer_list<DrawReceipt> expected) {
    std::printf("%.*s:", int(name.size()), name.data());
    for (const auto& draw : draws) {
        const auto& d = draw.descriptor;
        std::printf(" [%08x,%08x,%08x,%08x ce=%u de=%u]", d[0], d[1], d[2], d[3], draw.ce_count,
                    draw.de_count);
    }
    const bool passed = std::ranges::equal(draws, expected);
    std::puts(passed ? " PASS" : " FAIL");
    draws.clear();
    return passed;
}

bool CrossSubmitReuse(bool baseline) {
    Liverpool gpu;
    gpu.ReserveCopyBufferSpace();
    RingSlot ring;
    PacketBuffer first_ccb, first_dcb, next_ccb, next_dcb;
    const std::array<u32, 1> prefix{0x80000000}; // Type 2 padding.
    EmitPublish(first_ccb, ring, BufferDescriptor);
    EmitDraw(first_dcb, ring);
    EmitPublish(next_ccb, ring, SamplerDescriptor);
    EmitDraw(next_dcb, ring);
    RunSubmits(gpu, {{prefix, {}}, {first_dcb, first_ccb}, {next_dcb, next_ccb}});
    if (baseline) {
        return CheckDraws("cross-submit ring reuse",
                          {{SamplerDescriptor, 2, 0}, {SamplerDescriptor, 2, 1}});
    }
    return CheckDraws("cross-submit ring reuse",
                      {{BufferDescriptor, 1, 0}, {SamplerDescriptor, 2, 1}});
}

bool NestedPublication(bool baseline) {
    Liverpool gpu;
    gpu.ReserveCopyBufferSpace();
    RingSlot ring;
    PacketBuffer child_ccb, parent_ccb, child_dcb, parent_dcb;
    EmitPublish(child_ccb, ring, BufferDescriptor);
    EmitIndirect(parent_ccb, PM4ItOpcode::IndirectBufferConst, child_ccb);
    EmitPublish(parent_ccb, ring, SamplerDescriptor);
    EmitDraw(child_dcb, ring);
    EmitIndirect(parent_dcb, PM4ItOpcode::IndirectBuffer, child_dcb);
    EmitDraw(parent_dcb, ring);
    RunSubmits(gpu, {{parent_dcb, parent_ccb}});
    if (baseline) {
        return CheckDraws("final CE increment in nested buffer",
                          {{SamplerDescriptor, 2, 0}, {SamplerDescriptor, 2, 1}});
    }
    return CheckDraws("final CE increment in nested buffer",
                      {{BufferDescriptor, 1, 0}, {SamplerDescriptor, 2, 1}});
}

bool LaterSubmissionUnblocksWait() {
    Liverpool gpu;
    gpu.ReserveCopyBufferSpace();
    RingSlot ring;
    PacketBuffer dcb, stage_ccb, publish_ccb;
    EmitDraw(dcb, ring);
    EmitStage(stage_ccb, BufferDescriptor);
    const auto [lo, hi] = Address(&ring.descriptor);
    Emit(publish_ccb, PM4ItOpcode::DumpConstRam, {0x300c, 4, lo, hi});
    Emit(publish_ccb, PM4ItOpcode::IncrementCeCounter, {0});
    RunSubmits(gpu, {{dcb, {}}, {{}, stage_ccb}, {{}, publish_ccb}});
    return CheckDraws("DCB-only wait on later CCB-only submission", {{BufferDescriptor, 1, 0}});
}

bool RelativeWaitFollowsDrawCounter() {
    Liverpool gpu;
    gpu.ReserveCopyBufferSpace();
    RingSlot ring;
    PacketBuffer ccb, dcb;
    EmitPublish(ccb, ring, BufferDescriptor);
    Emit(ccb, PM4ItOpcode::WaitOnDeCounterDiff, {1});
    EmitPublish(ccb, ring, SamplerDescriptor);
    EmitDraw(dcb, ring);
    EmitDraw(dcb, ring);
    RunSubmits(gpu, {{dcb, ccb}});
    return CheckDraws("relative wait releases at DE parity",
                      {{BufferDescriptor, 1, 0}, {SamplerDescriptor, 2, 1}});
}

bool CountersSurviveIdle() {
    Liverpool gpu;
    gpu.ReserveCopyBufferSpace();
    RingSlot ring;
    PacketBuffer advance_dcb, ccb, draw_dcb;
    Emit(advance_dcb, PM4ItOpcode::IncrementDeCounter, {0});
    RunSubmits(gpu, {{advance_dcb, {}}});

    // CE starts behind DE. A zero relative threshold allows a negative difference.
    Emit(ccb, PM4ItOpcode::WaitOnDeCounterDiff, {0});
    EmitPublish(ccb, ring, BufferDescriptor);
    Emit(ccb, PM4ItOpcode::IncrementCeCounter, {0});
    RunSubmits(gpu, {{{}, ccb}});

    EmitDraw(draw_dcb, ring);
    RunSubmits(gpu, {{draw_dcb, {}}});
    return CheckDraws("CE and DE counters survive submission and idle boundaries",
                      {{BufferDescriptor, 2, 1}});
}

bool MemoryWaitCanUseCeDump() {
    Libraries::VideoOut::VideoOutPort port{};
    Liverpool gpu;
    gpu.SetVoPort(&port);
    gpu.ReserveCopyBufferSpace();
    RingSlot ring;
    PacketBuffer ccb, dcb;
    const auto [lo, hi] = Address(ring.descriptor.data());
    Emit(dcb, PM4ItOpcode::WaitRegMem,
         {0x13, lo, hi, BufferDescriptor[0], std::numeric_limits<u32>::max(), 0});
    EmitDraw(dcb, ring, false);
    EmitStage(ccb, BufferDescriptor);
    Emit(ccb, PM4ItOpcode::DumpConstRam, {0x300c, 4, lo, hi});
    RunSubmits(gpu, {{dcb, {}}, {{}, ccb}});
    return CheckDraws("DE memory wait permits a CE dump without a counter",
                      {{BufferDescriptor, 0, 0}});
}

bool AsyncComputeRemainsRunnable() {
    Libraries::VideoOut::VideoOutPort port{};
    Liverpool gpu;
    gpu.SetVoPort(&port);
    gpu.ReserveCopyBufferSpace();
    RingSlot ring;
    PacketBuffer dcb, ccb, acb;
    u32 signal = 0;
    u32 read_ptr = 0;
    const auto [lo, hi] = Address(&signal);
    Emit(dcb, PM4ItOpcode::WaitRegMem, {0x13, lo, hi, 1, std::numeric_limits<u32>::max(), 0});
    EmitDraw(dcb, ring);
    EmitPublish(ccb, ring, BufferDescriptor);
    Emit(acb, PM4ItOpcode::WriteData, {2 << 8, lo, hi, 1});
    const auto slot = gpu.asc_queues.Insert(Liverpool::AscQueueInfo{
        .map_addr = reinterpret_cast<VAddr>(acb.data()),
        .read_addr = &read_ptr,
        .ring_size_dw = 256,
    });
    RunSubmits(gpu, {{dcb, ccb}}, {slot.index + 1, acb});
    return CheckDraws("ASC write releases the DE while CE is active", {{BufferDescriptor, 1, 0}}) &&
           read_ptr == acb.size();
}

} // namespace

namespace AmdGpu {

// Called at the real DrawIndexAuto dispatch point by a test-only build-time hook.
void ObserveSchedulerControlDraw(const Regs& regs, u32 ce_count, u32 de_count) {
    const auto& ud = regs.ps_program.user_data;
    const auto address = u64(ud[2]) | (u64(ud[3]) << 32);
    const auto* ring = reinterpret_cast<const RingSlot*>(address);
    draws.push_back({ring->descriptor, ce_count, de_count});
}

} // namespace AmdGpu

int main(int argc, char** argv) {
    const bool baseline = argc == 2 && std::string_view(argv[1]) == "--baseline";
    if (argc != 1 && !baseline) {
        return 2;
    }
    bool passed = true;
    for (bool copy : {false, true}) {
        EmulatorSettings.SetCopyGpuBuffers(copy);
        std::printf("Command buffer copies %s\n", copy ? "on" : "off");
        passed &= CrossSubmitReuse(baseline);
        passed &= NestedPublication(baseline);
        passed &= LaterSubmissionUnblocksWait();
        passed &= RelativeWaitFollowsDrawCounter();
        passed &= CountersSurviveIdle();
        passed &= MemoryWaitCanUseCeDump();
        passed &= AsyncComputeRemainsRunnable();
    }
    return passed ? 0 : 1;
}
