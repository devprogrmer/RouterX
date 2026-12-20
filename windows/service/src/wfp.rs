use routerx_service::{Profile, hash, now};
use std::{
    ffi::c_void,
    fs::File,
    io,
    os::windows::{ffi::OsStrExt, fs::OpenOptionsExt},
    path::Path,
};

unsafe extern "C" {
    fn rx_open(path: *const u16, port: u16, pid: u32, output: *mut *mut c_void) -> u32;
    fn rx_close(engine: *mut c_void);
}
pub struct Gate {
    pub(crate) engine: *mut c_void,
    _image: File,
}
impl Gate {
    pub fn open(root: &Path, port: u16, pid: u32) -> io::Result<Self> {
        let denied = || io::Error::other("invalid local admission");
        let policy = Profile::load(root).ok_or_else(denied)?;
        if port < 1024 {
            return Err(denied());
        }
        // Deny replacement or editing while the path-based WFP app ID is in use.
        let image = File::options()
            .read(true)
            .share_mode(1)
            .open(&policy.path)?;
        if hash(&policy.path)? != policy.expected || policy.expires <= now() {
            return Err(denied());
        }
        let mut name: Vec<u16> = policy.path.as_os_str().encode_wide().collect();
        name.push(0);
        let mut engine = std::ptr::null_mut();
        // SAFETY: name is NUL terminated. The synchronous SDK call copies each
        // filter and returns one owned engine handle through a valid out parameter.
        let status = unsafe { rx_open(name.as_ptr(), port, pid, &mut engine) };
        if status != 0 {
            return Err(io::Error::from_raw_os_error(status as i32));
        }
        Ok(Self {
            engine,
            _image: image,
        })
    }
}
impl Drop for Gate {
    fn drop(&mut self) {
        // SAFETY: Gate is non-cloneable and owns this handle until drop.
        unsafe { rx_close(self.engine) }
    }
}

