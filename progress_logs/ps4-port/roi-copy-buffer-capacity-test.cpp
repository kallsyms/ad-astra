#include <algorithm>
#include <cassert>
#include <cstdint>
#include <iostream>
#include <span>
#include <vector>
int main() {
    constexpr std::size_t bytes = 64 * 1024 * 1024;
    constexpr std::size_t legal_packet_words = 0x3ffffc / sizeof(uint32_t);
    static_assert(legal_packet_words * sizeof(uint32_t) > 2 * 1024 * 1024);
    for (int arena = 0; arena < 2; ++arena) {
        std::vector<uint32_t> storage;
        storage.reserve(bytes / sizeof(uint32_t));
        auto* fixed = storage.data();
        std::vector<std::span<const uint32_t>> pending;
        std::size_t offset = 0;
        for (uint32_t submission = 1; submission <= 16; ++submission) {
            assert(offset + legal_packet_words <= storage.capacity());
            storage.resize(offset + legal_packet_words);
            std::fill(storage.begin() + offset, storage.end(), submission);
            pending.emplace_back(storage.data() + offset, legal_packet_words);
            offset += legal_packet_words;
            assert(storage.data() == fixed);
            for (std::size_t i = 0; i < pending.size(); ++i) {
                assert(pending[i].front() == i + 1);
                assert(pending[i].back() == i + 1);
            }
        }
        assert(offset + legal_packet_words > storage.capacity());
    }
    std::cout << "PASS: two bounded64MiB arenas retain stable pending spans across16 maximum legal DCB-sized packets; overflow remains bounded\n";
}
