// WFP ALE admission for one private loopback endpoint. No global firewall
// policy is changed. All objects belong to an atomic, dynamic engine session.
#define WIN32_LEAN_AND_MEAN
#include <winsock2.h>
#include <windows.h>
#include <objbase.h>
#include <initguid.h>
#include <fwpmu.h>

static DWORD install(HANDLE engine, const GUID& layer, const GUID& sublayer,
                     FWP_BYTE_BLOB* app, UINT16 port, UINT8 protocol, bool v6) {
    FWP_BYTE_ARRAY16 loop6{};
    loop6.byteArray16[15] = 1;
    FWPM_FILTER_CONDITION0 scope[4]{};
    scope[0].fieldKey = FWPM_CONDITION_IP_REMOTE_ADDRESS;
    scope[0].matchType = FWP_MATCH_EQUAL;
    if (v6) {
        scope[0].conditionValue.type = FWP_BYTE_ARRAY16_TYPE;
        scope[0].conditionValue.byteArray16 = &loop6;
    } else {
        scope[0].conditionValue.type = FWP_UINT32;
        scope[0].conditionValue.uint32 = 0x7f000001;
    }
    scope[1].fieldKey = FWPM_CONDITION_IP_REMOTE_PORT;
    scope[1].matchType = FWP_MATCH_EQUAL;
    scope[1].conditionValue.type = FWP_UINT16;
    scope[1].conditionValue.uint16 = port;
    scope[2].fieldKey = FWPM_CONDITION_IP_PROTOCOL;
    scope[2].matchType = FWP_MATCH_EQUAL;
    scope[2].conditionValue.type = FWP_UINT8;
    scope[2].conditionValue.uint8 = protocol;
    scope[3].fieldKey = FWPM_CONDITION_ALE_APP_ID;
    scope[3].matchType = FWP_MATCH_EQUAL;
    scope[3].conditionValue.type = FWP_BYTE_BLOB_TYPE;
    scope[3].conditionValue.byteBlob = app;

    FWPM_FILTER0 rule{};
    wchar_t name[] = L"RouterX game endpoint";
    rule.displayData.name = name;
    rule.layerKey = layer;
    rule.subLayerKey = sublayer;
    rule.filterCondition = scope;
    rule.weight.type = FWP_UINT8;
    // The permit is soft. Existing firewall policy can still deny the app.
    rule.weight.uint8 = 12;
    rule.action.type = FWP_ACTION_PERMIT;
    rule.numFilterConditions = 4;
    DWORD status = FwpmFilterAdd0(engine, &rule, nullptr, nullptr);
    if (status != ERROR_SUCCESS) return status;
    rule.weight.uint8 = 2;
    rule.action.type = FWP_ACTION_BLOCK;
    rule.numFilterConditions = 3;
    return FwpmFilterAdd0(engine, &rule, nullptr, nullptr);
}

extern "C" DWORD rx_open(const wchar_t* path, UINT16 port, HANDLE* output) {
    *output = nullptr;
    GUID id{};
    if (FAILED(CoCreateGuid(&id))) return ERROR_INVALID_DATA;
    FWPM_SESSION0 session{};
    session.flags = FWPM_SESSION_FLAG_DYNAMIC;
    session.txnWaitTimeoutInMSec = 3000;
    HANDLE h{};
    auto status = FwpmEngineOpen0(nullptr, RPC_C_AUTHN_WINNT, nullptr, &session, &h);
    if (status != ERROR_SUCCESS) return status;
    FWP_BYTE_BLOB* app = nullptr;
    status = FwpmGetAppIdFromFileName0(path, &app);
    if (!status) status = FwpmTransactionBegin0(h, 0);
    if (!status) {
        wchar_t name[] = L"RouterX scoped local admission";
        FWPM_SUBLAYER0 sub{};
        sub.displayData.name = name;
        sub.subLayerKey = id;
        sub.weight = 0x4000;
        status = FwpmSubLayerAdd0(h, &sub, nullptr);
        for (int i = 0; i < 4 && !status; ++i) {
            bool v6 = i >= 2;
            status = install(h, v6 ? FWPM_LAYER_ALE_AUTH_CONNECT_V6 : FWPM_LAYER_ALE_AUTH_CONNECT_V4,
                             id, app, port, i % 2 ? IPPROTO_TCP : IPPROTO_UDP, v6);
        }
        if (!status) status = FwpmTransactionCommit0(h);
        if (status) FwpmTransactionAbort0(h);
    }
    if (app) FwpmFreeMemory0(reinterpret_cast<void**>(&app));
    if (status) FwpmEngineClose0(h);
    else *output = h;
    return status;
}

extern "C" void rx_close(HANDLE engine) {
    FwpmEngineClose0(engine);
}
