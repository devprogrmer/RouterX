use ring::{
    rand::SystemRandom,
    signature::{Ed25519KeyPair, KeyPair},
};
use routerx_service::{DOMAIN, Profile, hash, now};
use std::{env, fs, path::Path};

fn main() {
    let Some(arg) = env::args().nth(1) else {
        std::thread::sleep(std::time::Duration::from_secs(90));
        return;
    };
    let dir = Path::new(&arg);
    let path = dir.join("fixture.exe");
    let secret = Ed25519KeyPair::generate_pkcs8(&SystemRandom::new()).unwrap();
    let signer = Ed25519KeyPair::from_pkcs8(secret.as_ref()).unwrap();
    let key = signer.public_key().as_ref();
    let mut body = DOMAIN.to_vec();
    let until = now() + 180;
    body.extend_from_slice(&until.to_be_bytes());
    body.extend_from_slice(&hash(&path).unwrap());
    body.extend_from_slice(path.to_str().unwrap().as_bytes());
    body.extend_from_slice(signer.sign(&body).as_ref());
    assert!(Profile::parse(&body, key, now()).is_some());
    assert!(Profile::parse(&body, key, until).is_none());
    fs::write(dir.join("authority.pub"), key).unwrap();
    fs::write(dir.join("image.signed"), &body).unwrap();
    body[2] ^= 1;
    assert!(Profile::parse(&body, key, now()).is_none());
}
