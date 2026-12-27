import {useEffect, useState} from 'react'
import {invoke} from '@tauri-apps/api/core'
import {RefreshCw} from 'lucide-react'

interface Game {game:string; version:string; regions:string; id:string; search?:string|null}
interface Library {expires:number; games:Game[]}
interface Result {stamp:string; data:Library|null}
type Booking='offer'|'checking'|'booked'|'renewed'|'denied'|'expired'|'unavailable'
export interface Catalog {stamp:string; active:string|null; booking?:Booking|null}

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

interface Props {fa:boolean; catalog:Catalog; library:ReturnType<typeof useLibrary>; disabled:boolean}
function searchKey(value:string){
 return value.trim().toLowerCase().replace(/[۰-۹٠-٩]/g,d=>String(d.charCodeAt(0)&15))
   .replace(/[يى]/g,'ی').replace(/ك/g,'ک').replace(/[\s\u200c_-]+/g,' ').trim()
}
export default function GameLibrary({fa,catalog,library,disabled}:Props){
 const {data,choice,choose,refresh}=library
 const [query,setQuery]=useState('')
 useEffect(()=>{setQuery('')},[data])
 const label=fa?'جست‌وجوی بازی، نسخه یا منطقه':'Search games, versions or regions'
 const key=searchKey(query)
 const matches=data?.games.filter(g=>[g.game,g.version,g.regions,g.search??''].some(v=>searchKey(v).includes(key)))??[]
 const title=fa?'بازی‌های نصب‌شده':'Installed games'
 const message=data===undefined?(fa?'در حال بررسی بازی‌ها…':'Checking installed games…')
   :data===null?(fa?'فهرست بازی‌ها در دسترس نیست. دوباره بررسی کنید.':'Game library unavailable. Refresh to try again.')
   :!data.games.length?(fa?'نسخهٔ تأییدشده‌ای پیدا نشد.':'No approved builds found.')
   :!choice?(fa?'بازی را برای اتصال انتخاب کنید.':'Select a game to boost.')
   :choice!==catalog.active?(fa?'نسخهٔ انتخاب‌شده را اجرا کنید و مسیر بازی را بررسی کنید.':'Launch the selected build and check its route.')
   :(fa?'نسخهٔ انتخاب‌شده با مسیر بازی مطابقت دارد.':'The selected build matches the game route.')
 return <section className="gameLibrary" aria-label={title}>
   <div className="flex items-center justify-between gap-3">
     <strong>{title}</strong>
     <button disabled={disabled||data===undefined} onClick={refresh}>
       <RefreshCw size={16}/>{fa?'به‌روزرسانی فهرست':'Refresh games'}
     </button>
   </div>
   <p role="status">{message}</p>
   {data && data.games.length>0 && <input type="search" dir="auto" aria-label={label} placeholder={label}
     maxLength={96} autoComplete="off" disabled={disabled} value={query}
     onChange={event=>{choose('');setQuery(event.target.value)}}/>}
   {data && data.games.length>0 && !matches.length && <p role="status">{fa?'نتیجه‌ای پیدا نشد.':'No matches.'}</p>}
   {matches.length>0 && <div className="choices">
     {matches.map(g=><button key={g.id} aria-label={[g.game,g.version,g.regions].join(' ')} aria-pressed={choice===g.id} disabled={disabled}
       onClick={()=>choose(g.id)}>
       <bdi dir="ltr">{g.game} · {g.version}</bdi>
       <small><bdi dir="ltr">{g.regions.split(',').join(', ')}</bdi></small>
     </button>)}
   </div>}
 </section>
}
