// Only IDs and simulator choices persist. Never restore a live session or consent.
const FrameStore=(()=>{
 const key=os=>'frame.library.v1.'+os
 const visible=(r,os)=>Boolean(r?.[os]||media[r?.id]?.some(a=>a.os===os))
 const index=new Map(frameRecords.map(r=>[r.id,r]))
 const pref=(name,fallback)=>{try{return localStorage.getItem('frame.'+name)??fallback}catch{return fallback}}
 function load(os){
  let s={}
  try{s=JSON.parse(localStorage.getItem(key(os)))||{}}catch{}
  const known=id=>index.has(id)&&visible(index.get(id),os)
  const ids=k=>[...new Set(Array.isArray(s[k])?s[k].filter(known):[])]
  const map=k=>Object.fromEntries(Object.entries(s[k]||{}).filter(([id,v])=>known(id)&&Number.isInteger(v)&&v>=0&&v<({prefs:5,modes:6,regions:5})[k]))
  return {game:known(s.game)&&!index.get(s.game).cat?s.game:null,apps:ids('apps').filter(id=>index.get(id).cat),
   pins:ids('pins'),fav:ids('fav'),recent:ids('recent').slice(0,100),installed:ids('installed'),
   prefs:map('prefs'),modes:map('modes'),regions:map('regions'),list:s.list===true,
   searches:Array.isArray(s.searches)?s.searches.filter(x=>typeof x==='string').slice(0,6):[],
   view:Array.isArray(s.view)&&typeof s.view[0]==='string'&&[11,7,3,1e8].every((max,i)=>Number.isFinite(s.view[i+1])&&s.view[i+1]>=0&&s.view[i+1]<=max)?s.view:[],unavailable:(s.game&&!known(s.game))||Array.isArray(s.apps)&&s.apps.some(id=>!known(id))}
 }
 function save(os,s,fa,light){
  try{
   localStorage.setItem(key(os),JSON.stringify(s))
   for(const [k,v] of Object.entries({os,lang:fa?'fa':'en',theme:light?'light':'dark'}))localStorage.setItem('frame.'+k,v)
   return true
  }catch{return false}
 }
 const slot=(r,os,order)=>{
  const files=media[r?.id]?.filter(a=>(a.os===os||a.brand===true&&a.slot==='icon'&&r.cat>0)&&/^file:\/\/\/[^"'<>\r\n]+$/i.test(a.url))||[]
  for(const key of order){const item=files.find(a=>a.slot===key&&a.eligible!==false&&(!a.w||!a.h||(key==='portrait'?a.w/a.h<1.12:key==='background'||key.startsWith('screen-')?a.w/a.h>=1.15:true)));if(item)return item}
 }
 return {pref,load,save,visible,index,slot}
})()
