#include <stdio.h>
#include <unistd.h>

int main(void) {
    pid_t pid = fork();
    if (pid < 0) {
        perror("fork");
        return 1;
    }

    if (pid == 0) {
        printf("子: 親は PID=%d\n", getppid());
        fflush(stdout);
        sleep(2);
        printf("子: 2秒後の親は PID=%d\n", getppid());
        return 0;
    }

    sleep(1);
    printf("親 PID=%d: 子を待たずに終わります\n", getpid());
    return 0;
}
