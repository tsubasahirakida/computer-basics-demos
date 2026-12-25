#include <stdio.h>
#include <stdlib.h>
#include <sys/resource.h>
#include <unistd.h>

#define SIZE (256L * 1024 * 1024)

static void report(const char *label) {
    struct rusage ru;
    getrusage(RUSAGE_SELF, &ru);
    printf("--- %s ---\n", label);
    printf("minflt: %ld\n", ru.ru_minflt);
    fflush(stdout);
    char cmd[64];
    snprintf(cmd, sizeof cmd, "ps -o pid,rss,vsz -p %d", getpid());
    system(cmd);
}

int main(void) {
    long page = sysconf(_SC_PAGESIZE);
    printf("page size: %ld, pages in 256MB: %ld\n", page, SIZE / page);
    report("start");

    volatile char *p = malloc(SIZE);
    if (p == NULL) {
        return 1;
    }
    report("after malloc");
    printf("Enter\n");
    getchar();

    for (long i = 0; i < SIZE; i += page) {
        p[i] = 1;
    }
    report("after touch");
    printf("Enter\n");
    getchar();
    return 0;
}
