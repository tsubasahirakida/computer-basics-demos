// シェルの "コマンド > ファイル" を再現する。
// 使い方: ./redirect 出力先 コマンド 引数...
#include <fcntl.h>
#include <stdio.h>
#include <unistd.h>

int main(int argc, char *argv[]) {
    if (argc < 3) {
        fprintf(stderr, "使い方: %s 出力先 コマンド 引数...\n", argv[0]);
        return 2;
    }

    int fd = open(argv[1], O_WRONLY | O_CREAT | O_TRUNC, 0644);
    if (fd < 0) {
        perror("open");
        return 1;
    }
    fprintf(stderr, "開いたファイルの fd = %d\n", fd);

    if (dup2(fd, 1) < 0) {
        perror("dup2");
        return 1;
    }
    close(fd);

    execvp(argv[2], &argv[2]);
    perror("execvp");
    return 127;
}
