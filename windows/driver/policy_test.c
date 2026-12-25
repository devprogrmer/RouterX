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
    // Exercise raw BFE values without relying on RxPack to reject them first.
    const RX64 game = (RX64)1300 << 40;
    assert(!RxEligible(game | ((RX64)4 << 16) | 49326,1300,6,0,0));
    assert(!RxEligible(game | ((RX64)1300 << 16) | 49326,1300,17,0,0));
    assert(!RxEligible(game | ((RX64)2700 << 16) | 1023,1300,6,0,0));
    assert(!RxEligible(c,((RX64)1 << 32) | 1300,17,0,0));
    assert(!RxPack(1300,1300,4096));
    assert(!RxPack(1300,4,4096));
    assert(!RxPack(0x1000000,2700,4096));
    assert(!RxPack(1300,0x1000000,4096));
    assert(!RxPack(1300,2700,1023));
    // Deterministic structured inputs. Keep each field independently observable.
    RX32 seed = 22017u;
    for (int i=0; i<4096; ++i) {
        seed = seed * 1664525u + 1013904223u;
        RX32 owner = 5u + (seed % 0x7ffffbu);
        RX32 service = 0x800000u | ((seed >> 9) & 0x7fffffu);
        RX16 port = (RX16)(1024u + seed % 64512u);
        RX64 packed = RxPack(owner,service,port);
        assert((packed >> 40) == owner);
        assert(((packed >> 16) & 0xffffffu) == service);
        assert((RX16)packed == port);
        assert(RxEligible(packed,owner,17,0,0));
        assert(!RxEligible(packed,service,17,0,0));
        assert(!RxEligible(packed,owner,17,1,0));
        assert(!RxPack(owner,owner,port));
    }
    return 0;
}

