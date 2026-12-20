// Hosted-only user-mode qualification. Same binary under two Windows logons.
// Only the production dynamic loopback gate is committed. No callout or driver.
#include "../service/native/wfp.cpp"
#include "../service/native/control.cpp"
#include <cassert>
#include <initializer_list>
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
        // A successful UDP send can be discarded at authorization. Only
        // the receiver can prove non-delivery. TCP must fail synchronously.
        bool queued=types[i]==SOCK_DGRAM && result==1;
        if (denied ? error!=WSAEACCES && !queued : error!=0) {
            printf("Unexpected loopback result for socket %d: %d\n",i,error);
            // Report the attempted socket even when SCM owns stdout.
            if (!first) first=(i+1)*100000+error;
        }
    }
    return first;
}

// Check both a direct control datagram and a late proxy reply per family.
// No outbound traffic from these fresh receivers can authorize a reply.
DWORD receiveReplies(SOCKET* sockets,bool deny) {
    for (int i=0;i<2;++i) {
        bool direct=false,reply=false;
        for (int n=0;n<3;++n) {
            fd_set read{};
            FD_SET(sockets[i],&read);
            timeval wait{1,0};
            int count=select(0,&read,nullptr,nullptr,&wait);
            if (count==SOCKET_ERROR) return WSAGetLastError();
            if (!count) break;
            char byte[2]{};
            if (recv(sockets[i],byte,sizeof(byte),0)!=1) return 500001;
            if (*byte=='d' && !direct) direct=true;
            else if (*byte=='r' && !reply) reply=true;
            else return 500002;
        }
        if (!direct) return 510000+i;
        if (reply==deny) return 520000+i;
    }
    return ERROR_SUCCESS;
}

void WINAPI control(DWORD) {}
void WINAPI runProbe(DWORD argc,LPWSTR* argv) {
    auto handle=RegisterServiceCtrlHandlerW(fixture,control);
    if (!handle) return;
    SERVICE_STATUS status{};
    status.dwServiceType=SERVICE_WIN32_OWN_PROCESS;
    SOCKET receivers[2]{INVALID_SOCKET,INVALID_SOCKET};
    DWORD failure=ERROR_INVALID_PARAMETER;
    BYTE sid[SECURITY_MAX_SID_SIZE]{};
    DWORD length=sizeof(sid);
    BOOL local=FALSE;
    if (argc==4 && CreateWellKnownSid(WinLocalServiceSid,nullptr,sid,&length) &&
        CheckTokenMembership(nullptr,sid,&local) && local) {
        const int port=_wtoi(argv[1]);
        const bool deny=!wcscmp(argv[2],L"deny");
        failure=ERROR_ACCESS_DENIED;
        if (port>=1024 && port<=65535)
            failure=probe(static_cast<UINT16>(port),deny);
        if (!failure && deny) {
                HANDLE channel=CreateFileW(name,0x00100083,0,nullptr,OPEN_EXISTING,
                                           SECURITY_SQOS_PRESENT|SECURITY_IDENTIFICATION,nullptr);
                if (channel!=INVALID_HANDLE_VALUE) {
                    CloseHandle(channel);
                    failure=ERROR_INVALID_ACCESS;
                } else if (GetLastError()!=ERROR_ACCESS_DENIED) {
                    failure=ERROR_INVALID_HANDLE;
                }
        }
        const int target=_wtoi(argv[3]);
        if (target<1024 || target>65535) failure=ERROR_INVALID_PARAMETER;
        for (int i=0;i<2 && !failure;++i) {
            Peer peer(families[2*i],static_cast<UINT16>(target));
            receivers[i]=socket(families[2*i],SOCK_DGRAM,0);
            if (bind(receivers[i],peer.address(),peer.size)) failure=WSAGetLastError();
        }
    }
    status.dwCurrentState=SERVICE_RUNNING;
    if (!SetServiceStatus(handle,&status)) return;
    if (!failure) failure=receiveReplies(receivers,!wcscmp(argv[2],L"deny"));
    for (auto s:receivers) if (s!=INVALID_SOCKET) closesocket(s);
    status.dwCurrentState=SERVICE_STOPPED;
    status.dwWin32ExitCode=failure?ERROR_SERVICE_SPECIFIC_ERROR:ERROR_SUCCESS;
    status.dwServiceSpecificExitCode=failure;
    SetServiceStatus(handle,&status);
}

void sendReplies(SOCKET* listeners,UINT16 target,bool deny) {
    for (int j : {1,3}) {
        Peer peer(families[j],target);
        SOCKET direct=socket(families[j],SOCK_DGRAM,0);
        assert(direct!=INVALID_SOCKET);
        assert(sendto(direct,"d",1,0,peer.address(),peer.size)==1);
        closesocket(direct);
        int result=sendto(listeners[j],"r",1,0,peer.address(),peer.size);
        assert(result==1 || (deny && WSAGetLastError()==WSAEACCES));
    }
}

bool otherLogon(SC_HANDLE service,UINT16 port,bool deny,SOCKET* listeners,UINT16 target) {
    std::wstring arg=std::to_wstring(port);
    std::wstring reply=std::to_wstring(target);
    LPCWSTR args[]={arg.c_str(),deny?L"deny":L"allow",reply.c_str()};
    assert(StartServiceW(service,3,args));
    bool sent=false;
    for (int i=0;i<300;++i) {
        SERVICE_STATUS status{};
        assert(QueryServiceStatus(service,&status));
        if (status.dwCurrentState==SERVICE_STOPPED) {
            printf("LocalService %s test returned %lu, detail %lu (socket index plus one times 100000 + error)\n",
                   deny?"denial":"access",status.dwWin32ExitCode,status.dwServiceSpecificExitCode);
            fflush(stdout);
            return sent && status.dwWin32ExitCode==ERROR_SUCCESS;
        }
        if (status.dwCurrentState==SERVICE_RUNNING && !sent) {
            sendReplies(listeners,target,deny);
            sent=true;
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
// Same token and binary contents, distinct WFP application path. Fresh
// receivers never initiate a flow that could independently permit replies.
void otherImage(const std::wstring& image,UINT16 port,SOCKET* listeners,UINT16 target,bool deny) {
    GUID id{};
    WCHAR token[40]{};
    assert(SUCCEEDED(CoCreateGuid(&id)) && StringFromGUID2(id,token,ARRAYSIZE(token)));
    std::wstring key=std::wstring(L"Local\\RouterX-")+token;
    HANDLE ready=CreateEventW(nullptr,TRUE,FALSE,key.c_str());
    assert(ready && GetLastError()!=ERROR_ALREADY_EXISTS);
    std::wstring command=L"fixture --peer "+std::to_wstring(port)+L" "+std::to_wstring(target)
                         +(deny?L" deny ":L" allow ")+key;
    STARTUPINFOW startup{};
    startup.cb=sizeof(startup);
    PROCESS_INFORMATION child{};
    assert(CreateProcessW(image.c_str(),command.data(),nullptr,nullptr,FALSE,0,nullptr,nullptr,&startup,&child));
    CloseHandle(child.hThread);
    HANDLE waits[]={ready,child.hProcess};
    assert(WaitForMultipleObjects(2,waits,FALSE,10000)==WAIT_OBJECT_0);
    CloseHandle(ready);
    sendReplies(listeners,target,deny);
    assert(WaitForSingleObject(child.hProcess,10000)==WAIT_OBJECT_0);
    DWORD code=1;
    assert(GetExitCodeProcess(child.hProcess,&code) && !code);
    CloseHandle(child.hProcess);
    collect(listeners,!deny);
    printf("Same logon competing image TCP/UDP and late replies v4/v6: %s\n",deny?"denied":"delivered");
}

HANDLE openGate(const WCHAR* path,UINT16 port,void*& channel) {
    DWORD pid=GetCurrentProcessId();
    channel=rx_channel_open(pid);
    assert(channel);
    HANDLE engine{};
    assert(!rx_open(path,port,pid,&engine));
    FWP_BYTE_BLOB* image=nullptr;
    FWP_BYTE_BLOB user{};
    assert(!FwpmGetAppIdFromFileName0(path,&image));
    assert(!gameUser(pid,image,&user));
    FWPM_SUBLAYER0 sub{};
    WCHAR label[]=L"RouterX return path fixture";
    sub.displayData.name=label;
    assert(SUCCEEDED(CoCreateGuid(&sub.subLayerKey)));
    assert(!FwpmTransactionBegin0(engine,0));
    assert(!FwpmSubLayerAdd0(engine,&sub,nullptr));
    for (bool v6 : {false,true})
        assert(!protectReplies(engine,sub.subLayerKey,image,&user,port,v6));
    assert(!FwpmTransactionCommit0(engine));
    LocalFree(user.data);
    FwpmFreeMemory0(reinterpret_cast<void**>(&image));
    return engine;
}

// Keep the listeners in the parent so an exit cannot look like a blocked
// delivery merely because the receiving socket vanished.
void verifyOwnerExit(const WCHAR* path,SC_HANDLE service,UINT16 port,SOCKET* listeners,UINT16 target) {
    GUID id{};
    WCHAR token[40]{};
    assert(SUCCEEDED(CoCreateGuid(&id)) && StringFromGUID2(id,token,ARRAYSIZE(token)));
    std::wstring key=std::wstring(L"Local\\RouterX-")+token;
    HANDLE ready=CreateEventW(nullptr,TRUE,FALSE,key.c_str());
    assert(ready && GetLastError()!=ERROR_ALREADY_EXISTS);
    HANDLE finish=CreateEventW(nullptr,TRUE,FALSE,(key+L"-finish").c_str());
    assert(finish && GetLastError()!=ERROR_ALREADY_EXISTS);
    std::wstring command=L"fixture --owner "+std::to_wstring(port)+L" "+key;
    STARTUPINFOW startup{};
    startup.cb=sizeof(startup);
    PROCESS_INFORMATION child{};
    assert(CreateProcessW(path,command.data(),nullptr,nullptr,FALSE,0,nullptr,nullptr,&startup,&child));
    CloseHandle(child.hThread);
    HANDLE waits[]={ready,child.hProcess};
    assert(WaitForMultipleObjects(2,waits,FALSE,10000)==WAIT_OBJECT_0);
    assert(!probe(port,false));
    collect(listeners,true);
    assert(otherLogon(service,port,true,listeners,target));
    collect(listeners,false);
    assert(SetEvent(finish));
    assert(WaitForSingleObject(child.hProcess,10000)==WAIT_OBJECT_0);
    DWORD code=1;
    assert(GetExitCodeProcess(child.hProcess,&code) && !code);
    CloseHandle(child.hProcess);
    CloseHandle(ready);
    CloseHandle(finish);
    void* replacement=rx_channel_open(GetCurrentProcessId());
    assert(replacement);
    rx_channel_close(replacement);
    assert(otherLogon(service,port,false,listeners,target));
    collect(listeners,true);
    puts("Owner exit without explicit close restored consent pipe, TCP/UDP and late replies on both families");
}
}

int wmain(int argc,WCHAR** argv) {
    WSADATA data{};
    assert(!WSAStartup(MAKEWORD(2,2),&data));
    if (argc==2 && !wcscmp(argv[1],L"--fixture")) {
        SERVICE_TABLE_ENTRYW table[]={{fixture,runProbe},{nullptr,nullptr}};
        return StartServiceCtrlDispatcherW(table)?0:1;
    }
    if (argc==6 && !wcscmp(argv[1],L"--peer")) {
        int port=_wtoi(argv[2]),target=_wtoi(argv[3]);
        assert(port>=1024 && port<=65535 && target>=1024 && target<=65535);
        bool deny=!wcscmp(argv[4],L"deny");
        HANDLE ready=OpenEventW(EVENT_MODIFY_STATE,FALSE,argv[5]);
        assert(ready && !probe(static_cast<UINT16>(port),deny));
        SOCKET receivers[2]{};
        for (int i=0;i<2;++i) {
            Peer peer(families[2*i],static_cast<UINT16>(target));
            receivers[i]=socket(families[2*i],SOCK_DGRAM,0);
            assert(!bind(receivers[i],peer.address(),peer.size));
        }
        assert(SetEvent(ready));
        CloseHandle(ready);
        DWORD result=receiveReplies(receivers,deny);
        for (auto s:receivers) closesocket(s);
        WSACleanup();
        return result?1:0;
    }
    if (argc==4 && !wcscmp(argv[1],L"--owner")) {
        int port=_wtoi(argv[2]);
        assert(port>=1024 && port<=65535);
        std::wstring key=argv[3];
        HANDLE ready=OpenEventW(EVENT_MODIFY_STATE,FALSE,key.c_str());
        HANDLE finish=OpenEventW(SYNCHRONIZE,FALSE,(key+L"-finish").c_str());
        assert(ready && finish);
        WCHAR path[32768]{};
        assert(GetModuleFileNameW(nullptr,path,ARRAYSIZE(path)));
        void* channel=nullptr;
        assert(openGate(path,static_cast<UINT16>(port),channel));
        assert(SetEvent(ready));
        // Deliberately leave both session and pipe open for OS cleanup.
        return WaitForSingleObject(finish,45000)==WAIT_OBJECT_0 ? 0 : 1;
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
    // Release a real client port for reuse by a different identity.
    Peer client(AF_INET,0);
    SOCKET prior=socket(AF_INET,SOCK_DGRAM,0);
    assert(!bind(prior,client.address(),client.size));
    assert(!getsockname(prior,client.address(),&client.size));
    UINT16 target=ntohs(reinterpret_cast<SOCKADDR_IN&>(client.storage).sin_port);
    closesocket(prior);
    assert(otherLogon(service,port,false,listeners,target));
    collect(listeners,true);
    WCHAR path[32768]{};
    assert(GetModuleFileNameW(nullptr,path,ARRAYSIZE(path)));
    std::wstring competitor=std::wstring(path)+L".peer.exe";
    assert(CopyFileW(path,competitor.c_str(),TRUE));
    otherImage(competitor,port,listeners,target,false);
    void* channel=nullptr;
    HANDLE engine=openGate(path,port,channel);
    // The approved logon can receive on the same ports before releasing
    // them to LocalService. Authorization must follow the socket owner.
    for (int j : {1,3}) {
        Peer peer(families[j],target);
        SOCKET approved=socket(families[j],SOCK_DGRAM,0);
        assert(!bind(approved,peer.address(),peer.size));
        DWORD wait=2000;
        assert(!setsockopt(approved,SOL_SOCKET,SO_RCVTIMEO,
                           reinterpret_cast<const char*>(&wait),sizeof(wait)));
        assert(sendto(listeners[j],"r",1,0,peer.address(),peer.size)==1);
        char byte[2]{};
        assert(recv(approved,byte,sizeof(byte),0)==1 && byte[0]=='r');
        closesocket(approved);
    }
    assert(!probe(port,false));
    collect(listeners,true);
    bool denied=otherLogon(service,port,true,listeners,target);
    collect(listeners,false);
    assert(denied);
    otherImage(competitor,port,listeners,target,true);
    assert(!probe(port,false));
    collect(listeners,true);
    rx_close(engine);
    rx_channel_close(channel);
    otherImage(competitor,port,listeners,target,false);
    assert(otherLogon(service,port,false,listeners,target));
    collect(listeners,true);
    verifyOwnerExit(path,service,port,listeners,target);
    for (auto s:listeners) closesocket(s);
    CloseServiceHandle(service);
    CloseServiceHandle(manager);
    WSACleanup();
    return 0;
}
