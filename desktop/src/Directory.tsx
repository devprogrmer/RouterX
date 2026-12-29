import {useEffect,useMemo,useState} from 'react'
import raw from '../../control/registry/directory.json?raw'

// This module never receives a route, build identity, consent or IPC capability.
type Art={key:string;hash:string;slot:string}
type Title={id:string;name:string;alias:string[];cat:number;Windows:boolean;art?:Art}
type Source={Game:string;Name:string;Persian:string;Alias:string;Windows:string}
const bundled=(JSON.parse(raw) as Source[]).filter(r=>!!r.Windows).map(r=>({
 id:r.Game,name:r.Name,alias:[r.Persian,r.Alias],cat:0,Windows:true
}))
const fold=(s:string)=>s.normalize('NFKD').toLowerCase().replace(/ي/g,'ی').replace(/ك/g,'ک')
 .replace(/[۰-۹٠-٩]/g,d=>String(d.charCodeAt(0)%16)).replace(/[^\p{L}\p{N}]/gu,'')
function readIndex(rows:Title[]){
 if(!Array.isArray(rows)||!rows.length||rows.length>5000)throw Error()
 const ids=new Set<string>()
 return rows.filter(r=>r.Windows===true).map(r=>{
   if(typeof r.id!=='string'||!r.id||ids.has(r.id)||typeof r.name!=='string'||!r.name.trim()||
     !Array.isArray(r.alias)||!r.alias.every(s=>typeof s==='string')||!Number.isInteger(r.cat)||r.cat<0||r.cat>9)throw Error()
   ids.add(r.id)
   const a=r.art
   if(a&&(typeof a.key!=='string'||typeof a.hash!=='string'||!/^[a-f0-9]{64}$/.test(a.hash)||
     !['portrait','icon','logo','cover','background','screen-01','preview'].includes(a.slot)))throw Error()
   return r
 })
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
 const keep=new Set(rows.map(r=>r.art?.hash))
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
async function refresh(rows:Title[],files:File[]){
 // Drop only the chosen root. Multiple games have Windows/portrait.jpg.
 const paths=new Map(files.map(f=>[f.webkitRelativePath.split('/').slice(1).join('/'),f]))
 const db=await openCache()
 const keys=await new Promise<IDBValidKey[]>((resolve,reject)=>{
   const req=db.transaction('local').objectStore('local').getAllKeys()
   req.onerror=()=>reject(req.error)
   req.onsuccess=()=>resolve(req.result)
   db.close()
 })
 const known=new Set(keys)
 let added=0,invalid=0
 for(const {art} of rows){
   if(!art||known.has(art.hash))continue
   const file=paths.get(art.key)
   if(!file)continue
   if(!/^image\/(png|jpeg|webp|x-icon|vnd\.microsoft\.icon)$/.test(file.type)||file.size>4*1024*1024){invalid++;continue}
   const bytes=await file.arrayBuffer()
   const digest=await crypto.subtle.digest('SHA-256',bytes)
   if(Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,'0')).join('')!==art.hash){invalid++;continue}
   await cache(art.hash,new Blob([bytes],{type:file.type}))
   known.add(art.hash)
   added++
 }
 return {added,invalid}
}
function Plate({art}:{art:Art}){
 const [src,set]=useState('')
 useEffect(()=>{
   let live=true
   const reader=new FileReader()
   reader.onload=()=>{if(live)set(String(reader.result))}
   void cache<Blob>(art.hash).then(blob=>{if(blob&&live)reader.readAsDataURL(blob)}).catch(()=>{})
   return ()=>{live=false;reader.abort()}
 },[art.hash])
 return src?<img src={src} alt="" decoding="async" onError={()=>set('')}/>:null
}
export default function Directory({fa}:{fa:boolean}){
 const t=(en:string,ir:string)=>fa?ir:en
 const [rows,setRows]=useState<Title[]>(bundled)
 const [query,search]=useState('')
 const [scope,filter]=useState('all')
 const [page,go]=useState(0)
 const [busy,lock]=useState(true)
 const [message,say]=useState('')
 const num=(n:number)=>n.toLocaleString(fa?'fa':'en')
 useEffect(()=>{
   void cache<Title[]>('index').then(data=>{if(data)setRows(readIndex(data))}).catch(()=>{}).finally(()=>lock(false))
 },[])
 async function load(files:File[],index:boolean){
   if(!files.length||busy)return
   lock(true)
   say('')
   try{
     if(index){
       if(files[0].size>4*1024*1024)throw Error()
       const next=readIndex(JSON.parse(await files[0].text()))
       if(!next.length)throw Error()
       await replaceIndex(next)
       setRows(next);search('');filter('all');go(0)
       say(t('Windows catalog updated.','فهرست ویندوز به‌روز شد.'))
     }else{
       const {added,invalid}=await refresh(rows,files)
       say(num(added)+t(' images added · ',' تصویر افزوده شد · ')+num(invalid)+t(' rejected',' رد شد'))
     }
   }catch{say(t('Import failed. Check the files and available storage.','ورود فایل‌ها انجام نشد. فایل‌ها و فضای ذخیره‌سازی را بررسی کنید.'))}
   finally{lock(false)}
 }
 const index=useMemo(()=>rows.map(r=>({r,key:fold([r.name,...r.alias].join(' '))})),[rows])
 const term=fold(query)
 const matches=index.filter(({key,r})=>key.includes(term)&&(scope==='all'||(scope==='games'?r.cat===0:r.cat>0)))
 return <section className="directory" aria-label={t('Windows directory','فهرست ویندوز')}>
   <div className="directoryHead">
     <input type="search" dir="auto" value={query} maxLength={96} autoComplete="off"
       aria-label={t('Search titles','جست‌وجوی عنوان‌ها')} placeholder={t('Search games and apps','جست‌وجوی بازی‌ها و برنامه‌ها')}
       onChange={e=>{search(e.target.value);go(0)}}/>
     <select aria-label={t('Show titles','نمایش عنوان‌ها')} value={scope} onChange={e=>{filter(e.target.value);go(0)}}>
       <option value="all">{t('All titles','همهٔ عنوان‌ها')}</option>
       <option value="games">{t('Games','بازی‌ها')}</option>
       <option value="apps">{t('Apps','برنامه‌ها')}</option>
     </select>
     <span aria-live="polite">{num(matches.length)} {t('on Windows','عنوان در ویندوز')}</span>
     <details>
       <summary>{t('Local artwork','تصاویر محلی')}</summary>
       <label>{t('Frame catalog','فهرست فریم')}<input type="file" accept=".json" disabled={busy}
         onChange={e=>{void load(Array.from(e.target.files??[]),true);e.target.value=''}}/></label>
       <label>{t('Artwork folder','پوشهٔ تصاویر')}<input type="file" multiple ref={node=>{node?.setAttribute('webkitdirectory','')}} disabled={busy}
         onChange={e=>{void load(Array.from(e.target.files??[]),false);e.target.value=''}}/></label>
       <small aria-live="polite">{busy?t('Reading local files…','در حال خواندن فایل‌های محلی…'):message}</small>
     </details>
   </div>
   <p>{t('Browse only. Connecting requires an approved build.','فقط برای مرور است. اتصال به نسخهٔ تأییدشده نیاز دارد.')}</p>
   <ul>{matches.slice(page*12,page*12+12).map(({r})=><li key={r.id}
     style={{'--tone':[...r.id].reduce((h,c)=>(h*31+c.codePointAt(0)!)%360,0)} as React.CSSProperties}>
     <small>{r.cat?t('App','برنامه'):t('Game','بازی')}</small>
     {!busy&&r.art&&<Plate key={r.art.hash} art={r.art}/>}
     <bdi>{r.name}</bdi>
   </li>)}</ul>
   {!matches.length&&<p>{t('No matching titles.','عنوانی پیدا نشد.')}</p>}
   {matches.length>12&&<div className="pages">
     <button disabled={!page} onClick={()=>go(page-1)}>{t('Previous','قبلی')}</button>
     <bdi>{num(page+1)} / {num(Math.ceil(matches.length/12))}</bdi>
     <button disabled={(page+1)*12>=matches.length} onClick={()=>go(page+1)}>{t('Next','بعدی')}</button>
   </div>}
 </section>
}
