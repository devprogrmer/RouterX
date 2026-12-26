//! The JVM owns the signing key. Cache only a handle to the application
//! singleton, never a service, activity, thread-local JNI reference or key.
use super::{enrolled, Result, CERT_LIMIT};
use jni::objects::{GlobalRef, JByteArray, JObject, JValue};
use jni::sys::jboolean;
use jni::{JNIEnv, JavaVM};
use rustls::client::ResolvesClientCert;
use rustls::pki_types::CertificateDer;
use rustls::sign::{CertifiedKey, Signer, SigningKey};
use rustls::{ClientConfig, Error, RootCertStore, SignatureAlgorithm, SignatureScheme};
use std::path::Path;
use std::sync::{Arc, OnceLock};

static PHONE: OnceLock<(JavaVM, GlobalRef)> = OnceLock::new();
const SCHEME: SignatureScheme = SignatureScheme::ECDSA_NISTP256_SHA256;

#[test]
fn platform_signer_requires_supported_scheme_and_bounded_reply() {
    assert!(Phone.choose_scheme(&[]).is_none());
    assert!(Phone.choose_scheme(&[SignatureScheme::ED25519]).is_none());
    assert_eq!(Phone.choose_scheme(&[SCHEME]).unwrap().scheme(), SCHEME);
    for len in [i32::MIN, -1, 0, 7, 73, i32::MAX] {
        assert!(copy_reply(len, || panic!("unexpected JNI copy")).is_err());
    }
    for len in [8, 71, 72] {
        let bytes = vec![0; len as usize];
        assert_eq!(copy_reply(len, || Ok(bytes.clone())).unwrap(), bytes);
    }
}

fn copy_reply(len: i32, copy: impl FnOnce() -> jni::errors::Result<Vec<u8>>) -> Result<Vec<u8>> {
    if !(8..=72).contains(&len) {
        return Err("phone signature unavailable".into());
    }
    Ok(copy()?)
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_bindKey(
    env: JNIEnv,
    owner: JObject,
) -> jboolean {
    let (Ok(vm), Ok(reference)) = (env.get_java_vm(), env.new_global_ref(owner)) else {
        return 0;
    };
    u8::from(PHONE.set((vm, reference)).is_ok())
}

#[no_mangle]
pub extern "system" fn Java_net_routerx_mobile_Signed_verifyReplacement(
    env: JNIEnv,
    _owner: JObject,
    pin: JByteArray,
    record: JByteArray,
) -> jboolean {
    use ring::signature::{UnparsedPublicKey, ED25519};
    if env.get_array_length(&pin).ok() != Some(32)
        || !matches!(env.get_array_length(&record), Ok(101..=49252))
    {
        return 0;
    }
    let Ok(key) = env.convert_byte_array(pin) else {
        return 0;
    };
    let Ok(raw) = env.convert_byte_array(record) else {
        return 0;
    };
    let (body, signature) = raw.split_at(raw.len() - 64);
    u8::from(
        body.starts_with(b"RXD1")
            && UnparsedPublicKey::new(&ED25519, key)
                .verify(body, signature)
                .is_ok(),
    )
}

#[derive(Debug)]
struct Phone;

impl SigningKey for Phone {
    fn choose_scheme(&self, offered: &[SignatureScheme]) -> Option<Box<dyn Signer>> {
        if offered.contains(&SCHEME) {
            Some(Box::new(Phone))
        } else {
            None
        }
    }

    fn algorithm(&self) -> SignatureAlgorithm {
        SignatureAlgorithm::ECDSA
    }
}

impl Signer for Phone {
    fn scheme(&self) -> SignatureScheme {
        SCHEME
    }

    fn sign(&self, message: &[u8]) -> std::result::Result<Vec<u8>, Error> {
        let unavailable = || Error::General("phone signature unavailable".into());
        let (vm, owner) = PHONE.get().ok_or_else(unavailable)?;
        let mut env = vm.attach_current_thread().map_err(|_| unavailable())?;
        let result = env.with_local_frame(4, |env| -> Result<Vec<u8>> {
            let input = env.byte_array_from_slice(message)?;
            let signature = env
                .call_method(
                    owner.as_obj(),
                    "signHandshake",
                    "([B)[B",
                    &[JValue::Object(&input)],
                )?
                .l()?;
            let signature = JByteArray::from(signature);
            // Java arrays have fixed length. Check it before allocating a Rust copy.
            let len = env.get_array_length(&signature)?;
            copy_reply(len, || env.convert_byte_array(&signature))
        });
        if env.exception_check().unwrap_or(true) {
            let _ = env.exception_clear();
            return Err(unavailable());
        }
        result.map_err(|_| unavailable())
    }
}

#[derive(Debug)]
struct Identity(Arc<CertifiedKey>);

impl ResolvesClientCert for Identity {
    fn resolve(&self, _: &[&[u8]], schemes: &[SignatureScheme]) -> Option<Arc<CertifiedKey>> {
        schemes.contains(&SCHEME).then(|| self.0.clone())
    }

    fn has_certs(&self) -> bool {
        true
    }
}

pub fn client(dir: &Path, root: &str) -> Result<ClientConfig> {
    let read = |file: &str| enrolled(dir, file, CERT_LIMIT).map(CertificateDer::from);
    let mut roots = RootCertStore::empty();
    roots.add(read(root)?)?;
    let key = CertifiedKey::new(vec![read("leaf.der")?], Arc::new(Phone));
    let provider = rustls::crypto::aws_lc_rs::default_provider();
    Ok(ClientConfig::builder_with_provider(provider.into())
        .with_protocol_versions(&[&rustls::version::TLS13])?
        .with_root_certificates(roots)
        .with_client_cert_resolver(Arc::new(Identity(Arc::new(key)))))
}
