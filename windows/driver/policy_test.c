#include <assert.h>
#include "policy.h"
int main(void) {
    RX64 c = RxPack(1300,2700,49326);
    assert(c && (RX16)c == 49326 && ((c>>16)&0xffffff)==2700);
    for (int p=0; p<256; ++p) {
        assert(RxEligible(c,1300,(RX8)p,0,0) == (p==6 || p==17));
    }
    assert(!RxEligible(c,2700,6,0,0));
    assert(!RxEligible(c,1301,17,0,0));
    assert(!RxEligible(c,1300,17,1,0));
    assert(!RxEligible(c,1300,6,0,1));
    assert(!RxEligible(0,0,6,0,0));
    assert(!RxPack(1300,1300,4096));
    assert(!RxPack(1300,4,4096));
    assert(!RxPack(0x1000000,2700,4096));
    assert(!RxPack(1300,0x1000000,4096));
    assert(!RxPack(1300,2700,1023));
    return 0;
}

