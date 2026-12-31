// User-scoped persisted signing key. No machine flags, export policy or key overwrite.
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <cstring>
#include <ncrypt.h>
#include <wincrypt.h>
#include <winhttp.h>

namespace {
struct Key {
    NCRYPT_PROV_HANDLE provider{};
    NCRYPT_KEY_HANDLE key{};
    ~Key() {
        if (key) NCryptFreeObject(key);
        if (provider) NCryptFreeObject(provider);
    }
    bool property(LPCWSTR name, DWORD want) {
        DWORD used=0, value=0;
        return !NCryptGetProperty(key,name,reinterpret_cast<PBYTE>(&value),sizeof(value),&used,0)
            && used==sizeof(value) && value==want;
    }
    bool open(LPCWSTR name, LPCWSTR ksp, bool create) {
        if (NCryptOpenStorageProvider(&provider,ksp,0)) return false;
        if (create) {
            if (NCryptCreatePersistedKey(provider,&key,NCRYPT_ECDSA_P256_ALGORITHM,name,0,0)) return false;
            DWORD usage=NCRYPT_ALLOW_SIGNING_FLAG;
            if (NCryptSetProperty(key,NCRYPT_KEY_USAGE_PROPERTY,reinterpret_cast<PBYTE>(&usage),sizeof(usage),0)
                || NCryptFinalizeKey(key,NCRYPT_SILENT_FLAG)) return false;
        } else if (NCryptOpenKey(provider,&key,name,0,NCRYPT_SILENT_FLAG)) return false;
        return property(NCRYPT_EXPORT_POLICY_PROPERTY,0)
            && property(NCRYPT_LENGTH_PROPERTY,256)
            && property(NCRYPT_KEY_USAGE_PROPERTY,NCRYPT_ALLOW_SIGNING_FLAG);
    }
};
}

extern "C" int rx_personal_proof(LPCWSTR name, BYTE *hash, BYTE *pub, BYTE *sig) {
    for (int i=0;i<4;++i) {
        Key k;
        if (!k.open(name,i%2?MS_KEY_STORAGE_PROVIDER:MS_PLATFORM_CRYPTO_PROVIDER,i>=2)) continue;
        struct { BCRYPT_ECCKEY_BLOB header; BYTE coordinates[64]; } blob{};
        DWORD used=0;
        if (NCryptExportKey(k.key,0,BCRYPT_ECCPUBLIC_BLOB,nullptr,reinterpret_cast<BYTE*>(&blob),
            sizeof(blob),&used,0) || used!=sizeof(blob) || blob.header.dwMagic!=BCRYPT_ECDSA_PUBLIC_P256_MAGIC ||
            blob.header.cbKey!=32) return 0;
        if (NCryptSignHash(k.key,nullptr,hash,32,sig,64,&used,NCRYPT_SILENT_FLAG) || used!=64) return 0;
        pub[0]=4;
        memcpy(pub+1,blob.coordinates,64);
        return i%2+1;
    }
    return 0;
}

// Attach the returned public leaf only to this one WinHTTP request. SChannel
// acquires the private key directly from the current user's KSP.
extern "C" int rx_personal_attach(HINTERNET request, LPCWSTR name, int provider, const BYTE *der, DWORD size) {
    if (provider!=1 && provider!=2) return 0;
    auto cert=CertCreateCertificateContext(X509_ASN_ENCODING,der,size);
    if (!cert) return 0;
    CRYPT_KEY_PROV_INFO info{};
    info.pwszContainerName=const_cast<LPWSTR>(name);
    info.pwszProvName=const_cast<LPWSTR>(provider==1?MS_PLATFORM_CRYPTO_PROVIDER:MS_KEY_STORAGE_PROVIDER);
    // dwProvType=0 forwards dwKeySpec as NCryptOpenKey's legacy key
    // identifier. The persisted CNG key was created with identifier zero.
    // CERT_NCRYPT_KEY_SPEC is instead the expected acquisition result.
    info.dwKeySpec=0;
    HCRYPTPROV_OR_NCRYPT_KEY_HANDLE acquired{};
    DWORD keySpec=0;
    BOOL callerFree=FALSE;
    // Cache ownership stays with this transient leaf. Compare the issued certificate's
    // public key against the user key before giving WinHTTP the certificate.
    bool ok=CertSetCertificateContextProperty(cert,CERT_KEY_PROV_INFO_PROP_ID,0,&info)
        && CryptAcquireCertificatePrivateKey(cert,CRYPT_ACQUIRE_ONLY_NCRYPT_KEY_FLAG |
            CRYPT_ACQUIRE_COMPARE_KEY_FLAG | CRYPT_ACQUIRE_SILENT_FLAG |
            CRYPT_ACQUIRE_CACHE_FLAG,nullptr,&acquired,&keySpec,&callerFree)
        && keySpec==CERT_NCRYPT_KEY_SPEC && !callerFree && acquired!=0
        && WinHttpSetOption(request,WINHTTP_OPTION_CLIENT_CERT_CONTEXT,
            const_cast<CERT_CONTEXT*>(cert),sizeof(CERT_CONTEXT));
    CertFreeCertificateContext(cert);
    return ok;
}
