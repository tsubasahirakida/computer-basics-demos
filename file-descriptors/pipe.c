// シェルの "ls | wc -l" を再現する。
// 引数に leak を付けると、親がパイプを閉じ忘れる。
// その場合も 10 秒後に親が閉じるので、必ず終わる。
#include <stdio.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

// 子を1つ作り、from の fd を to の番号に付け替えてから cmd に入れ替える
static pid_t spawn(int from, int to, int p[2], char *const cmd[]) {
    pid_t pid = fork();
    if (pid < 0) {
        perror("fork");
        _exit(1);
    }
    if (pid == 0) {
        dup2(from, to);
        close(p[0]);
        close(p[1]);
        execvp(cmd[0], cmd);
        perror("execvp");
        _exit(127);
    }
    return pid;
}

int main(int argc, char *argv[]) {
    int leak = argc > 1 && strcmp(argv[1], "leak") == 0;

    int p[2];
    if (pipe(p) < 0) {
        perror("pipe");
        return 1;
    }
    fprintf(stderr, "pipe: 読む側 fd=%d 書く側 fd=%d\n", p[0], p[1]);

    char *const ls[] = {"ls", NULL};
    char *const wc[] = {"wc", "-l", NULL};
    pid_t left = spawn(p[1], 1, p, ls);
    pid_t right = spawn(p[0], 0, p, wc);

    if (!leak) {
        close(p[0]);
        close(p[1]);
    }

    waitpid(left, NULL, 0);
    fprintf(stderr, "ls は終わった\n");

    if (leak) {
        fprintf(stderr, "wc（PID %d）の終わりを 10 秒待つ\n", right);
        for (int i = 0; i < 100; i++) {
            if (waitpid(right, NULL, WNOHANG) == right) {
                return 0;
            }
            usleep(100 * 1000);
        }
        fprintf(stderr, "wc はまだ終わらない。親がパイプを閉じる\n");
        close(p[0]);
        close(p[1]);
    }

    waitpid(right, NULL, 0);
    fprintf(stderr, "wc は終わった\n");
    return 0;
}
