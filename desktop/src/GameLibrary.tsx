import {useEffect, useState} from 'react'
import {invoke} from '@tauri-apps/api/core'
import {Plate,preferred,type DirectoryData} from './catalog'
import {Check, LayoutGrid, List, Pin, RefreshCw, Star} from 'lucide-react'

interface Game {game:string; version:string; regions:string; id:string; search?:string|null}
interface Library {expires:number; games:Game[]}
interface Result {stamp:string; data:Library|null}
type Booking='offer'|'checking'|'booked'|'renewed'|'denied'|'expired'|'unavailable'
export interface Catalog {regional?:boolean; offers?:[string,[number,string,string,number][]]|null; stamp:string; active:string|null; booking?:Booking|null}

const bookingText:Record<Booking,[string,string]>={
 offer:['Auto · Book a seat with your subscription. It renews during play and is released on disconnect.','خودکار · با اشتراکتان یک جایگاه رزرو کنید. رزرو هنگام بازی تمدید می‌شود و با قطع اتصال آزاد می‌شود.'],
 checking:['Checking subscription and seat availability…','در حال بررسی اشتراک و ظرفیت اتصال…'],
 booked:['Seat reserved. Automatic renewal is on.','جایگاه رزرو شد. تمدید خودکار فعال است.'],
 renewed:['Seat renewed. This confirms your reservation only.','رزرو تمدید شد. فقط رزرو جایگاه تأیید شده است.'],
 denied:['Access denied. Check your subscription, device and available seats.','دسترسی تأیید نشد. اشتراک، دستگاه و ظرفیت اتصال را بررسی کنید.'],
 expired:['Reservation expired. Book again to reconnect.','زمان رزرو تمام شد. برای اتصال دوباره رزرو کنید.'],
 unavailable:['Booking service unavailable. Try again when you’re online.','سرویس رزرو در دسترس نیست. پس از برقراری اینترنت دوباره تلاش کنید.'],
}

export function BookingStatus({catalog,fa}:{catalog:Catalog;fa:boolean}){
 const state=catalog.booking
 if(!state)return null
 return <p role="status" className="mt-2 text-sm leading-6">{bookingText[state][fa?1:0]}</p>
}

export function useLibrary(stamp?:string){
 const [result,setResult]=useState<Result>()
 const [choice,choose]=useState('')
 const [attempt,retry]=useState(0)
 useEffect(()=>{
   let cancelled=false
   let timer:number|undefined
   setResult(undefined)
   choose('')
   if(!stamp)return
   const clear=()=>{if(!cancelled){setResult({stamp,data:null});choose('')}}
   let end=0
   function check(){
     if(!end||cancelled)return
     window.clearTimeout(timer)
     const left=end-Date.now()
     if(left<=0){clear();return}
     timer=window.setTimeout(check,Math.min(left,3600000))
   }
   void invoke<Library|null>('installed_games').then(data=>{
     if(cancelled)return
     if(!data || data.expires*1000<=Date.now()){clear();return}
     setResult({stamp,data})
     end=data.expires*1000
     check()
   }).catch(clear)
   window.addEventListener('focus',check)
   document.addEventListener('visibilitychange',check)
   return ()=>{
     cancelled=true
     window.clearTimeout(timer)
     window.removeEventListener('focus',check)
     document.removeEventListener('visibilitychange',check)
   }
 },[stamp,attempt])
 const data=result && result.stamp===stamp ? result.data : undefined
 return {data,choice:data?.games.some(g=>g.id===choice)?choice:'',choose,refresh:()=>retry(n=>n+1)}
}

interface Props {directory:DirectoryData;full:boolean;fa:boolean; catalog:Catalog; library:ReturnType<typeof useLibrary>; disabled:boolean}
function searchKey(value:string){
 return value.trim().toLowerCase().replace(/[۰-۹٠-٩]/g,d=>String(d.charCodeAt(0)&15))
   .replace(/[يى]/g,'ی').replace(/ك/g,'ک').replace(/[\s\u200c_-]+/g,' ').trim()
}
export default function GameLibrary({full,fa,catalog,library,disabled,directory}:Props){
 const {data,choice,refresh}=library
 const title=fa?'بازی‌های نصب‌شده':'Installed games'
 const message=data===undefined?(fa?'در حال بررسی بازی‌ها…':'Checking installed games…')
   :data===null?(fa?'فهرست بازی‌ها در دسترس نیست. دوباره بررسی کنید.':'Game library unavailable. Refresh to try again.')
   :!data.games.length?(fa?'نسخهٔ تأییدشده‌ای پیدا نشد.':'No approved builds found.')
   :!choice?(fa?'بازی را برای اتصال انتخاب کنید.':'Select a game to boost.')
   :choice!==catalog.active?(fa?'نسخهٔ انتخاب‌شده را اجرا کنید و مسیر بازی را بررسی کنید.':'Launch the selected build and check its route.')
   :(fa?'نسخهٔ انتخاب‌شده با مسیر بازی مطابقت دارد.':'The selected build matches the game route.')
 return <section className="gameLibrary" aria-label={title}>
   {full&&<h1 tabIndex={-1} className="libraryTitle">{fa?'کتابخانه':'Library'}</h1>}
   <div className="shelfHeader flex items-center justify-between gap-3">
     <strong>{title}</strong>
     <button disabled={disabled||data===undefined} onClick={refresh}>
       <RefreshCw size={16}/>{fa?'به‌روزرسانی فهرست':'Refresh games'}
     </button>
   </div>
   <p role="status">{message}</p>
   {!!data?.games.length&&<Shelf directory={directory} library={library} disabled={disabled} fa={fa}/>}
 </section>
}

type Scope='all'|'favorites'|'pinned'
type Marks={favorites:string[]; pinned:string[]}

export function Shelf({fa,library,disabled,directory}:{fa:boolean;directory:DirectoryData;library:Props['library'];disabled:boolean}){
 const {data,choice,choose}=library
 const [query,setQuery]=useState('')
 const [scope,setScope]=useState<Scope>('all')
 const [list,setList]=useState(false)
 const [marks,setMarks]=useState<Marks>({favorites:[],pinned:[]})
 if(!data?.games.length)return null
 const text=(en:string,ir:string)=>fa?ir:en
 const groups:Record<Scope,string>={all:text('Games','بازی‌ها'),favorites:text('Favorites','علاقه‌مندی‌ها'),pinned:text('Pinned','سنجاق‌شده‌ها')}
 const label=text('Search games, versions or regions','جست‌وجوی بازی، نسخه یا منطقه')
 const key=searchKey(query)
 const matches=data.games.filter(g=>(scope==='all'||marks[scope].includes(g.id))&&
   [g.game,g.version,g.regions,g.search??''].some(v=>searchKey(v).includes(key)))
 const mark=(kind:Exclude<Scope,'all'>,id:string)=>{
   if(scope===kind&&id===choice&&marks[kind].includes(id))choose('')
   setMarks(old=>({...old,[kind]:old[kind].includes(id)?old[kind].filter(value=>value!==id):[...old[kind],id]}))
 }
 return <>
   <div className="shelfTools">
     <div>{(Object.keys(groups) as Scope[]).map(k=><button key={k} aria-pressed={scope===k}
       onClick={()=>{if(k!=='all'&&!marks[k].includes(choice))choose('');setScope(k)}}>{groups[k]}</button>)}</div>
     <button aria-pressed={list} onClick={()=>setList(!list)}>{list?<LayoutGrid size={18}/>:<List size={18}/>}{text('List view','نمای فهرست')}</button>
   </div>
   <div className="shelfSearch">
     <input type="search" dir={fa?'rtl':'ltr'} aria-keyshortcuts="Control+K" aria-label={label} placeholder={label} maxLength={96} autoComplete="off" disabled={disabled}
       value={query} onKeyDown={event=>{
         if(event.key==='Escape'){event.preventDefault();setQuery('');choose('')}
       }} onChange={event=>{choose('');setQuery(event.target.value)}}/>
     <small>{matches.length.toLocaleString(fa?'fa-IR':'en-US')} {text(matches.length===1?'build':'builds','نسخه')}</small>
   </div>
   {!matches.length&&<p role="status">{text('No matches.','نتیجه‌ای پیدا نشد.')}</p>}
   <div className={list?'choices list':'choices'}>
     {matches.map(g=><article key={g.id} data-selected={choice===g.id}>
       <button className="build" aria-label={[g.game,g.version,g.regions].join(' ')} aria-pressed={choice===g.id} disabled={disabled}
         onClick={()=>choose(g.id)}>
         {!list&&<Plate className="buildPlate" art={preferred(directory.images(directory.byId.get(g.game)),['portrait','cover','icon'])}/>}
         <bdi dir="ltr">{g.game} · {g.version}</bdi>
         <small><bdi dir="ltr">{g.regions.split(',').join(', ')}</bdi></small>
         {choice===g.id&&<Check size={18} aria-hidden="true"/>}
       </button>
     </article>)}
     {/* Keep the build sequence contiguous for Tab. The same grid tracks
         place the secondary actions above the matching title. */}
     <div className="markGrid">
       {matches.map(g=><div key={g.id} className="marks">
         <button aria-label={text('Favorite','علاقه‌مندی')+' '+g.game+' '+g.version} aria-pressed={marks.favorites.includes(g.id)} onClick={()=>mark('favorites',g.id)}><Star size={18}/></button>
         <button aria-label={text('Pin','سنجاق')+' '+g.game+' '+g.version} aria-pressed={marks.pinned.includes(g.id)} onClick={()=>mark('pinned',g.id)}><Pin size={18}/></button>
       </div>)}
     </div>
   </div>
   <small>{text('Favorites and pins last until you refresh this library or leave the session.','علاقه‌مندی‌ها و سنجاق‌ها تا به‌روزرسانی فهرست یا خروج از نشست حفظ می‌شوند.')}</small>
 </>
}
