// The BFE validates real filters in a transaction. No transaction commits,
// no traffic is sent, and no unsigned driver is installed or loaded.
#include "../service/native/wfp.cpp"
#include "../service/native/control.cpp"
#include <ws2tcpip.h>
#include <cassert>
#include <cstdio>
#include <cstdint>
#include <initializer_list>
#include "stage.h"

static void datagramProof(bool v6) {
    DWORD pid=GetCurrentProcessId();
    RedirectTarget t{};
    t.version=v6?6:4;
    t.protocol=IPPROTO_UDP;
    t.port=49100;
    t.listener=49326;
    t.game=pid+4;
    t.address[0]=v6?0x20:192;
    t.address[v6?15:3]=1;
    RX_REDIRECT_INFO info{RxPack(t.game,pid,t.listener),73,1,htons(t.port),
        static_cast<BYTE>(v6?AF_INET6:AF_INET),IPPROTO_UDP,{}};
    memcpy(info.address,t.address,sizeof(t.address));
    alignas(WSACMSGHDR) char control[256]{};
    WSAMSG msg{};
    msg.Control={static_cast<ULONG>(WSA_CMSG_SPACE(sizeof(info))+WSA_CMSG_SPACE(8)),control};
    auto context=WSA_CMSG_FIRSTHDR(&msg);
    context->cmsg_level=v6?IPPROTO_IPV6:IPPROTO_IP;
    context->cmsg_type=IP_WFP_REDIRECT_CONTEXT;
    context->cmsg_len=WSA_CMSG_LEN(sizeof(info));
    memcpy(WSA_CMSG_DATA(context),&info,sizeof(info));
    auto records=WSA_CMSG_NXTHDR(&msg,context);
    assert(records);
    records->cmsg_level=context->cmsg_level;
    records->cmsg_type=IP_WFP_REDIRECT_RECORDS;
    records->cmsg_len=WSA_CMSG_LEN(8);
    memset(WSA_CMSG_DATA(records),0x6a,8);
    RxDatagram packet{};
    assert(rxProof(msg,73,t,packet) && packet.used==8 && packet.records[7]==0x6a);
    assert(!rxProof(msg,74,t,packet) && !packet.used);
    for (size_t i=0;i<sizeof(info);++i) {
        WSA_CMSG_DATA(context)[i]^=1;
        assert(!rxProof(msg,73,t,packet));
        WSA_CMSG_DATA(context)[i]^=1;
    }
    ULONG full=msg.Control.len;
    for (ULONG n=0;n<full;++n) {
        msg.Control.len=n;
        assert(!rxProof(msg,73,t,packet));
    }
    msg.Control.len=full;
    msg.dwFlags=MSG_CTRUNC;
    assert(!rxProof(msg,73,t,packet));
    msg.dwFlags=0;
    records->cmsg_type=IP_WFP_REDIRECT_CONTEXT;
    assert(!rxProof(msg,73,t,packet));
    records->cmsg_type=IP_WFP_REDIRECT_RECORDS;
    records->cmsg_len=WSA_CMSG_LEN(0);
    assert(!rxProof(msg,73,t,packet));
    records->cmsg_len=SIZE_MAX;
    assert(!rxProof(msg,73,t,packet));
}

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

// Read the actual BFE predicates, independent of their returned order.
// The same destination alone must never suffice for a redirect.
static void verifyScope(const FWPM_FILTER0& filter,const FWP_BYTE_BLOB& image,
                        const SOCKADDR_STORAGE& peer,int protocol) {
    assert(filter.numFilterConditions==5);
    auto condition=[&](const GUID& key,FWP_DATA_TYPE type) -> const FWP_CONDITION_VALUE0& {
        const FWPM_FILTER_CONDITION0* found=nullptr;
        for (UINT32 i=0;i<filter.numFilterConditions;++i) {
            const auto& item=filter.filterCondition[i];
            if (IsEqualGUID(item.fieldKey,key)) {
                assert(!found && item.matchType==FWP_MATCH_EQUAL);
                found=&item;
            }
        }
        assert(found && found->conditionValue.type==type);
        return found->conditionValue;
    };
    auto app=condition(FWPM_CONDITION_ALE_APP_ID,FWP_BYTE_BLOB_TYPE).byteBlob;
    assert(app && app->size==image.size && !memcmp(app->data,image.data,image.size));
    auto user=condition(FWPM_CONDITION_ALE_USER_ID,FWP_SECURITY_DESCRIPTOR_TYPE).sd;
    assert(user && user->data);
    verifyLogon(*user);
    assert(condition(FWPM_CONDITION_IP_PROTOCOL,FWP_UINT8).uint8==protocol);
    auto port=condition(FWPM_CONDITION_IP_REMOTE_PORT,FWP_UINT16).uint16;
    if (peer.ss_family==AF_INET) {
        const auto& ip=reinterpret_cast<const SOCKADDR_IN&>(peer);
        assert(port==ntohs(ip.sin_port));
        assert(condition(FWPM_CONDITION_IP_REMOTE_ADDRESS,FWP_UINT32).uint32==ntohl(ip.sin_addr.s_addr));
    } else {
        const auto& ip=reinterpret_cast<const SOCKADDR_IN6&>(peer);
        assert(port==ntohs(ip.sin6_port));
        auto addr=condition(FWPM_CONDITION_IP_REMOTE_ADDRESS,FWP_BYTE_ARRAY16_TYPE).byteArray16;
        assert(addr && !memcmp(addr->byteArray16,&ip.sin6_addr,16));
    }
}

// Queue a real request before invalidation. The next pipe must start empty
// and reject a request for the previous revision even from the same client.
static void verifyConsentRotation(const WCHAR* path) {
    DWORD pid=GetCurrentProcessId();
    BYTE request[37]{128};
    memcpy(request+1,&pid,sizeof(pid));
    BYTE revision[32]{1};
    for (int step=0;step<3;++step) {
        void* channel=rx_channel_open(pid);
        assert(channel);
        assert(!rx_channel_poll(channel,path,pid,revision));
        HANDLE client=CreateFileW(name,0x00100083,0,nullptr,OPEN_EXISTING,
                                  SECURITY_SQOS_PRESENT|SECURITY_IDENTIFICATION,nullptr);
        assert(client!=INVALID_HANDLE_VALUE);
        request[5]=step==1?0:1;
        DWORD used=0;
        assert(WriteFile(client,request,sizeof(request),&used,nullptr) && used==sizeof(request));
        if (step) {
            DWORD expected=step==1?0:128;
            DWORD action=0,available=0;
            for (int retry=0;retry<100 && !available;++retry) {
                action=rx_channel_poll(channel,path,pid,revision);
                assert(PeekNamedPipe(client,nullptr,0,nullptr,&available,nullptr));
                if (!available) Sleep(10);
            }
            BYTE reply=255;
            assert(available==1 && ReadFile(client,&reply,1,&used,nullptr) && used==1);
            assert(reply==expected && action==expected);
        }
        rx_channel_close(channel);
        CloseHandle(client);
    }
}

static void verifyRollback(HANDLE engine,FWP_BYTE_BLOB* image,FWP_BYTE_BLOB& user,
                           const PROCESS_INFORMATION& child,HANDLE original);

// Keep the service's duplicate of the original game handle through staging,
// child exit and rollback. No desktop request should be needed to revoke consent.
static void verifyExit(const WCHAR* path,HANDLE engine,FWP_BYTE_BLOB* image,FWP_BYTE_BLOB& user) {
    STARTUPINFOW startup{};
    startup.cb=sizeof(startup);
    PROCESS_INFORMATION child{};
    WCHAR command[]=L"fixture --exit";
    assert(CreateProcessW(path,command,nullptr,nullptr,FALSE,CREATE_SUSPENDED,
                          nullptr,nullptr,&startup,&child));
    void* channel=rx_channel_open(child.dwProcessId);
    assert(channel);
    DWORD session=0;
    assert(ProcessIdToSessionId(child.dwProcessId,&session));
    assert(rx_channel_session(channel)==session);
    HANDLE original=rx_channel_game(channel);
    assert(original && GetProcessId(original)==child.dwProcessId);
    verifyRollback(engine,image,user,child,original);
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

static void driverCompatibility() {
    // Validate the INF service contract without creating a driver service.
    QUERY_SERVICE_CONFIGW config{};
    config.dwServiceType=SERVICE_KERNEL_DRIVER;
    config.dwStartType=SERVICE_DEMAND_START;
    const std::wstring root=L"C:\\Windows";
    const std::wstring folder=L"\\System32\\DriverStore\\FileRepository\\routerx-wfp.inf_amd64_";
    const std::wstring relative=folder+L"0123456789abcdef\\routerx-wfp.sys";
    const auto expected=root+relative;
    auto accepts=[&](std::wstring input) {
        std::wstring resolved;
        config.lpBinaryPathName=input.data();
        bool ok=packagePath(config,root.c_str(),resolved);
        config.lpBinaryPathName=nullptr;
        if (ok) assert(resolved==expected);
        return ok;
    };
    assert(accepts(expected) && accepts(L"\\SystemRoot"+relative));
    assert(accepts(L"\\??\\"+expected) && accepts(L"\""+expected+L"\""));
    assert(!accepts(L"D:\\Windows"+relative) && !accepts(expected+L" args"));
    assert(!accepts(root+folder+L"\\routerx-wfp.sys"));
    assert(!accepts(root+folder+L"abcg\\routerx-wfp.sys"));
    assert(!accepts(root+folder+L"abc\\other.sys"));
    assert(!accepts(root+folder+L"abc\\..\\routerx-wfp.sys"));
    config.dwStartType=SERVICE_AUTO_START;
    assert(!accepts(expected));
    config.dwStartType=SERVICE_DEMAND_START;
    config.dwServiceType=SERVICE_WIN32_OWN_PROCESS;
    assert(!accepts(expected));
    puts("W01 demand-start driver service type and package path checked");
    WCHAR path[MAX_PATH]{};
    DWORD length=GetFullPathNameW(L"routerx-wfp.sys",ARRAYSIZE(path),path,nullptr);
    assert(length && length<ARRAYSIZE(path));
    VS_FIXEDFILEINFO info{};
    assert(driverVersion(path,info) && compatibleDriver(info));
    HANDLE image=CreateFileW(path,GENERIC_READ,FILE_SHARE_READ,nullptr,OPEN_EXISTING,0,nullptr);
    assert(image!=INVALID_HANDLE_VALUE);
    assert(!trustedImage(image,path)); // version compatibility cannot grant trust
    CloseHandle(image);
    auto changed=info;
    changed.dwFileVersionLS--;
    assert(!compatibleDriver(changed));
    changed=info;
    changed.dwFileVersionLS++;
    assert(!compatibleDriver(changed));
    changed=info;
    changed.dwFileVersionMS++;
    assert(!compatibleDriver(changed));
    changed=info;
    changed.dwFileType=VFT_APP;
    assert(!compatibleDriver(changed));
    changed=info;
    changed.dwFileSubtype=VFT2_DRV_PRINTER;
    assert(!compatibleDriver(changed));
    changed=info;
    changed.dwSignature=0;
    assert(!compatibleDriver(changed));
    assert(!driverVersion(L"routerx-wfp.inf",info));
    assert(!compatibleDriver(info));
}

int main(int argc,char** argv){
    if(argc==2 && !strcmp(argv[1],"--exit")) return 0;
    driverCompatibility();
    FWPM_SESSION0 session{};
    session.flags=FWPM_SESSION_FLAG_DYNAMIC;
    HANDLE engine{};
    assert(FwpmEngineOpen0(nullptr,RPC_C_AUTHN_WINNT,nullptr,&session,&engine)==0);
    WCHAR path[32768]{};
    assert(GetModuleFileNameW(nullptr,path,ARRAYSIZE(path)));
    verifyConsentRotation(path);
    datagramProof(false);
    datagramProof(true);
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
        UINT32 previousId=0;
        GUID previousGeneration{};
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
            UINT32 calloutId=0;
            auto status=RxStageRedirect(engine,sub.subLayerKey,image,&user,pid,pid+1,49326,peer,(UINT8)protocol,&filterId,true,&calloutId);
            if(status){FwpmTransactionAbort0(engine);return (int)status;}
            assert(filterId!=0);
            FWPM_FILTER0* scoped=nullptr;
            assert(!FwpmFilterGetById0(engine,filterId,&scoped));
            assert(scoped->rawContext==RxPack(pid,pid+1,49326));
            verifyScope(*scoped,*image,peer,protocol);
            assert(scoped->action.type==FWP_ACTION_CALLOUT_TERMINATING);
            assert(IsEqualGUID(scoped->action.calloutKey,RxKeys[family==AF_INET6?1:0]));
            FwpmFreeMemory0(reinterpret_cast<void**>(&scoped));
            const bool v6=family==AF_INET6;
            const GUID generation=sub.subLayerKey;
            assert(!registeredCallout(engine,v6,calloutId,generation));
            FWPM_CALLOUT0* staged=nullptr;
            assert(!FwpmCalloutGetByKey0(engine,&RxKeys[v6?1:0],&staged));
            assert(staged->calloutId==calloutId);
            // Only simulate registration on a local copy. Never register a driver.
            auto observed=*staged; // keep the BFE blob alive through all comparisons
            observed.flags|=FWPM_CALLOUT_FLAG_REGISTERED;
            assert(matchesCallout(observed,v6,calloutId,generation));
            // The first transaction was aborted and its object disappeared.
            // Recreating that key must not satisfy the previous session's pin.
            if (protocol==IPPROTO_UDP) {
                assert(!IsEqualGUID(previousGeneration,generation));
                assert(!matchesCallout(observed,v6,previousId,previousGeneration));
                // Force the reused-ID case even if this BFE assigned a new one.
                observed.calloutId=previousId;
                assert(!matchesCallout(observed,v6,previousId,previousGeneration));
                observed.calloutId=calloutId;
            }
            previousId=calloutId;
            previousGeneration=generation;
            observed.providerData.size--;
            assert(!matchesCallout(observed,v6,calloutId,generation));
            observed.providerData.size=sizeof(GUID);
            observed.providerData.data=nullptr;
            assert(!matchesCallout(observed,v6,calloutId,generation));
            observed.providerData=staged->providerData;
            observed.calloutId^=1;
            assert(!matchesCallout(observed,v6,calloutId,generation));
            observed.calloutId=calloutId;
            observed.calloutKey=RxKeys[v6?0:1];
            assert(!matchesCallout(observed,v6,calloutId,generation));
            observed.calloutKey=RxKeys[v6?1:0];
            observed.applicableLayer=v6?FWPM_LAYER_ALE_CONNECT_REDIRECT_V4:FWPM_LAYER_ALE_CONNECT_REDIRECT_V6;
            assert(!matchesCallout(observed,v6,calloutId,generation));
            FwpmFreeMemory0(reinterpret_cast<void**>(&staged));
            assert(!FwpmTransactionAbort0(engine));
            FWPM_CALLOUT0* missing=nullptr;
            assert(FwpmCalloutGetByKey0(engine,&RxKeys[family==AF_INET6?1:0],&missing)==(DWORD)FWP_E_CALLOUT_NOT_FOUND);
        }
    }
    verifyExit(path,engine,image,user);
    puts("W02 BFE readback matched image, logon, protocol, port and origin for both families");
    LocalFree(user.data);
    FwpmFreeMemory0(reinterpret_cast<void**>(&image));
    return (int)FwpmEngineClose0(engine);
}

static void verifyRollback(HANDLE engine,FWP_BYTE_BLOB* image,FWP_BYTE_BLOB& user,
                           const PROCESS_INFORMATION& child,HANDLE original) {
    // Both families share one transaction, with exactly one callout per
    // family. Repeat with a rejected final listener to cover partial setup.
    enum class Denial { Revoked, Expired, Duplicate, Withdrawn, WrongProcess, Exited };
    for (auto denial : {Denial::Revoked,Denial::Expired,Denial::Duplicate,Denial::Withdrawn,
                        Denial::WrongProcess,Denial::Exited}) {
        const bool reject=denial==Denial::Duplicate;
        assert(!FwpmTransactionBegin0(engine,0));
        FWPM_SUBLAYER0 sub{};
        wchar_t name[]=L"RouterX bundle validation";
        sub.displayData.name=name;
        assert(SUCCEEDED(CoCreateGuid(&sub.subLayerKey)));
        assert(!FwpmSubLayerAdd0(engine,&sub,nullptr));
        RedirectTarget targets[4]{};
        RedirectIds ids{};
        for (int i=0;i<4;++i) {
            auto& target=targets[i];
            target.game=child.dwProcessId;
            target.port=static_cast<UINT16>(49100+i);
            target.listener=static_cast<UINT16>(49320+i);
            target.protocol=i%2 ? IPPROTO_UDP : IPPROTO_TCP;
            target.version=i<2?4:6;
            target.address[0]=i<2?192:0x20;
            target.address[i<2?3:15]=1;
        }
        if (reject) targets[3].listener=targets[0].listener;
        assert(stageBatch(engine,sub.subLayerKey,image,&user,targets,4,ids)==!reject);
        assert(ids.filters[0] && ids.filters[1] && ids.filters[2] && (!!ids.filters[3])==!reject);
        assert(ids.callouts[0]!=ids.callouts[1]);
        assert(IsEqualGUID(ids.generation,sub.subLayerKey));
        const auto stagedIds=ids;
        const WCHAR marker[]=L"fixture-device.revoked";
        assert(admissionCurrent(marker,UINT64_MAX));
        assert(!admissionCurrent(marker,0));
        assert(!admissionCurrent(L"missing-fixture-directory\\device.revoked",UINT64_MAX));
        HANDLE revoked=INVALID_HANDLE_VALUE;
        if (denial==Denial::Revoked) {
            revoked=CreateFileW(marker,GENERIC_WRITE,FILE_SHARE_READ,nullptr,CREATE_NEW,
                                FILE_ATTRIBUTE_TEMPORARY|FILE_FLAG_DELETE_ON_CLOSE,nullptr);
            assert(revoked!=INVALID_HANDLE_VALUE);
            assert(!markerClear(marker));
        }
        // A withdrawn policy aborts even after all four listeners staged,
        // with no marker and a still-valid deadline.
        const bool current=!reject && denial!=Denial::Withdrawn;
        const auto expires=denial==Denial::Expired?0:UINT64_MAX;
        const HANDLE process=denial==Denial::WrongProcess?GetCurrentProcess():original;
        assert(rx_redirect_process_current(original,targets[0].game));
        if (denial==Denial::Exited) {
            // Only the process changes between a fully eligible bundle and
            // finalization. Wait for actual exit, not a termination request.
            assert(commitAllowed(current,marker,expires,original,targets[0].game));
            assert(ResumeThread(child.hThread)!=DWORD(-1));
            assert(WaitForSingleObject(original,10000)==WAIT_OBJECT_0);
            assert(GetProcessId(original)==targets[0].game);
            assert(current && admissionCurrent(marker,expires));
        }
        assert(!commitAllowed(current,marker,expires,process,targets[0].game));
        assert(!rx_finish_redirect(engine,current,marker,expires,process,targets[0].game,&ids));
        if (revoked!=INVALID_HANDLE_VALUE) CloseHandle(revoked);
        for (auto id:ids.filters) assert(!id);
        for (auto id:ids.callouts) assert(!id);
        const GUID empty{};
        assert(IsEqualGUID(ids.generation,empty));
        for (auto id:stagedIds.filters) if (id) {
            FWPM_FILTER0* removed=nullptr;
            assert(FwpmFilterGetById0(engine,id,&removed)==(DWORD)FWP_E_FILTER_NOT_FOUND);
        }
        for (const auto& key:RxKeys) {
            FWPM_CALLOUT0* removed=nullptr;
            assert(FwpmCalloutGetByKey0(engine,&key,&removed)==(DWORD)FWP_E_CALLOUT_NOT_FOUND);
        }
        FWPM_SUBLAYER0* removedSub=nullptr;
        assert(FwpmSubLayerGetByKey0(engine,&sub.subLayerKey,&removedSub)==(DWORD)FWP_E_SUBLAYER_NOT_FOUND);
    }
    // Prove the final abort released the transaction before session teardown.
    assert(!FwpmTransactionBegin0(engine,0));
    assert(!FwpmTransactionAbort0(engine));
    std::puts("W01 post-stage process mismatch and exit rolled back both families, cleared IDs and released transaction");
}
