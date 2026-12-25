long add(long a, long b) {
    return a + b;
}

long sum(long *a, long n) {
    long s = 0;
    for (long i = 0; i < n; i++) {
        s += a[i];
    }
    return s;
}
