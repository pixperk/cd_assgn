#include <stdio.h>
#include <stdlib.h>

long long gcd(long long a, long long b);

long long gcd(long long a, long long b) {
    long long _t0, _t1;
L0:;
    _t0 = (b != 0);
    if (!_t0) goto L1;
    long long temp = b;
    _t1 = a % b;
    b = _t1;
    a = temp;
    goto L0;
L1:;
    return a;
}

int main(void) {
    long long _t2;
    long long x = 0;
    long long y = 0;
    printf("%s", "Enter two numbers:");
    printf("\n");
    scanf("%lld", &x);
    scanf("%lld", &y);
    _t2 = gcd(x, y);
    long long result = _t2;
    printf("%s", "GCD is: ");
    printf("%lld", result);
    printf("\n");
    return 0;
}

