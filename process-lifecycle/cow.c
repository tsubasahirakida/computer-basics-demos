#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int value = 100;

int main(void) {
    printf("fork の前  番地=%p 値=%d\n", (void *)&value, value);
    fflush(stdout);

    pid_t pid = fork();
    if (pid < 0) {
        perror("fork");
        return 1;
    }

    if (pid == 0) {
        value = 200;
        printf("子が書いた 番地=%p 値=%d\n", (void *)&value, value);
        return 0;
    }

    waitpid(pid, NULL, 0);
    printf("親が読んだ 番地=%p 値=%d\n", (void *)&value, value);
    return 0;
}
