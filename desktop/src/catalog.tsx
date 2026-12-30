import {useEffect,useMemo,useState} from 'react'
import raw from '../../control/registry/directory.json?raw'

// This module never receives a route, build identity, consent or IPC capability.
export type Art={key:string;hash:string;slot:string}
export type Title={id:string;name:string;alias:string[];cat:number;Windows:boolean;art?:Art;media?:Art[]}
type Source={Game:string;Name:string;Persian:string;Alias:string;Windows:string}
const bundled=(JSON.parse(raw) as Source[]).filter(r=>!!r.Windows).map(r=>({
 id:r.Game,name:r.Name,alias:[r.Persian,r.Alias],cat:0,Windows:true
}))
export const fold=(s:string)=>s.normalize('NFKD').toLowerCase().replace(/ي/g,'ی').replace(/ك/g,'ک')
 .replace(/[۰-۹٠-٩]/g,d=>String(d.charCodeAt(0)%16)).replace(/[^\p{L}\p{N}]/gu,'')

export const tone=(id:string)=>[...id].reduce((h,c)=>(h*31+c.codePointAt(0)!)%360,0)
export function sound(term:string){
 return fold(term).replace(/sh/g,'ش').replace(/ch/g,'چ').replace(/kh/g,'خ').replace(/th/g,'ت')
  .replace(/[bcdfghjklmnpqrstvwxyz]/g,c=>'بکدفگهجکلمنپقرستووسیز'['bcdfghjklmnpqrstvwxyz'.indexOf(c)])
  .replace(/[aeiouآایوئءع]/g,'').replace(/[صث]/g,'س').replace(/ق/g,'ک').replace(/(\p{L})\1+/gu,'$1')
}

function readIndex(rows:Title[]):Title[]{
 if(!Array.isArray(rows)||!rows.length||rows.length>5000)throw Error()
 const ids=new Set<string>()
 const label=(s:unknown):s is string=>typeof s==='string'&&s.length<=512&&!/[\x00-\x1f\u202a-\u202e\u2066-\u2069]/.test(s)
 const windows=rows.filter(r=>r?.Windows===true).map(r=>{
   if(!label(r.id)||!r.id.trim()||ids.has(r.id)||!label(r.name)||!r.name.trim()||
     !Array.isArray(r.alias)||r.alias.length>128||!r.alias.every(label)||!Number.isInteger(r.cat)||r.cat<0||r.cat>9)throw Error()
   ids.add(r.id)
   const media=r.media??(r.art?[r.art]:[])
   if(!Array.isArray(media)||media.length>64)throw Error()
   const safe=media.map(({key,slot,hash})=>{
     if(!label(key)||!key||key.split('/').some(s=>!s||s==='..'||s==='.'||/[\\:]/.test(s))||
       !label(hash)||!/^[a-f0-9]{64}$/.test(hash)||!label(slot)||
       !/^(?:portrait|icon|logo|cover|background|screen-\d{1,3}|preview)$/.test(slot))throw Error()
     return {key,slot,hash}
   })
   return {id:r.id,name:r.name,alias:r.alias,cat:r.cat,Windows:true,media:safe.filter(a=>
     !a.key.split('/').some(segment=>/^(?:android|x\d+-mobile)$/i.test(segment)))}
 })
 if(!windows.length)throw Error()
 return windows
}
// Keep one immutable copy per digest. An index replacement immediately drops
// withdrawn associations, even when the previous image is still in storage.
function openCache():Promise<IDBDatabase>{
 return new Promise((resolve,reject)=>{
   const req=indexedDB.open('frame-review',1)
   req.onupgradeneeded=()=>req.result.createObjectStore('local')
   req.onsuccess=()=>resolve(req.result)
   req.onerror=()=>reject(req.error)
 })
}
async function cache<T>(key:string,value?:unknown):Promise<T>{
 const db=await openCache()
 try{
   return await new Promise<T>((resolve,reject)=>{
     const tx=db.transaction('local',value===undefined?'readonly':'readwrite')
     const store=tx.objectStore('local')
     const req=value===undefined?store.get(key):store.put(value,key)
     tx.oncomplete=()=>resolve(req.result)
     tx.onabort=()=>reject(tx.error)
   })
 }finally{db.close()}
}
// Replace metadata and drop unreferenced blobs in the same transaction.
// A quota or write failure must preserve the previous usable index.
async function replaceIndex(rows:Title[]){
 const keep=new Set(rows.flatMap(r=>r.media?.map(a=>a.hash)??[]))
 const db=await openCache()
 try{
   await new Promise<void>((resolve,reject)=>{
     const tx=db.transaction('local','readwrite')
     const store=tx.objectStore('local')
     const keys=store.getAllKeys()
     keys.onsuccess=()=>{
       for(const key of keys.result)
         if(typeof key==='string'&&key!=='index'&&!keep.has(key))store.delete(key)
       store.put(rows,'index')
     }
     tx.oncomplete=()=>resolve()
     tx.onabort=()=>reject(tx.error)
   })
 }finally{db.close()}
}

async function digests(){
 const db=await openCache()
 try{
   return await new Promise<Set<IDBValidKey>>((resolve,reject)=>{
     const req=db.transaction('local').objectStore('local').getAllKeys()
     req.onerror=()=>reject(req.error)
     req.onsuccess=()=>resolve(new Set(req.result))
   })
 }finally{db.close()}
}
async function refresh(rows:Title[],files:File[],progress:(n:number)=>void){
 const paths=new Map(files.map(f=>[f.webkitRelativePath.split('/').slice(1).join('/'),f]))
 const known=await digests()
 const db=await openCache()
 let added=0,invalid=0
 try{
   for(const art of rows.flatMap(r=>r.media??[])){
     if(known.has(art.hash))continue
     const file=paths.get(art.key)
     if(!file)continue
     if(!/^image\/(png|jpeg|webp|x-icon|vnd\.microsoft\.icon)$/.test(file.type)||!file.size||file.size>16*1024*1024){invalid++;continue}
     const bytes=await file.arrayBuffer()
     const digest=await crypto.subtle.digest('SHA-256',bytes)
     if(Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,'0')).join('')!==art.hash){invalid++;continue}
     // Commit per digest so an interrupted refresh can continue offline.
     await new Promise<void>((resolve,reject)=>{
       const tx=db.transaction('local','readwrite')
       tx.objectStore('local').put(new Blob([bytes],{type:file.type}),art.hash)
       tx.oncomplete=()=>resolve()
       tx.onabort=()=>reject(tx.error)
     })
     known.add(art.hash)
     if(++added%32===0)progress(added)
   }
 }finally{db.close()}
 return {added,invalid}
}

const noImages=():Art[]=>[]
export function useDirectory(fa:boolean,textOnly=false){
 const t=(en:string,ir:string)=>fa?ir:en
 const [rows,setRows]=useState<Title[]>(bundled)
 const [known,setKnown]=useState<Set<IDBValidKey>>(new Set())
 const [busy,lock]=useState(true)
 const [message,say]=useState('')
 const num=(n:number)=>n.toLocaleString(fa?'fa':'en')
 useEffect(()=>{
   void Promise.all([cache<Title[]>('index'),digests()]).then(([data,keys])=>{
     if(data)setRows(readIndex(data))
     setKnown(keys)
   }).catch(()=>say(t('Local library unavailable. Import the catalog again.','کتابخانهٔ محلی در دسترس نیست. فهرست را دوباره وارد کنید.'))).finally(()=>lock(false))
 },[])
 async function load(files:File[],index:boolean){
   if(!files.length||busy)return
   lock(true)
   say('')
   try{
     if(index){
       if(files[0].size>8*1024*1024)throw Error()
       const next=readIndex(JSON.parse(await files[0].text()))
       await replaceIndex(next)
       setRows(next)
       say(t('Windows catalog updated.','فهرست ویندوز به‌روز شد.'))
     }else{
       const {added,invalid}=await refresh(rows,files,n=>say(num(n)+t(' images saved…',' تصویر ذخیره شد…')))
       say(num(added)+t(' images added · ',' تصویر افزوده شد · ')+num(invalid)+t(' rejected',' رد شد'))
     }
   }catch{say(t('Import failed. Check the files and available storage.','ورود فایل‌ها انجام نشد. فایل‌ها و فضای ذخیره‌سازی را بررسی کنید.'))}
   finally{
     await digests().then(setKnown).catch(()=>setKnown(new Set()))
     lock(false)
   }
 }
 const images=useMemo(()=>(r?:Title)=>(r?.media??[]).filter(a=>known.has(a.hash)),[known])
 // Imported metadata can describe more titles, but never changes signed discovery.
 // Require both an exact registry ID and matching name before counting a match.
 const reconciliation=useMemo(()=>{
   if(rows===bundled)return null
   const names=new Map(bundled.map(row=>[row.id,fold(row.name)]))
   let matched=0,conflicts=0
   for(const row of rows){
     const name=names.get(row.id)
     if(name===undefined)continue
     if(name===fold(row.name))matched++
     else conflicts++
   }
   return {matched,conflicts,extra:rows.length-matched-conflicts,total:bundled.length}
 },[rows])
 const byId=useMemo(()=>new Map(rows.map(r=>[r.id,r])),[rows])
 return {rows,reconciliation,images:textOnly?noImages:images,cached:images,busy,message,load,byId}
}
export type DirectoryData=ReturnType<typeof useDirectory>
export function preferred(media:Art[],slots:string[]){
 return slots.map(s=>media.find(a=>a.slot===s)).find(a=>a!==undefined)
}
export function Plate({art,className,alt=''}:{art?:Art;className?:string;alt?:string}){
 const [image,setImage]=useState<{hash:string;src:string}>()
 const hash=art?.hash
 useEffect(()=>{
   if(!hash)return
   let live=true
   const reader=new FileReader()
   reader.onload=()=>{if(live)setImage({hash,src:String(reader.result)})}
   void cache<Blob>(hash).then(blob=>{if(blob&&live)reader.readAsDataURL(blob)}).catch(()=>{})
   return ()=>{live=false;reader.abort()}
 },[hash])
 return image&&image.hash===hash?<img className={className} src={image.src} alt={alt} decoding="async" onError={()=>setImage(undefined)}/>:null
}
