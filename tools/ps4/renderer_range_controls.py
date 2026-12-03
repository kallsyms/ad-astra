#!/usr/bin/env python3
"""Compile isolated controls around supplied shadPS4 ClampRangeSize bodies.

The actual function bodies are copied into a standard-library VMA fixture.
Expected assertion failures throw in this harness. No guest, Vulkan device,
process memory or active emulator is used; production assertions are unchanged.
"""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def body(path, name):
    source = path.read_text()
    start = source.index('u64 MemoryManager::ClampRangeSize(')
    end = source.index('\n}\n', start) + 3
    return source[start:end].replace('MemoryManager::', name + '::')


PREFIX = r'''
#include <algorithm>
#include <cstdint>
#include <iostream>
#include <map>
#include <shared_mutex>
#include <stdexcept>
#include <string>
using u64 = std::uint64_t;
using VAddr = u64;
constexpr u64 operator""_GB(unsigned long long n) { return n << 30; }
#define ASSERT_MSG(value, ...) do { if (!(value)) throw std::out_of_range("assertion"); } while (0)
#define LOG_DEBUG(...) do {} while (0)
struct Area {
    u64 base, size;
    bool mapped;
    bool IsMapped() const { return mapped; }
};
struct MemoryFixture {
    std::map<u64, Area> vma_map;
    std::shared_mutex mutex;
    MemoryFixture() {
        for (Area area : {Area{0x400000, 0x1000, true}, Area{0x401000, 0x2000, true},
                          Area{0x403000, 0x1000, false}, Area{0x404000, 0x2000, true}})
            vma_map.emplace(area.base, area);
    }
    auto FindVMA(u64 address) { return std::prev(vma_map.upper_bound(address)); }
    bool IsValidMapping(u64 address) {
        const auto& last = vma_map.rbegin()->second;
        return address >= vma_map.begin()->first && address < last.base + last.size;
    }
};
struct OriginalMemory : MemoryFixture { u64 ClampRangeSize(VAddr address, u64 size); };
struct ObservedMemory : MemoryFixture { u64 ClampRangeSize(VAddr address, u64 size); };
'''

SUFFIX = r'''
template <typename Memory> void controls(const std::string& name) {
    Memory memory;
    auto check = [&](const char* label, u64 address, u64 size, u64 expected, bool rejects = false) {
        try {
            const auto result = memory.ClampRangeSize(address, size);
            if (rejects || result != expected) throw std::logic_error(label);
        } catch (const std::out_of_range&) {
            if (!rejects) throw std::logic_error(label);
        }
    };
    check("small unmapped fast path", 0x92, 256, 256);
    check("zero length fast path", 0x492, 0, 0);
    check("below threshold fast path", 0x92, (1_GB) - 1, (1_GB) - 1);
    check("observed low address 92", 0x92, 1_GB, 0, true);
    check("observed low address 492", 0x492, 4_GB, 0, true);
    check("contiguous mappings", 0x400800, 1_GB, 0x2800);
    check("stops before unmapped interval", 0x400000, 1_GB, 0x3000);
    check("last partial mapping", 0x404800, 1_GB, 0x1800);
    check("upper boundary rejection", 0x406000, 1_GB, 0, true);
    memory.vma_map.clear();
    memory.vma_map.emplace(0x400000, Area{0x400000, 2_GB, true});
    check("request bounds mapped span", 0x400000, 1_GB, 1_GB);
    std::cout << name << ": 10 controls passed\n";
}
int main() {
    controls<OriginalMemory>("original");
    controls<ObservedMemory>("observer");
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--original', type=Path, required=True)
    parser.add_argument('--candidate', type=Path, required=True)
    parser.add_argument('--output-dir', type=Path, required=True)
    parser.add_argument('--cxx', default='g++')
    args = parser.parse_args()
    args.output_dir.mkdir(parents=True, exist_ok=True)
    original = body(args.original, 'OriginalMemory')
    candidate = body(args.candidate, 'ObservedMemory')
    source = PREFIX + original + candidate + SUFFIX
    cpp = args.output_dir / 'range_controls.cpp'
    binary = args.output_dir / 'range_controls'
    cpp.write_text(source)
    subprocess.run([args.cxx, '-std=c++20', '-Wall', '-Wextra', '-Werror', '-pthread',
                    str(cpp), '-o', str(binary)], check=True)
    result = subprocess.run([str(binary)], text=True, capture_output=True, check=True)
    record = dict(version=1, controls_per_body=10, result=result.stdout.strip(),
                  original_body_sha256=hashlib.sha256(original.encode()).hexdigest(),
                  candidate_body_sha256=hashlib.sha256(candidate.encode()).hexdigest(),
                  harness_sha256=hashlib.sha256(source.encode()).hexdigest(),
                  limits=('Synthetic VMA fixture using actual supplied function bodies. '
                          'The two observed addresses use synthetic large sizes because actual '
                          'request sizes/callers were not logged. This is not a root-cause fix '
                          'or native renderer acceptance.'))
    (args.output_dir / 'validation.json').write_text(json.dumps(record, indent=2) + '\n')
    print(result.stdout, end='')


if __name__ == '__main__':
    main()
