// Hosted stand-in installed under both approved and unapproved paths.
// Exercise the same client implementation that the desktop uses.
#[path="../src/control_client.rs"]
mod control_client;

fn main(){
 let root=std::path::PathBuf::from(std::env::args_os().nth(1).unwrap());
 let mode=std::env::args().nth(2).unwrap();
 let file=root.join("state/target");
 let original=std::fs::read(&file).unwrap();
 if mode=="stale"{
   let mut stale=original.clone();
   stale[4]^=1;
   std::fs::write(&file,stale).unwrap();
 }
 let profile=if mode=="managed-compare"{16}else{mode.parse::<u8>().unwrap_or_default()};
 let game=if matches!(mode.as_str(),"redirect"|"managed"|"managed-compare"|"delayed-managed"|"queued-on") {Some(control_client::selected(&original).unwrap().unwrap())}else{None};
 let enable=!matches!(mode.as_str(),"off"|"delayed-off"|"queued-off");
 let result=control_client::request(&root,enable,profile,game.as_deref());
 if matches!(mode.as_str(),"queued-on"|"queued-off"){
   // qualify.ps1 also requires a matching server peek and a broken pipe.
   assert_eq!(result,None,"retiring pipe answered a queued command");
   return;
 }
 if mode=="stale"{std::fs::write(&file,original).unwrap()}
 assert_eq!(result,Some(matches!(mode.as_str(),"on"|"off"|"redirect"|"managed") || (1..=5).contains(&profile) || (16..=21).contains(&profile)));
 println!("verified desktop request {mode}");
}
