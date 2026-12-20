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

// A local UDP source port can outlive its owner in a proxy's reply queue.
// Check the receiving process and logon even when the new owner has never
// contacted the proxy. The remote port of that inbound flow is the listener.
static DWORD protectReplies(HANDLE engine,const GUID& sub,FWP_BYTE_BLOB* app,
                            FWP_BYTE_BLOB* user,UINT16 listener,bool v6) {
    return install(engine,v6?FWPM_LAYER_ALE_AUTH_RECV_ACCEPT_V6:FWPM_LAYER_ALE_AUTH_RECV_ACCEPT_V4,
                   sub,app,user,listener,IPPROTO_UDP,v6);
}

// Only reuse a callout created earlier in this same transaction. An
// externally owned object with a matching key must still fail the batch.
static bool stageBatch(HANDLE engine,const GUID& sub,FWP_BYTE_BLOB* app,FWP_BYTE_BLOB* user,
                       const RedirectTarget* targets,DWORD count,UINT64* ids) {
    bool created[2]{};
    if (!count || count>4) return false;
    for (DWORD i=0;i<count;++i) {
        const auto& t=targets[i];
        SOCKADDR_STORAGE origin{};
        if (t.game!=targets[0].game || !destination(t,origin)) return false;
        for (DWORD j=0;j<i;++j) if (targets[j].listener==t.listener) return false;
        const int family=t.version==6?1:0;
        if (t.protocol==IPPROTO_UDP && protectReplies(engine,sub,app,user,t.listener,family!=0))
            return false;
        if (RxStageRedirect(engine,sub,app,user,t.game,GetCurrentProcessId(),t.listener,
                            origin,t.protocol,&ids[i],!created[family]) || !ids[i]) return false;
        created[family]=true;
    }
    return true;
}

// All listeners are already bound. The primary dynamic gate owns every
// redirect in the bundle, with one atomic commit for both IP families.
extern "C" bool rx_redirect(HANDLE engine,HANDLE process,HANDLE file,const WCHAR* path,
                            const RedirectTarget* t,DWORD count,UINT64* ids) {
    if (!count || count>4 || GetProcessId(process)!=t->game ||
        WaitForSingleObject(process,0)!=WAIT_TIMEOUT) return false;
    FWP_BYTE_BLOB* app=nullptr;
    if (FwpmGetAppIdFromFileName0(path,&app)) return false;
    FWP_BYTE_BLOB user{};
    bool committed=false;
    FWPM_SUBLAYER0 sub{};
    WCHAR name[]=L"RouterX signed game origin";
    sub.displayData.name=name;
    sub.weight=0x4000;
    if (!gameUser(t->game,app,&user) && SUCCEEDED(CoCreateGuid(&sub.subLayerKey)) &&
        !FwpmTransactionBegin0(engine,0)) {
        bool ok=!FwpmSubLayerAdd0(engine,&sub,nullptr) &&
                stageBatch(engine,sub.subLayerKey,app,&user,t,count,ids);
        for (DWORD i=0;ok && i<count;++i) ok=rx_redirect_live(engine,process,file,&t[i]);
        committed=ok && !FwpmTransactionCommit0(engine);
        if (!committed) {
            FwpmTransactionAbort0(engine);
            ZeroMemory(ids,count*sizeof(*ids));
        }
    }
    if (user.data) LocalFree(user.data);
    FwpmFreeMemory0(reinterpret_cast<void**>(&app));
    return committed;
}

extern "C" bool rx_transfer_tcp(SOCKET accepted,SOCKET outbound,UINT64 filter,
                                const RedirectTarget* t) {
    SOCKADDR_STORAGE origin{};
    return t->protocol==IPPROTO_TCP && destination(*t,origin) &&
           RxTransferTcp(accepted,outbound,filter,t->game,t->listener,origin);
}

#include "datagram.hpp"
