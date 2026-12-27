//! Only fetch the current assignment from the enrolled platform. Trust
//! anchors and client credentials are installed independently of the reply.
use super::{profile_bytes, Result};
use rustls::pki_types::ServerName;
use rustls::{ClientConnection, Stream};
use std::io::{Read, Write};
use std::net::{SocketAddr, TcpStream};
use std::path::Path;
use std::str;
use std::sync::Mutex;
use std::time::{Duration, Instant};

struct Assignment {
    data: Vec<u8>,
    tag: Option<String>,
}

static CURRENT: Mutex<Option<Assignment>> = Mutex::new(None);
static FETCH: Mutex<()> = Mutex::new(());
const LIMIT: usize = 10 + 2048 + 384 * 2;
const TRANSPORT: &str = "quic-datagram/1";

fn negotiated(raw: &[u8]) -> Result<()> {
    let mut found = false;
    for line in str::from_utf8(raw)?.split("\r\n").skip(1) {
        let (key, value) = line.split_once(':').ok_or("header")?;
        if key.eq_ignore_ascii_case("x-routerx-profile") {
            if found || value.trim() != TRANSPORT {
                return Err("unexpected transport".into());
            }
            found = true;
        }
    }
    if !found {
        return Err("missing transport".into());
    }
    Ok(())
}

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
    if profile.starts_with(b"routerx/android/tcp2 ") {
        return Err("unexpected dual transport".into());
    }
    let (first, second) = rest.split_at(b);
    let expected = if c == 0 { 1 } else { 2 };
    let text = profile_bytes(dir, profile, &[first, second][..expected])?;
    Ok(text)
}

pub fn current(dir: &Path) -> Result<String> {
    let saved = CURRENT.lock().map_err(|_| "assignment unavailable")?;
    let assignment = saved.as_ref().ok_or("no current assignment")?;
    unpack(dir, &assignment.data)
}

// Only the fixed-length, identity-encoded response produced by the native
// HTTPS service is accepted. No redirect, proxy, cookies or URL parameters.
fn header(raw: &[u8], limit: usize) -> Result<Option<usize>> {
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
    if !binary || !size.is_some_and(|n| (10..=limit).contains(&n)) {
        return Err("invalid content".into());
    }
    Ok(size)
}

fn reservation(raw: &[u8]) -> Result<Option<String>> {
    let mut tag = None;
    for line in str::from_utf8(raw)?.split("\r\n").skip(1) {
        let (key, value) = line.split_once(':').ok_or("header")?;
        if !key.eq_ignore_ascii_case("etag") {
            continue;
        }
        let value = value.trim();
        let valid = value.len() == 66
            && value.starts_with('"')
            && value.ends_with('"')
            && value[1..65]
                .bytes()
                .all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase());
        if !valid || tag.is_some() {
            return Err("invalid reservation".into());
        }
        tag = Some(value.to_owned());
    }
    Ok(tag)
}

fn exchange(
    dir: &Path,
    tag: Option<&str>,
    games: bool,
    expiry: Option<u64>,
) -> Result<Option<Assignment>> {
    let address = String::from_utf8(super::enrolled(dir, "platform.addr", 128)?)?;
    let addr: SocketAddr = address.trim().parse()?;
    let name = String::from_utf8(super::enrolled(dir, "platform.name", 512)?)?;
    let host = name.trim();
    let server = ServerName::try_from(host.to_owned())?;
    if addr.port() == 0 || addr.ip().is_unspecified() || addr.ip().is_multicast() {
        return Err("invalid platform".into());
    }
    let tls = super::identity::client(dir, "platform-ca.der")?;
    let mut conn = ClientConnection::new(tls.into(), server)?;
    let deadline = Instant::now() + Duration::from_secs(6);
    let mut tcp = TcpStream::connect_timeout(&addr, Duration::from_secs(3))?;
    tcp.set_read_timeout(Some(Duration::from_secs(3)))?;
    tcp.set_write_timeout(Some(Duration::from_secs(3)))?;
    let (method, extra) = match tag {
        Some(id) if games => ("POST", format!("X-RouterX: 1\r\nIf-Match: {id}\r\n")),
        None if games => ("GET", "X-RouterX: 1\r\n".to_owned()),
        Some(tag) if expiry.is_some() => {
            let end = expiry.ok_or("deadline")?;
            let proof = format!("If-Match: {tag}\r\nX-RouterX-Expiry: {end}\r\n");
            ("POST", format!("X-RouterX: 1\r\n{proof}"))
        }
        Some(tag) => ("DELETE", format!("X-RouterX: 1\r\nIf-Match: {tag}\r\n")),
        None => ("GET", String::new()),
    };
    let path = match games {
        true => "mobile-start",
        false => "mobile-profile",
    };
    let profile = if games {
        format!("X-RouterX-Profile: {TRANSPORT}\r\nX-RouterX-Selection: auto/1\r\n")
    } else {
        String::new()
    };
    let request = format!(
        "{method} /v1/{path} HTTP/1.1\r\nHost: {host}:{}\r\n{extra}{profile}Connection: close\r\n\r\n",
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
            if tag.is_some() {
                if data.starts_with(b"HTTP/1.1 204 No Content\r\n") && data.len() == i + 4 {
                    if games {
                        negotiated(&data[..i])?;
                        routerx_core::observation::received(
                            routerx_core::observation::Event::MobileStart,
                            &data[..i],
                        );
                    }
                    return Ok(None);
                }
                return Err("change unconfirmed".into());
            }
            let limit = if games { 1 << 20 } else { LIMIT };
            let Some(len) = header(&data[..i], limit)? else {
                return Ok(None);
            };
            if games {
                negotiated(&data[..i])?;
            }
            let end = i + 4 + len;
            if data.len() == end {
                return Ok(Some(Assignment {
                    tag: reservation(&data[..i])?,
                    data: data.split_off(i + 4),
                }));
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

pub fn games(dir: &Path) -> Result<String> {
    let _guard = FETCH.lock().map_err(|_| "sync unavailable")?;
    match exchange(dir, None, true, None)? {
        Some(list) => Ok(String::from_utf8(list.data)?),
        None => Ok("[]".to_owned()),
    }
}

pub fn start(dir: &Path, id: &str) -> Result<i32> {
    let _guard = FETCH.lock().map_err(|_| "sync unavailable")?;
    let valid = |b: u8| b.is_ascii_hexdigit() && !b.is_ascii_uppercase();
    if id.len() != 64 || !id.bytes().all(valid) {
        return Err("invalid choice".into());
    }
    exchange(dir, Some(&format!("\"{id}\"")), true, None)?;
    Ok(1)
}

pub fn refresh(dir: &Path, active: &str) -> Result<i32> {
    let _guard = FETCH.lock().map_err(|_| "sync unavailable")?;
    if !active.is_empty() && reference().as_deref() == Some(active) {
        if let Ok(profile) = current(dir) {
            let (_, end) = profile.rsplit_once(' ').ok_or("deadline")?;
            let end = end.parse::<u64>()?;
            if end.saturating_sub(super::Grant::now()) <= 95 {
                // A lost POST response is ambiguous. Always fetch the signed
                // assignment, even after rejection or transport failure.
                let _ = exchange(dir, Some(active), false, Some(end));
            }
        }
    }
    let next = exchange(dir, None, false, None)?;
    if let Some(bytes) = &next {
        unpack(dir, &bytes.data)?;
    }
    let status = i32::from(next.is_some());
    *CURRENT.lock().map_err(|_| "assignment unavailable")? = next;
    Ok(status)
}

pub fn reference() -> Option<String> {
    CURRENT.lock().ok()?.as_ref()?.tag.clone()
}

pub fn release(dir: &Path, tag: &str) -> Result<i32> {
    let _guard = FETCH.lock().map_err(|_| "sync unavailable")?;
    // Only the validated tag from the current HTTPS response can go on the wire.
    if reference().as_deref() != Some(tag) {
        return Err("assignment changed".into());
    }
    exchange(dir, Some(tag), false, None)?;
    *CURRENT.lock().map_err(|_| "assignment unavailable")? = None;
    Ok(1)
}

#[test]
fn reservation_contract() {
    let tag = format!("\"{}\"", "a".repeat(64));
    let single = format!("HTTP/1.1 200 OK\r\nETag: {tag}");
    assert_eq!(reservation(single.as_bytes()).unwrap(), Some(tag.clone()));
    assert_eq!(reservation(b"HTTP/1.1 200 OK").unwrap(), None);
    let twice = format!("{single}\r\netag: {tag}");
    assert!(reservation(twice.as_bytes()).is_err());
    assert!(reservation(b"HTTP/1.1 200 OK\r\nETag: *").is_err());
    assert!(reservation(single.to_uppercase().as_bytes()).is_err());
}

#[test]
fn transport_response() {
    let normal = "HTTP/1.1 204 No Content\r\nX-RouterX-Profile: quic-datagram/1";
    assert!(negotiated(normal.as_bytes()).is_ok());
    assert!(negotiated(b"HTTP/1.1 204 No Content").is_err());
    assert!(negotiated(normal.replace("datagram/1", "datagram/2").as_bytes()).is_err());
    let twice = format!("{normal}\r\nx-routerx-profile: quic-datagram/1");
    assert!(negotiated(twice.as_bytes()).is_err());
}

#[test]
fn response_contract() {
    let ok = b"HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: 200";
    assert_eq!(header(ok, LIMIT).unwrap(), Some(200));
    assert_eq!(header(b"HTTP/1.1 204 No Content", LIMIT).unwrap(), None);
    assert_eq!(header(b"HTTP/1.1 403 Forbidden", LIMIT).unwrap(), None);
    assert!(header(b"HTTP/1.1 503 Service Unavailable", LIMIT).is_err());
    assert!(header(b"HTTP/1.1 302 Found", LIMIT).is_err());
    for tail in [
        "\r\nContent-Length: 6",
        "\r\nTransfer-Encoding: chunked",
        "00",
    ] {
        assert!(header(&[&ok[..], tail.as_bytes()].concat(), LIMIT).is_err());
    }
}
