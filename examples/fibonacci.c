#include <stdio.h>
#include <stdlib.h>


int main(void) {
    long long _t0, _t1, _t2, _t3, _t4, _t5, _t6, _t7, _t8, _t9;
    long long n = 0;
    printf("%s", "Enter number of Fibonacci terms:");
    printf("\n");
    scanf("%lld", &n);
    long long fib[50];
    fib[0] = 0;
    fib[1] = 1;
    long long i = 2;
L0:;
    _t0 = (i < n);
    if (!_t0) goto L1;
    _t1 = i - 1;
    _t2 = fib[_t1];
    _t3 = i - 2;
    _t4 = fib[_t3];
    _t5 = _t2 + _t4;
    fib[i] = _t5;
    _t6 = i + 1;
    i = _t6;
    goto L0;
L1:;
    long long j = 0;
L2:;
    _t7 = (j < n);
    if (!_t7) goto L3;
    _t8 = fib[j];
    printf("%lld", _t8);
    printf("\n");
    _t9 = j + 1;
    j = _t9;
    goto L2;
L3:;
    return 0;
}

