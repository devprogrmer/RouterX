#define WIN32_LEAN_AND_MEAN
#include <winsock2.h>
#include <ws2tcpip.h>
#include <iphlpapi.h>

// Local routing table lookup only. Do not send a probe or modify the host.
extern "C" bool rx_relay_path(const BYTE* address, bool v6, ULONG scope,
                              UINT64* luid, BYTE* source) noexcept {
    SOCKADDR_INET dest{}, selected{};
    if (v6) {
        dest.Ipv6.sin6_family=AF_INET6;
        dest.Ipv6.sin6_scope_id=scope;
        memcpy(&dest.Ipv6.sin6_addr,address,16);
    } else {
        dest.Ipv4.sin_family=AF_INET;
        memcpy(&dest.Ipv4.sin_addr,address,4);
    }
    MIB_IPFORWARD_ROW2 route{};
    if (GetBestRoute2(nullptr,0,nullptr,&dest,0,&route,&selected)!=NO_ERROR ||
        !route.InterfaceLuid.Value || selected.si_family!=dest.si_family) return false;
    *luid=route.InterfaceLuid.Value;
    if (v6) memcpy(source,&selected.Ipv6.sin6_addr,16);
    else memcpy(source,&selected.Ipv4.sin_addr,4);
    return true;
}

// One local snapshot per connection. Keep the existing minimum OS by
// resolving this newer IP Helper entry point only when available.
extern "C" bool rx_unrestricted_network() noexcept {
    const auto module=GetModuleHandleW(L"iphlpapi.dll");
    if (!module) return false;
    using Query=DWORD (WINAPI *)(NL_NETWORK_CONNECTIVITY_HINT*);
    const auto query=reinterpret_cast<Query>(
        GetProcAddress(module,"GetNetworkConnectivityHint"));
    NL_NETWORK_CONNECTIVITY_HINT hint{};
    return query && query(&hint)==NO_ERROR &&
        hint.ConnectivityCost==NetworkConnectivityCostHintUnrestricted &&
        !hint.Roaming && !hint.ApproachingDataLimit && !hint.OverDataLimit;
}
