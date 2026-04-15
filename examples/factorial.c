#include <stdio.h>
#include <stdlib.h>

long long factorial(long long n);

long long factorial(long long n) {
    long long _t0, _t1, _t2, _t3;
    _t0 = (n <= 1);
    if (!_t0) goto L0;
    return 1;
L0:;
    _t1 = n - 1;
    _t2 = factorial(_t1);
    _t3 = n * _t2;
    return _t3;
}

int main(void) {
    long long _t4;
    long long num = 0;
    printf("%s", "Enter a number:");
    printf("\n");
    scanf("%lld", &num);
    _t4 = factorial(num);
    long long result = _t4;
    printf("%s", "Factorial: ");
    printf("%lld", result);
    printf("\n");
    return 0;
}

