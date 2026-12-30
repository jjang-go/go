#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdlib>
#include <iostream>
#include <vector>

[[gnu::noinline]] static uint64_t sum(const uint8_t* data, size_t size) {
    uint64_t total = 0;
    for (size_t i = 0; i < size; ++i) {
        total += data[i];
    }
    return total;
}

int main(int argc, char** argv) {
    if (argc < 2) {
        return 1;
    }
    const size_t size = std::strtoull(argv[1], nullptr, 10);
    std::vector<uint8_t> data(size);
    for (size_t i = 0; i < size; ++i) {
        data[i] = static_cast<uint8_t>(i * 37 + 11);
    }
    const size_t iterations = std::min<size_t>(2000000, 67108864 / size);
    uint64_t sink = 0;
    const auto start = std::chrono::steady_clock::now();
    for (size_t i = 0; i < iterations; ++i) {
        const uint8_t* ptr = data.data();
        size_t len = size;
        asm volatile("" : "+r"(ptr), "+r"(len) : : "memory");
        sink += sum(ptr, len);
    }
    const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - start).count();
    std::cout << elapsed << ' ' << sink << '\n';
    return 0;
}
