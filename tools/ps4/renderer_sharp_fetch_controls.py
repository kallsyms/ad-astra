#!/usr/bin/env python3
"""Exercise supplied SharpFetch/ConstructSharpFetch source without a GPU.

The IR-value adapter supplies only independently specified immediate words and
flattened-buffer locations. The production fetch and constructor bodies are
compiled unchanged apart from distinct constructor names.
"""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def constructor(path, name):
    text = path.read_text()
    start = text.index('template <typename T>\nSharpFetch<T> ConstructSharpFetch(')
    end = text.index('\n}\n', start) + 3
    return text[start:end].replace('ConstructSharpFetch(', name + '(')


PREFIX = r'''
#include <array>
#include <cstdint>
#include <cstring>
#include <iostream>
#include <stdexcept>
#include <string>
using u8 = std::uint8_t;
using u16 = std::uint16_t;
using u32 = std::uint32_t;
using SharpLocation = u16;
constexpr SharpLocation UNKNOWN_LOCATION = 0xffff;
'''

ADAPTER = r'''
struct SourceWord {
    bool immediate;
    u32 value;
    bool IsImmediate() const { return immediate; }
    u32 U32() const { return value; }
    const SourceWord* Inst() const { return this; }
};
struct SharpReference {
    u32 num_dwords;
    std::array<SourceWord, 8> dwords{};
};
SharpLocation SharpLocationFromSource(const SourceWord* word) { return word->value; }
struct Words4 { std::array<u32, 4> values; };
struct Words8 { std::array<u32, 8> values; };
'''

SUFFIX = r'''
template <typename Words, typename Factory>
bool matches(const SharpReference& source, Factory factory, bool invalid = false) {
    const std::array<u32, 16> flat{0x92, 0, 0xffffffff, 0, 40, 50, 60, 70,
                                  80, 90, 100, 110, 120, 130, 140, 150};
    Words actual{};
    const auto fetch = factory(source);
    const bool loaded = fetch.Fetch(flat.data(), &actual);
    if (invalid) return !loaded;
    if (!loaded) return false;
    Words expected{};
    for (u32 i = 0; i < source.num_dwords; ++i)
        expected.values[i] = source.dwords[i].immediate ? source.dwords[i].value
                                                       : flat.at(source.dwords[i].value);
    return expected.values == actual.values;
}
int main() {
    SharpReference mixed{4, {{{true, 0}, {false, 1}, {false, 2}, {false, 3}}}};
    SharpReference contiguous{4, {{{false, 4}, {false, 5}, {false, 6}, {false, 7}}}};
    SharpReference scattered{4, {{{false, 4}, {false, 8}, {false, 6}, {false, 10}}}};
    SharpReference middle{4, {{{false, 4}, {true, 0x1234}, {false, 6}, {false, 7}}}};
    SharpReference constants{4, {{{true, 1}, {true, 2}, {true, 3}, {true, 4}}}};
    SharpReference invalid{4, {{{false, UNKNOWN_LOCATION}, {false, 5}, {false, 6}, {false, 7}}}};
    SharpReference partial{3, {{{false, 4}, {false, 5}, {false, 6}}}};
    SharpReference eight{8, {{{false, 4}, {false, 5}, {false, 6}, {false, 7},
                              {false, 8}, {false, 9}, {false, 10}, {false, 11}}}};
    const auto original = [](const auto& source) { return ConstructOriginal<Words4>(source); };
    const auto fixed = [](const auto& source) { return ConstructFixed<Words4>(source); };
    if (matches<Words4>(mixed, original) || matches<Words4>(partial, original))
        throw std::logic_error("baseline failed to reproduce the two promotion errors");
    for (const auto& source : {mixed, contiguous, scattered, middle, constants, partial})
        if (!matches<Words4>(source, fixed)) throw std::logic_error("candidate changed descriptor words");
    if (!matches<Words4>(invalid, fixed, true)) throw std::logic_error("invalid source was accepted");
    if (!matches<Words8>(eight, [](const auto& source) { return ConstructFixed<Words8>(source); }))
        throw std::logic_error("full eight-word load changed");
    std::cout << "baseline: immediate-first and partial-width promotion errors reproduced\n"
                 "candidate: 8 descriptor word-preservation/invalid-source controls passed\n";
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--resource-header', type=Path, required=True)
    parser.add_argument('--original', type=Path, required=True)
    parser.add_argument('--candidate', type=Path, required=True)
    parser.add_argument('--output-dir', type=Path, required=True)
    parser.add_argument('--cxx', default='g++')
    args = parser.parse_args()
    header = args.resource_header.read_text()
    start = header.index('template <typename T>\nstruct SharpFetch {')
    end = header.index('\nenum class SharpFetchPostOp', start)
    fetch = header[start:end]
    original = constructor(args.original, 'ConstructOriginal')
    candidate = constructor(args.candidate, 'ConstructFixed')
    code = PREFIX + fetch + ADAPTER + original + candidate + SUFFIX
    args.output_dir.mkdir(parents=True, exist_ok=True)
    cpp, binary = args.output_dir / 'sharp_controls.cpp', args.output_dir / 'sharp_controls'
    cpp.write_text(code)
    subprocess.run([args.cxx, '-std=c++20', '-Wall', '-Wextra', '-Werror', str(cpp), '-o',
                    str(binary)], check=True)
    result = subprocess.run([str(binary)], capture_output=True, text=True, check=True)
    proof = dict(version=1, controls=8, result=result.stdout.strip(),
                 fetch_source_sha256=hashlib.sha256(fetch.encode()).hexdigest(),
                 original_constructor_sha256=hashlib.sha256(original.encode()).hexdigest(),
                 candidate_constructor_sha256=hashlib.sha256(candidate.encode()).hexdigest(),
                 harness_sha256=hashlib.sha256(code.encode()).hexdigest(),
                 limits=('Actual fetch/constructor bodies with a controlled IR-value adapter. '
                         'Synthetic descriptor can turn intended null base0 into flatword0=0x92 '
                         'on the baseline. Native Walls crash attribution remains separate.'))
    (args.output_dir / 'validation.json').write_text(json.dumps(proof, indent=2) + '\n')
    print(result.stdout, end='')


if __name__ == '__main__':
    main()
