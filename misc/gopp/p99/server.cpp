#include <arpa/inet.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <sys/socket.h>
#include <unistd.h>

#include <cstdio>
#include <cstring>
#include <string>

static void handle_conn(int fd) {
    int one = 1;
    setsockopt(fd, IPPROTO_TCP, TCP_NODELAY, &one, sizeof(one));
    const std::string body = R"({"status":"ok","service":"gopp","value":42})";
    const std::string resp =
        "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: " +
        std::to_string(body.size()) + "\r\nConnection: keep-alive\r\n\r\n" + body;
    char buf[4096];
    std::string pending;
    for (;;) {
        size_t end = pending.find("\r\n\r\n");
        while (end == std::string::npos) {
            ssize_t n = recv(fd, buf, sizeof(buf), 0);
            if (n <= 0) {
                close(fd);
                return;
            }
            pending.append(buf, static_cast<size_t>(n));
            end = pending.find("\r\n\r\n");
        }
        pending.erase(0, end + 4);
        size_t sent = 0;
        while (sent < resp.size()) {
            ssize_t w = send(fd, resp.data() + sent, resp.size() - sent, 0);
            if (w <= 0) {
                close(fd);
                return;
            }
            sent += static_cast<size_t>(w);
        }
    }
}

int main() {
    int sfd = socket(AF_INET, SOCK_STREAM, 0);
    if (sfd < 0) return 1;
    int one = 1;
    setsockopt(sfd, SOL_SOCKET, SO_REUSEADDR, &one, sizeof(one));
    sockaddr_in addr{};
    addr.sin_family = AF_INET;
    addr.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    addr.sin_port = 0;
    if (bind(sfd, reinterpret_cast<sockaddr*>(&addr), sizeof(addr)) < 0) return 1;
    if (listen(sfd, 16) < 0) return 1;
    socklen_t len = sizeof(addr);
    getsockname(sfd, reinterpret_cast<sockaddr*>(&addr), &len);
    std::printf("127.0.0.1:%u\n", static_cast<unsigned>(ntohs(addr.sin_port)));
    std::fflush(stdout);
    for (;;) {
        int cfd = accept(sfd, nullptr, nullptr);
        if (cfd < 0) break;
        handle_conn(cfd);
    }
    close(sfd);
    return 0;
}
