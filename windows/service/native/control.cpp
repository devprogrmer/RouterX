// Local control plane for the two explicit desktop actions. The service
// owns the first and only instance. No caller-supplied path or address.
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <sddl.h>
#include <string>
#include <cstring>
#include "logon.hpp"
#include <wincrypt.h>
#include <wintrust.h>
#include <softpub.h>
#pragma comment(lib, "crypt32.lib")

// Inspect the leaf of the chain Windows actually accepted, never a
// certificate selected by subject string from the embedded certificate bag.
extern "C" DWORD rx_publisher(HANDLE file, const WCHAR* path, BYTE* output) {
    HMODULE module=GetModuleHandleW(L"wintrust.dll");
    if(!module) return 0;
    auto provider=reinterpret_cast<decltype(&WTHelperProvDataFromStateData)>(
        GetProcAddress(module,"WTHelperProvDataFromStateData"));
    auto signer=reinterpret_cast<decltype(&WTHelperGetProvSignerFromChain)>(
        GetProcAddress(module,"WTHelperGetProvSignerFromChain"));
    if(!provider || !signer) return 0;
    WINTRUST_FILE_INFO image{};
    image.cbStruct=sizeof(image);
    image.pcwszFilePath=path;
    image.hFile=file;
    WINTRUST_DATA data{};
    data.cbStruct=sizeof(data);
    data.dwUIChoice=WTD_UI_NONE;
    data.fdwRevocationChecks=WTD_REVOKE_WHOLECHAIN;
    data.dwUnionChoice=WTD_CHOICE_FILE;
    data.pFile=&image;
    data.dwStateAction=WTD_STATEACTION_VERIFY;
    data.dwProvFlags=WTD_CACHE_ONLY_URL_RETRIEVAL|WTD_REVOCATION_CHECK_CHAIN_EXCLUDE_ROOT;
    GUID policy=WINTRUST_ACTION_GENERIC_VERIFY_V2;
    DWORD success=0;
    const HWND silent=reinterpret_cast<HWND>(INVALID_HANDLE_VALUE);
    if(WinVerifyTrust(silent,&policy,&data)==ERROR_SUCCESS) {
        auto state=provider(data.hWVTStateData);
        auto chain=state ? signer(state,0,FALSE,0) : nullptr;
        if(chain && chain->csCertChain && chain->pasCertChain) {
            auto cert=chain->pasCertChain[0].pCert;
            DWORD size=32;
            if(cert && CryptHashCertificate2(L"SHA256",0,nullptr,cert->pbCertEncoded,
                cert->cbCertEncoded,output,&size) && size==32) success=1;
        }
    }
    data.dwStateAction=WTD_STATEACTION_CLOSE;
    WinVerifyTrust(silent,&policy,&data);
    return success;
}

namespace {
struct Owned {
    HANDLE value;
    ~Owned(){ if(value && value!=INVALID_HANDLE_VALUE) CloseHandle(value); }
};
struct Pipe {
    HANDLE handle;
    HANDLE game;
    GameLogon logon;
    DWORD session;
    ULONGLONG connected;
    bool answered;
};
constexpr wchar_t name[]=L"\\\\.\\pipe\\RouterX.Game.v1";

bool sameClient(Pipe* p,const WCHAR* expected) {
    ULONG pid=0, clientSession=0;
    if(!GetNamedPipeClientProcessId(p->handle,&pid) || pid<=4 ||
       !GetNamedPipeClientSessionId(p->handle,&clientSession) || clientSession!=p->session) return false;
    Owned process{OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION|SYNCHRONIZE,FALSE,pid)};
    if(!process.value || WaitForSingleObject(process.value,0)!=WAIT_TIMEOUT) return false;
    WCHAR path[32768];
    DWORD length=ARRAYSIZE(path);
    if(!QueryFullProcessImageNameW(process.value,0,path,&length)) return false;
    GameLogon client{};
    return CompareStringOrdinal(path,(int)length,expected,-1,TRUE)==CSTR_EQUAL &&
           client.read(process.value) && EqualSid(client.sid,p->logon.sid) &&
           WaitForSingleObject(process.value,0)==WAIT_TIMEOUT;
}
void reset(Pipe* p) {
    DisconnectNamedPipe(p->handle);
    p->answered=false;
    p->connected=0;
}
}

extern "C" void* rx_channel_open(DWORD game) {
    DWORD session=0;
    Owned process{OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION|SYNCHRONIZE,FALSE,game)};
    if(!process.value || !ProcessIdToSessionId(game,&session) ||
       WaitForSingleObject(process.value,0)!=WAIT_TIMEOUT) return nullptr;
    GameLogon logon{};
    if(!logon.read(process.value)) return nullptr;
    WCHAR* sid=nullptr;
    if(!ConvertSidToStringSidW(logon.sid,&sid)) return nullptr;
    // The game logon can read and write messages, but cannot create
    // another pipe instance. Only SYSTEM receives full access.
    std::wstring acl=L"D:P(A;;GA;;;SY)(A;;0x00100083;;;";
    acl+=sid;
    acl+=L")";
    LocalFree(sid);
    PSECURITY_DESCRIPTOR sd=nullptr;
    if(!ConvertStringSecurityDescriptorToSecurityDescriptorW(acl.c_str(),SDDL_REVISION_1,&sd,nullptr)) return nullptr;
    SECURITY_ATTRIBUTES security{sizeof(SECURITY_ATTRIBUTES),sd,FALSE};
    HANDLE channel=CreateNamedPipeW(name,PIPE_ACCESS_DUPLEX|FILE_FLAG_FIRST_PIPE_INSTANCE,
        PIPE_TYPE_MESSAGE|PIPE_READMODE_MESSAGE|PIPE_NOWAIT|PIPE_REJECT_REMOTE_CLIENTS,
        1,64,64,1000,&security);
    LocalFree(sd);
    if(channel==INVALID_HANDLE_VALUE) return nullptr;
    auto p=static_cast<Pipe*>(HeapAlloc(GetProcessHeap(),HEAP_ZERO_MEMORY,sizeof(Pipe)));
    if(!p) { CloseHandle(channel); return nullptr; }
    p->handle=channel;
    p->logon=logon;
    p->game=process.value;
    process.value=nullptr;
    p->session=session;
    return p;
}

extern "C" DWORD rx_channel_session(const void* ctx) {
    return static_cast<const Pipe*>(ctx)->session;
}

extern "C" HANDLE rx_channel_game(void* ctx) {
    auto p=static_cast<Pipe*>(ctx);
    HANDLE copy=nullptr;
    if (WaitForSingleObject(p->game,0)!=WAIT_TIMEOUT ||
        !DuplicateHandle(GetCurrentProcess(),p->game,GetCurrentProcess(),&copy,
                         0,FALSE,DUPLICATE_SAME_ACCESS)) return nullptr;
    return copy;
}

extern "C" void rx_channel_close(void* ctx) {
    auto p=static_cast<Pipe*>(ctx);
    CloseHandle(p->handle);
    CloseHandle(p->game);
    HeapFree(GetProcessHeap(),0,p);
}

// Read-only probe for the SCM test harness. Leave both the message and the
// connection untouched so retirement takes the normal channel close path.
extern "C" DWORD rx_channel_queued(void* ctx,const WCHAR* expected,DWORD game,const BYTE* revision) {
    auto p=static_cast<Pipe*>(ctx);
    BYTE message[37]{};
    DWORD used=0,available=0;
    if(p->answered || !PeekNamedPipe(p->handle,message,sizeof(message),&used,&available,nullptr) ||
       used!=sizeof(message) || available!=sizeof(message) ||
       memcmp(message+1,&game,4) || memcmp(message+5,revision,32) ||
       GetProcessId(p->game)!=game || WaitForSingleObject(p->game,0)!=WAIT_TIMEOUT ||
       !sameClient(p,expected)) return 0;
    return message[0];
}

// Polled from the service reconciliation loop. No blocking connect or
// flush, and at most one fixed-size request per connected client.
extern "C" DWORD rx_channel_poll(void* ctx,const WCHAR* expected,DWORD game,const BYTE* revision) {
    auto p=static_cast<Pipe*>(ctx);
    // An exited game revokes approval even if discovery still reports its PID.
    if(GetProcessId(p->game)!=game || WaitForSingleObject(p->game,0)!=WAIT_TIMEOUT) return 129;
    if(!p->connected) {
        if(ConnectNamedPipe(p->handle,nullptr)) return 0;
        DWORD error=GetLastError();
        if(error==ERROR_PIPE_LISTENING) return 0;
        if(error!=ERROR_PIPE_CONNECTED){reset(p);return 0;}
        p->connected=GetTickCount64();
    }
    DWORD available=0;
    if(!PeekNamedPipe(p->handle,nullptr,0,nullptr,&available,nullptr) ||
       GetTickCount64()-p->connected>3000) {reset(p);return 0;}
    if(p->answered || !available) return 0;
    BYTE message[37]{};
    DWORD used=0;
    BYTE action=0;
    if(available==sizeof(message) &&
       ReadFile(p->handle,message,sizeof(message),&used,nullptr) && used==sizeof(message) &&
       (message[0]==128 || message[0]==129 || (message[0]>=130 && message[0]<=134) ||
        (message[0]>=144 && message[0]<=149) || (message[0]>=160 && message[0]<=163)) &&
       !memcmp(message+1,&game,4) && !memcmp(message+5,revision,32) &&
       sameClient(p,expected) && WaitForSingleObject(p->game,0)==WAIT_TIMEOUT) action=message[0];
    p->answered=true;
    if(!WriteFile(p->handle,&action,1,&used,nullptr) || used!=1){reset(p);return 0;}
    return action;
}

// Read-only user-mode inventory. No ShellExecute, command parsing, registry
// enumeration or fallback to PATH. Caller provides a bounded writable buffer.
extern "C" DWORD rx_app_path(const WCHAR* key, DWORD view, WCHAR* output, DWORD capacity) {
    if (!key || !output || view >= 4 || capacity < 2 || capacity > 32768) return 0;
    const HKEY hive = view < 2 ? HKEY_CURRENT_USER : HKEY_LOCAL_MACHINE;
    DWORD size = capacity * sizeof(WCHAR);
    const DWORD flags = RRF_RT_REG_SZ | RRF_NOEXPAND |
        (view % 2 == 0 ? RRF_SUBKEY_WOW6464KEY : RRF_SUBKEY_WOW6432KEY);
    if (RegGetValueW(hive,key,nullptr,flags,nullptr,output,&size) != ERROR_SUCCESS ||
        size % sizeof(WCHAR) != 0 || size < 2*sizeof(WCHAR) || size > capacity*sizeof(WCHAR)) return 0;
    const DWORD count = size / sizeof(WCHAR) - 1;
    return output[count] == L'\0' ? count : 0;
}

extern "C" DWORD rx_fixed_drive(WCHAR letter) {
    const WCHAR root[] = {letter,L':',L'\\',0};
    return GetDriveTypeW(root) == DRIVE_FIXED;
}
