// The private key never crosses the KSP boundary. The caller supplies only
// a SHA-256 digest and a fixed 72-byte buffer for the DER P-256 signature.
#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <ncrypt.h>
#include <wincrypt.h>
#include <algorithm>
#include <cstring>

namespace {
struct Key {
    NCRYPT_PROV_HANDLE provider{};
    NCRYPT_KEY_HANDLE key{};
    bool open(DWORD software) {
        return software<=1 &&
            !NCryptOpenStorageProvider(&provider,software?MS_KEY_STORAGE_PROVIDER:MS_PLATFORM_CRYPTO_PROVIDER,0) &&
            !NCryptOpenKey(provider,&key,L"RouterX.Device.v1",0,NCRYPT_MACHINE_KEY_FLAG|NCRYPT_SILENT_FLAG) &&
            property(NCRYPT_EXPORT_POLICY_PROPERTY,0) &&
            property(NCRYPT_LENGTH_PROPERTY,256) &&
            property(NCRYPT_KEY_USAGE_PROPERTY,NCRYPT_ALLOW_SIGNING_FLAG);
    }
    ~Key() {
        if (key) NCryptFreeObject(key);
        if (provider) NCryptFreeObject(provider);
    }
    bool property(LPCWSTR name,DWORD expected) const {
        DWORD value=0,used=0;
        return !NCryptGetProperty(key,name,reinterpret_cast<PBYTE>(&value),sizeof(value),&used,0)
            && used==sizeof(value) && value==expected;
    }
};
}

// Reopen on every authorization poll so a cached handle cannot mask rotation.
extern "C" DWORD rx_device_matches(DWORD software,const BYTE* point) {
    Key device;
    struct { BCRYPT_ECCKEY_BLOB header; BYTE coordinates[64]; } blob{};
    static_assert(sizeof(blob)==72);
    DWORD used=0;
    return point && point[0]==4 && device.open(software) &&
        !NCryptExportKey(device.key,0,BCRYPT_ECCPUBLIC_BLOB,nullptr,
            reinterpret_cast<PBYTE>(&blob),sizeof(blob),&used,NCRYPT_SILENT_FLAG) &&
        used==sizeof(blob) && blob.header.dwMagic==BCRYPT_ECDSA_PUBLIC_P256_MAGIC &&
        blob.header.cbKey==32 && !std::memcmp(blob.coordinates,point+1,64);
}

extern "C" DWORD rx_device_sign(DWORD software,const BYTE* digest,BYTE* output) {
    Key device;
    if (!digest || !output || !device.open(software)) return 0;
    BYTE signature[64]{};
    DWORD used=0;
    if (NCryptSignHash(device.key,nullptr,const_cast<PBYTE>(digest),32,signature,sizeof(signature),
                       &used,NCRYPT_SILENT_FLAG) || used!=sizeof(signature)) return 0;
    // CNG returns two big-endian integers. Crypt32 UINT_BLOBs are little-endian.
    std::reverse(signature,signature+32);
    std::reverse(signature+32,signature+64);
    CERT_ECC_SIGNATURE pair{{32,signature},{32,signature+32}};
    DWORD size=72;
    return CryptEncodeObject(X509_ASN_ENCODING,X509_ECC_SIGNATURE,&pair,output,&size)?size:0;
}
