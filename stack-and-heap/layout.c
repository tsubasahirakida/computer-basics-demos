#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>

int counter = 1;

int main(void) {
    int local = 2;
    char *small = malloc(64);
    char *large = malloc(16 * 1024 * 1024);
    if (small == NULL || large == NULL) {
        return 1;
    }
    small[0] = 1;
    large[0] = 1;

    printf("PID:    %d\n", getpid());
    printf("code:   %p (main)\n", (void *)main);
    printf("data:   %p (counter)\n", (void *)&counter);
    printf("small:  %p (malloc 64B)\n", (void *)small);
    printf("large:  %p (malloc 16MB)\n", (void *)large);
    printf("stack:  %p (local)\n", (void *)&local);
    printf("Enter\n");
    fflush(stdout);
    getchar();

    free(small);
    free(large);
    return 0;
}
