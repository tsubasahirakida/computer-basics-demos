#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    pid_t pid = fork();
    if (pid < 0) {
        perror("fork");
        return 1;
    }

    if (pid == 0) {
        return 7;
    }

    printf("親 PID=%d 子 PID=%d（30秒後に wait します）\n", getpid(), pid);
    fflush(stdout);
    sleep(30);

    int status;
    waitpid(pid, &status, 0);
    printf("wait した: 子の終了コード %d\n", WEXITSTATUS(status));
    return 0;
}
