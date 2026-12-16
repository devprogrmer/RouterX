//! Only fetch the current assignment from the enrolled platform. Trust
//! anchors and client credentials are installed independently of the reply.
use super::{profile_bytes, Result};
use rustls::pki_types::{CertificateDer, PrivatePkcs8KeyDer, ServerName};
use rustls::{ClientConfig, ClientConnection, RootCertStore, Stream};
use std::io::{Read, Write};
use std::net::{SocketAddr, TcpStream};
use std::path::Path;
use std::sync::Mutex;
use std::time::{Duration, Instant};
use std::{fs, str};

static CURRENT: Mutex<Option<Vec<u8>>> = Mutex::new(None);
static FETCH: Mutex<()> = Mutex::new(());
const LIMIT: usize = 10 + 2048 + 384 * 2;

fn unpack(dir: &Path, data: &[u8]) -> Result<String> {
    if data.len() < 10 || &data[..4] != b"RXM1" {
        return Err("assignment header".into());
    }
    let size = |i: usize| u16::from_be_bytes([data[i], data[i + 1]]) as usize;
    let (a, b, c) = (size(4), size(6), size(8));
    if a > 2048 || b > 384 || c > 384 || data.len() != 10 + a + b + c {
        return Err("assignment length".into());
    }
    let (profile, rest) = data[10..].split_at(a);
    let (first, second) = rest.split_at(b);
    let expected = if c == 0 { 1 } else { 2 };
    let text = profile_bytes(dir, profile, &[first, second][..expected])?;
    Ok(text)
}

pub fn current(dir: &Path) -> Result<String> {
    let saved = CURRENT.lock().map_err(|_| "assignment unavailable")?;
    unpack(dir, saved.as_deref().ok_or("no current assignment")?)
}

// Only the fixed-length, identity-encoded response produced by the native
// HTTPS service is accepted. No redirect, proxy, cookies or URL parameters.
fn header(raw: &[u8]) -> Result<Option<usize>> {
    let mut lines = str::from_utf8(raw)?.split("\r\n");
    match lines.next() {
        Some("HTTP/1.1 200 OK") => {}
        Some("HTTP/1.1 204 No Content" | "HTTP/1.1 403 Forbidden") => return Ok(None),
        _ => return Err("request failed".into()),
    }
    let mut size = None;
    let mut binary = false;
    for line in lines {
        let (key, value) = line.split_once(':').ok_or("header")?;
        match key.to_ascii_lowercase().as_str() {
            "content-length" if size.is_none() => size = Some(value.trim().parse::<usize>()?),
            "content-type" if !binary && value.trim() == "application/octet-stream" => {
                binary = true;
            }
            "content-length" | "content-type" | "transfer-encoding" | "content-encoding" => {
                return Err("unexpected encoding".into());
            }
            _ => {}
        }
    }
    if !binary || !size.is_some_and(|n| (10..=LIMIT).contains(&n)) {
        return Err("invalid content".into());
    }
    Ok(size)
}

fn download(dir: &Path) -> Result<Option<Vec<u8>>> {
    let address = fs::read_to_string(dir.join("platform.addr"))?;
    let addr: SocketAddr = address.trim().parse()?;
    let name = fs::read_to_string(dir.join("platform.name"))?;
    let host = name.trim();
    let server = ServerName::try_from(host.to_owned())?;
    if addr.port() == 0 || addr.ip().is_unspecified() || addr.ip().is_multicast() {
        return Err("invalid platform".into());
    }
    let mut roots = RootCertStore::empty();
    let read = |file| fs::read(dir.join(file));
    roots.add(CertificateDer::from(read("platform-ca.der")?))?;
    let provider = rustls::crypto::aws_lc_rs::default_provider();
    let tls = ClientConfig::builder_with_provider(provider.into())
        .with_protocol_versions(&[&rustls::version::TLS13])?
        .with_root_certificates(roots)
        .with_client_auth_cert(
            vec![CertificateDer::from(read("leaf.der")?)],
            PrivatePkcs8KeyDer::from(read("key.der")?).into(),
        )?;
    let mut conn = ClientConnection::new(tls.into(), server)?;
    let deadline = Instant::now() + Duration::from_secs(6);
    let mut tcp = TcpStream::connect_timeout(&addr, Duration::from_secs(3))?;
    tcp.set_read_timeout(Some(Duration::from_secs(3)))?;
    tcp.set_write_timeout(Some(Duration::from_secs(3)))?;
    let request = format!(
        "GET /v1/mobile-profile HTTP/1.1\r\nHost: {host}:{}\r\nConnection: close\r\n\r\n",
        addr.port()
    );
    let mut stream = Stream::new(&mut conn, &mut tcp);
    stream.write_all(request.as_bytes())?;
    stream.flush()?;
    let mut data = Vec::new();
    let mut buf = [0; 1024];
    while Instant::now() < deadline {
        let n = stream.read(&mut buf)?;
        if n == 0 {
            break;
        }
        data.extend_from_slice(&buf[..n]);
        if let Some(i) = data.windows(4).position(|w| w == b"\r\n\r\n") {
            if i > 4096 {
                break;
            }
            let Some(len) = header(&data[..i])? else {
                return Ok(None);
            };
            let end = i + 4 + len;
            if data.len() == end {
                return Ok(Some(data.split_off(i + 4)));
            }
            if data.len() > end {
                break;
            }
        } else if data.len() > 4096 {
            break;
        }
    }
    Err("incomplete response".into())
}

pub fn refresh(dir: &Path) -> Result<i32> {
    let _guard = FETCH.lock().map_err(|_| "sync unavailable")?;
    let next = download(dir)?;
    if let Some(bytes) = &next {
        unpack(dir, bytes)?;
    }
    let status = i32::from(next.is_some());
    *CURRENT.lock().map_err(|_| "assignment unavailable")? = next;
    Ok(status)
}

#[test]
fn response_contract() {
    let ok = b"HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: 200";
    assert_eq!(header(ok).unwrap(), Some(200));
    assert_eq!(header(b"HTTP/1.1 204 No Content").unwrap(), None);
    assert_eq!(header(b"HTTP/1.1 403 Forbidden").unwrap(), None);
    assert!(header(b"HTTP/1.1 503 Service Unavailable").is_err());
    assert!(header(b"HTTP/1.1 302 Found").is_err());
    for tail in [
        "\r\nContent-Length: 6",
        "\r\nTransfer-Encoding: chunked",
        "00",
    ] {
        assert!(header(&[&ok[..], tail.as_bytes()].concat()).is_err());
    }
}
