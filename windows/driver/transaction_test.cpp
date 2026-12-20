// The BFE validates real filters in a transaction. No transaction commits,
// no traffic is sent, and no unsigned driver is installed or loaded.
#include "../service/native/wfp.cpp"
#include "../service/native/control.cpp"
#include <ws2tcpip.h>
#include <cassert>
#include <initializer_list>
#include "stage.h"

// Exercise the actual WFP match DACL with the same account, first with
// its logon SID enabled and then with only that SID made deny-only.
static bool permits(HANDLE token, PACL acl, PSID owner) {
    SECURITY_DESCRIPTOR sd{};
    assert(InitializeSecurityDescriptor(&sd, SECURITY_DESCRIPTOR_REVISION));
    assert(SetSecurityDescriptorOwner(&sd, owner, FALSE));
    assert(SetSecurityDescriptorGroup(&sd, owner, FALSE));
    assert(SetSecurityDescriptorDacl(&sd, TRUE, acl, FALSE));
    HANDLE client{};
    assert(DuplicateToken(token, SecurityImpersonation, &client));
    GENERIC_MAPPING mapping{};
    PRIVILEGE_SET privileges{};
    DWORD length=sizeof(privileges), granted=0;
    BOOL allowed=FALSE;
    assert(AccessCheck(&sd,client,FWP_ACTRL_MATCH_FILTER,&mapping,
                       &privileges,&length,&granted,&allowed));
    CloseHandle(client);
    return allowed && granted==FWP_ACTRL_MATCH_FILTER;
}

static void verifyLogon(const FWP_BYTE_BLOB& descriptor) {
    HANDLE token{}, restricted{};
    assert(OpenProcessToken(GetCurrentProcess(),TOKEN_QUERY|TOKEN_DUPLICATE,&token));
    alignas(TOKEN_GROUPS) BYTE storage[sizeof(TOKEN_GROUPS)+SECURITY_MAX_SID_SIZE+64]{};
    DWORD used=0;
    assert(GetTokenInformation(token,TokenLogonSid,storage,sizeof(storage),&used));
    auto groups=reinterpret_cast<TOKEN_GROUPS*>(storage);
    assert(groups->GroupCount==1);
    SID_AND_ATTRIBUTES disabled{groups->Groups[0].Sid,0};
    assert(CreateRestrictedToken(token,0,1,&disabled,0,nullptr,0,nullptr,&restricted));
    PACL acl=nullptr;
    BOOL present=FALSE, defaulted=FALSE;
    assert(GetSecurityDescriptorDacl(descriptor.data,&present,&acl,&defaulted));
    assert(present && acl && acl->AceCount==1);
    void* raw=nullptr;
    assert(GetAce(acl,0,&raw));
    auto ace=static_cast<ACCESS_ALLOWED_ACE*>(raw);
    assert(ace->Header.AceType==ACCESS_ALLOWED_ACE_TYPE && ace->Mask==FWP_ACTRL_MATCH_FILTER);
    assert(EqualSid(&ace->SidStart,disabled.Sid));
    assert(permits(token,acl,disabled.Sid));
    assert(!permits(restricted,acl,disabled.Sid));
    CloseHandle(restricted);
    CloseHandle(token);
}

// Use the same executable in a short-lived child. No desktop request
// should be needed to revoke consent after the original process exits.
static void verifyExit(const WCHAR* path) {
    STARTUPINFOW startup{};
    startup.cb=sizeof(startup);
    PROCESS_INFORMATION child{};
    WCHAR command[]=L"fixture --exit";
    assert(CreateProcessW(path,command,nullptr,nullptr,FALSE,CREATE_SUSPENDED,
                          nullptr,nullptr,&startup,&child));
    void* channel=rx_channel_open(child.dwProcessId);
    assert(channel);
    HANDLE original=rx_channel_game(channel);
    assert(original && GetProcessId(original)==child.dwProcessId);
    assert(ResumeThread(child.hThread)!=DWORD(-1));
    assert(WaitForSingleObject(child.hProcess,10000)==WAIT_OBJECT_0);
    DWORD code=1;
    assert(GetExitCodeProcess(child.hProcess,&code) && code==0);
    BYTE revision[32]{};
    assert(rx_channel_poll(channel,path,child.dwProcessId,revision)==129);
    assert(!rx_channel_game(channel));
    rx_channel_close(channel);
    assert(WaitForSingleObject(original,0)==WAIT_OBJECT_0);
    CloseHandle(original);
    CloseHandle(child.hThread);
    CloseHandle(child.hProcess);
}

int main(int argc,char** argv){
    if(argc==2 && !strcmp(argv[1],"--exit")) return 0;
    FWPM_SESSION0 session{};
    session.flags=FWPM_SESSION_FLAG_DYNAMIC;
    HANDLE engine{};
    assert(FwpmEngineOpen0(nullptr,RPC_C_AUTHN_WINNT,nullptr,&session,&engine)==0);
    WCHAR path[32768]{};
    assert(GetModuleFileNameW(nullptr,path,ARRAYSIZE(path)));
    verifyExit(path);
    assert(!rx_driver_file());
    HANDLE unsignedFile=CreateFileW(path,GENERIC_READ,FILE_SHARE_READ,nullptr,OPEN_EXISTING,0,nullptr);
    assert(unsignedFile!=INVALID_HANDLE_VALUE && !trustedImage(unsignedFile,path));
    assert(!currentDriver(unsignedFile));
    CloseHandle(unsignedFile);
    FWP_BYTE_BLOB* image=nullptr;
    assert(!FwpmGetAppIdFromFileName0(path,&image));
    FWP_BYTE_BLOB user{};
    DWORD pid=GetCurrentProcessId();
    assert(!gameUser(pid,image,&user));
    verifyLogon(user);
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
            FWPM_FILTER0* scoped=nullptr;
            assert(!FwpmFilterGetById0(engine,filterId,&scoped));
            assert(scoped->rawContext==RxPack(pid,pid+1,49326));
            assert(scoped->numFilterConditions==5);
            assert(scoped->action.type==FWP_ACTION_CALLOUT_TERMINATING);
            assert(IsEqualGUID(scoped->action.calloutKey,RxKeys[family==AF_INET6?1:0]));
            FwpmFreeMemory0(reinterpret_cast<void**>(&scoped));
            assert(!registeredCallout(engine,family==AF_INET6));
            assert(!FwpmTransactionAbort0(engine));
            FWPM_CALLOUT0* missing=nullptr;
            assert(FwpmCalloutGetByKey0(engine,&RxKeys[family==AF_INET6?1:0],&missing)==(DWORD)FWP_E_CALLOUT_NOT_FOUND);
        }
    }
    LocalFree(user.data);
    FwpmFreeMemory0(reinterpret_cast<void**>(&image));
    return (int)FwpmEngineClose0(engine);
}
