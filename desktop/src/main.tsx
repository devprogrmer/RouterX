import {useEffect, useState, useCallback, memo} from 'react'
import {createRoot} from 'react-dom/client'
import {invoke} from '@tauri-apps/api/core'
import {Activity, Gamepad2, ShieldCheck, RefreshCw, Sun, Moon, Languages, Radio, CircleDot} from 'lucide-react'
import '@fontsource-variable/vazirmatn'
import '@fontsource-variable/space-grotesk'
import './theme.css'

const strings = {
 fa:{
   overview:'وضعیت بازی', active:'تشخیص بازی', service:'سرویس ویندوز', route:'مسیر بازی',
   detected:'بازی شناسایی شد', idle:'در انتظار اجرای بازی', offline:'سرویس در دسترس نیست', unknown:'وضعیت نامشخص', checking:'در حال بررسی',
   hints:{
     detected:'فایل اجرایی بازی با پروفایل امضاشده مطابقت دارد. شتاب‌دهی هنوز فعال نیست.',
     idle:'سرویس در حال اجراست. برای شناسایی، بازی دارای پروفایل معتبر را باز کنید.',
     offline:'نصب‌کنندهٔ این نسخه فقط برنامهٔ دسکتاپ را نصب می‌کند. برای تشخیص بازی، سرویس RouterX باید جداگانه نصب و اجرا شود.',
     unknown:'وضعیت سرویس خوانده نشد. مجوز دسترسی و نصب سرویس را بررسی کنید.',
     checking:'در حال خواندن وضعیت سرویس از ویندوز…'
   },
   refresh:'بررسی دوباره', last:'آخرین بررسی', online:'در حال اجرا', inactive:'غیرفعال', unconfirmed:'تأیید نشده',
   privacy:'تشخیص روی همین دستگاه انجام می‌شود.', theme:'تغییر پوسته', build:'نسخهٔ مهندسی',automatic:'بررسی خودکار', seconds:'هر ۵ ثانیه'
 },
 en:{
   overview:'Game status', active:'Game detection', service:'Windows service', route:'Game routing',
   detected:'Game detected', idle:'Waiting for a game', offline:'Service offline', unknown:'Status unavailable', checking:'Checking service',
   hints:{
     detected:'The running game matches a signed profile. Acceleration is still inactive.',
     idle:'The service is running. Launch a game with a valid signed profile to check detection.',
     offline:'This installer includes the desktop app only. Game detection requires the separate RouterX service to be installed and running.',
     unknown:'Could not read the service report. Check installation and access permissions.',
     checking:'Reading the Windows service status…'
   },
   refresh:'Check again', last:'Last check', online:'Running', inactive:'Inactive', unconfirmed:'Unconfirmed',
   privacy:'Game detection stays on this device.', theme:'Switch theme',build:'Engineering build',automatic:'Auto-refresh',seconds:'Every 5 seconds'
 }
}
type Status=keyof typeof strings.en.hints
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
 const [last,setLast]=useState<Date>()
 const [busy,setBusy]=useState(false)
 const t=fa?strings.fa:strings.en
 const refresh=useCallback(async()=>{
   setBusy(true)
   try{setStatus(await invoke<Exclude<Status,'checking'>>('discovery'))}
   catch{setStatus('unknown')}
   finally{setLast(new Date());setBusy(false)}
 },[])
 useEffect(()=>{
   document.documentElement.lang=localStorage.language=fa?'fa':'en'
   document.documentElement.dir=fa?'rtl':'ltr'
   document.documentElement.dataset.theme=localStorage.theme=light?'light':'dark'
 },[fa,light])
 useEffect(()=>{void refresh()},[refresh])
 useEffect(()=>{
   localStorage.auto=auto?'on':'off'
   if(!auto||busy)return
   const tick=()=>{if(!document.hidden)void refresh()}
   const id=setInterval(tick,5000)
   document.addEventListener('visibilitychange',tick)
   return ()=>{clearInterval(id);document.removeEventListener('visibilitychange',tick)}
 },[auto,busy,refresh])
 const running=status==='idle'||status==='detected'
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
   <section className="hero">
     <Terrain/>
     <div className="relative max-w-[59%]">
       <div className="eyebrow flex gap-2 items-center"><Gamepad2 size={21}/>{t.active}</div>
       <div aria-live="polite"><h2>{t[status]}</h2><p>{t.hints[status]}</p></div>
       <button className="primary" disabled={busy} onClick={refresh}><RefreshCw size={17}/>{t.refresh}</button>
     </div>
   </section>
   <section className="readings grid grid-cols-3">
    <div><Radio/><p>{t.service}</p><strong>{running?t.online:status==='offline'?t.offline:t.unconfirmed}</strong></div>
    <div><CircleDot/><p>{t.route}</p><strong>{t.inactive}</strong></div>
    <div><label className="flex justify-between gap-2 items-center"><span>{t.automatic}</span>
     <input type="checkbox" role="switch" checked={auto} onChange={()=>setAuto(!auto)}/></label>
     <strong>{auto?t.seconds:t.inactive}</strong></div>
   </section>
   <footer className="flex items-center justify-between mt-5"><span className="flex gap-2 items-center"><ShieldCheck size={17}/>{t.privacy}</span>
   <span>{t.last} <bdi>{last?.toLocaleTimeString(fa?'fa-IR':'en-GB')??'—'}</bdi></span></footer>
 </main>
}
createRoot(document.getElementById('root')!).render(<App/>)
