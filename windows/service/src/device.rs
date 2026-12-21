//! The operator publishes only public enrollment material. Pin the first
//! verified profile for this service lifetime. Rotation requires a restart.
use crate::inventory::read;
use ring::{digest::{SHA256,digest},signature::{ECDSA_P256_SHA256_ASN1,UnparsedPublicKey}};
use routerx_core::tunnel::Result;
use rustls::{
    ClientConfig, Error, RootCertStore, SignatureAlgorithm, SignatureScheme,
    crypto::aws_lc_rs, pki_types::{CertificateDer,SubjectPublicKeyInfoDer,UnixTime},
    server::{WebPkiClientVerifier,danger::ClientCertVerifier},
    sign::{CertifiedKey,Signer,SigningKey,SingleCertAndKey},
};
use std::{fs,os::windows::fs::MetadataExt,path::{Path,PathBuf},sync::{Arc,OnceLock}};

unsafe extern "C" {
    fn rx_device_matches(software:u32, point:*const u8)->u32;
    fn rx_device_sign(software:u32, digest:*const u8, output:*mut u8)->u32;
}

#[derive(Clone,Debug)]
struct DeviceKey {
    software: bool,
    public: SubjectPublicKeyInfoDer<'static>,
}

impl SigningKey for DeviceKey {
    fn choose_scheme(&self, offered:&[SignatureScheme])->Option<Box<dyn Signer>> {
        offered.contains(&self.scheme()).then(||Box::new(self.clone()) as Box<dyn Signer>)
    }
    fn public_key(&self)->Option<SubjectPublicKeyInfoDer<'_>> { Some(self.public.clone()) }
    fn algorithm(&self)->SignatureAlgorithm { SignatureAlgorithm::ECDSA }
}

impl Signer for DeviceKey {
    fn scheme(&self)->SignatureScheme { SignatureScheme::ECDSA_NISTP256_SHA256 }
    fn sign(&self,message:&[u8])->std::result::Result<Vec<u8>,Error> {
        let hash=digest(&SHA256,message);
        let mut output=[0u8;72];
        // SAFETY: CNG reads exactly 32 bytes and writes at most 72 bytes
        // synchronously. Neither buffer is retained by the native adapter.
        let used=unsafe { rx_device_sign(self.software.into(),hash.as_ref().as_ptr(),output.as_mut_ptr()) };
        let failed=||Error::General("device signature unavailable".into());
        let signature=output.get(..used as usize).filter(|s|!s.is_empty()).ok_or_else(failed)?;
        // This fixed-length P-256 SPKI is also checked against the leaf by
        // rustls. Reject replacement of the named key, including after boot.
        let spki=self.public.as_ref();
        let point=spki.last_chunk::<65>().ok_or_else(failed)?;
        UnparsedPublicKey::new(&ECDSA_P256_SHA256_ASN1,point)
            .verify(message,signature).map_err(|_|failed())?;
        Ok(signature.to_vec())
    }
}

#[derive(PartialEq)]
struct Profile {
    root: PathBuf,
    leaf: CertificateDer<'static>,
    issuer: CertificateDer<'static>,
    relay: CertificateDer<'static>,
    public: SubjectPublicKeyInfoDer<'static>,
    software: bool,
    authority: [u8;32],
    library: [u8;32],
}

fn plain(path:&Path, directory:bool)->Option<()> {
    let m=fs::symlink_metadata(path).ok()?;
    (m.file_attributes()&0x400==0 && if directory { m.is_dir() } else { m.is_file() }).then_some(())
}

impl Profile {
    fn read(root:&Path,slot:&str)->Option<Self> {
        let dir=root.join(slot);
        plain(root,true)?;
        plain(&dir,true)?;
        let field=|name:&str,limit| {
            let path=dir.join(name);
            plain(&path,false)?;
            read(&path,limit).ok()
        };
        let software=match field("provider",8)?.as_slice() {
            b"tpm"=>false, b"software"=>true, _=>return None,
        };
        let authority=field("authority.pub",32)?;
        let library=field("library.pub",32)?;
        if !authority.iter().any(|b|*b!=0) || !library.iter().any(|b|*b!=0)
        { return None; }
        let public=field("spki.der",91)?;
        if public.len()!=91 { return None; }
        Some(Self {root:root.to_owned(),software,public:public.into(),
            authority:authority.try_into().ok()?,library:library.try_into().ok()?,
            leaf:field("leaf.der",8192)?.into(),issuer:field("issuer.der",8192)?.into(),
            relay:field("trust.der",8192)?.into()})
    }
}

struct Device {
    profile: Profile,
    verifier: Arc<dyn ClientCertVerifier>,
    tls: ClientConfig,
}
static DEVICE: OnceLock<Device> = OnceLock::new();

impl Device {
    fn open(profile:Profile)->Result<Self> {
        let provider=Arc::new(aws_lc_rs::default_provider());
        let mut issuers=RootCertStore::empty();
        issuers.add(profile.issuer.clone())?;
        let verifier=WebPkiClientVerifier::builder_with_provider(Arc::new(issuers),provider.clone()).build()?;
        verifier.verify_client_cert(&profile.leaf,&[],UnixTime::now())?;
        let key=Arc::new(DeviceKey { software:profile.software, public:profile.public.clone() });
        let certified=CertifiedKey::new(vec![profile.leaf.clone()],key.clone());
        certified.keys_match()?;
        key.sign(b"routerx/windows-device/1 proof of possession")?;
        let mut relays=RootCertStore::empty();
        relays.add(profile.relay.clone())?;
        let tls=ClientConfig::builder_with_provider(provider)
            .with_protocol_versions(&[&rustls::version::TLS13])?
            .with_root_certificates(relays)
            .with_client_cert_resolver(Arc::new(SingleCertAndKey::from(certified)));
        Ok(Self {profile,verifier,tls})
    }
}

pub fn verify_pending(root:&Path)->bool {
    Profile::read(root,"device.pending").is_some_and(|p|Device::open(p).is_ok())
}

pub fn active(root:&Path)->Option<&'static [u8]> {
    if root.join("device.revoked").try_exists().ok()? { return None; }
    let profile=Profile::read(root,"device")?;
    if read(&root.join("authority.pub"),32).ok()?!=profile.authority
        || (root.join("library.pub").try_exists().ok()? && read(&root.join("library.pub"),32).ok()?!=profile.library)
    { return None; }
    if let Some(device)=DEVICE.get() {
        if device.profile!=profile {return None;}
        let point=device.profile.public.as_ref().last_chunk::<65>()?;
        // SAFETY: the adapter reads the 65-byte uncompressed P-256 point
        // synchronously and never retains the pointer.
        if unsafe { rx_device_matches(profile.software.into(),point.as_ptr()) }!=1 {return None;}
        device.verifier.verify_client_cert(&profile.leaf,&[],UnixTime::now()).ok()?;
    } else {
        DEVICE.set(Device::open(profile).ok()?).ok()?;
    }
    Some(DEVICE.get()?.profile.leaf.as_ref())
}

pub fn tls(dir:&Path)->Result<ClientConfig> {
    let device=DEVICE.get().ok_or("device not enrolled")?;
    if dir!=device.profile.root.join("client") || active(&device.profile.root).is_none() {
        return Err("device authorization changed".into());
    }
    Ok(device.tls.clone())
}
