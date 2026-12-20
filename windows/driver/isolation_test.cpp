// Hosted-only user-mode qualification. Same binary under two Windows logons.
// Only the production dynamic loopback gate is committed. No callout or driver.
#include "../service/native/wfp.cpp"
#include "../service/native/control.cpp"
#include <cassert>
#include <cstdio>

namespace {
WCHAR fixture[]=L"RouterXAdmissionFixture";
constexpr int families[]={AF_INET,AF_INET,AF_INET6,AF_INET6};
constexpr int types[]={SOCK_STREAM,SOCK_DGRAM,SOCK_STREAM,SOCK_DGRAM};

struct Peer {
    SOCKADDR_STORAGE storage{};
    int size;
    Peer(int family,UINT16 port) {
        if (family==AF_INET) {
            auto& peer=reinterpret_cast<SOCKADDR_IN&>(storage);
            peer.sin_family=AF_INET;
            peer.sin_addr.s_addr=htonl(INADDR_LOOPBACK);
            peer.sin_port=htons(port);
            size=sizeof(peer);
        } else {
            auto& peer=reinterpret_cast<SOCKADDR_IN6&>(storage);
            peer.sin6_family=AF_INET6;
            peer.sin6_addr=in6addr_loopback;
            peer.sin6_port=htons(port);
            size=sizeof(peer);
        }
    }
    SOCKADDR* address() { return reinterpret_cast<SOCKADDR*>(&storage); }
};

DWORD probe(UINT16 port,bool denied) {
    DWORD first=0;
    for (int i=0;i<4;i++) {
        Peer peer(families[i],port);
        SOCKET s=socket(families[i],types[i],0);
        if (s==INVALID_SOCKET) return WSAGetLastError();
        int result=types[i]==SOCK_STREAM ?
            connect(s,peer.address(),peer.size) :
            sendto(s,"g",1,0,peer.address(),peer.size);
        int error=result==SOCKET_ERROR?WSAGetLastError():0;
        closesocket(s);
        if (denied ? error!=WSAEACCES : error!=0) {
            printf("Unexpected loopback result for socket %d: %d\n",i,error);
            // Report the attempted socket even when SCM owns stdout.
            if (!first) first=(i+1)*100000+error;
        }
    }
    return first;
}

void WINAPI control(DWORD) {}
void WINAPI runProbe(DWORD argc,LPWSTR* argv) {
    auto handle=RegisterServiceCtrlHandlerW(fixture,control);
    if (!handle) return;
    SERVICE_STATUS status{};
    status.dwServiceType=SERVICE_WIN32_OWN_PROCESS;
    status.dwCurrentState=SERVICE_RUNNING;
    if (!SetServiceStatus(handle,&status)) return;
    DWORD failure=ERROR_INVALID_PARAMETER;
    BYTE sid[SECURITY_MAX_SID_SIZE]{};
    DWORD length=sizeof(sid);
    BOOL local=FALSE;
    if (argc==3 && CreateWellKnownSid(WinLocalServiceSid,nullptr,sid,&length) &&
        CheckTokenMembership(nullptr,sid,&local) && local) {
        const int port=_wtoi(argv[1]);
        const bool deny=!wcscmp(argv[2],L"deny");
        failure=ERROR_ACCESS_DENIED;
        if (port>=1024 && port<=65535)
            failure=probe(static_cast<UINT16>(port),deny);
        if (!failure) {
            if (deny) {
                HANDLE channel=CreateFileW(name,0x00100083,0,nullptr,OPEN_EXISTING,
                                           SECURITY_SQOS_PRESENT|SECURITY_IDENTIFICATION,nullptr);
                if (channel!=INVALID_HANDLE_VALUE) {
                    CloseHandle(channel);
                    failure=ERROR_INVALID_ACCESS;
                } else if (GetLastError()!=ERROR_ACCESS_DENIED) {
                    failure=ERROR_INVALID_HANDLE;
                }
            }
        }
    }
    status.dwCurrentState=SERVICE_STOPPED;
    status.dwWin32ExitCode=failure?ERROR_SERVICE_SPECIFIC_ERROR:ERROR_SUCCESS;
    status.dwServiceSpecificExitCode=failure;
    SetServiceStatus(handle,&status);
}

bool otherLogon(SC_HANDLE service,UINT16 port,bool deny) {
    std::wstring arg=std::to_wstring(port);
    LPCWSTR args[]={arg.c_str(),deny?L"deny":L"allow"};
    assert(StartServiceW(service,2,args));
    for (int i=0;i<300;++i) {
        SERVICE_STATUS status{};
        assert(QueryServiceStatus(service,&status));
        if (status.dwCurrentState==SERVICE_STOPPED) {
            printf("LocalService %s test returned %lu, detail %lu (socket index plus one times 100000 + error)\n",
                   deny?"denial":"access",status.dwWin32ExitCode,status.dwServiceSpecificExitCode);
            fflush(stdout);
            return status.dwWin32ExitCode==ERROR_SUCCESS;
        }
        Sleep(50);
    }
    assert(false && "LocalService did not finish");
    return false;
}

void collect(SOCKET* listeners,bool expected) {
    for (int i=0;i<4;i++) {
        fd_set read{};
        FD_SET(listeners[i],&read);
        timeval timeout{expected?3L:0L,expected?0L:100000L};
        int count=select(0,&read,nullptr,nullptr,&timeout);
        printf("socket %d expected %d delivered %d\n",i,expected,count);
        fflush(stdout);
        assert(count==(expected?1:0));
        if (!expected) continue;
        if (types[i]==SOCK_STREAM) {
            SOCKET accepted=accept(listeners[i],nullptr,nullptr);
            assert(accepted!=INVALID_SOCKET);
            closesocket(accepted);
        } else {
            char data[2]{};
            assert(recv(listeners[i],data,sizeof(data),0)==1 && data[0]=='g');
        }
    }
}
}

int wmain(int argc,WCHAR** argv) {
    WSADATA data{};
    assert(!WSAStartup(MAKEWORD(2,2),&data));
    if (argc==2 && !wcscmp(argv[1],L"--fixture")) {
        SERVICE_TABLE_ENTRYW table[]={{fixture,runProbe},{nullptr,nullptr}};
        return StartServiceCtrlDispatcherW(table)?0:1;
    }
    assert(argc==1);
    SC_HANDLE manager=OpenSCManagerW(nullptr,nullptr,SC_MANAGER_CONNECT);
    assert(manager);
    SC_HANDLE service=OpenServiceW(manager,fixture,SERVICE_START|SERVICE_QUERY_STATUS);
    assert(service);
    SOCKET listeners[4]{};
    UINT16 port=0;
    for (int i=0;i<4;++i) {
        Peer peer(families[i],port);
        SOCKET s=listeners[i]=socket(families[i],types[i],0);
        assert(s!=INVALID_SOCKET);
        BOOL exclusive=TRUE;
        assert(!setsockopt(s,SOL_SOCKET,SO_EXCLUSIVEADDRUSE,
                           reinterpret_cast<const char*>(&exclusive),sizeof(exclusive)));
        assert(!bind(s,peer.address(),peer.size));
        if (!i) {
            assert(!getsockname(s,peer.address(),&peer.size));
            port=ntohs(reinterpret_cast<SOCKADDR_IN&>(peer.storage).sin_port);
            assert(port>=1024);
        }
        if (types[i]==SOCK_STREAM) assert(!listen(s,4));
    }
    assert(otherLogon(service,port,false));
    collect(listeners,true);
    WCHAR path[32768]{};
    assert(GetModuleFileNameW(nullptr,path,ARRAYSIZE(path)));
    DWORD pid=GetCurrentProcessId();
    void* channel=rx_channel_open(pid);
    assert(channel);
    HANDLE engine{};
    assert(!rx_open(path,port,pid,&engine));
    assert(!probe(port,false));
    collect(listeners,true);
    bool denied=otherLogon(service,port,true);
    collect(listeners,false);
    assert(denied);
    assert(!probe(port,false));
    collect(listeners,true);
    rx_close(engine);
    rx_channel_close(channel);
    assert(otherLogon(service,port,false));
    collect(listeners,true);
    for (auto s:listeners) closesocket(s);
    CloseServiceHandle(service);
    CloseServiceHandle(manager);
    WSACleanup();
    return 0;
}
