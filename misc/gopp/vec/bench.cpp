#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <vector>

[[gnu::noinline]] static void vec_add(double* __restrict c, const double* __restrict a, const double* __restrict b, size_t n) {
    for (size_t i = 0; i < n; ++i) {
        c[i] = a[i] + b[i];
    }
}

[[gnu::noinline]] static void vec_mul(double* __restrict c, const double* __restrict a, const double* __restrict b, size_t n) {
    for (size_t i = 0; i < n; ++i) {
        c[i] = a[i] * b[i];
    }
}

[[gnu::noinline]] static int64_t vec_sum_i64(const int64_t* a, size_t n) {
    int64_t s = 0;
    for (size_t i = 0; i < n; ++i) {
        s += a[i];
    }
    return s;
}

int main(int argc, char** argv) {
    const char* op = argv[1];
    const size_t n = std::strtoull(argv[2], nullptr, 10);
    const size_t iters = std::max<size_t>(10, 4194304 / n);

    if (std::strcmp(op, "vadd") == 0 || std::strcmp(op, "vmul") == 0) {
        const bool is_add = std::strcmp(op, "vadd") == 0;
        std::vector<double> a(n), b(n), c(n, 0.0);
        for (size_t i = 0; i < n; ++i) {
            a[i] = static_cast<double>((i * 17 + 3) % 1024) * 0.25;
            b[i] = static_cast<double>((i * 31 + 7) % 1024) * 0.125;
        }
        const auto start = std::chrono::steady_clock::now();
        double sink = 0.0;
        for (size_t it = 0; it < iters; ++it) {
            double* cp = c.data();
            const double* ap = a.data();
            const double* bp = b.data();
            asm volatile("" : "+r"(cp), "+r"(ap), "+r"(bp) : : "memory");
            if (is_add) {
                vec_add(cp, ap, bp, n);
            } else {
                vec_mul(cp, ap, bp, n);
            }
            sink += c[it % n];
        }
        const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
            std::chrono::steady_clock::now() - start).count();
        std::printf("%lld %.6f\n", static_cast<long long>(elapsed), sink);
    } else if (std::strcmp(op, "sumi64") == 0) {
        std::vector<int64_t> a(n);
        for (size_t i = 0; i < n; ++i) {
            a[i] = static_cast<int64_t>((i * 37 + 11) % 10000) - 5000;
        }
        const auto start = std::chrono::steady_clock::now();
        int64_t sink = 0;
        for (size_t it = 0; it < iters; ++it) {
            const int64_t* ap = a.data();
            asm volatile("" : "+r"(ap) : : "memory");
            sink += vec_sum_i64(ap, n);
        }
        const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
            std::chrono::steady_clock::now() - start).count();
        std::printf("%lld %lld\n", static_cast<long long>(elapsed), static_cast<long long>(sink));
    } else {
        return 1;
    }
    return 0;
}
