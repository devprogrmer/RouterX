//! One-shot discovery in the invoking user's context. Neither matches nor
//! installation paths are persisted or used as live process authorization.
use ring::signature::{ED25519, UnparsedPublicKey};
use routerx_service::{hash, now};
use std::{
    collections::{BTreeSet, HashMap, HashSet},
    fs::{self, File},
    io::{self, Read, Write},
    os::windows::fs::{MetadataExt, OpenOptionsExt},
    path::{Path, PathBuf},
};

// SAFETY: ABI and fixed-width arguments match native/control.cpp. Neither
// function retains a reference or invokes caller-controlled code.
unsafe extern "C" {
    fn rx_app_path(key: *const u16, view: u32, output: *mut u16, capacity: u32) -> u32;
    fn rx_fixed_drive(letter: u16) -> u32;
}

#[derive(Debug)]
struct Build<'a> {
    game: &'a str,
    role: &'a str,
    version: &'a str,
    regions: &'a str,
}
type Images<'a> = HashMap<&'a str, HashMap<[u8; 32], Build<'a>>>;

fn pin(value: &str) -> Option<[u8; 32]> {
    if value.len() != 64 || !value.bytes().all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase()) {
        return None;
    }
    let mut result = [0; 32];
    for (i, byte) in result.iter_mut().enumerate() {
        *byte = u8::from_str_radix(&value[2*i..2*i+2],16).ok()?;
    }
    (result != [0; 32]).then_some(result)
}

fn token(s: &str) -> bool {
    !s.is_empty() && s.len() <= 63 && s.bytes().all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b"._-".contains(&b))
}

fn parse<'a>(raw: &'a [u8], key: &[u8], revision: u64, at: u64) -> Option<(u64, Images<'a>)> {
    if !(65..=1<<20).contains(&raw.len()) || revision == 0 {return None;}
    let (body, sig) = raw.split_at(raw.len()-64);
    UnparsedPublicKey::new(&ED25519,key).verify(body,sig).ok()?;
    let mut lines = std::str::from_utf8(body).ok()?.strip_suffix('\n')?.split('\n');
    let mut header=lines.next()?.split(' ');
    if header.next()? != "routerx/windows-library/1" || header.next()? != revision.to_string() {return None;}
    let expires=header.next()?.parse::<u64>().ok()?;
    if expires<=at || header.next().is_some(){return None;}
    let mut images=Images::new();
    let mut seen=HashSet::new();
    for line in lines {
        let mut f=line.split(' ');
        let (game,role,image,version)=(f.next()?,f.next()?,f.next()?,f.next()?);
        pin(f.next()?)?;
        let digest=pin(f.next()?)?;
        let regions=f.next()?;
        if f.next().is_some() || !token(game) || !matches!(role,"game"|"launcher"|"helper")
            || !seen.insert(digest) || image.len()>124 || !image.ends_with(".exe")
            || !image.starts_with(|c: char| c.is_ascii_alphanumeric())
            || !image.bytes().all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b"._-".contains(&b))
            || version.is_empty() || version.len()>64 || !version.bytes().all(|b| b.is_ascii_alphanumeric() || b"._+-".contains(&b))
            || !regions.split(',').all(token) {return None;}
        images.entry(image).or_default().insert(digest,Build{game,role,version,regions});
    }
    Some((expires,images))
}

fn registered(image: &str, view: u32) -> Option<PathBuf> {
    let key:Vec<_>=format!(r"Software\Microsoft\Windows\CurrentVersion\App Paths\{image}")
        .encode_utf16().chain([0]).collect();
    let mut buf=[0u16;4096];
    // SAFETY: key is NUL terminated. buf remains writable for the supplied
    // word count, and get() checks the returned count before reading it.
    let count=unsafe{rx_app_path(key.as_ptr(),view,buf.as_mut_ptr(),4096)} as usize;
    if count==0{return None;}
    let text=String::from_utf16(buf.get(..count)?).ok()?;
    let path=PathBuf::from(text.trim_matches('"'));
    path.file_name()?.to_str()?.eq_ignore_ascii_case(image).then_some(path)
}

fn measure(path:&Path)->Option<[u8;32]>{
    let s=path.to_str()?;
    let bytes=s.as_bytes();
    if bytes.len()<4 || !bytes[0].is_ascii_alphabetic() || &bytes[1..3]!=b":\\"
        || s[3..].contains([':', '/', '\0']) || s[3..].split('\\').any(|p| p.is_empty() || p.ends_with(['.', ' '])) {return None;}
    // SAFETY: the C++ adapter receives a single ASCII drive letter by value.
    if unsafe{rx_fixed_drive(u16::from(bytes[0]))}==0{return None;}
    let parts:Vec<_>=path.ancestors().collect();
    for part in parts.into_iter().rev() {
        if fs::symlink_metadata(part).ok()?.file_attributes() & 0x400 != 0 {return None;}
    }
    let _hold=File::options().read(true).share_mode(1).open(path).ok()?;
    hash(path).ok()
}

fn read(path:&Path, limit:u64)->Result<Vec<u8>,()> {
    let mut data=Vec::new();
    File::open(path).map_err(|_|())?.take(limit+1).read_to_end(&mut data).map_err(|_|())?;
    if data.len() as u64>limit{return Err(());}
    Ok(data)
}

pub fn run()->Result<(),()> {
    let exe=std::env::current_exe().map_err(|_|())?;
    let home=exe.parent().ok_or(())?;
    let dirs:Vec<PathBuf>=std::env::args_os().skip(2).map(PathBuf::from).collect();
    if dirs.len()>32 || dirs.iter().any(|d| !d.is_absolute()){return Err(());}
    let snapshot=||->Result<_,()>{
        Ok((read(&home.join("library.pub"),32)?,read(&home.join("library.version"),32)?,read(&home.join("library.signed"),1<<20)?))
    };
    let files=snapshot()?;
    let revision=std::str::from_utf8(&files.1).map_err(|_|())?.trim().parse().map_err(|_|())?;
    let (until,images)=parse(&files.2,&files.0,revision,now()).ok_or(())?;
    let mut results=BTreeSet::new();
    for (image,builds) in images {
        let candidates:BTreeSet<_>=(0..4).filter_map(|view|registered(image,view))
            .chain(dirs.iter().map(|dir|dir.join(image))).collect();
        for path in candidates {
            if let Some(b)=measure(&path).and_then(|d|builds.get(&d)){
                results.insert(format!("{} {} {} {}",b.game,b.role,b.version,b.regions));
            }
        }
    }
    if now()>=until || snapshot()?!=files{return Err(());}
    let mut out=io::stdout().lock();
    for row in results {writeln!(out,"{row}").map_err(|_|())?;}
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use ring::signature::{Ed25519KeyPair, KeyPair};

    #[test]
    fn only_complete_current_builds_can_be_discovered() {
        let signer=Ed25519KeyPair::from_seed_unchecked(&[7;32]).unwrap();
        let key=signer.public_key().as_ref();
        let signed=|rows:&str|{
            let mut raw=format!("routerx/windows-library/1 8 200\n{rows}").into_bytes();
            raw.extend_from_slice(signer.sign(&raw).as_ref());
            raw
        };
        let row=format!("arena game arena.exe 1.2 {} {} eu,me\n","1".repeat(64),"2".repeat(64));
        let raw=signed(&row);
        let (_,images)=parse(&raw,key,8,199).unwrap();
        assert_eq!(images["arena.exe"][&[0x22;32]].regions,"eu,me");
        assert!(parse(&raw,key,8,200).is_none());
        assert!(parse(&raw,key,9,199).is_none());
        assert!(parse(&raw,&[0;32],8,199).is_none());
        for rows in [row.repeat(2), row.replace("game","update"),row.replace("arena.exe","../arena.exe"),row.replace("eu,me","eu,")]{
            assert!(parse(&signed(&rows),key,8,199).is_none());
        }
        let auxiliary=signed(&row.replace("game","helper"));
        let (_,images)=parse(&auxiliary,key,8,199).unwrap();
        assert_eq!(images["arena.exe"][&[0x22;32]].role,"helper");
        assert!(parse(&signed(""),key,8,199).unwrap().1.is_empty());
    }
}
