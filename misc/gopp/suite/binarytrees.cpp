#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <memory>

struct Node {
    std::unique_ptr<Node> left;
    std::unique_ptr<Node> right;
};

static std::unique_ptr<Node> make_tree(int depth) {
    if (depth <= 0) {
        return std::make_unique<Node>();
    }
    auto n = std::make_unique<Node>();
    n->left = make_tree(depth - 1);
    n->right = make_tree(depth - 1);
    return n;
}

static int64_t check_tree(const Node* n) {
    if (!n->left) {
        return 1;
    }
    return 1 + check_tree(n->left.get()) + check_tree(n->right.get());
}

int main(int argc, char** argv) {
    int max_depth = argc > 1 ? std::atoi(argv[1]) : 14;
    constexpr int min_depth = 4;
    if (max_depth < min_depth + 2) {
        max_depth = min_depth + 2;
    }
    const auto start = std::chrono::steady_clock::now();
    int64_t total = check_tree(make_tree(max_depth + 1).get());
    auto long_lived = make_tree(max_depth);
    for (int depth = min_depth; depth <= max_depth; depth += 2) {
        int iters = 1 << (max_depth - depth + min_depth);
        for (int i = 0; i < iters; ++i) {
            total += check_tree(make_tree(depth).get());
        }
    }
    total += check_tree(long_lived.get());
    const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - start).count();
    std::printf("%lld %lld\n", static_cast<long long>(elapsed), static_cast<long long>(total));
    return 0;
}
