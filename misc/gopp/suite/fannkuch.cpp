#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <utility>
#include <vector>

static std::pair<int64_t, int64_t> fannkuch(int n) {
    std::vector<int> perm(n), perm1(n), count(n);
    for (int i = 0; i < n; ++i) {
        perm1[i] = i;
    }
    int64_t max_flips = 0;
    int64_t checksum = 0;
    int64_t perm_count = 0;
    int r = n;
    for (;;) {
        while (r != 1) {
            count[r - 1] = r;
            --r;
        }
        std::copy(perm1.begin(), perm1.end(), perm.begin());
        int64_t flips = 0;
        for (;;) {
            int k = perm[0];
            if (k == 0) {
                break;
            }
            for (int i = 0, j = k; i < j; ++i, --j) {
                std::swap(perm[i], perm[j]);
            }
            ++flips;
        }
        if (flips > max_flips) {
            max_flips = flips;
        }
        if ((perm_count & 1) == 0) {
            checksum += flips;
        } else {
            checksum -= flips;
        }
        for (;;) {
            if (r == n) {
                return {checksum, max_flips};
            }
            int p0 = perm1[0];
            for (int i = 0; i < r; ++i) {
                perm1[i] = perm1[i + 1];
            }
            perm1[r] = p0;
            if (--count[r] > 0) {
                break;
            }
            ++r;
        }
        ++perm_count;
    }
}

int main(int argc, char** argv) {
    int n = argc > 1 ? std::atoi(argv[1]) : 9;
    const auto start = std::chrono::steady_clock::now();
    auto [checksum, max_flips] = fannkuch(n);
    const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - start).count();
    std::printf("%lld %lld:%lld\n", static_cast<long long>(elapsed),
                static_cast<long long>(checksum), static_cast<long long>(max_flips));
    return 0;
}
