#pragma once
// Shared by the kernel build and the hosted startup failure fixture.
// Publish only successful acquisitions, independently of numeric ID values.
static UINT32 ids[2];
static UINT32 registeredCount;

VOID RxUnload(PDRIVER_OBJECT driver) {
    while (registeredCount) {
        FwpsCalloutUnregisterById0(ids[--registeredCount]);
    }
    if (redirect) {
        FwpsRedirectHandleDestroy0(redirect);
        redirect = NULL;
    }
    if (driver->DeviceObject) IoDeleteDevice(driver->DeviceObject);
}

NTSTATUS DriverEntry(PDRIVER_OBJECT driver, PUNICODE_STRING registry) {
    UNREFERENCED_PARAMETER(registry);
    PDEVICE_OBJECT device = NULL;
    HANDLE acquired = NULL;
    NTSTATUS result = IoCreateDevice(driver,0,NULL,FILE_DEVICE_NETWORK,
        FILE_DEVICE_SECURE_OPEN,FALSE,&device);
    if (!NT_SUCCESS(result)) return result;
    result = FwpsRedirectHandleCreate0(&RxProvider,0,&acquired);
    if (NT_SUCCESS(result)) redirect = acquired;
    for (int i=0;i<2 && NT_SUCCESS(result);++i) {
        FWPS_CALLOUT1 cb = {0};
        UINT32 id = 0;
        cb.calloutKey = RxKeys[i];
        cb.classifyFn = RxClassify;
        cb.notifyFn = RxNotify;
        result = FwpsCalloutRegister1(device,&cb,&id);
        if (NT_SUCCESS(result)) ids[registeredCount++] = id;
    }
    if (!NT_SUCCESS(result)) {
        RxUnload(driver);
        return result;
    }
    driver->DriverUnload = RxUnload;
    device->Flags &= ~DO_DEVICE_INITIALIZING;
    return STATUS_SUCCESS;
}
