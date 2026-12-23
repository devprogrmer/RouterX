#pragma once
#include "keys.h"
#include "policy.h"

// Called inside the service's dynamic WFP transaction only. The caller must
// have authenticated both the image and exact origin, verified the registered
// driver and bound the local proxy before committing any redirect.
static DWORD RxStageRedirect(HANDLE engine, const GUID& sublayer,
                             FWP_BYTE_BLOB* image, FWP_BYTE_BLOB* user,
                             DWORD game, DWORD service, UINT16 local,
                             const SOCKADDR_STORAGE& origin, UINT8 proto, UINT64* filterId,
                             bool createCallout=true, UINT32* calloutId=nullptr) {
    if (!filterId) return ERROR_INVALID_PARAMETER;
    *filterId=0;
    auto context = RxPack(game,service,local);
    bool v6 = origin.ss_family == AF_INET6;
    if (!context || !image || !user || !image->size || !user->size ||
        (!v6 && origin.ss_family!=AF_INET) ||
        (proto!=IPPROTO_TCP && proto!=IPPROTO_UDP)) return ERROR_INVALID_PARAMETER;

    FWPM_FILTER_CONDITION0 scope[5]{};
    for (auto& c:scope) c.matchType=FWP_MATCH_EQUAL;
    scope[0].fieldKey=FWPM_CONDITION_ALE_APP_ID;
    scope[0].conditionValue.type=FWP_BYTE_BLOB_TYPE;
    scope[0].conditionValue.byteBlob=image;
    scope[1].fieldKey=FWPM_CONDITION_ALE_USER_ID;
    scope[1].conditionValue.type=FWP_SECURITY_DESCRIPTOR_TYPE;
    scope[1].conditionValue.sd=user;
    scope[2].fieldKey=FWPM_CONDITION_IP_PROTOCOL;
    scope[2].conditionValue.type=FWP_UINT8;
    scope[2].conditionValue.uint8=proto;
    scope[3].fieldKey=FWPM_CONDITION_IP_REMOTE_PORT;
    scope[3].conditionValue.type=FWP_UINT16;
    scope[4].fieldKey=FWPM_CONDITION_IP_REMOTE_ADDRESS;
    auto& address=scope[4].conditionValue;
    FWP_BYTE_ARRAY16 ip{};
    if (v6) {
        const auto& peer=reinterpret_cast<const SOCKADDR_IN6&>(origin);
        if (!peer.sin6_port || peer.sin6_scope_id ||
            IN6_IS_ADDR_UNSPECIFIED(&peer.sin6_addr) || IN6_IS_ADDR_LOOPBACK(&peer.sin6_addr) ||
            IN6_IS_ADDR_MULTICAST(&peer.sin6_addr) || IN6_IS_ADDR_V4MAPPED(&peer.sin6_addr))
            return ERROR_INVALID_PARAMETER;
        scope[3].conditionValue.uint16=ntohs(peer.sin6_port);
        memcpy(ip.byteArray16,&peer.sin6_addr,16);
        address.type=FWP_BYTE_ARRAY16_TYPE;
        address.byteArray16=&ip;
    } else {
        const auto& peer=reinterpret_cast<const SOCKADDR_IN&>(origin);
        auto dst=ntohl(peer.sin_addr.s_addr);
        if (!peer.sin_port || !(dst>>24) || (dst>>24)==127 || (dst>>24)>=224)
            return ERROR_INVALID_PARAMETER;
        scope[3].conditionValue.uint16=ntohs(peer.sin_port);
        address.type=FWP_UINT32;
        address.uint32=dst;
    }
    wchar_t name[]=L"RouterX scoped game connect";
    FWPM_CALLOUT0 callout{};
    callout.calloutKey=RxKeys[v6?1:0];
    callout.displayData.name=name;
    callout.applicableLayer=v6 ? FWPM_LAYER_ALE_CONNECT_REDIRECT_V6 : FWPM_LAYER_ALE_CONNECT_REDIRECT_V4;
    if (createCallout) {
        // BFE may recycle the numeric ID after deletion. Copy this dynamic
        // batch's unique sublayer key into each callout as a generation tag.
        GUID generation=sublayer;
        callout.providerData.size=sizeof(generation);
        callout.providerData.data=reinterpret_cast<BYTE*>(&generation);
        DWORD status=FwpmCalloutAdd0(engine,&callout,nullptr,calloutId);
        if (status) return status;
    }
    FWPM_FILTER0 rule{};
    rule.displayData.name=name;
    rule.layerKey=callout.applicableLayer;
    rule.subLayerKey=sublayer;
    rule.action.type=FWP_ACTION_CALLOUT_TERMINATING;
    rule.action.calloutKey=callout.calloutKey;
    rule.rawContext=context;
    rule.filterCondition=scope;
    rule.numFilterConditions=ARRAYSIZE(scope);
    rule.weight.type=FWP_EMPTY;
    return FwpmFilterAdd0(engine,&rule,nullptr,filterId);
}
