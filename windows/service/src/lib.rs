#![forbid(unsafe_code)]
use ring::{
    digest::{Context, SHA256},
    signature::{ED25519, UnparsedPublicKey},
};
use std::{
    fs::File,
    io::{self, Read},
    path::{Path, PathBuf},
    time::{SystemTime, UNIX_EPOCH},
};
use sysinfo::{ProcessRefreshKind, ProcessesToUpdate, System, UpdateKind};

pub const DOMAIN: &[u8] = b"routerx/windows-image/1\0";
pub fn now() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_or(u64::MAX, |t| t.as_secs())
}

pub fn hash(file: &Path) -> io::Result<[u8; 32]> {
    let mut f = File::open(file)?;
    let size = f.metadata()?.len();
    if size == 0 || size > 1024 * 1024 * 1024 {
        return Err(io::Error::other("image size"));
    }
    let mut ctx = Context::new(&SHA256);
    let mut buf = [0; 65536];
    let mut remaining = size;
    while remaining > 0 {
        let n = remaining.min(buf.len() as u64) as usize;
        f.read_exact(&mut buf[..n])?;
        ctx.update(&buf[..n]);
        remaining -= n as u64;
    }
    if f.read(&mut buf)? != 0 {
        return Err(io::Error::other("changed image"));
    }
    Ok(ctx.finish().as_ref().try_into().unwrap())
}

// Signed path hints only drive discovery. WFP admission requires a separate
// identity check against the live process at classification time.
#[derive(PartialEq, Eq)]
pub struct Profile {
    pub path: PathBuf,
    pub expected: [u8; 32],
    pub expires: u64,
}

impl Profile {
    pub fn parse(raw: &[u8], public: &[u8], at: u64) -> Option<Self> {
        if !(105..=4096).contains(&raw.len()) {
            return None;
        }
        let (body, sig) = raw.split_at(raw.len() - 64);
        UnparsedPublicKey::new(&ED25519, public)
            .verify(body, sig)
            .ok()?;
        let fields = body.strip_prefix(DOMAIN)?;
        let expires = u64::from_be_bytes(fields.get(..8)?.try_into().ok()?);
        if expires <= at || expires - at > 86400 {
            return None;
        }
        let expected = fields.get(8..40)?.try_into().ok()?;
        let name = std::str::from_utf8(fields.get(40..)?).ok()?;
        let path = PathBuf::from(name);
        if !path.is_absolute()
            || name.starts_with(['\\', '/'])
            || name.contains('\0')
            || !path.extension()?.to_str()?.eq_ignore_ascii_case("exe")
        {
            return None;
        }
        Some(Self {
            path,
            expected,
            expires,
        })
    }
    pub fn load(root: &Path) -> Option<Self> {
        let read = |name: &str| -> Option<Vec<u8>> {
            let mut data = vec![];
            File::open(root.join(name))
                .ok()?
                .take(4097)
                .read_to_end(&mut data)
                .ok()?;
            Some(data)
        };
        Self::parse(&read("image.signed")?, &read("authority.pub")?, now())
    }
}

#[derive(Default)]
pub struct Discovery {
    system: System,
    verified: Option<(u32, u64, Profile)>,
}

impl Discovery {
    pub fn detected(&mut self, root: &Path) -> Option<u32> {
        let Some(profile) = Profile::load(root) else {
            self.verified = None;
            return None;
        };
        self.system.refresh_processes_specifics(
            ProcessesToUpdate::All,
            true,
            ProcessRefreshKind::nothing().with_exe(UpdateKind::Always),
        );
        for (pid, process) in self.system.processes() {
            let Some(path) = process.exe() else { continue };
            if path != profile.path {
                continue;
            }
            let pid = pid.as_u32();
            let start = process.start_time();
            if self
                .verified
                .as_ref()
                .is_some_and(|(p, t, m)| (*p, *t) == (pid, start) && m == &profile)
            {
                return Some(pid);
            }
            if hash(path).ok() == Some(profile.expected) && profile.expires > now() {
                self.verified = Some((pid, start, profile));
                return Some(pid);
            }
        }
        self.verified = None;
        None
    }
}

