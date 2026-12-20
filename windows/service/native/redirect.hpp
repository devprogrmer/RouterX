#pragma once
#include <ws2tcpip.h>
#include "../../driver/stage.h"
#include "../../driver/proxy.h"
#include "driver.hpp"

// Network-order address bytes, host-order scalar fields. No borrowed pointers.
struct RedirectTarget {
    BYTE address[16];
    DWORD game;
    UINT16 port;
    UINT16 listener;
    BYTE version;
    BYTE protocol;
    UINT16 reserved;
};
static_assert(sizeof(RedirectTarget)==28);

static bool destination(const RedirectTarget& t, SOCKADDR_STORAGE& storage) {
    if (t.reserved || !t.port || !RxPack(t.game,GetCurrentProcessId(),t.listener)) return false;
    if (t.version==4) {
        auto& peer=reinterpret_cast<SOCKADDR_IN&>(storage);
        for (int i=4;i<16;++i) if (t.address[i]) return false;
        peer.sin_family=AF_INET;
        peer.sin_port=htons(t.port);
        memcpy(&peer.sin_addr,t.address,4);
        return true;
    }
    if (t.version!=6) return false;
    auto& peer=reinterpret_cast<SOCKADDR_IN6&>(storage);
    peer.sin6_family=AF_INET6;
    peer.sin6_port=htons(t.port);
    memcpy(&peer.sin6_addr,t.address,16);
    return true;
}

static bool registeredCallout(HANDLE engine,bool v6) {
    FWPM_CALLOUT0* object=nullptr;
    if (FwpmCalloutGetByKey0(engine,&RxKeys[v6?1:0],&object)) return false;
    const auto& layer=v6?FWPM_LAYER_ALE_CONNECT_REDIRECT_V6:FWPM_LAYER_ALE_CONNECT_REDIRECT_V4;
    bool ok=IsEqualGUID(object->applicableLayer,layer) &&
            (object->flags & FWPM_CALLOUT_FLAG_REGISTERED)!=0;
    FwpmFreeMemory0(reinterpret_cast<void**>(&object));
    return ok;
}

extern "C" bool rx_redirect_live(HANDLE engine,HANDLE process,HANDLE file,const RedirectTarget* t) {
    return GetProcessId(process)==t->game && WaitForSingleObject(process,0)==WAIT_TIMEOUT &&
           currentDriver(file) && registeredCallout(engine,t->version==6);
}

// The configured loopback gate and the redirect share a dynamic session.
// The listener is bound first. Missing driver registration always aborts.
extern "C" UINT64 rx_redirect(HANDLE engine,HANDLE process,HANDLE file,const WCHAR* path,
                              const RedirectTarget* t) {
    SOCKADDR_STORAGE origin{};
    if (t->protocol!=IPPROTO_TCP || !destination(*t,origin) ||
        GetProcessId(process)!=t->game || WaitForSingleObject(process,0)!=WAIT_TIMEOUT) return 0;
    FWP_BYTE_BLOB* app=nullptr;
    if (FwpmGetAppIdFromFileName0(path,&app)) return 0;
    FWP_BYTE_BLOB user{};
    UINT64 id=0;
    FWPM_SUBLAYER0 sub{};
    WCHAR name[]=L"RouterX signed game origin";
    sub.displayData.name=name;
    sub.weight=0x4000;
    if (!gameUser(t->game,app,&user) && SUCCEEDED(CoCreateGuid(&sub.subLayerKey)) &&
        !FwpmTransactionBegin0(engine,0)) {
        if (FwpmSubLayerAdd0(engine,&sub,nullptr) ||
            RxStageRedirect(engine,sub.subLayerKey,app,&user,t->game,GetCurrentProcessId(),
                            t->listener,origin,t->protocol,&id) ||
            !id || !rx_redirect_live(engine,process,file,t) || FwpmTransactionCommit0(engine)) {
            FwpmTransactionAbort0(engine);
            id=0;
        }
    }
    if (user.data) LocalFree(user.data);
    FwpmFreeMemory0(reinterpret_cast<void**>(&app));
    return id;
}

extern "C" bool rx_transfer_tcp(SOCKET accepted,SOCKET outbound,UINT64 filter,
                                const RedirectTarget* t) {
    SOCKADDR_STORAGE origin{};
    return t->protocol==IPPROTO_TCP && destination(*t,origin) &&
           RxTransferTcp(accepted,outbound,filter,t->game,t->listener,origin);
}
