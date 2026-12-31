use super::{https, secret, Result, Session};
use serde::Deserialize;
use sha2::{Digest,Sha256};
use std::ffi::c_void;

unsafe extern "C" {
    fn rx_personal_proof(name:*const u16,hash:*mut u8,public:*mut u8,sig:*mut u8)->i32;
    fn rx_personal_attach(request:*mut c_void,name:*const u16,provider:i32,der:*const u8,size:u32)->i32;
}

pub(super) struct Leaf { name:Vec<u16>, provider:i32, der:Vec<u8> }
impl Leaf {
    pub(super) fn attach(&self,request:*mut c_void)->Result<()> {
        // SAFETY: synchronous call with live request, nul-terminated name
        // and bounded DER. WinHTTP duplicates the certificate context.
        if unsafe{rx_personal_attach(request,self.name.as_ptr(),self.provider,
            self.der.as_ptr(),self.der.len() as u32)}!=1 {return Err("enrollment")}
        Ok(())
    }
}

fn hex(b:&[u8])->String {b.iter().map(|v|format!("{v:02x}")).collect()}
fn key_name(host:&str,user:&str)->Vec<u16>{
    let scope=Sha256::digest(format!("{host}\n{user}").as_bytes());
    format!("RouterX.Personal.v1.{}",hex(&scope)).encode_utf16().chain([0]).collect()
}

pub(super) fn enroll(s:&Session,user:&str,unchanged:impl Fn()->bool)->Result<()> {
    #[derive(Deserialize)]
    struct Challenge { challenge:String }
    #[derive(Deserialize)]
    struct Certificate { certificate:String }
    if !unchanged(){return Err("changed")}
    let r=https::post(&s.host,"/v1/windows-challenge",b"{}",Some(&s.token))?;
    let nonce=serde_json::from_slice::<Challenge>(&r.body).map_err(|_|"response")?.challenge;
    if !secret(&nonce){return Err("response")}
    let name=key_name(&s.host,user);
    let mut hash:[u8;32]=Sha256::digest(format!("RouterX Windows enrollment v1\n{nonce}").as_bytes()).into();
    let mut public=[0u8;65];
    let mut sig=[0u8;64];
    // SAFETY: all buffers have the exact sizes used by the synchronous CNG bridge.
    let provider=unsafe{rx_personal_proof(name.as_ptr(),hash.as_mut_ptr(),public.as_mut_ptr(),sig.as_mut_ptr())};
    if provider==0 {return Err("enrollment")}
    let body=serde_json::to_vec(&serde_json::json!({"Challenge":nonce,"PublicKey":hex(&public),"Signature":hex(&sig)}))
        .map_err(|_|"invalid")?;
    if !unchanged(){return Err("changed")}
    let r=https::post(&s.host,"/v1/windows-enroll",&body,Some(&s.token))?;
    let raw=serde_json::from_slice::<Certificate>(&r.body).map_err(|_|"response")?.certificate;
    if raw.is_empty() || !raw.is_ascii() || raw.len()%2!=0 || raw.len()>4000 {return Err("response")}
    let der=(0..raw.len()).step_by(2).map(|i|u8::from_str_radix(&raw[i..i+2],16)
        .map_err(|_|"response")).collect::<Result<Vec<_>>>()?;
    if !unchanged(){return Err("changed")}
    https::send(&s.host,"/v1/device",b"{}",Some(&s.token),Some(&Leaf{name,provider,der}))?;
    Ok(())
}

#[test]
fn container_is_account_and_host_scoped() {
    let n=key_name("a.test","alice");
    assert_eq!(n,key_name("a.test","alice"));
    assert_ne!(n,key_name("b.test","alice"));
    assert_ne!(n,key_name("a.test","bob"));
    assert_eq!(n.last(),Some(&0));
}
