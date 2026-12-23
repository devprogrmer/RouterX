// Compile the same entry/unload code against deterministic user-mode doubles.
// Failed acquisitions deliberately write unusable values to the out parameters.
#include <assert.h>
#include <stddef.h>
#include <string.h>

typedef int NTSTATUS;
typedef unsigned int UINT32;
typedef void VOID;
typedef void *HANDLE, *PUNICODE_STRING;
typedef struct { unsigned int Flags; } DEVICE_OBJECT, *PDEVICE_OBJECT;
typedef struct driver {
    PDEVICE_OBJECT DeviceObject;
    void (*DriverUnload)(struct driver*);
} DRIVER_OBJECT, *PDRIVER_OBJECT;
typedef struct { int calloutKey, classifyFn, notifyFn; } FWPS_CALLOUT1;
enum { FILE_DEVICE_NETWORK=1, FILE_DEVICE_SECURE_OPEN, DO_DEVICE_INITIALIZING,
       RxClassify, RxNotify, FALSE=0, STATUS_SUCCESS=0 };
#define NT_SUCCESS(s) ((s)>=0)
#define UNREFERENCED_PARAMETER(x) ((void)(x))

static const int RxProvider=7, RxKeys[2]={11,12};
static DEVICE_OBJECT fixtureDevice;
static int failAt, token, invalid;
static HANDLE redirect;
static char events[16];
static size_t used;
static void record(char event) {
    assert(used+1<sizeof(events));
    events[used++]=event;
    events[used]=0;
}
static NTSTATUS IoCreateDevice(PDRIVER_OBJECT driver,int extra,void* name,int type,
                               int flags,int exclusive,PDEVICE_OBJECT* out) {
    record('D');
    assert(!extra && !name && type==FILE_DEVICE_NETWORK &&
           flags==FILE_DEVICE_SECURE_OPEN && !exclusive);
    if (failAt==1) return -1;
    fixtureDevice.Flags=DO_DEVICE_INITIALIZING;
    driver->DeviceObject=*out=&fixtureDevice;
    return 0;
}
static NTSTATUS FwpsRedirectHandleCreate0(const int* provider,int flags,HANDLE* out) {
    record('H');
    assert(provider==&RxProvider && !flags);
    *out=failAt==2 ? &invalid : &token;
    return failAt==2 ? -2 : 0;
}
static NTSTATUS FwpsCalloutRegister1(PDEVICE_OBJECT dev,FWPS_CALLOUT1* cb,UINT32* id) {
    int index=cb->calloutKey-RxKeys[0];
    assert(index==0 || index==1);
    assert(dev==&fixtureDevice && redirect==&token && cb->classifyFn==RxClassify && cb->notifyFn==RxNotify);
    record(index ? 'B' : 'A');
    if (failAt==3+index) { *id=999; return -failAt; }
    *id=(UINT32)index; // successful ID zero must still be released
    return 0;
}
static NTSTATUS FwpsCalloutUnregisterById0(UINT32 id) {
    assert(id<2 && redirect==&token);
    record(id ? 'b' : 'a');
    return 0;
}
static void FwpsRedirectHandleDestroy0(HANDLE handle) {
    assert(handle==&token);
    record('h');
}
static void IoDeleteDevice(PDEVICE_OBJECT dev) {
    assert(dev==&fixtureDevice);
    record('d');
}

#include "lifecycle.h"

int main(void) {
    const char* expected[]={"DHABbahd","D","DHd","DHAhd","DHABahd"};
    for (failAt=4;failAt>=0;--failAt) {
        DRIVER_OBJECT driver={0};
        used=0;
        assert(DriverEntry(&driver,NULL)==-failAt);
        if (failAt) {
            assert(!driver.DriverUnload);
        } else {
            assert(driver.DriverUnload && !(fixtureDevice.Flags & DO_DEVICE_INITIALIZING));
            driver.DriverUnload(&driver);
        }
        assert(!strcmp(events,expected[failAt]));
        assert(!redirect && !registeredCount);
    }
    return 0;
}
