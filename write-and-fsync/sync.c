#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

#define COUNT 1000
#define SIZE 4096

static double now(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return ts.tv_sec + ts.tv_nsec / 1e9;
}

// mode 0: write だけ、1: 毎回 fsync、2: 毎回 F_FULLFSYNC
static void run(const char *name, const char *path, int mode) {
    char buf[SIZE];
    memset(buf, 'a', SIZE);
    int fd = open(path, O_WRONLY | O_CREAT | O_TRUNC, 0644);
    if (fd < 0) { perror("open"); exit(1); }

    double start = now();
    for (int i = 0; i < COUNT; i++) {
        if (write(fd, buf, SIZE) != SIZE) { perror("write"); exit(1); }
        if (mode == 1 && fsync(fd) != 0) { perror("fsync"); exit(1); }
        if (mode == 2 && fcntl(fd, F_FULLFSYNC) != 0) { perror("F_FULLFSYNC"); exit(1); }
    }
    double sec = now() - start;

    printf("%-12s 合計 %8.1f ms  1回あたり %8.1f us\n",
           name, sec * 1000, sec * 1e6 / COUNT);
    close(fd);
    unlink(path);
}

int main(void) {
    const char *tmp = getenv("TMPDIR");
    char dir[1024], path[1100];
    snprintf(dir, sizeof dir, "%s/sync-XXXXXX", tmp ? tmp : "/tmp");
    if (mkdtemp(dir) == NULL) { perror("mkdtemp"); return 1; }
    snprintf(path, sizeof path, "%s/data", dir);

    run("write", path, 0);
    run("fsync", path, 1);
    run("F_FULLFSYNC", path, 2);

    rmdir(dir);
    return 0;
}
