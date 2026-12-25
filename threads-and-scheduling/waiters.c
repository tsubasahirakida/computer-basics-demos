// 同じ仕事を持つスレッドを N 本作り、全部が終わるまでの時間を測る。
// 使い方: ./waiters wait|cpu N
//   wait: 各スレッドは 100 ミリ秒待つだけ
//   cpu:  各スレッドは 3000万回の掛け算をする
#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/time.h>
#include <unistd.h>

static volatile unsigned long sink;

static void *wait_task(void *arg) {
    (void)arg;
    usleep(100 * 1000);
    return NULL;
}

static void *cpu_task(void *arg) {
    unsigned long x = (unsigned long)arg + 1;
    for (long i = 0; i < 30000000; i++) {
        x = x * 6364136223846793005UL + 1;
    }
    sink = x;
    return NULL;
}

static double now(void) {
    struct timeval tv;
    gettimeofday(&tv, NULL);
    return tv.tv_sec + tv.tv_usec / 1e6;
}

int main(int argc, char *argv[]) {
    if (argc != 3 || (strcmp(argv[1], "wait") != 0 && strcmp(argv[1], "cpu") != 0)) {
        fprintf(stderr, "使い方: %s wait|cpu 本数\n", argv[0]);
        return 2;
    }
    void *(*task)(void *) = strcmp(argv[1], "wait") == 0 ? wait_task : cpu_task;
    int n = atoi(argv[2]);
    if (n < 1 || n > 1000) {
        fprintf(stderr, "本数は 1〜1000\n");
        return 2;
    }

    pthread_t *t = malloc(sizeof(pthread_t) * n);
    double start = now();
    for (long i = 0; i < n; i++) {
        if (pthread_create(&t[i], NULL, task, (void *)i) != 0) {
            fprintf(stderr, "pthread_create に失敗（%ld 本目）\n", i + 1);
            return 1;
        }
    }
    for (int i = 0; i < n; i++) {
        pthread_join(t[i], NULL);
    }
    printf("%s %d本: %.2f秒\n", argv[1], n, now() - start);
    free(t);
    return 0;
}
