#pragma once
#include <mswsock.h>

// Datagram redirect proof comes from WSARecvMsg ancillary data only. It
// never comes from game payloads, and is never serialized into QUIC.
constexpr size_t RxRecordLimit=16384;
struct RxDatagram {
    BYTE payload[1150];
    BYTE records[RxRecordLimit];
    UINT16 length;
    UINT16 used;
    UINT16 port;
};
static_assert(sizeof(RxDatagram)==17540);

static bool rxProof(const WSAMSG& msg, UINT64 filter, const RedirectTarget& t,
                    RxDatagram& packet) {
    packet.used=0;
    SOCKADDR_STORAGE origin{};
    if (t.protocol!=IPPROTO_UDP || !destination(t,origin) ||
        (msg.dwFlags & (MSG_TRUNC|MSG_CTRUNC)) || !msg.Control.buf) return false;
    bool matched=false;
    const BYTE* records=nullptr;
    size_t size=0;
    const int level=t.version==4?IPPROTO_IP:IPPROTO_IPV6;
    auto cursor=reinterpret_cast<const BYTE*>(msg.Control.buf);
    size_t left=msg.Control.len;
    if (left>RxRecordLimit+512) return false;
    while (left) {
        if (left<WSA_CMSG_LEN(0)) return false;
        WSACMSGHDR header{};
        memcpy(&header,cursor,sizeof(header));
        if (header.cmsg_len<WSA_CMSG_LEN(0) || header.cmsg_len>left) return false;
        const size_t n=header.cmsg_len-WSA_CMSG_LEN(0);
        const BYTE* data=cursor+WSA_CMSG_LEN(0);
        if (header.cmsg_level!=level) return false;
        if (header.cmsg_type==IP_WFP_REDIRECT_CONTEXT) {
            if (matched || n!=sizeof(RX_REDIRECT_INFO)) return false;
            RX_REDIRECT_INFO info{};
            memcpy(&info,data,sizeof(info));
            if (!RxMatches(info,sizeof(info),filter,t.game,GetCurrentProcessId(),
                           t.listener,origin,IPPROTO_UDP)) return false;
            matched=true;
        } else if (header.cmsg_type==IP_WFP_REDIRECT_RECORDS) {
            if (records || !n || n>RxRecordLimit) return false;
            records=data;
            size=n;
        } else return false;
        if (header.cmsg_len==left) break;
        size_t step=WSA_CMSG_SPACE(n);
        if (step>left) return false;
        left-=step;
        cursor+=step;
    }
    if (!matched || !records) return false;
    memcpy(packet.records,records,size);
    packet.used=static_cast<UINT16>(size);
    return true;
}

extern "C" LPFN_WSARECVMSG rx_udp_reader(SOCKET socket) {
    LPFN_WSARECVMSG read=nullptr;
    GUID id=WSAID_WSARECVMSG;
    DWORD size=0;
    if (WSAIoctl(socket,SIO_GET_EXTENSION_FUNCTION_POINTER,&id,sizeof(id),
                 &read,sizeof(read),&size,nullptr,nullptr) || size!=sizeof(read)) return nullptr;
    return read;
}

extern "C" int rx_udp_read(SOCKET socket,LPFN_WSARECVMSG read,UINT64 filter,
                            const RedirectTarget* t,RxDatagram* packet) {
    alignas(WSACMSGHDR) char control[RxRecordLimit+512]{};
    SOCKADDR_STORAGE peer{};
    WSABUF data{sizeof(packet->payload),reinterpret_cast<char*>(packet->payload)};
    WSAMSG msg{};
    msg.name=reinterpret_cast<SOCKADDR*>(&peer);
    msg.namelen=sizeof(peer);
    msg.lpBuffers=&data;
    msg.dwBufferCount=1;
    msg.Control={sizeof(control),control};
    DWORD received=0;
    if (read(socket,&msg,&received,nullptr,nullptr)) return WSAGetLastError();
    if (received>sizeof(packet->payload) || !rxProof(msg,filter,*t,*packet)) return WSAEACCES;
    if (peer.ss_family==AF_INET && t->version==4) {
        const auto& ip=reinterpret_cast<const SOCKADDR_IN&>(peer);
        if (ntohl(ip.sin_addr.s_addr)!=INADDR_LOOPBACK) return WSAEACCES;
        packet->port=ntohs(ip.sin_port);
    } else if (peer.ss_family==AF_INET6 && t->version==6) {
        const auto& ip=reinterpret_cast<const SOCKADDR_IN6&>(peer);
        if (ip.sin6_scope_id || !IN6_IS_ADDR_LOOPBACK(&ip.sin6_addr)) return WSAEACCES;
        packet->port=ntohs(ip.sin6_port);
    } else return WSAEACCES;
    packet->length=static_cast<UINT16>(received);
    return packet->port?0:WSAEACCES;
}

// QUIC sends only to the signed relay, from a dedicated unconnected socket.
// Forward the opaque record as ancillary data with every encrypted packet.
extern "C" int rx_udp_send(SOCKET socket,const RedirectTarget* relay,
                           const BYTE* records,UINT32 used,const BYTE* payload,UINT32 length) {
    SOCKADDR_STORAGE addr{};
    if (!used || used>RxRecordLimit || !length || length>65535 ||
        !destination(*relay,addr) || relay->protocol!=IPPROTO_UDP) return WSAEINVAL;
    alignas(WSACMSGHDR) char control[WSA_CMSG_SPACE(RxRecordLimit)]{};
    WSABUF data{length,reinterpret_cast<char*>(const_cast<BYTE*>(payload))};
    WSAMSG msg{};
    msg.name=reinterpret_cast<SOCKADDR*>(&addr);
    msg.namelen=relay->version==4?sizeof(SOCKADDR_IN):sizeof(SOCKADDR_IN6);
    msg.lpBuffers=&data;
    msg.dwBufferCount=1;
    msg.Control={static_cast<ULONG>(WSA_CMSG_SPACE(used)),control};
    auto c=WSA_CMSG_FIRSTHDR(&msg);
    c->cmsg_level=relay->version==4?IPPROTO_IP:IPPROTO_IPV6;
    c->cmsg_type=IP_WFP_REDIRECT_RECORDS;
    c->cmsg_len=WSA_CMSG_LEN(used);
    memcpy(WSA_CMSG_DATA(c),records,used);
    DWORD sent=0;
    if (WSASendMsg(socket,&msg,0,&sent,nullptr,nullptr)) return WSAGetLastError();
    return sent==length?0:WSAEMSGSIZE;
}
