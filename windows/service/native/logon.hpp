#pragma once
#include <windows.h>

// A user account can have several simultaneous logons. Keep the SID in
// caller-owned storage so it outlives both the token and its query buffer.
struct GameLogon {
    alignas(DWORD) BYTE sid[SECURITY_MAX_SID_SIZE];

    bool read(HANDLE process) {
        HANDLE token=nullptr;
        if (!OpenProcessToken(process, TOKEN_QUERY, &token)) return false;
        alignas(TOKEN_GROUPS) BYTE storage[sizeof(TOKEN_GROUPS)+SECURITY_MAX_SID_SIZE+64]{};
        DWORD used=0;
        BOOL ok=GetTokenInformation(token, TokenLogonSid, storage, sizeof(storage), &used);
        CloseHandle(token);
        if (!ok || used<sizeof(TOKEN_GROUPS)) return false;
        auto groups=reinterpret_cast<TOKEN_GROUPS*>(storage);
        if (groups->GroupCount!=1) return false;
        const auto& group=groups->Groups[0];
        return IsValidSid(group.Sid) &&
               (group.Attributes & SE_GROUP_USE_FOR_DENY_ONLY)==0 &&
               CopySid(sizeof(sid),sid,group.Sid);
    }
};
