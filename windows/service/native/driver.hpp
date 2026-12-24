#pragma once
#include <wincrypt.h>
#include <wintrust.h>
#include <softpub.h>
#include <winver.h>
#include <memory>
#include <new>
#include <string>

// This service never installs, starts or changes the kernel service. Only
// the primitive driver from the WDK package can supply the image path.
struct DriverStatus {
    SC_HANDLE manager = OpenSCManagerW(nullptr,nullptr,SC_MANAGER_CONNECT);
    SC_HANDLE service = manager ? OpenServiceW(manager,L"RouterXWfp",
        SERVICE_QUERY_STATUS|SERVICE_QUERY_CONFIG) : nullptr;
    ~DriverStatus() {
        if (service) CloseServiceHandle(service);
        if (manager) CloseServiceHandle(manager);
    }
    bool running() const {
        SERVICE_STATUS status{};
        return service && QueryServiceStatus(service,&status) &&
            status.dwServiceType==SERVICE_KERNEL_DRIVER && status.dwCurrentState==SERVICE_RUNNING;
    }
};

static bool packagePath(const QUERY_SERVICE_CONFIGW& cfg,const WCHAR* windows,std::wstring& path) {
    if (cfg.dwServiceType!=SERVICE_KERNEL_DRIVER || cfg.dwStartType!=SERVICE_DEMAND_START ||
        !cfg.lpBinaryPathName) return false;
    path=cfg.lpBinaryPathName;
    if (path.size()>2 && path.front()==L'"' && path.back()==L'"') path=path.substr(1,path.size()-2);
    if (_wcsnicmp(path.c_str(),L"\\SystemRoot\\",12)==0)
        path=std::wstring(windows)+path.substr(11);
    if (path.compare(0,4,L"\\??\\")==0) path.erase(0,4);
    std::wstring prefix=std::wstring(windows)+
        L"\\System32\\DriverStore\\FileRepository\\routerx-wfp.inf_amd64_";
    if (_wcsnicmp(path.c_str(),prefix.c_str(),prefix.size())!=0) return false;
    auto end=path.find_first_not_of(L"0123456789abcdefABCDEF",prefix.size());
    return end!=std::wstring::npos && end>prefix.size() &&
           _wcsicmp(path.c_str()+end,L"\\routerx-wfp.sys")==0;
}

static bool driverPath(const DriverStatus& status, std::wstring& path) {
    alignas(QUERY_SERVICE_CONFIGW) BYTE data[8192]{};
    auto cfg=reinterpret_cast<QUERY_SERVICE_CONFIGW*>(data);
    DWORD used=0;
    if (!status.running() || !QueryServiceConfigW(status.service,cfg,sizeof(data),&used)) return false;
    WCHAR windows[MAX_PATH]{};
    UINT size=GetSystemWindowsDirectoryW(windows,ARRAYSIZE(windows));
    return size && size<ARRAYSIZE(windows) && packagePath(*cfg,windows,path);
}

// Read the fixed resource only. Never load the driver as executable code.
static bool driverVersion(const WCHAR* path, VS_FIXEDFILEINFO& info) noexcept {
    info={};
    DWORD unused=0;
    constexpr DWORD flags=FILE_VER_GET_NEUTRAL;
    DWORD size=GetFileVersionInfoSizeExW(flags,path,&unused);
    if (size<sizeof(info) || size>65536) return false;
    std::unique_ptr<BYTE[]> bytes(new(std::nothrow) BYTE[size]);
    if (!bytes || !GetFileVersionInfoExW(flags,path,0,size,bytes.get())) return false;
    void* fixed=nullptr;
    UINT length=0;
    if (!VerQueryValueW(bytes.get(),L"\\",&fixed,&length) ||
        !fixed || length!=sizeof(info)) return false;
    memcpy(&info,fixed,sizeof(info));
    return true;
}

// Service-side allowlist, independent of the package being built. Widen
// only after qualifying another driver against this redirect contract.
static bool compatibleDriver(const VS_FIXEDFILEINFO& info) noexcept {
    return info.dwSignature==VS_FFI_SIGNATURE && info.dwFileType==VFT_DRV &&
           info.dwFileSubtype==VFT2_DRV_NETWORK &&
           info.dwFileVersionMS==0 && info.dwFileVersionLS==0x00010001u; // 0.0.1.1
}

static bool trustedImage(HANDLE file, const WCHAR* path) {
    WINTRUST_FILE_INFO image{};
    image.cbStruct=sizeof(image);
    image.pcwszFilePath=path;
    image.hFile=file;
    WINTRUST_DATA trust{};
    trust.cbStruct=sizeof(trust);
    trust.dwUIChoice=WTD_UI_NONE;
    trust.fdwRevocationChecks=WTD_REVOKE_WHOLECHAIN;
    trust.dwUnionChoice=WTD_CHOICE_FILE;
    trust.pFile=&image;
    trust.dwStateAction=WTD_STATEACTION_VERIFY;
    trust.dwProvFlags=WTD_CACHE_ONLY_URL_RETRIEVAL|WTD_REVOCATION_CHECK_CHAIN_EXCLUDE_ROOT;
    GUID policy=WINTRUST_ACTION_GENERIC_VERIFY_V2;
    LONG result=WinVerifyTrust(reinterpret_cast<HWND>(INVALID_HANDLE_VALUE),&policy,&trust);
    trust.dwStateAction=WTD_STATEACTION_CLOSE;
    WinVerifyTrust(reinterpret_cast<HWND>(INVALID_HANDLE_VALUE),&policy,&trust);
    return result==ERROR_SUCCESS;
}

static bool sameDriverFile(HANDLE file,const std::wstring& path) {
    WCHAR actual[1024]{};
    DWORD length=GetFinalPathNameByHandleW(file,actual,ARRAYSIZE(actual),FILE_NAME_NORMALIZED);
    return length>4 && length<ARRAYSIZE(actual) && _wcsicmp(actual+4,path.c_str())==0;
}

static bool currentDriver(HANDLE file) noexcept {
    try {
        std::wstring path;
        return driverPath(DriverStatus(),path) && sameDriverFile(file,path);
    } catch (...) {
        return false;
    }
}

// Transfer a single read-only handle, denying modification and deletion.
// Rust hashes this exact open file against the signed route before staging.
extern "C" HANDLE rx_driver_file() noexcept {
    try {
        DriverStatus status;
        std::wstring path;
        if (!driverPath(status,path)) return nullptr;
        HANDLE file=CreateFileW(path.c_str(),GENERIC_READ,FILE_SHARE_READ,nullptr,OPEN_EXISTING,
                                FILE_FLAG_OPEN_REPARSE_POINT,nullptr);
        if (file==INVALID_HANDLE_VALUE) return nullptr;
        BY_HANDLE_FILE_INFORMATION info{};
        VS_FIXEDFILEINFO version{};
        if (sameDriverFile(file,path) &&
            GetFileInformationByHandle(file,&info) &&
            !(info.dwFileAttributes & (FILE_ATTRIBUTE_DIRECTORY|FILE_ATTRIBUTE_REPARSE_POINT)) &&
            !info.nFileSizeHigh && info.nFileSizeLow && info.nFileSizeLow<=16*1024*1024 &&
            trustedImage(file,path.c_str()) && driverVersion(path.c_str(),version) &&
            compatibleDriver(version) && currentDriver(file)) return file;
        CloseHandle(file);
    } catch (...) {
        // Never propagate C++ exceptions through the Rust boundary.
    }
    return nullptr;
}
