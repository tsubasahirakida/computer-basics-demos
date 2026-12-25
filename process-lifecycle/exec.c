#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(int argc, char *argv[]) {
    if (argc < 2) {
        fprintf(stderr, "使い方: exec コマンド [引数...]\n");
        return 2;
    }

    pid_t pid = fork();
    if (pid < 0) {
        perror("fork");
        return 1;
    }

    if (pid == 0) {
        printf("子 PID=%d: %s に入れ替わります\n", getpid(), argv[1]);
        fflush(stdout);
        execvp(argv[1], &argv[1]);
        perror("execvp");
        _exit(127);
    }

    int status;
    waitpid(pid, &status, 0);
    if (WIFEXITED(status)) {
        printf("親: PID=%d は終了コード %d で終わった\n",
               pid, WEXITSTATUS(status));
    } else if (WIFSIGNALED(status)) {
        printf("親: PID=%d はシグナル %d で終わった\n",
               pid, WTERMSIG(status));
    }
    return 0;
}
