// The BFE validates real filters in a transaction. No transaction commits,
// no traffic is sent, and no unsigned driver is installed or loaded.
#include "../service/native/wfp.cpp"
#include <ws2tcpip.h>
#include <cassert>
#include <initializer_list>
#include "stage.h"

int main(){
    FWPM_SESSION0 session{};
    session.flags=FWPM_SESSION_FLAG_DYNAMIC;
    HANDLE engine{};
    assert(FwpmEngineOpen0(nullptr,RPC_C_AUTHN_WINNT,nullptr,&session,&engine)==0);
    WCHAR path[32768]{};
    assert(GetModuleFileNameW(nullptr,path,ARRAYSIZE(path)));
    FWP_BYTE_BLOB* image=nullptr;
    assert(!FwpmGetAppIdFromFileName0(path,&image));
    FWP_BYTE_BLOB user{};
    DWORD pid=GetCurrentProcessId();
    assert(!gameUser(pid,image,&user));
    for(int family : {AF_INET,AF_INET6}) {
        for(int protocol : {IPPROTO_TCP,IPPROTO_UDP}){
            assert(!FwpmTransactionBegin0(engine,0));
            FWPM_SUBLAYER0 sub{};
            wchar_t name[]=L"RouterX validation";
            sub.displayData.name=name;
            assert(SUCCEEDED(CoCreateGuid(&sub.subLayerKey)));
            assert(!FwpmSubLayerAdd0(engine,&sub,nullptr));
            UINT64 filterId=1;
            SOCKADDR_STORAGE peer{};
            peer.ss_family=(ADDRESS_FAMILY)family;
            assert(RxStageRedirect(engine,sub.subLayerKey,image,&user,pid,pid+1,49326,peer,(UINT8)protocol,&filterId)==ERROR_INVALID_PARAMETER);
            assert(!filterId);
            if(family==AF_INET) {
                auto& v4=reinterpret_cast<SOCKADDR_IN&>(peer);
                v4.sin_port=htons(49100);
                v4.sin_addr.s_addr=htonl(0xc0000201);
            }else{
                auto& v6=reinterpret_cast<SOCKADDR_IN6&>(peer);
                v6.sin6_port=htons(49100);
                assert(InetPtonW(AF_INET6,L"2001:db8::1",&v6.sin6_addr)==1);
            }
            auto status=RxStageRedirect(engine,sub.subLayerKey,image,&user,pid,pid+1,49326,peer,(UINT8)protocol,&filterId);
            if(status){FwpmTransactionAbort0(engine);return (int)status;}
            assert(filterId!=0);
            assert(!FwpmTransactionAbort0(engine));
            FWPM_CALLOUT0* missing=nullptr;
            assert(FwpmCalloutGetByKey0(engine,&RxKeys[family==AF_INET6?1:0],&missing)==(DWORD)FWP_E_CALLOUT_NOT_FOUND);
        }
    }
    LocalFree(user.data);
    FwpmFreeMemory0(reinterpret_cast<void**>(&image));
    return (int)FwpmEngineClose0(engine);
}
