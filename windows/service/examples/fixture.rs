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
    if arg == "probe" {
        use std::net::{SocketAddr, TcpStream, UdpSocket};
        let addr: SocketAddr = env::args().nth(2).unwrap().parse().unwrap();
        assert!(addr.ip().is_loopback() && (49326..=49327).contains(&addr.port()));
        let udp = UdpSocket::bind(SocketAddr::new(addr.ip(), 0)).unwrap();
        let sent = udp.connect(addr).and_then(|_|udp.send(b"fixture"));
        println!("probe UDP result {sent:?}");
        let tcp = TcpStream::connect_timeout(&addr, std::time::Duration::from_secs(2));
        if tcp.as_ref().is_err_and(|e| e.raw_os_error() == Some(10013))
            && (sent.is_ok() || sent
                .as_ref()
                .is_err_and(|e| e.raw_os_error() == Some(10013)))
        {
            std::process::exit(21)
        }
        sent.unwrap();
        tcp.unwrap();
        return;
    }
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

