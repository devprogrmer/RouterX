//! Synchronous WinHTTP on the account worker. No redirects, ambient
//! authentication, shared cookie jar, custom root store or TLS exceptions.
use super::{Reply, Result, secret};
use std::{ffi::c_void, ptr::{null, null_mut}, time::{Duration, Instant}};
use windows_sys::Win32::Networking::WinHttp::*;

struct Handle(*mut c_void);
impl Handle {
    fn new(raw:*mut c_void)->Result<Self> {
        if raw.is_null(){Err("unavailable")}else{Ok(Self(raw))}
    }
}
impl Drop for Handle {
    fn drop(&mut self) {
        // SAFETY: each handle has one owner and requests are synchronous.
        unsafe { WinHttpCloseHandle(self.0); }
    }
}
fn wide(s:&str)->Vec<u16> {s.encode_utf16().chain([0]).collect()}
fn ok(result:i32)->Result<()> {if result==0 {Err("unavailable")}else{Ok(())}}

fn parse_cookie(header:&str)->Result<String> {
    let mut fields=header.split(';').map(str::trim);
    let value=fields.next().and_then(|v|v.strip_prefix("__Host-rx=")).filter(|v|secret(v)).ok_or("response")?;
    let attrs:Vec<_>=fields.map(str::to_ascii_lowercase).collect();
    if attrs.iter().any(|a|a.starts_with("domain=")) ||
        !["path=/","secure","httponly","samesite=strict"].iter().all(|key|attrs.iter().any(|a|a==key)) {
        return Err("response")
    }
    Ok(value.to_owned())
}

fn cookie(request:&Handle)->Result<String> {
    let mut data=[0u16;512];
    let mut size=std::mem::size_of_val(&data) as u32;
    // SAFETY: WinHTTP receives the writable byte size, excluding no storage.
    // On success size excludes the final UTF-16 zero.
    unsafe {ok(WinHttpQueryHeaders(request.0,WINHTTP_QUERY_SET_COOKIE,null(),
        data.as_mut_ptr().cast(),&mut size,null_mut()))?}
    if size%2!=0 || size as usize>=std::mem::size_of_val(&data){return Err("response")}
    parse_cookie(&String::from_utf16(&data[..size as usize/2]).map_err(|_|"response")?)
}

pub(super) fn post(host:&str,path:&'static str,body:&[u8],token:Option<&str>)->Result<Reply>{
    send(host,path,body,token,None)
}

pub(super) fn send(host:&str,path:&'static str,body:&[u8],token:Option<&str>,
    leaf:Option<&super::personal::Leaf>)->Result<Reply>{
    let started=Instant::now();
    if !super::host_valid(host) || body.len()>8192 || token.is_some_and(|t|!secret(t)){
        return Err("invalid")
    }
    let mut headers=String::from("Content-Type: application/json\r\nX-RouterX: 1\r\n");
    if let Some(t)=token {headers.push_str("Cookie: __Host-rx=");headers.push_str(t);headers.push_str("\r\n")}
    let headers=wide(&headers);
    let host=wide(host);
    let object=wide(path);
    let method=wide("POST");
    let agent=wide("RouterX Windows");
    // SAFETY: no asynchronous flags. Host, object, verb and headers are
    // nul-terminated and live through the call. The request body outlives
    // ReceiveResponse and every pointer/length pair uses its buffer's size.
    unsafe {
        let session=Handle::new(WinHttpOpen(agent.as_ptr(),WINHTTP_ACCESS_TYPE_NO_PROXY,null(),null(),0))?;
        ok(WinHttpSetTimeouts(session.0,4000,4000,5000,8000))?;
        let connection=Handle::new(WinHttpConnect(session.0,host.as_ptr(),443,0))?;
        let request=Handle::new(WinHttpOpenRequest(connection.0,method.as_ptr(),object.as_ptr(),
            null(),null(),null(),WINHTTP_FLAG_SECURE))?;
        let disable:u32=WINHTTP_DISABLE_REDIRECTS|WINHTTP_DISABLE_COOKIES|WINHTTP_DISABLE_AUTHENTICATION;
        ok(WinHttpSetOption(request.0,WINHTTP_OPTION_DISABLE_FEATURE,
            std::ptr::addr_of!(disable).cast(),4))?;
        if let Some(cert)=leaf {
            if path!="/v1/device" {return Err("invalid")}
            cert.attach(request.0)?;
        } else {
            // WINHTTP_NO_CLIENT_CERT_CONTEXT. No ambient identity on login.
            ok(WinHttpSetOption(request.0,WINHTTP_OPTION_CLIENT_CERT_CONTEXT,null(),0))?;
        }
        let len=body.len() as u32;
        ok(WinHttpSendRequest(request.0,headers.as_ptr(),(headers.len()-1) as u32,
            body.as_ptr().cast(),len,len,0))?;
        ok(WinHttpReceiveResponse(request.0,null_mut()))?;
        let mut status=0u32;
        let mut size=4;
        ok(WinHttpQueryHeaders(request.0,WINHTTP_QUERY_STATUS_CODE|WINHTTP_QUERY_FLAG_NUMBER,null(),
            std::ptr::addr_of_mut!(status).cast(),&mut size,null_mut()))?;
        match status {
            200=>{},
            403=>return Err("denied"),
            429=>return Err("limited"),
            _=>return Err("unavailable"),
        }
        let cookie=if path=="/v1/login"{Some(cookie(&request)?)}else{None};
        let mut bytes=Vec::new();
        let mut chunk=[0u8;1024];
        loop {
            if started.elapsed()>Duration::from_secs(20){return Err("unavailable")}
            let mut count=0;
            ok(WinHttpReadData(request.0,chunk.as_mut_ptr().cast(),chunk.len() as u32,&mut count))?;
            if count==0 {break}
            let cap=if path=="/v1/player-center"{4*1024*1024}else if path=="/v1/player-draft"{20*1024}else{4096}; if bytes.len()+count as usize>cap {return Err("response")}
            bytes.extend_from_slice(&chunk[..count as usize]);
        }
        Ok(Reply{cookie,body:bytes})
    }
}

#[test]
fn accepts_only_protected_session_cookie(){
    let token="a".repeat(64);
    let raw=format!("__Host-rx={token}; Path=/; Max-Age=28800; HttpOnly; Secure; SameSite=Strict");
    assert_eq!(parse_cookie(&raw).unwrap(),token);
    for invalid in [raw.replace("Secure;",""),raw.replace("Path=/","Path=/v1"),
        raw.replace("Strict","Lax"),format!("{raw}; Domain=example.test"),raw.replace(&token,"invalid")] {
        assert!(parse_cookie(&invalid).is_err());
    }
}
