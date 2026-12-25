#include <stdio.h>
#include <stdlib.h>

static long dive(long depth, long max) {
    volatile char buf[1024];
    buf[0] = (char)depth;
    if (depth % 1000 == 0) {
        printf("depth %ld, %p\n", depth, (void *)buf);
        fflush(stdout);
    }
    if (depth == max) {
        return buf[0];
    }
    return dive(depth + 1, max) + buf[0];
}

int main(int argc, char **argv) {
    long max = 100000;
    if (argc > 1) {
        max = atol(argv[1]);
    }
    dive(1, max);
    printf("done: %ld\n", max);
    return 0;
}
