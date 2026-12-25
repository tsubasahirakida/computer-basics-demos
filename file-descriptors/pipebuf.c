// 誰も読まないパイプに、あと何バイト書けるかを数える。
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <unistd.h>

int main(void) {
    int p[2];
    if (pipe(p) < 0) {
        perror("pipe");
        return 1;
    }
    // 書けないときに待たず、エラーを返すようにする
    fcntl(p[1], F_SETFL, O_NONBLOCK);

    char buf[1024] = {0};
    long total = 0;
    ssize_t n;
    while ((n = write(p[1], buf, sizeof(buf))) > 0) {
        total += n;
    }
    if (errno == EAGAIN) {
        printf("%ld バイト書いたところで、これ以上書けなくなった\n", total);
        return 0;
    }
    perror("write");
    return 1;
}
