#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    printf("fork の前: PID=%d\n", getpid());
    fflush(stdout);

    pid_t pid = fork();
    if (pid < 0) {
        perror("fork");
        return 1;
    }

    printf("fork の後: PID=%d 親=%d fork の戻り値=%d\n",
           getpid(), getppid(), pid);

    if (pid > 0) {
        waitpid(pid, NULL, 0);
    }
    return 0;
}
