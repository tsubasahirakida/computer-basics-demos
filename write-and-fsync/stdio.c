#include <stdio.h>
#include <unistd.h>

int main(void) {
    printf("1 printf\n");
    write(1, "2 write\n", 8);
    return 0;
}
