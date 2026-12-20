//! Signed, real SCM consent with no installed callout. Never contact an
//! external address. Both possible relay protocols terminate on the runner.
use ring::{digest::{SHA256, digest}, signature::{Ed25519KeyPair, KeyPair}};
use std::{fs, io::ErrorKind, net::{TcpListener, UdpSocket}, path::Path, time::Duration};

pub fn denied(root: &Path, mode: &str, signer: &Ed25519KeyPair, image: &[u8], until: u64) {
    let v6 = mode.ends_with('6');
    let udp = mode.contains("udp");
    let kind = if udp { "udp" } else { "tls" };
    let revision = 20 + 2*u64::from(udp) + u64::from(v6);
    let family = if v6 { "v6" } else { "v4" };
    let origin = if v6 { "[2001:db8::1]:443" } else { "192.0.2.1:443" };
    let ip = if v6 { "::1" } else { "127.0.0.1" };
    let port = crate::ports::choose();
    let relay = TcpListener::bind((ip, port+1)).unwrap();
    let datagrams = UdpSocket::bind((ip, port+1)).unwrap();
    relay.set_nonblocking(true).unwrap();
    datagrams.set_nonblocking(true).unwrap();
    let signed = |mut bytes: Vec<u8>| {
        bytes.extend_from_slice(signer.sign(&bytes).as_ref());
        bytes
    };
    let hex = |bytes: &[u8]| {
        use std::fmt::Write;
        let mut text = String::new();
        for b in bytes { write!(text, "{b:02x}").unwrap(); }
        text
    };
    let app = hex(&routerx_service::hash(&root.join("fixture.exe")).unwrap());
    let library = signed(format!("routerx/windows-library/1 {revision} {until}\nfixture game fixture.exe 1.0 {} {app} eu\n", "1".repeat(64)).into_bytes());
    let stamp = hex(digest(&SHA256, &library).as_ref());
    let mut routes = format!("routerx/windows-routes/1 {revision} {until} {stamp}\nfixture eu {app} gameplay {kind} {origin}\n");
    if !udp { routes.push_str(&format!("fixture eu {app} gameplay tcp {origin}\n")); }
    let rules = signed(routes.into_bytes());
    let mut blob = digest(&SHA256, &fs::read(root.join("client/leaf.der")).unwrap()).as_ref().to_vec();
    blob.extend_from_slice(format!("routerx/game/1 {kind} {origin} {until}").as_bytes());
    let proof = signed(blob);
    let mut body = digest(&SHA256, image).as_ref().to_vec();
    body.extend_from_slice(digest(&SHA256, &proof).as_ref());
    body.extend_from_slice(format!("routerx/windows-redirect/1 {family} {port} {} relay.routerx.test {origin} {until} {}",relay.local_addr().unwrap(),"3".repeat(64)).as_bytes());
    let slot = root.join("choices/0");
    fs::create_dir_all(slot.join("client")).unwrap();
    fs::write(root.join("library.pub"),signer.public_key().as_ref()).unwrap();
    fs::write(root.join("library.signed"),library).unwrap();
    fs::write(root.join("routes.signed"),rules).unwrap();
    fs::write(root.join("library.version"),revision.to_string()).unwrap();
    fs::write(slot.join("client/game.grant"),proof).unwrap();
    fs::write(slot.join("route.signed"),signed(body)).unwrap();

    let mut requested = false;
    let mut refused = false;
    for _ in 0..400 {
        assert!(!root.join("state/endpoint").exists());
        let state = fs::read_to_string(root.join("state/route")).unwrap_or_default();
        requested |= state == "requested";
        if requested && state == "available" {
            refused = true;
            break;
        }
        std::thread::sleep(Duration::from_millis(50));
    }
    assert!(refused, "expected consent then admission refusal");
    assert_eq!(relay.accept().unwrap_err().kind(), ErrorKind::WouldBlock);
    assert_eq!(datagrams.recv_from(&mut [0;1]).unwrap_err().kind(), ErrorKind::WouldBlock);
    let _free = TcpListener::bind((ip,port)).unwrap();
    let _udp_free = UdpSocket::bind((ip,port)).unwrap();
    fs::remove_file(slot.join("route.signed")).unwrap();
    println!("Signed {family} {kind} consent refused without driver, listeners free, no TCP or UDP relay traffic");
}
