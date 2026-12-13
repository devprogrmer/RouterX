#pragma once
#include <mstcpip.h>
#include "redirect_info.h"

static_assert(sizeof(RX_REDIRECT_INFO)==40);

static bool RxMatches(const RX_REDIRECT_INFO& info, DWORD length, UINT64 filterId,
                      DWORD game,DWORD service,UINT16 listener,
                      const SOCKADDR_STORAGE& approved,UINT8 proto) {
    auto expected=RxPack(game,service,listener);
    if(length!=sizeof(info) || info.version!=1 || !filterId || info.filterId!=filterId ||
       !expected || info.policy!=expected || info.protocol!=proto ||
       (proto!=IPPROTO_TCP && proto!=IPPROTO_UDP) || info.family!=approved.ss_family || !info.port)
       return false;
    if(info.family==AF_INET) {
        const auto& ip=reinterpret_cast<const SOCKADDR_IN&>(approved);
        BYTE address[16]{};
        memcpy(address,&ip.sin_addr,sizeof(ip.sin_addr));
        return info.port==ip.sin_port && memcmp(address,info.address,16)==0;
    }
    if(info.family!=AF_INET6) return false;
    const auto& ip=reinterpret_cast<const SOCKADDR_IN6&>(approved);
    return !ip.sin6_scope_id && info.port==ip.sin6_port && memcmp(&ip.sin6_addr,info.address,16)==0;
}

// For a dedicated TCP proxy socket only. Never transfer per-connection
// records to a shared QUIC endpoint. Caller closes both sockets on failure.
static bool RxTransferTcp(SOCKET accepted,SOCKET outbound,UINT64 filterId,
                          DWORD game,UINT16 listener,const SOCKADDR_STORAGE& approved) {
    if(accepted==INVALID_SOCKET || outbound==INVALID_SOCKET || accepted==outbound) return false;
    RX_REDIRECT_INFO info{};
    DWORD size=0;
    if(WSAIoctl(accepted,SIO_QUERY_WFP_CONNECTION_REDIRECT_CONTEXT,nullptr,0,
       &info,sizeof(info),&size,nullptr,nullptr)!=0 ||
       !RxMatches(info,size,filterId,game,GetCurrentProcessId(),listener,approved,IPPROTO_TCP)) return false;
    BYTE records[16384]{};
    DWORD used=0;
    if(WSAIoctl(accepted,SIO_QUERY_WFP_CONNECTION_REDIRECT_RECORDS,nullptr,0,
       records,sizeof(records),&used,nullptr,nullptr)!=0 || !used || used>sizeof(records)) return false;
    return WSAIoctl(outbound,SIO_SET_WFP_CONNECTION_REDIRECT_RECORDS,records,used,
       nullptr,0,&size,nullptr,nullptr)==0;
}
