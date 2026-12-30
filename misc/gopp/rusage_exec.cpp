#include <fcntl.h>
#include <sys/resource.h>
#include <sys/wait.h>
#include <unistd.h>

#include <cstdio>

// Lightweight exec wrapper (~1 MiB RSS) so wait4 ru_maxrss reflects the child
// process rather than inheriting Python's ~15 MiB RSS across fork().
int main(int argc, char** argv) {
    if (argc < 2) {
        return 2;
    }
    pid_t pid = fork();
    if (pid < 0) {
        return 3;
    }
    if (pid == 0) {
        int devnull = open("/dev/null", O_WRONLY);
        if (devnull >= 0) {
            dup2(devnull, STDOUT_FILENO);
            close(devnull);
        }
        execvp(argv[1], &argv[1]);
        _exit(127);
    }
    int status = 0;
    rusage ru{};
    if (wait4(pid, &status, 0, &ru) < 0) {
        return 4;
    }
    if (!WIFEXITED(status) || WEXITSTATUS(status) != 0) {
        return 5;
    }
    long rss = ru.ru_maxrss;
#ifdef __APPLE__
    rss /= 1024;
#endif
    std::printf("%ld\n", rss);
    return 0;
}
