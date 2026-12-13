#define WIN32_LEAN_AND_MEAN
#include <winsock2.h>
#include <windows.h>
#include <ws2tcpip.h>
#include <cassert>
#include "proxy.h"

int main(){
    WSADATA wsa{};
    assert(!WSAStartup(MAKEWORD(2,2),&wsa));
    DWORD service=GetCurrentProcessId(),game=service+4;
    SOCKADDR_STORAGE approved{};
    auto& target=reinterpret_cast<SOCKADDR_IN&>(approved);
    target.sin_family=AF_INET;
    target.sin_addr.s_addr=htonl(0xc0000201);
    target.sin_port=htons(49100);
    RX_REDIRECT_INFO info{RxPack(game,service,49326),73,1,target.sin_port,AF_INET,IPPROTO_TCP,{}};
    memcpy(info.address,&target.sin_addr,4);
    auto matches=[&](){return RxMatches(info,sizeof(info),73,game,service,49326,approved,IPPROTO_TCP);};
    assert(matches());
    assert(!RxMatches(info,sizeof(info)-1,73,game,service,49326,approved,IPPROTO_TCP));
    for(size_t n=0;n<sizeof(info);++n) {
        auto& byte=reinterpret_cast<unsigned char*>(&info)[n];
        byte^=1;
        assert(!matches());
        byte^=1;
    }
    auto tcp=[](){SOCKET s=socket(AF_INET,SOCK_STREAM,IPPROTO_TCP);assert(s!=INVALID_SOCKET);return s;};
    SOCKET server=tcp(),client=tcp(),outbound=tcp();
    SOCKADDR_IN local{};
    local.sin_family=AF_INET;
    local.sin_addr.s_addr=htonl(INADDR_LOOPBACK);
    int len=sizeof(local);
    auto addr=reinterpret_cast<sockaddr*>(&local);
    assert(!bind(server,addr,len) && !getsockname(server,addr,&len) && !listen(server,1));
    assert(!connect(client,addr,len));
    SOCKET accepted=accept(server,nullptr,nullptr);
    assert(accepted!=INVALID_SOCKET);
    assert(!RxTransferTcp(accepted,outbound,73,game,ntohs(local.sin_port),approved));
    closesocket(accepted); closesocket(outbound); closesocket(client); closesocket(server);
    WSACleanup();
    approved={};
    auto& ip=reinterpret_cast<SOCKADDR_IN6&>(approved);
    ip.sin6_family=AF_INET6;
    ip.sin6_port=info.port;
    assert(InetPtonW(AF_INET6,L"2001:db8::1",&ip.sin6_addr)==1);
    info.family=AF_INET6;
    memcpy(info.address,&ip.sin6_addr,16);
    assert(matches());
    ip.sin6_scope_id=2;
    assert(!matches());
    return 0;
}
