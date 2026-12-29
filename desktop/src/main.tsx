import {useEffect, useState, useCallback, useRef, memo} from 'react'
import {createRoot} from 'react-dom/client'
import {invoke} from '@tauri-apps/api/core'
import {Activity, Gamepad2, ShieldCheck, RefreshCw, Sun, Moon, Languages, Radio, CircleDot} from 'lucide-react'
import '@fontsource-variable/vazirmatn'
import '@fontsource-variable/space-grotesk'
import SessionReports, {observe, type History} from './SessionReports'
import PathMap from './PathMap'
import GameLibrary, {BookingStatus, useLibrary, type Catalog} from './GameLibrary'
import './theme.css'

function selectionNotice(fa:boolean, library:ReturnType<typeof useLibrary>) {
 const {data,choice}=library
 if(data===undefined) return fa
   ? ['بررسی بازی‌ها','تا پایان بررسی نمی‌توانید متصل شوید.']
   : ['Checking games','Wait for the library check to finish.']
 if(data===null) return fa
   ? ['فهرست در دسترس نیست','برای بررسی دوباره، «به‌روزرسانی فهرست» را بزنید.']
   : ['Library unavailable','Use Refresh games to check your installed builds again.']
 if(!data.games.length) return fa
   ? ['نسخه‌ای تأیید نشد','پس از نصب نسخهٔ پشتیبانی‌شده، فهرست را به‌روز کنید.']
   : ['No approved builds','Install a supported build, then refresh the list.']
 if(!choice) return fa
   ? ['یک بازی انتخاب کنید','انتخاب بازی به‌تنهایی اتصال را برقرار نمی‌کند.']
   : ['Choose a game','Selecting a build does not start a connection.']
 return fa
   ? ['نسخهٔ بازی متفاوت است','نسخهٔ انتخاب‌شده را اجرا کنید تا مسیر آن بررسی شود.']
   : ['Build mismatch','Start the selected version so RouterX can check its route.']
}

const strings = {
 fa:{
   available:'آماده اتصال',connecting:'در حال اتصال',ready:'مسیر آماده است',recovering:'در حال بازیابی مسیر',single:'یک مسیر متصل است',dual:'دو مسیر متصل هستند',start:'اتصال بازی',disconnect:'قطع اتصال',denied:'سرویس درخواست را نپذیرفت. مجوز و پروفایل بازی را بررسی کنید.',
   overview:'وضعیت بازی', active:'تشخیص بازی', service:'سرویس ویندوز', route:'مسیر بازی',
   detected:'بازی شناسایی شد', idle:'در انتظار اجرای بازی', offline:'سرویس در دسترس نیست', unknown:'وضعیت نامشخص', checking:'در حال بررسی',
   hints:{
     available:'بازی شناسایی شد. مسیر تأییدشده برای اتصال آماده است.',connecting:'در حال برقراری ارتباط امن با رله…',ready:'مسیر بازی آماده است. هنوز میزان بهبود تأیید نشده است.',recovering:'اتصال قطع شده است. بسته‌های قدیمی دوباره فرستاده نمی‌شوند.',single:'یک مسیر فعال است و مسیر دوم در حال بازیابی است.',dual:'هر دو مسیر امن برای بازی در دسترس هستند.',
     detected:'فایل اجرایی بازی با پروفایل امضاشده مطابقت دارد. وضعیت مسیر را بررسی کنید.',
     idle:'سرویس در حال اجراست. برای شناسایی، بازی دارای پروفایل معتبر را باز کنید.',
     offline:'سرویس بازی اجرا نمی‌شود. وضعیت RouterX Game Network را در سرویس‌های ویندوز بررسی کنید.',
     unknown:'وضعیت سرویس خوانده نشد. مجوز دسترسی و نصب سرویس را بررسی کنید.',
     checking:'در حال خواندن وضعیت سرویس از ویندوز…'
   },
   refresh:'بررسی دوباره', last:'آخرین بررسی', online:'در حال اجرا', inactive:'غیرفعال', unconfirmed:'تأیید نشده',
   privacy:'تشخیص روی همین دستگاه انجام می‌شود.', theme:'تغییر پوسته', build:'نسخهٔ مهندسی',automatic:'بررسی خودکار', seconds:'هر ۵ ثانیه'
 },
 en:{
   available:'Ready to boost',connecting:'Connecting',ready:'Endpoint ready',recovering:'Restoring paths',single:'One path online',dual:'Two paths online',start:'Boost game',disconnect:'Disconnect',denied:'The service declined the request. Check access and the game profile.',
   overview:'Game status', active:'Game detection', service:'Windows service', route:'Game routing',
   detected:'Game detected', idle:'Waiting for a game', offline:'Service offline', unknown:'Status unavailable', checking:'Checking service',
   hints:{
     available:'The game matches a signed endpoint. Connect to enable this game route.',connecting:'Opening an authenticated relay connection…',ready:'The game endpoint is listening. Latency improvement is unverified.',recovering:'Waiting for a working path. Old inputs will be dropped.',single:'One path is available while the other reconnects.',dual:'Both authenticated transport paths are available.',
     detected:'The running game matches a signed profile. Checking the game route.',
     idle:'The service is running. Launch a game with a valid signed profile to check detection.',
     offline:'The installed game service is offline. Check RouterX Game Network in Windows Services.',
     unknown:'Could not read the service report. Check installation and access permissions.',
     checking:'Reading the Windows service status…'
   },
   refresh:'Check again', last:'Last check', online:'Running', inactive:'Inactive', unconfirmed:'Unconfirmed',
   privacy:'Game detection stays on this device.', theme:'Switch theme',build:'Engineering build',automatic:'Auto-refresh',seconds:'Every 5 seconds'
 }
}
type Status=keyof typeof strings.en.hints
const activeStates = ['connecting','recovering','ready','dual','single']
const maxAge = 15000
type Reading = {wall:number,monotonic:number}
type Comparison = [[number,number,number,number,number],number]
function remaining(reading:Reading){
 return maxAge-Math.max(Date.now()-reading.wall,performance.now()-reading.monotonic)
}

const Terrain=memo(function Terrain(){
 return <svg className="terrain" aria-hidden="true" viewBox="0 0 640 350" preserveAspectRatio="xMaxYMid slice">
    <defs><linearGradient id="ridge"><stop stopColor="#31e8ed"/><stop offset="1" stopColor="#8871ff"/></linearGradient></defs>
    {Array.from({length:48},(_,j)=>{
      const points=Array.from({length:112},(_,i)=>{
        const x=i*6, p=j/48
        const a=Math.exp(-((x-420+p*130)**2)/15000)
        const y=248+j*2.7-a*(180-p*70)+Math.sin(i*.18+p*6)*(15+p*12)+Math.cos(i*.04+p*9)*33
        return x+','+y.toFixed(2)
      })
      return <polyline key={j} points={points.join(' ')} stroke="url(#ridge)" strokeWidth="1.15" fill="none" opacity={0.96-j*.015}/>
    })}
 </svg>
})
function App(){
 const [fa,setFa]=useState(localStorage.language!=='en')
 const [light,setLight]=useState(localStorage.theme==='light')
 const [auto,setAuto]=useState(localStorage.auto!=='off')
 const [status,setStatus]=useState<Status>('checking')
 const [catalog,setCatalog]=useState<Catalog>()
 const library=useLibrary(catalog?.stamp)
 const [last,setLast]=useState<Reading>()
 const [comparison,setComparison]=useState<Comparison|null>(null)
 const gameTimes=comparison?.[0]
 const lifetime=comparison?.[1]
 const [expired,expire]=useState(false)
 const [canStop,allowStop]=useState(false)
 useEffect(()=>{
   if(!last)return
   const reading=last
   let timer:number|undefined
   function check(){
     window.clearTimeout(timer)
     const left=remaining(reading)
     if(left<=0){expire(true);setComparison(null);return}
     // Charge the IPC time against the native file's remaining lifetime.
     const gameLeft=lifetime===undefined?left:lifetime-(maxAge-left)
     if(gameLeft<=0){setComparison(null);return}
     timer=window.setTimeout(check,Math.ceil(Math.min(left,gameLeft)))
   }
   check()
   document.addEventListener('visibilitychange',check)
   window.addEventListener('focus',check)
   return ()=>{
     window.clearTimeout(timer)
     document.removeEventListener('visibilitychange',check)
     window.removeEventListener('focus',check)
   }
 },[last,lifetime])
 const [legs,read]=useState<number[][]>([])
 const [compare,setCompare]=useState(false)
 const [sending,send]=useState(false)
 const [busy,setBusy]=useState(false)
 const [history,remember]=useState<History>([])
 const request=useRef(0)
 const t=fa?strings.fa:strings.en
 const refresh=useCallback(async()=>{
   const current=++request.current
   setBusy(true)
   const reading={wall:Date.now(),monotonic:performance.now()}
   let timeout:number|undefined
   const limit=new Promise<never>((_,reject)=>{
     timeout=window.setTimeout(()=>reject(Error('status deadline')),4000)
   })
   let next:Status='unknown'
   let snapshot:number[][]=[]
   let game:Comparison|null=null
   let managed:Catalog|undefined
   try{
     const report=await Promise.race([invoke<Status|(Catalog & {status:Status})>('discovery'),limit])
     if(typeof report==='string')next=report
     else {managed=report;next=report.status}
     if(['dual','ready','single'].includes(next)){
       snapshot=(await Promise.race([invoke<number[][]|null>('metrics'),limit]).catch(()=>null))??[]
       if(next==='ready')game=await Promise.race([invoke<Comparison|null>('comparison'),limit]).catch(()=>null)
     }
   }catch{next='unknown'}finally{window.clearTimeout(timeout)}
   if(current!==request.current)return
   if(next!=='unknown')setCatalog(managed)
   if(next!=='unknown')allowStop(activeStates.includes(next))
   expire(remaining(reading)<=0)
   setStatus(next)
   read(snapshot)
   setComparison(game && game[1]>maxAge-remaining(reading) && game[1]<=10000 ? game : null)
   if(next!=='unknown')remember(records=>observe(records,next,snapshot,reading.wall))
   setLast(reading)
   setBusy(false)
 },[])
 useEffect(()=>{
   document.documentElement.lang=localStorage.language=fa?'fa':'en'
   document.documentElement.dir=fa?'rtl':'ltr'
   document.documentElement.dataset.theme=localStorage.theme=light?'light':'dark'
 },[fa,light])
 useEffect(()=>{void refresh()},[refresh])
 const initialized=last!==undefined
 useEffect(()=>{
   if(!initialized)return
   // Only the idempotent native title acknowledgement may be retried.
   // Never replay discovery, consent or a Boost command here.
   let cancelled=false
   let timer:number|undefined
   const signal=async(attempt:number)=>{
     if(cancelled)return
     try{await invoke("interface_ready")}
     catch{
       if(!cancelled&&attempt<3){
         timer=window.setTimeout(()=>void signal(attempt+1),250*(2**attempt))
       }
     }
   }
   void document.fonts.ready.then(()=>signal(0))
   return ()=>{cancelled=true;window.clearTimeout(timer)}
 },[initialized])
 useEffect(()=>{
   localStorage.auto=auto?'on':'off'
   if(!auto||busy||sending)return
   const tick=()=>{if(!document.hidden)void refresh()}
   const id=setInterval(tick,5000)
   document.addEventListener('visibilitychange',tick)
   return ()=>{clearInterval(id);document.removeEventListener('visibilitychange',tick)}
 },[auto,busy,sending,refresh])
 const stale=expired&&status!=='unknown'&&status!=='checking'
 const running=!stale&&!['offline','unknown','checking'].includes(status)
 const [error,failed]=useState(false)
 const engaged=activeStates.includes(status)
 const actionable=!stale&&status==='available'
 const matches=!catalog || (!!library.choice && library.choice===catalog.active)
 const notice=actionable&&!canStop&&!matches?selectionNotice(fa,library):null
 const [profile,setProfile]=useState(0)
 const profiles=fa
   ? ['خودکار · ۳۵٪','مصرف کم · ۰٪','کمترین تأخیر · ۵٪','بیشترین پایداری · ۳۵٪','رقابتی · ۲۵٪','متعادل · ۱۵٪']
   : ['Automatic · 35%','Low data · 0%','Lowest latency · 5%','Maximum stability · 35%','Competitive · 25%','Balanced · 15%']
 const refreshButton=<button className={canStop||actionable?'manual':'primary'} disabled={busy||sending} onClick={refresh}>
   <RefreshCw size={17}/>{t.refresh}
 </button>
 async function toggle(){
   if(!canStop&&(!matches || (catalog && (library.data?.expires??0)*1000<=Date.now())))return
   if(!canStop&&(!actionable||!last||remaining(last)<=0)){await refresh();return}
   request.current++
   setBusy(false);send(true);failed(false)
   try{
     const game=!canStop&&catalog?library.choice:null
     if(!await invoke<boolean>('boost',{enable:!canStop,profile:catalog?.booking?0:profile,compare:!catalog?.booking&&compare,game})){
       failed(true)
       if(game)library.refresh()
       await refresh()
       return
     }
     setCompare(false)
     if(!canStop)allowStop(true)
     await new Promise(resolve=>setTimeout(resolve,1300))
     await refresh()
   }catch{failed(true)}finally{send(false)}
 }
 return <main className="mx-auto max-w-[1300px] px-8 py-6">
   <header className="flex items-center justify-between">
    <div dir="ltr" className="brand flex items-center gap-3"><img width="40" height="40" src="/mark.svg" alt=""/>ROUTER<span>X</span></div>
    <div className="flex gap-2"><button onClick={()=>setFa(!fa)}><Languages size={17}/>{fa?'English':'فارسی'}</button>
    <button aria-label={t.theme} onClick={()=>setLight(!light)}>{light?<Moon size={18}/>:<Sun size={18}/>}</button></div>
   </header>
   <div className="flex items-center justify-between mb-4 mt-7">
     <h1 className="flex gap-3 items-center"><Activity size={21}/>{t.overview}</h1>
     <small>{t.build} <bdi>0.0.1-rc.1</bdi></small>
   </div>
   {catalog&&!canStop&&<GameLibrary fa={fa} catalog={catalog} library={library} disabled={sending}/>}
   <section className={engaged&&!stale?(legs.length?'hero connected mapped':'hero connected'):'hero'}>
     <Terrain/>
     {!stale&&legs.length>0&&<PathMap fa={fa} legs={legs}/>} 
     <div className="relative max-w-[59%]">
       <div className="eyebrow flex gap-2 items-center"><Gamepad2 size={21}/>{t.active}</div>
       <div aria-live="polite"><h2>{stale?(fa?'نیاز به بررسی دوباره':'Check status again'):(notice?.[0]??t[status])}</h2>
       <p>{stale?(fa?'از آخرین بررسی بیش از ۱۵ ثانیه گذشته است. برای دیدن وضعیت فعلی دوباره بررسی کنید.':'The last check is over 15 seconds old. Refresh to see the current route.'):(notice?.[1]??t.hints[status])}</p></div>
       {catalog?.booking&&!stale&&status!=='unknown'&&<BookingStatus catalog={catalog} fa={fa}/>}
       {actionable&&!canStop&&!catalog?.booking&&<label className="profile">
         {fa?'حالت چندمسیری و سقف ترافیک اضافی برای بازیابی بسته‌ها':'Multipath mode and maximum extra repair traffic'}
         <select value={profile} disabled={sending} onChange={event=>setProfile(Number(event.target.value))}>
           {profiles.map((label,id)=><option key={id} value={id}>{label}</option>)}
         </select>
       </label>}
       {actionable&&!canStop&&!catalog?.booking&&profile!==1&&<label className="flex items-center gap-2 text-sm">
        <input type="checkbox" checked={compare} disabled={sending} onChange={event=>setCompare(event.target.checked)}/>
        {fa?'مقایسه با اتصال مستقیم برای این بازی (در صورت پشتیبانی)':'Compare with direct for this game if supported'}
       </label>}
       <div className="routeActions">
         {(canStop||actionable)&&<button className="primary" disabled={sending||(!canStop&&(busy||!matches))} onClick={toggle}><Gamepad2 size={17}/>{sending?t.checking:canStop?t.disconnect:catalog?.booking?(fa?'رزرو و اتصال':'Book and boost'):t.start}</button>}
         {(!actionable&&!canStop||!auto||stale||status==='unknown')&&refreshButton}
       </div>
       {error&&<p role="alert">{t.denied}</p>}
     </div>
   </section>
   {!stale&&legs.length>0&&<section aria-label={fa?'اندازه‌گیری رله':'Relay measurements'} className="measure">
    {legs.map(([id,micros,delta,loss])=><div key={id} className="leg">
     <strong><i/>{fa?'مسیر':'Path'} {id===0?'A':'B'}</strong>
     {[[fa?'رفت‌وبرگشت رله':'Relay RTT',(micros/1000).toFixed(1)+' ms'],
       [fa?'تغییر تأخیر':'RTT change',delta<0?'—':(delta/1000).toFixed(1)+' ms'],
       [fa?'اتلاف بسته‌های QUIC':'QUIC loss',(loss/100).toFixed(2)+'%']].map(([label,number])=>
        <div key={label}><small>{label}</small><bdi dir="ltr">{number}</bdi></div>)}
    </div>)}
   </section>}
   {!stale&&status==='ready'&&gameTimes&&<section className="measure" aria-live="polite">
    <div className="leg">
     <strong>{fa?'پیشنهاد برای بازی بعدی':'Next match'} · {gameTimes[0]===0?(fa?'مستقیم':'Direct'):gameTimes[0]===1?(fa?'رله فعلی':'Current relay'):(fa?'رله دوم':'Alternate relay')}</strong>
     {(fa?['اتصال مستقیم','از طریق رله','رله دوم','پاسخ بازی']:['Direct game RTT','Routed game RTT','Alternate RTT','Session response']).map((label,i)=>
      i===2&&gameTimes[3]<0?null:<div key={label}><small>{label}</small><bdi dir="ltr">{gameTimes[i+1]<0?'—':(gameTimes[i+1]/1000).toFixed(1)+' ms'}</bdi></div>)}
    </div>
   </section>}
   <section className="readings grid grid-cols-3">
    <div><Radio/><p>{t.service}</p><strong>{running?t.online:!stale&&status==='offline'?t.offline:t.unconfirmed}</strong></div>
    <div><CircleDot/><p>{t.route}</p><strong>{stale?t.unconfirmed:engaged?t[status]:running?t.inactive:t.unconfirmed}</strong></div>
    <div><label className="flex justify-between gap-2 items-center"><span>{t.automatic}</span>
     <input type="checkbox" role="switch" checked={auto} onChange={()=>setAuto(!auto)}/></label>
     <strong>{auto?t.seconds:t.inactive}</strong></div>
   </section>
   <SessionReports uncertain={stale||status==='unknown'} history={history} fa={fa} clear={()=>remember([])}/>
   <footer className="flex items-center justify-between mt-5"><span className="flex gap-2 items-center"><ShieldCheck size={17}/>{t.privacy}</span>
   <span>{t.last} <bdi>{last?new Date(last.wall).toLocaleTimeString(fa?'fa-IR':'en-GB'):'—'}</bdi></span></footer>
 </main>
}
createRoot(document.getElementById('root')!).render(<App/>)
