// WFP connect redirect. There is no user-accessible device, control channel,
// packet parsing, process manipulation or persistent filter in this driver.
#include <ntddk.h>
#include <ndis.h>
#include <fwpsk.h>
#include "redirect_info.h"
C_ASSERT(sizeof(RX_REDIRECT_INFO)==40);
#include "keys.h"

static HANDLE redirect;
static UINT32 ids[2];
DRIVER_INITIALIZE DriverEntry;
DRIVER_UNLOAD RxUnload;

static NTSTATUS NTAPI RxNotify(FWPS_CALLOUT_NOTIFY_TYPE type, const GUID* key,
                                FWPS_FILTER1* filter) {
    UNREFERENCED_PARAMETER(type);
    UNREFERENCED_PARAMETER(key);
    UNREFERENCED_PARAMETER(filter);
    return STATUS_SUCCESS;
}

static VOID NTAPI RxClassify(const FWPS_INCOMING_VALUES0* values,
    const FWPS_INCOMING_METADATA_VALUES0* info, VOID* layerData, const VOID* ctx,
    const FWPS_FILTER1* filter, UINT64 flow, FWPS_CLASSIFY_OUT0* out) {
    UNREFERENCED_PARAMETER(flow);
    UNREFERENCED_PARAMETER(layerData);
    if (!(out->rights & FWPS_RIGHT_ACTION_WRITE)) return;
    out->actionType = FWP_ACTION_CONTINUE;
    if (!ctx || !FWPS_IS_METADATA_FIELD_PRESENT(info, FWPS_METADATA_FIELD_PROCESS_ID)) return;
    BOOLEAN v6 = values->layerId == FWPS_LAYER_ALE_CONNECT_REDIRECT_V6;
    if (!v6 && values->layerId != FWPS_LAYER_ALE_CONNECT_REDIRECT_V4) return;
    UINT32 proto = v6 ? FWPS_FIELD_ALE_CONNECT_REDIRECT_V6_IP_PROTOCOL :
                        FWPS_FIELD_ALE_CONNECT_REDIRECT_V4_IP_PROTOCOL;
    UINT32 flags = v6 ? FWPS_FIELD_ALE_CONNECT_REDIRECT_V6_FLAGS :
                        FWPS_FIELD_ALE_CONNECT_REDIRECT_V4_FLAGS;
    if (proto>=values->valueCount || flags>=values->valueCount) return;
    UINT64 policy = filter->context;
    if (!RxEligible(policy,info->processId,values->incomingValue[proto].value.uint8,
        info->redirectRecords &&
        FwpsQueryConnectionRedirectState0(info->redirectRecords, redirect, NULL) != FWPS_CONNECTION_NOT_REDIRECTED,
        (values->incomingValue[flags].value.uint32 & FWP_CONDITION_FLAG_IS_LOOPBACK)!=0)) return;

    UINT64 handle = 0;
    if (!NT_SUCCESS(FwpsAcquireClassifyHandle0((VOID*)ctx,0,&handle))) return;
    RX_REDIRECT_INFO* original = (RX_REDIRECT_INFO*)ExAllocatePool2(
        POOL_FLAG_NON_PAGED,sizeof(RX_REDIRECT_INFO),'IfXR');
    if (!original) {
        FwpsReleaseClassifyHandle0(handle);
        return;
    }
    FWPS_CONNECT_REQUEST0* request = NULL;
    NTSTATUS status = FwpsAcquireWritableLayerDataPointer0(handle,filter->filterId,0,
        (VOID**)&request,out);
    if (NT_SUCCESS(status)) {
        SOCKADDR_STORAGE* addr = &request->remoteAddressAndPort;
        if (addr->ss_family == (v6 ? AF_INET6 : AF_INET) &&
            !request->localRedirectContext && !request->localRedirectHandle &&
            (!v6 || !((SOCKADDR_IN6*)addr)->sin6_scope_id)) {
            original->version = 1;
            original->policy = policy;
            original->filterId = filter->filterId;
            original->family = (RX8)addr->ss_family;
            original->protocol = values->incomingValue[proto].value.uint8;
            if (v6) {
                SOCKADDR_IN6* peer = (SOCKADDR_IN6*)addr;
                original->port = peer->sin6_port;
                RtlCopyMemory(original->address,&peer->sin6_addr,sizeof(peer->sin6_addr));
            } else {
                SOCKADDR_IN* peer = (SOCKADDR_IN*)addr;
                original->port = peer->sin_port;
                RtlCopyMemory(original->address,&peer->sin_addr,sizeof(peer->sin_addr));
            }
            // WFP owns the context after the modified request is applied.
            request->localRedirectContext = original;
            request->localRedirectContextSize = sizeof(*original);
            original = NULL;
            RtlZeroMemory(addr,sizeof(*addr));
            if (v6) {
                SOCKADDR_IN6* peer = (SOCKADDR_IN6*)addr;
                peer->sin6_family = AF_INET6;
                peer->sin6_port = RtlUshortByteSwap((UINT16)policy);
                peer->sin6_addr.u.Byte[15] = 1;
            } else {
                SOCKADDR_IN* peer = (SOCKADDR_IN*)addr;
                peer->sin_family = AF_INET;
                peer->sin_port = RtlUshortByteSwap((UINT16)policy);
                peer->sin_addr.S_un.S_addr = RtlUlongByteSwap(0x7f000001);
            }
            request->localRedirectTargetPID = (UINT32)((policy>>16)&0xffffff);
            request->localRedirectHandle = redirect;
            out->actionType = FWP_ACTION_PERMIT;
            out->rights |= FWPS_RIGHT_ACTION_WRITE;
        }
        FwpsApplyModifiedLayerData0(handle,request,0);
    }
    if (original) ExFreePoolWithTag(original,'IfXR');
    FwpsReleaseClassifyHandle0(handle);
}

VOID RxUnload(PDRIVER_OBJECT driver) {
    for (int i=0;i<2;++i) {
        if (ids[i]) FwpsCalloutUnregisterById0(ids[i]);
    }
    if (redirect) FwpsRedirectHandleDestroy0(redirect);
    if (driver->DeviceObject) IoDeleteDevice(driver->DeviceObject);
}

NTSTATUS DriverEntry(PDRIVER_OBJECT driver, PUNICODE_STRING registry) {
    UNREFERENCED_PARAMETER(registry);
    PDEVICE_OBJECT device = NULL;
    NTSTATUS result = IoCreateDevice(driver,0,NULL,FILE_DEVICE_NETWORK,
        FILE_DEVICE_SECURE_OPEN,FALSE,&device);
    if (!NT_SUCCESS(result)) return result;
    result = FwpsRedirectHandleCreate0(&RxProvider,0,&redirect);
    for (int i=0;i<2 && NT_SUCCESS(result);++i) {
        FWPS_CALLOUT1 cb = {0};
        cb.calloutKey = RxKeys[i];
        cb.classifyFn = RxClassify;
        cb.notifyFn = RxNotify;
        result = FwpsCalloutRegister1(device,&cb,&ids[i]);
    }
    if (!NT_SUCCESS(result)) {
        RxUnload(driver);
        return result;
    }
    driver->DriverUnload = RxUnload;
    device->Flags &= ~DO_DEVICE_INITIALIZING;
    return STATUS_SUCCESS;
}
