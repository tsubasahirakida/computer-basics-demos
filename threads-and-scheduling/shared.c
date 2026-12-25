// スレッドは同じメモリを見る。第13章の cow.c（fork）と並べて読む。
#include <pthread.h>
#include <stdio.h>

int value = 100;

static void *worker(void *arg) {
    (void)arg;
    int local = 0;
    value = 200;
    printf("新しいスレッド value の番地=%p 値=%d  local の番地=%p\n",
           (void *)&value, value, (void *)&local);
    return NULL;
}

int main(void) {
    int local = 0;
    printf("最初のスレッド value の番地=%p 値=%d  local の番地=%p\n",
           (void *)&value, value, (void *)&local);

    pthread_t t;
    if (pthread_create(&t, NULL, worker, NULL) != 0) {
        fprintf(stderr, "pthread_create に失敗\n");
        return 1;
    }
    pthread_join(t, NULL);

    printf("最初のスレッドが読み直す value の値=%d\n", value);
    return 0;
}
