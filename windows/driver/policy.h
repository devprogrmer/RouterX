#pragma once
typedef unsigned __int64 RX64;
typedef unsigned __int32 RX32;
typedef unsigned __int16 RX16;
typedef unsigned __int8 RX8;

// WFP rawContext is copied by BFE and contains no pointers. Reject process
// identifiers outside the encoded range instead of truncating them.
static __inline RX64 RxPack(RX32 game, RX32 service, RX16 port) {
    if (game <= 4 || game >= 0x1000000 || service <= 4 || service >= 0x1000000 ||
        game == service || port < 1024) return 0;
    return ((RX64)game << 40) | ((RX64)service << 16) | port;
}

static __inline int RxEligible(RX64 context, RX64 pid, RX8 protocol,
                               int alreadyRedirected, int loopback) {
    RX32 game = (RX32)(context >> 40);
    RX32 service = (RX32)((context >> 16) & 0xffffff);
    return context && RxPack(game,service,(RX16)context) == context &&
        pid == game && (protocol == 6 || protocol == 17) &&
        !alreadyRedirected && !loopback;
}

