#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <string>
#include <vector>

struct Record {
    int64_t id = 0;
    int64_t score = 0;
    bool active = false;
    int64_t tag_len = 0;
};

struct Parser {
    const uint8_t* b;
    size_t len;
    size_t pos = 0;

    void skip_ws() {
        while (pos < len) {
            uint8_t c = b[pos];
            if (c == ' ' || c == '\n' || c == '\r' || c == '\t') {
                ++pos;
            } else {
                break;
            }
        }
    }

    std::string parse_string() {
        skip_ws();
        ++pos; // '"'
        size_t start = pos;
        while (b[pos] != '"') {
            ++pos;
        }
        std::string s(reinterpret_cast<const char*>(b + start), pos - start);
        ++pos;
        return s;
    }

    int64_t parse_int() {
        skip_ws();
        bool neg = false;
        if (b[pos] == '-') {
            neg = true;
            ++pos;
        }
        int64_t v = 0;
        while (pos < len && b[pos] >= '0' && b[pos] <= '9') {
            v = v * 10 + (b[pos] - '0');
            ++pos;
        }
        return neg ? -v : v;
    }

    bool parse_bool() {
        skip_ws();
        if (b[pos] == 't') {
            pos += 4;
            return true;
        }
        pos += 5;
        return false;
    }
};

static std::vector<Record> parse_records(const uint8_t* data, size_t len) {
    Parser p{data, len, 0};
    p.skip_ws();
    ++p.pos; // '['
    std::vector<Record> out;
    for (;;) {
        p.skip_ws();
        if (p.b[p.pos] == ']') {
            ++p.pos;
            break;
        }
        ++p.pos; // '{'
        Record r;
        for (;;) {
            std::string key = p.parse_string();
            p.skip_ws();
            ++p.pos; // ':'
            if (key == "id") {
                r.id = p.parse_int();
            } else if (key == "score") {
                r.score = p.parse_int();
            } else if (key == "active") {
                r.active = p.parse_bool();
            } else if (key == "tag") {
                r.tag_len = static_cast<int64_t>(p.parse_string().size());
            }
            p.skip_ws();
            if (p.b[p.pos] == ',') {
                ++p.pos;
                continue;
            }
            if (p.b[p.pos] == '}') {
                ++p.pos;
                break;
            }
        }
        out.push_back(r);
        p.skip_ws();
        if (p.b[p.pos] == ',') {
            ++p.pos;
        }
    }
    return out;
}

static std::string build_input(int n) {
    std::string s;
    s.reserve(static_cast<size_t>(n) * 64);
    s.push_back('[');
    char buf[128];
    for (int i = 0; i < n; ++i) {
        if (i > 0) {
            s.push_back(',');
        }
        const char* active = (i % 3 == 0) ? "true" : "false";
        int score = ((i * 37 + 11) % 10000) - 2500;
        int len = std::snprintf(buf, sizeof(buf),
            "{\"id\":%d,\"score\":%d,\"active\":%s,\"tag\":\"item_%d\"}",
            i, score, active, i % 97);
        s.append(buf, static_cast<size_t>(len));
    }
    s.push_back(']');
    return s;
}

int main(int argc, char** argv) {
    int n = argc > 1 ? std::atoi(argv[1]) : 5000;
    std::string data = build_input(n);
    const auto start = std::chrono::steady_clock::now();
    int64_t total = 0;
    for (int iter = 0; iter < 20; ++iter) {
        const uint8_t* ptr = reinterpret_cast<const uint8_t*>(data.data());
        size_t len = data.size();
        asm volatile("" : "+r"(ptr), "+r"(len) : : "memory");
        auto recs = parse_records(ptr, len);
        for (const auto& r : recs) {
            total += r.id + r.score + r.tag_len;
            if (r.active) {
                ++total;
            }
        }
    }
    const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
        std::chrono::steady_clock::now() - start).count();
    std::printf("%lld %lld\n", static_cast<long long>(elapsed), static_cast<long long>(total));
    return 0;
}
