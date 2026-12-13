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
        let sent = udp.connect(addr).and_then(|_| udp.send(b"fixture"));
        println!("probe UDP result {sent:?}");
        let tcp = TcpStream::connect_timeout(&addr, std::time::Duration::from_secs(2));
        if tcp.as_ref().is_err_and(|e| e.raw_os_error() == Some(10013))
            && (sent.is_ok()
                || sent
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
    if let Some(mode) = env::args().nth(2) {
        endpoint(dir, &mode, &signer, &body, until);
    }
    body[2] ^= 1;
    assert!(Profile::parse(&body, key, now()).is_none());
}

fn endpoint(dir: &Path, mode: &str, signer: &Ed25519KeyPair, image: &[u8], until: u64) {
    use ring::digest::{SHA256, digest};
    use routerx_core::{grant::Grant, tunnel};
    use tokio::{
        io::{AsyncReadExt, AsyncWriteExt},
        net::{TcpListener, TcpStream, UdpSocket},
        time::{Duration, sleep, timeout},
    };
    assert!(matches!(mode, "udp" | "tcp"));
    let client = dir.join("client");
    let cert = fs::read(client.join("leaf.der")).unwrap();
    let game = "127.0.0.1:49349";
    let relay = "127.0.0.1:49348";
    let local = "127.0.0.1:49345";
    let mut proof = digest(&SHA256, &cert).as_ref().to_vec();
    proof.extend_from_slice(format!("routerx/game/1 {mode} {game} {until}").as_bytes());
    proof.extend_from_slice(signer.sign(&proof).as_ref());
    fs::write(client.join("game.grant"), &proof).unwrap();
    let grant = Grant::verify(
        &proof,
        signer.public_key().as_ref().try_into().unwrap(),
        now(),
    )
    .unwrap();
    let mut route = digest(&SHA256, image).as_ref().to_vec();
    route.extend_from_slice(digest(&SHA256, &proof).as_ref());
    route.extend_from_slice(
        format!("routerx/windows-endpoint/1 49345 {relay} relay.routerx.test {game} {until}")
            .as_bytes(),
    );
    route.extend_from_slice(signer.sign(&route).as_ref());
    let rt = tokio::runtime::Builder::new_current_thread()
        .enable_all()
        .build()
        .unwrap();
    rt.block_on(async {
        timeout(Duration::from_secs(30), async {
            let server =
                tunnel::server(relay.parse().unwrap(), &dir.join("server"), &grant).unwrap();
            let grant = std::sync::Arc::new(grant);
            let hop = dir.join("unused");
            let relay_task = tokio::spawn(async move {
                let incoming = server.accept().await.unwrap();
                let result = tunnel::serve(incoming, grant, None, hop).await;
                server.wait_idle().await;
                result
            });
            fs::write(dir.join("route.signed"), &route).unwrap();
            let ready = dir.join("state/endpoint");
            while fs::read(&ready).ok().as_deref() != Some(b"ready") {
                sleep(Duration::from_millis(100)).await
            }
            let metrics=dir.join("state/metrics");
            let stats=fs::read_to_string(&metrics).unwrap();
            let counts:Vec<i64>=stats.split_whitespace().map(|s|s.parse().unwrap()).collect();
            assert_eq!(counts.len(),4);
            assert_eq!(counts[0],0);
            assert!((0..=60_000_000).contains(&counts[1]));
            assert!((0..=10000).contains(&counts[3]));
            let mut buffer = [0; 512];
            if mode == "udp" {
                let destination = UdpSocket::bind(game).await.unwrap();
                let source = UdpSocket::bind("127.0.0.1:0").await.unwrap();
                source.connect(local).await.unwrap();
                let mut mapping = None;
                for i in 0..10u8 {
                    let payload = [i; 256];
                    source.send(&payload).await.unwrap();
                    let (len, peer) = destination.recv_from(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..len], payload);
                    assert_eq!(*mapping.get_or_insert(peer), peer);
                    destination.send_to(&payload, peer).await.unwrap();
                    let n = source.recv(&mut buffer).await.unwrap();
                    assert_eq!(&buffer[..n], payload);
                }
            } else {
                let destination = TcpListener::bind(game).await.unwrap();
                let mut source = TcpStream::connect(local).await.unwrap();
                source.write_all(b"gaming").await.unwrap();
                source.shutdown().await.unwrap();
                let (mut origin, _) = destination.accept().await.unwrap();
                let mut data = Vec::new();
                origin.read_to_end(&mut data).await.unwrap();
                assert_eq!(data, b"gaming");
                origin.write_all(b"response").await.unwrap();
                origin.shutdown().await.unwrap();
                data.clear();
                source.read_to_end(&mut data).await.unwrap();
                assert_eq!(data, b"response");
            }
            // Removing only the endpoint grant must stop the worker with the image still active.
            fs::remove_file(dir.join("route.signed")).unwrap();
            while ready.exists() {
                sleep(Duration::from_millis(100)).await
            }
            assert!(!metrics.exists());
            relay_task.abort();
            println!("SCM WFP -> authenticated QUIC -> {mode} verified and revoked");
        })
        .await
        .unwrap()
    });
}

