#pragma once
#include <stdint.h>

// WFP rawContext is copied by BFE and contains no pointers. Reject process
// identifiers outside the encoded range instead of truncating them.
static __inline uint64_t RxPack(uint32_t game, uint32_t service, uint16_t port) {
    if (game <= 4 || game >= 0x1000000 || service <= 4 || service >= 0x1000000 ||
        game == service || port < 1024) return 0;
    return ((uint64_t)game << 40) | ((uint64_t)service << 16) | port;
}

static __inline int RxEligible(uint64_t context, uint64_t pid, uint8_t protocol,
                               int alreadyRedirected, int loopback) {
    uint32_t game = (uint32_t)(context >> 40);
    uint32_t service = (uint32_t)((context >> 16) & 0xffffff);
    return context && RxPack(game,service,(uint16_t)context) == context &&
        pid == game && (protocol == 6 || protocol == 17) &&
        !alreadyRedirected && !loopback;
}
