#include <chrono>
#include <cmath>
#include <cstdio>
#include <cstdlib>
#include <vector>

static inline double eval_a(int i, int j) {
    return 1.0 / static_cast<double>((i + j) * (i + j + 1) / 2 + i + 1);
}

static void mult_av(const std::vector<double>& v, std::vector<double>& out) {
    const int n = static_cast<int>(v.size());
    for (int i = 0; i < n; ++i) {
        double sum = 0.0;
        for (int j = 0; j < n; ++j) {
            sum += eval_a(i, j) * v[j];
        }
        out[i] = sum;
    }
}

static void mult_atv(const std::vector<double>& v, std::vector<double>& out) {
    const int n = static_cast<int>(v.size());
    for (int i = 0; i < n; ++i) {
        double sum = 0.0;
        for (int j = 0; j < n; ++j) {
            sum += eval_a(j, i) * v[j];
        }
        out[i] = sum;
    }
}

static void mult_at_av(const std::vector<double>& v, std::vector<double>& out, std::vector<double>& tmp) {
    mult_av(v, tmp);
    mult_atv(tmp, out);
}

int main(int argc, char** argv) {
    int n = argc > 1 ? std::atoi(argv[1]) : 500;
    std::vector<double> u(n, 1.0), v(n, 0.0), tmp(n, 0.0);
    const auto start = std::chrono::steady_clock::now();
    for (int i = 0; i < 10; ++i) {
        mult_at_av(u, v, tmp);
        mult_at_av(v, u, tmp);
    }
    double vbv = 0.0, vv = 0.0;
    for (int i = 0; i < n; ++i) {
        vbv += u[i] * v[i];
        vv += v[i] * v[i];
    }
    const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - start).count();
    std::printf("%lld %.9f\n", static_cast<long long>(elapsed), std::sqrt(vbv / vv));
    return 0;
}
