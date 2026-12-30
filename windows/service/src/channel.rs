use std::{ffi::c_void,fs,os::windows::ffi::OsStrExt,path::Path,ptr::NonNull};
use std::os::windows::io::{FromRawHandle, OwnedHandle};
use ring::rand::{SecureRandom,SystemRandom};

unsafe extern "C"{
 fn rx_channel_open(game:u32)->*mut c_void;
 fn rx_channel_session(ctx:*const c_void)->u32;
 fn rx_channel_game(ctx:*mut c_void)->*mut c_void;
 fn rx_channel_close(ctx:*mut c_void);
 fn rx_channel_poll(ctx:*mut c_void,client:*const u16,game:u32,revision:*const u8)->u32;
 #[cfg(test)]
 fn rx_channel_queued(ctx:*mut c_void,client:*const u16,game:u32,revision:*const u8)->u32;
}

pub struct Channel{
 pub target:(u32,[u8;32]),
 pub slot:Option<usize>,
 pub regional:bool,
 // The same signed route can return after withdrawal. Only desktop
 // snapshots taken during this pipe's lifetime may control it.
 instance:[u8;32],
 client:Vec<u16>,
 handle:NonNull<c_void>,
}
impl Channel{
 pub fn open(root:&Path,target:(u32,[u8;32]),game:Option<[u8;32]>)->Option<Self>{
  Self::open_with_menu(root,target,game,"")
 }
 pub fn open_with_menu(root:&Path,target:(u32,[u8;32]),game:Option<[u8;32]>,menu:&str)->Option<Self>{
  let mut client:Vec<_>=root.join("routerx.exe").as_os_str().encode_wide().collect();
  client.push(0);
  let mut instance=[0u8;32];
  SystemRandom::new().fill(&mut instance).ok()?;
  // SAFETY: the OS validates the process ID. The handle has one owning wrapper.
  let handle=NonNull::new(unsafe{rx_channel_open(target.0)})?;
  let regional=!menu.is_empty();
  let channel=Self{target,instance,client,handle,slot:None,regional};
  if regional{
   let mut bytes=instance.to_vec();
   let mut epoch=[0u8;16];
   SystemRandom::new().fill(&mut epoch).ok()?;
   bytes.extend_from_slice(&epoch);
   bytes.extend_from_slice(menu.as_bytes());
   fs::write(root.join("state/regions"),bytes).ok()?;
  }
  let mut data=target.0.to_le_bytes().to_vec();
  data.extend_from_slice(&channel.instance);
  if let Some(id)=game{data.extend_from_slice(&id);}
  fs::write(root.join("state/target"),data).ok()?;
  Some(channel)
 }
 pub fn session_id(&self)->u32{
  // SAFETY: this live pipe owns the immutable session captured at open.
  unsafe { rx_channel_session(self.handle.as_ptr()) }
 }
 pub fn game(&self)->Option<OwnedHandle>{
  // SAFETY: the live channel returns a new, non-inheritable process handle
  // or null. Only this wrapper owns the duplicate.
  unsafe {
   let handle=NonNull::new(rx_channel_game(self.handle.as_ptr()))?;
   Some(OwnedHandle::from_raw_handle(handle.as_ptr()))
  }
 }
 #[cfg(test)]
 pub fn queued(&self)->u32{
  // SAFETY: the probe only peeks during this borrow. The channel owns the
  // live handle, NUL-terminated client path and 32-byte instance throughout.
  unsafe{rx_channel_queued(self.handle.as_ptr(),self.client.as_ptr(),self.target.0,self.instance.as_ptr())}
 }
 pub fn poll(&mut self)->u32{
  // SAFETY: handle is live and exclusively borrowed. No input pointers escape.
  unsafe{rx_channel_poll(self.handle.as_ptr(),self.client.as_ptr(),self.target.0,self.instance.as_ptr())}
 }
}
impl Drop for Channel{
 fn drop(&mut self){
  // SAFETY: there are no outstanding calls or duplicated handle owners.
  unsafe{rx_channel_close(self.handle.as_ptr())}
 }
}
