#include "../src-tauri/src/account/personal.cpp"
#include <cstdio>

int wmain(int argc,wchar_t** argv) {
    if(argc!=2) return 1;
    BYTE hash[32]={1},pub[65]={},sig[64]={},again[65]={};
    int provider=rx_personal_proof(argv[1],hash,pub,sig);
    if(!provider || provider!=rx_personal_proof(argv[1],hash,again,sig) ||
        memcmp(pub,again,65)) return 2;
    Key k;
    if(!k.open(argv[1],provider==1?MS_PLATFORM_CRYPTO_PROVIDER:MS_KEY_STORAGE_PROVIDER,false))return 3;
    if(NCryptVerifySignature(k.key,nullptr,hash,32,sig,64,0))return 4;
    hash[0]^=1;
    if(!NCryptVerifySignature(k.key,nullptr,hash,32,sig,64,0))return 5;
    DWORD size=0;
    BYTE privateBlob[512]={};
    if(!NCryptExportKey(k.key,0,BCRYPT_ECCPRIVATE_BLOB,nullptr,privateBlob,sizeof(privateBlob),&size,0)){
        SecureZeroMemory(privateBlob,sizeof(privateBlob));
        return 6;
    }
    if(NCryptDeleteKey(k.key,NCRYPT_SILENT_FLAG))return 7;
    k.key=0;
    for(auto b:pub) std::printf("%02x",static_cast<unsigned>(b));
    return 0;
}
