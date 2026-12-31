import Caption,{moveFrame,nativeFrame} from './Caption'
import {latency,packetLoss} from './measurements'
import Directory,{useShelf} from './Directory'
import PlayerAccount from './PlayerAccount'
import useBuildPolicy from './useBuildPolicy'
import {Plate,preferred,useDirectory} from './catalog'
import {CircleUserRound,Activity,Minimize2,Maximize2,History as HistoryIcon,Trash2,Star,Pin} from 'lucide-react'
import {useEffect, useState, useCallback, useRef} from 'react'
import {createRoot} from 'react-dom/client'
import {invoke} from '@tauri-apps/api/core'
import {X, ChevronRight, Gamepad2, ShieldCheck, RefreshCw, Sun, Moon} from 'lucide-react'
import '@fontsource-variable/vazirmatn'
import '@fontsource-variable/manrope'
import SessionReports, {observe, type History} from './SessionReports'
import PathMap from './PathMap'
import GameLibrary, {BookingStatus, useLibrary, type Catalog} from './GameLibrary'
import './theme.css'
import './frame.css'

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
type Comparison = [[number,number,number,number,number],number,number[]?]
function remaining(reading:Reading){
 return maxAge-Math.max(Date.now()-reading.wall,performance.now()-reading.monotonic)
}

function FrameMark(){return <svg width="35" height="35" viewBox="0 0 40 40" aria-hidden="true"><path fill="currentColor" d="M2 6h23L7 34H0l12-20H2zm28 0h9L29 21l9 13H27l-8-12z"/></svg>}

function Elapsed({start,fa}:{start:number;fa:boolean}){
 const [now,tick]=useState(Date.now)
 useEffect(()=>{
   let id:number|undefined
   function sync(){
     window.clearInterval(id)
     if(!document.hidden){tick(Date.now());id=window.setInterval(()=>tick(Date.now()),1000)}
   }
   sync();document.addEventListener('visibilitychange',sync)
   return ()=>{window.clearInterval(id);document.removeEventListener('visibilitychange',sync)}
 },[])
 const sec=Math.max(0,Math.floor((now-start)/1000))
 const time=[Math.floor(sec/3600),Math.floor(sec/60)%60,sec%60].map(n=>n.toLocaleString(fa?'fa':'en',{minimumIntegerDigits:2,useGrouping:false})).join(':')
 return <span className="elapsed">{fa?'زمان مشاهده':'Observed'} <bdi dir="ltr">{time}</bdi></span>
}

function preference(key:string,value?:string){
 try{
   if(value!==undefined)localStorage.setItem(key,value)
   return localStorage.getItem(key)
 }catch{return null}
}

function App(){
 const [fa,setFa]=useState(()=>preference('language')!=='en')
 const [compact,setCompact]=useState(false)
 const [textOnly,setTextOnly]=useState(()=>preference('frameText')==='on')
 const [reduce,setReduce]=useState(()=>preference('frameMotion')==='reduce')
 const data=useDirectory(fa,textOnly)
 const shelf=useShelf()
 const [light,setLight]=useState(()=>preference('theme')==='light')
 const [auto,setAuto]=useState(()=>preference('auto')!=='off')
 const [status,setStatus]=useState<Status>('checking')
 const [catalog,setCatalog]=useState<Catalog>()
 const library=useLibrary(catalog?.stamp)
 const [last,setLast]=useState<Reading>()
 const [comparison,setComparison]=useState<Comparison|null>(null)
 const gameTimes=comparison?.[0]
 const quality=comparison?.[2]
 // Older services publish the signed decision without a quality companion.
 const complete=(i:number)=>!!gameTimes && gameTimes[i+1]>0 && gameTimes[i+1]<=250000 &&
   (!quality || (quality[2*i]>=0 && quality[2*i]<=250000 && quality[2*i+1]===0))
 const comparable=gameTimes&&complete(0)&&gameTimes[4]>0&&gameTimes[4]<=250000&&
   (gameTimes[0]===0?complete(1)||complete(2):[1,2].includes(gameTimes[0])&&complete(gameTimes[0]))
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
 const policy=useBuildPolicy(library.choice)
 const {profile,setProfile,compare,setCompare}=policy
 const [pending,commandPending]=useState<'start'|'stop'|null>(null)
 const sending=pending!==null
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
   document.documentElement.lang=fa?'fa':'en'
   preference('language',document.documentElement.lang)
   document.documentElement.dir=fa?'rtl':'ltr'
   document.documentElement.dataset.theme=light?'light':'dark'
   preference('theme',document.documentElement.dataset.theme)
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
   preference('auto',auto?'on':'off')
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
 const [manual,setManual]=useState<{epoch:string;slot:number;game:string}|null>(null)
 const offerMenu=catalog?.offers
 const eligible=offerMenu?.[1].filter(row=>row[3]*1000>Date.now())??[]
 const current=manual&&manual.epoch===offerMenu?.[0]&&manual.game===library.choice&&eligible.some(r=>r[0]===manual.slot)
 const changed=!!manual&&!current
 const regionReady=!changed&&(!catalog?.regional||!!eligible.length)
 const matches=!catalog || (!!library.choice && library.choice===catalog.active)
 const notice=actionable&&!canStop&&!matches?selectionNotice(fa,library):null
 const profiles=fa
   ? ['خودکار · ۳۵٪','مصرف کم · ۰٪','کمترین تأخیر · ۵٪','بیشترین پایداری · ۳۵٪','رقابتی · ۲۵٪','متعادل · ۱۵٪']
   : ['Automatic · 35%','Low data · 0%','Lowest latency · 5%','Maximum stability · 35%','Competitive · 25%','Balanced · 15%']
 const refreshButton=<button className={canStop||actionable?'manual':'primary'} disabled={busy||sending} onClick={refresh}>
   <RefreshCw size={17}/>{t.refresh}
 </button>
 async function toggle(){
   if(!canStop&&(!regionReady || !matches || (catalog && (library.data?.expires??0)*1000<=Date.now())))return
   if(!canStop&&(!actionable||!last||remaining(last)<=0)){await refresh();return}
   request.current++
   setBusy(false);commandPending(canStop?'stop':'start');failed(false)
   try{
     const game=!canStop&&catalog?library.choice:null
     if(!await invoke<boolean>('boost',{enable:!canStop,profile:catalog?.booking?0:profile,compare:!catalog?.booking&&profile!==1&&compare,game,
       ...(!canStop&&offerMenu?{epoch:offerMenu[0],slot:manual?.slot??null}:{})})){
       failed(true)
       if(game)library.refresh()
       await refresh()
       return
     }
     setCompare(false)
     if(!canStop)allowStop(true)
     await new Promise(resolve=>setTimeout(resolve,1300))
     await refresh()
   }catch{failed(true)}finally{commandPending(null)}
 }
 const [view,setView]=useState<'home'|'library'>('home')
 const [sheet,setSheet]=useState<'menu'|'network'|'settings'|'multipath'|'guide'|'sessions'|'account'|'recovery'>('menu')
 const dialog=useRef<HTMLDialogElement>(null)
 const [identity,showIdentity]=useState(false)
 const [support,showSupport]=useState(false)
 const [submitting,lockIdentity]=useState(false)
 const [introduced,introduce]=useState(()=>preference('frameGuide')==='done')
 const selected=library.data?.games.find(g=>g.id===library.choice)
 const text=(en:string,ir:string)=>fa?ir:en
 const title=stale?text('Check status again','نیاز به بررسی دوباره'):(notice?.[0]??t[status])
 const hint=stale?text('The last check is over 15 seconds old. Refresh to see the current route.','از آخرین بررسی بیش از ۱۵ ثانیه گذشته است. برای دیدن وضعیت فعلی دوباره بررسی کنید.'):(notice?.[1]??t.hints[status])
 const [backStack,stack]=useState<(typeof sheet)[]>([])
 const open=(next:typeof sheet)=>{
   stack(dialog.current?.open?[...backStack,sheet].slice(-8):[])
   showSupport(false)
   setSheet(next)
   if(!dialog.current?.open)dialog.current?.showModal()
   requestAnimationFrame(()=>dialog.current?.querySelector<HTMLElement>('#sheetTitle')?.focus())
   dialog.current?.scrollTo(0,0)
 }
 const navigate=(next:typeof view)=>{
   setView(next)
   window.scrollTo(0,0)
 }
 useEffect(()=>{
   function shortcut(e:KeyboardEvent){
     if(!document.querySelector('dialog[open]')&&e.ctrlKey&&e.code==='KeyK'){
       e.preventDefault()
       setView('library')
       window.requestAnimationFrame(()=>(document.querySelector<HTMLElement>('.gameLibrary input,.directory input[type=search]')??document.querySelector<HTMLElement>('.libraryTitle'))?.focus())
     }
   }
   window.addEventListener('keydown',shortcut)
   return ()=>window.removeEventListener('keydown',shortcut)
 },[])
 const leaveSheet=(next:typeof view)=>{
   dialog.current?.close()
   navigate(next)
 }
 const libraryName=text('Library','کتابخانه')
 const multi=text('Multipath','چندمسیری')
 const network=text('Network','شبکه')
 const guide=text('Getting started','شروع کار')
 const menu=text('Menu','منو')
 const account=text('Account','حساب کاربری')
 const recovery=text('Connection help','راهنمای اتصال')
 const sessions=text('Sessions','نشست‌ها')
 const selectedTitles=shelf.prefs.selected.flatMap(id=>data.byId.get(id)??[])
 const recent=shelf.prefs.recent.flatMap(id=>data.byId.get(id)??[]).slice(0,3)
 const openShelf=(scope:string)=>{
   shelf.update({scope,category:'',query:''})
   navigate('library')
 }
 const signed=canStop?library.data?.games.find(g=>g.id===catalog?.active):selected
 // A private display choice must never imply that the service granted that title.
 const browsing=!canStop&&!signed&&!actionable&&!engaged
 const focus=signed?data.byId.get(signed.game):browsing?selectedTitles[0]:undefined
 const media=data.images(focus)
 const scene=preferred(media,['background','screen-01','screen-02','screen-03','cover','portrait','preview'])
 const logo=preferred(media,['logo','icon'])
 const live=!stale&&['ready','dual','single'].includes(status)
 const count=(n:number)=>n.toLocaleString(fa?'fa':'en')
 const previous=history[0]?.points.at(-2)
 const loss=live&&legs.some(row=>row[3]>0)
 const resumed=live&&legs.length>0&&previous&&(!previous.paths.length||
   (previous.paths.some(row=>row[3]>0)&&legs.every(row=>row[3]===0)))
 const warning=loss?text('QUIC loss observed on the relay path. This does not identify the cause.','در مسیر رله افت بسته‌های QUIC دیده شد. علت آن مشخص نیست.'):
   live&&!legs.length?text('No relay reading. Check again before changing paths.','آمار رله در دسترس نیست. پیش از تغییر مسیر، دوباره بررسی کنید.'):
   resumed?text('Fresh relay readings received.','آمار تازهٔ رله دریافت شد.'):null
 const activeCount=stale||status==='unknown'||status==='checking'||status==='offline'?'—':count(live?1:0)
 const activeLabel=text('Active routes','مسیرهای فعال')+' '+activeCount
 const selectionLabel=text('Library selection','انتخاب‌های کتابخانه')+' '+count(selectedTitles.length)
 const elapsed=live&&history[0]?.ended===undefined&&history[0]?<Elapsed start={history[0].started} fa={fa}/>:null
 const browse=(embedded=false)=><Directory fa={fa} data={data} shelf={shelf} home={browsing?()=>navigate('home'):undefined} active={live}
   embedded={embedded} sessions={()=>open('sessions')}/>
 const controls=<div className="routeActions">
   {(canStop||actionable)&&<button className="primary" disabled={sending||(!canStop&&(busy||!matches||!regionReady))} onClick={toggle}>{sending?t.checking:canStop?t.disconnect:catalog?.booking?text('Book and boost','رزرو و اتصال'):t.start}</button>}
   {(!actionable&&!canStop||!auto||stale||status==='unknown')&&refreshButton}
 </div>
 const modes=actionable&&!canStop&&!catalog?.booking?<div className="modes">
   <label className="profile">
     <span>{text('Multipath mode and maximum extra repair traffic','حالت چندمسیری و سقف ترافیک اضافی برای بازیابی بسته‌ها')}</span>
     <select value={profile} disabled={sending} onChange={event=>setProfile(Number(event.target.value))}>
       {profiles.map((label,id)=><option key={id} value={id}>{label}</option>)}
     </select>
   </label>
   {profile!==1&&<label className="flex items-center gap-2 text-sm">
    <input type="checkbox" checked={compare} disabled={sending} onChange={event=>setCompare(event.target.checked)}/>
    {text('Compare with direct for this game if supported','مقایسه با اتصال مستقیم برای این بازی (در صورت پشتیبانی)')}
   </label>}
   {profile!==1&&compare&&<small>{text('Supported games see your direct address. Three eligible lobby replies start one comparison.','سرور بازی نشانی مستقیم شما را می‌بیند. مقایسه پس از سه پاسخ معتبر در لابی بازی آغاز می‌شود.')}</small>}
 </div>:null
 const service=running?t.online:!stale&&status==='offline'?t.offline:t.unconfirmed
 const route=stale?t.unconfirmed:engaged?t[status]:running?t.inactive:t.unconfirmed
 const phase=pending??(stale?'stale':error?'failed':status)
 const commandLabel=pending==='stop'?text('Disconnect requested','درخواست قطع اتصال ثبت شد'):
   pending==='start'?text('Connection requested','درخواست اتصال ثبت شد'):null
 useEffect(()=>{
   const sync=()=>document.documentElement.toggleAttribute('data-hidden',document.hidden)
   sync()
   document.addEventListener('visibilitychange',sync)
   return ()=>document.removeEventListener('visibilitychange',sync)
 },[])
 const gameName=signed?<bdi dir="ltr">{signed.game} · {signed.version}</bdi>:null
 const home=view==='home'
 const command=useRef<HTMLElement>(null)
 const caption=useRef<HTMLElement>(null)
 useEffect(()=>{
   const root=document.documentElement
   let timer=0
   function reveal(){
     if(!root.hasAttribute('data-scrolling'))root.setAttribute('data-scrolling','')
     window.clearTimeout(timer)
     timer=window.setTimeout(()=>root.removeAttribute('data-scrolling'),1050)
   }
   document.addEventListener('scroll',reveal,true)
   document.addEventListener('pointermove',reveal,{passive:true})
   return ()=>{
     document.removeEventListener('scroll',reveal,true)
     document.removeEventListener('pointermove',reveal)
     window.clearTimeout(timer)
     root.removeAttribute('data-scrolling')
   }
 },[])
 // Keep consent visible when a build is chosen below the scene. When zoom
 // or wrapping would cover the shelf, leave the controls in document flow.
 useEffect(()=>{
   const bar=command.current
   const mast=caption.current
   if(!mast)return
   function measure(){
     if(!mast)return
     const top=nativeFrame?mast.offsetHeight:0
     const height=bar?.offsetHeight??0
     const fits=!!(home&&(selected||canStop))&&height<=(window.innerHeight-top)*.4&&window.innerWidth>=700
     bar?.toggleAttribute('data-follow',fits)
     document.documentElement.style.setProperty('--caption-height',top+'px')
     document.documentElement.style.scrollPaddingTop=(top+(fits?height+12:0))+'px'
   }
   const observer=new ResizeObserver(measure)
   if(bar)observer.observe(bar)
   observer.observe(mast)
   window.addEventListener('resize',measure)
   measure()
   return ()=>{
     observer.disconnect()
     window.removeEventListener('resize',measure)
     bar?.removeAttribute('data-follow')
     document.documentElement.style.scrollPaddingTop=''
   }
 },[home,selected,canStop])
 return <main className={'frame '+view} data-motion={reduce?'reduce':'system'} data-text={textOnly}>
   <header ref={caption} className="mast" data-native={nativeFrame} onMouseDown={moveFrame}>
     <button className="brand" dir="ltr" onClick={()=>navigate('home')}>
       <FrameMark/>RouterX
     </button>
     <nav aria-label={text('Main','اصلی')}>
       <button aria-current={home?'page':undefined} onClick={()=>navigate('home')}>{text('Home','خانه')}</button>
       <button aria-current={view==='library'?'page':undefined} aria-keyshortcuts="Control+K" onClick={()=>navigate('library')}>{libraryName}</button>
       <button onClick={()=>open('multipath')}>{multi}</button>
       <button onClick={()=>open('network')}>{network}</button>
       <button onClick={()=>open('menu')}>{menu}</button>
     </nav>
     <div className="tools">{!home&&<bdi className="platform">Windows</bdi>}
       <button onClick={()=>setFa(!fa)}>{fa?'English':'فارسی'}</button>
       <button aria-label={t.theme} onClick={()=>setLight(!light)}>{light?<Moon size={18}/>:<Sun size={18}/>}</button>
     </div>
     {nativeFrame&&<Caption fa={fa}/>}
   </header>
   {home&&<section data-compact={compact} className={'scene'+(legs.length&&!stale&&!compact?' withMap':'')+(engaged?' inPlay':'')} aria-label={t.overview}>
     <Plate art={compact?undefined:scene} className={'backdrop '+(scene&&['portrait','cover','preview'].includes(scene.slot)?'contained':'')}/>
     <div className="sceneTop"><button onClick={()=>open('account')}><CircleUserRound size={18}/>{account}</button>
       <button className="sessions" aria-label={[sessions,activeLabel,selectionLabel].join(' · ')} onClick={()=>open('sessions')}>
         <Activity size={18}/>{sessions} · <bdi>{activeCount}</bdi><Gamepad2 size={17}/><bdi>{count(selectedTitles.length)}</bdi>
       </button>
       <button aria-pressed={compact} aria-label={text('Compact view','نمای فشرده')} title={text('Compact view','نمای فشرده')} onClick={()=>setCompact(!compact)}>
         {compact?<Maximize2 size={18}/>:<Minimize2 size={18}/>}
       </button>
       <button onClick={()=>open('guide')}>{introduced?text('Help','راهنما'):guide}</button>
     </div>
     <div className="story">
       <div className={'signal '+(live?'live':'')}><i/>{focus&&browsing?text('Library preview','پیش‌نمایش کتابخانه'):t.active}{elapsed}</div>
       {focus&&<div className={'identity '+(focus.id==='cs2'?'backed':'')}>
         <Plate art={compact?undefined:logo}/><strong className="titlePlate"><bdi>{signed?signed.game:focus.name}</bdi></strong>
       </div>}
       {gameName&&<strong className={focus?'version':'titlePlate'}>{gameName}</strong>}
       <div aria-live="polite" aria-atomic="true" data-phase={phase} className="routePhase">
         <h2>{commandLabel??title}</h2>
         <p>{pending?text('Waiting for the service to confirm the change.','در انتظار تأیید تغییر از سوی سرویس هستیم.'):hint}</p>
         <span key={phase} aria-hidden="true" className="phaseTrace"><i/><i/><i/></span>
       </div>
       <div className="sceneActions">
         <button className="glass" onClick={()=>navigate('library')}><Gamepad2 size={19}/>{libraryName}</button>
         {focus&&<button className="glass" aria-pressed={shelf.prefs.favorites.includes(focus.id)}
           aria-label={text('Favorite','علاقه‌مندی')} onClick={()=>shelf.mark('favorites',focus.id)}><Star size={18}/></button>}
         {browsing&&selectedTitles.length>1&&<button className="glass" onClick={()=>open('sessions')}>
           {selectedTitles.length.toLocaleString(fa?'fa':'en')} {text('selected','انتخاب‌شده')}</button>}
       </div>
     </div>
     {!compact&&!stale&&legs.length>0&&<PathMap fa={fa} legs={legs}/>}
   </section>}
   {catalog?.booking&&!stale&&status!=='unknown'&&<div className="booking"><BookingStatus catalog={catalog} fa={fa}/></div>}
   {!canStop&&actionable&&matches&&(catalog?.regional||changed)&&
     <fieldset disabled={sending||busy} style={{display:'flex',flexWrap:'wrap',gap:8,border:0,marginBlock:8}}>
       <legend>{text('Region and server','منطقه و سرور')}</legend>
       {eligible.length>0&&!changed&&<small style={{flexBasis:'100%'}}>{text('Suggested region','منطقهٔ پیشنهادی')} · <bdi dir="ltr">{eligible[0][1]}</bdi>
         {text(' · first available in the signed list. Latency unmeasured.',' · نخستین گزینهٔ موجود در فهرست امضاشده. تأخیر اندازه‌گیری نشده است.')}</small>}
       {changed&&<span role="alert">{text('Server list changed. Choose again.','فهرست سرورها تغییر کرد. دوباره انتخاب کنید.')}</span>}
       <button className={manual?'manual':'primary'} aria-pressed={!manual} onClick={()=>setManual(null)}>
         {text('Automatic','خودکار')}</button>
       {eligible.map(([slot,region,server])=>
         <button key={slot} aria-label={region+' '+server} className={current&&manual?.slot===slot?'primary':'manual'}
           aria-pressed={!!current&&manual?.slot===slot}
           onClick={()=>offerMenu&&library.choice&&setManual({epoch:offerMenu[0],slot,game:library.choice})}>
           <bdi dir="ltr">{region} · {server}</bdi></button>)}
       {catalog?.regional&&!eligible.length&&<span role="status">{text('No current server offers. Refresh to retry.','سروری در دسترس نیست. فهرست را به‌روز کنید.')}</span>}
     </fieldset>}
   {error&&<p className="failure" role="alert">{t.denied}</p>}
   {view==='library'&&catalog&&!canStop?<section className="command selectionBar" aria-label={t.route}>
     <button onClick={()=>navigate('home')}>{text('Home','خانه')}</button>
     <div aria-live="polite"><strong>{gameName??title}</strong>
       {gameName&&<small>{title} · <bdi dir="ltr">{selected?.regions}</bdi></small>}
     </div>
     <button onClick={()=>open('multipath')}>{modes?profiles[profile]:multi}</button>
     {controls}
   </section>:home?<section ref={command} className="command" aria-label={t.route}>
     <div><small>{selected&&!canStop?text('Supported regions','مناطق پشتیبانی‌شده'):t.service}</small>
       <strong>{selected&&!canStop?<bdi dir="ltr">{selected.regions.split(',').join(', ')}</bdi>:service}</strong></div>
     <div><small>{t.route}</small><strong>{route}</strong></div>
     {modes||<div className="auto"><label>{t.automatic}<input type="checkbox" role="switch" checked={auto} onChange={()=>setAuto(!auto)}/></label>
       <strong>{auto?t.seconds:t.inactive}</strong></div>}
     {controls}
   </section>:null}
   {home&&!catalog&&browsing&&<div className="recents">
     {recent.length>0&&<small>{text('Recent','اخیر')}</small>}
     {recent.map(r=><button key={r.id} onClick={()=>{
       shelf.update({selected:[r.id,...shelf.prefs.selected.filter(k=>k!==r.id)],recent:[r.id,...shelf.prefs.recent.filter(k=>k!==r.id)]})
     }}>
       <Plate art={preferred(data.images(r),['icon','portrait','cover'])}/><bdi>{r.name}</bdi>
     </button>)}
     <button onClick={()=>openShelf('favorites')}><Star size={18}/>{text('Favorites','علاقه‌مندی‌ها')}</button>
     <button onClick={()=>openShelf('pinned')}><Pin size={18}/>{text('Pinned','سنجاق‌شده‌ها')}</button>
   </div>}
   {home&&modes&&<div className="auto strip"><label>{t.automatic}<input type="checkbox" role="switch" checked={auto} onChange={()=>setAuto(!auto)}/></label>
     <span>{auto?t.seconds:t.inactive}</span></div>}
   <div className="shelf">{catalog&&!canStop?<GameLibrary full={!home} fa={fa} catalog={catalog} library={library} disabled={sending} directory={data}/>:!home&&browse()}
     {!home&&catalog&&!canStop&&<details className="moreTitles">
       <summary>{text('Browse Windows titles','مرور عنوان‌های ویندوز')}</summary>
       {browse(true)}
     </details>}
   </div>

   {home&&warning&&<p role="status" className="failure">{warning}</p>}
   {home&&!stale&&legs.length>0&&<section aria-label={fa?'اندازه‌گیری رله':'Relay measurements'} className="measure">
    {legs.map(([id,micros,delta,loss])=><div key={id} className="leg">
     <strong><i/>{fa?'مسیر':'Path'} {id===0?'A':'B'}</strong>
     {[[fa?'رفت‌وبرگشت رله':'Relay RTT',latency(fa,micros)],
       [fa?'تغییر تأخیر':'RTT change',delta<0?'—':latency(fa,delta)],
       [fa?'اتلاف بسته‌های QUIC':'QUIC loss',packetLoss(fa,loss)]].map(([label,number])=>
        <div key={label}><small>{label}</small><bdi dir="ltr">{number}</bdi></div>)}
    </div>)}
   </section>}
   {!stale&&status==='ready'&&gameTimes&&<section className="measure">
    <div className="leg">
     <strong aria-live="polite" aria-atomic="true">{fa?'پیشنهاد برای بازی بعدی':'Next match'} · {!comparable?text('Insufficient evidence','دادهٔ ناکافی'):gameTimes[0]===0?(fa?'مستقیم':'Direct'):gameTimes[0]===1?(fa?'رله فعلی':'Current relay'):(fa?'رله دوم':'Alternate relay')}</strong>
     {(fa?['اتصال مستقیم','از طریق رله','رله دوم','پاسخ بازی']:['Direct game RTT','Routed game RTT','Alternate RTT','Session response']).map((label,i)=>
      i===2&&gameTimes[3]<0?null:<div key={label}><small>{label}</small><bdi dir="ltr">{gameTimes[i+1]<0?'—':latency(fa,gameTimes[i+1])}</bdi></div>)}
    </div>
   </section>}
   <SessionReports uncertain={stale||status==='unknown'} history={history} fa={fa} clear={()=>remember([])}/>
   {home&&<footer className="strip">
     <span><ShieldCheck size={17}/>{t.privacy}</span>
     {<span>{t.last} <bdi>{last?new Date(last.wall).toLocaleTimeString(fa?'fa-IR':'en-GB'):'—'}</bdi></span>}
   </footer>}
   <dialog ref={dialog} onClose={()=>showIdentity(false)} onCancel={event=>{if(submitting)event.preventDefault()}} aria-labelledby="sheetTitle" className={sheet==='multipath'?'wideSheet':sheet==='sessions'?'sessionSheet':''}>
     <div className="sheetHead">
       <button disabled={submitting} onClick={()=>{
         if(identity){showIdentity(false);dialog.current?.querySelector<HTMLElement>('#sheetTitle')?.focus();return}
         const prev=backStack.at(-1)
         if(!prev){dialog.current?.close();return}
         stack(backStack.slice(0,-1));setSheet(prev);dialog.current?.scrollTo(0,0)
         requestAnimationFrame(()=>dialog.current?.querySelector<HTMLElement>('#sheetTitle')?.focus())
       }}>{text('Back','بازگشت')}</button>
       <small><bdi>RouterX</bdi> · Windows</small>
       <button disabled={submitting} aria-label={text('Close','بستن')} onClick={()=>dialog.current?.close()}><X size={20}/></button>
     </div>
     <h3 id="sheetTitle" tabIndex={-1}>{sheet==='sessions'?sessions:sheet==='account'?account:sheet==='recovery'?recovery:sheet==='menu'?menu:sheet==='network'?network:sheet==='guide'?guide:sheet==='settings'?text('Settings','تنظیمات'):multi}</h3>
     {sheet==='sessions'?<>
       <section className="observed">
         <strong>{title}</strong>{elapsed}<div className="activeCount">{activeLabel}</div>
         {gameName&&<div>{gameName}</div>}
         <p>{hint}</p>
         {canStop&&<div className="sessionStop">{controls}</div>}
         {error&&<p role="alert">{t.denied}</p>}
       </section>
       <button onClick={()=>open('network')}>{network}<ChevronRight/></button>
       {!!history.length&&<button onClick={()=>{
         dialog.current?.close()
         const trigger=document.querySelector<HTMLButtonElement>('.reportButton')
         if(trigger?.getAttribute('aria-expanded')==='true')document.getElementById('reportTitle')?.focus()
         else trigger?.click()
       }}><HistoryIcon size={18}/>{text('View reports','مشاهدهٔ گزارش‌ها')}<ChevronRight/></button>}
       <h4>{text('Library selection','انتخاب‌های کتابخانه')} · {selectedTitles.length.toLocaleString(fa?'fa':'en')}</h4>
       <p>{text('Saved here for browsing. Only an approved game build can connect.','این انتخاب‌ها برای مرور ذخیره شده‌اند. فقط نسخهٔ تأییدشدهٔ بازی می‌تواند متصل شود.')}</p>
       {selectedTitles.map(r=><div key={r.id} className="sessionRow">
         <span><Plate art={preferred(data.images(r),['icon','logo','portrait'])}/><bdi>{[...r.name][0]}</bdi></span>
         <button disabled={!browsing} onClick={()=>{
           shelf.update({selected:[r.id,...shelf.prefs.selected.filter(k=>k!==r.id)]})
           leaveSheet('home')
         }}><bdi>{r.name}</bdi></button>
         <button aria-label={text('Remove ','حذف ')+r.name} onClick={()=>shelf.mark('selected',r.id)}><Trash2 size={18}/></button>
       </div>)}
       <button onClick={()=>leaveSheet('library')}>{libraryName}<ChevronRight/></button>
     </>:sheet==='account'&&identity?<PlayerAccount fa={fa} lock={lockIdentity} support={support}/>:sheet==='account'?<>
       <button onClick={()=>showIdentity(true)}>{text('Sign in or manage account','ورود و مدیریت حساب')}<ChevronRight/></button>
       <h4>{text('Subscription and access','اشتراک و دسترسی')}</h4>
       {catalog?.booking&&!stale&&status!=='unknown'?<BookingStatus catalog={catalog} fa={fa}/>:
         <p>{text('No current reservation information.','اطلاعات رزرو در دسترس نیست.')}</p>}
       <button onClick={()=>open('sessions')}>{sessions}<ChevronRight/></button>
       <button onClick={()=>open('recovery')}>{recovery}<ChevronRight/></button>
     </>:sheet==='recovery'?<>
       <h4 aria-live="polite">{title}</h4>
       <p>{hint}</p>
       <ol>
         <li>{text('Check that RouterX Game Network is running in Windows Services.','در بخش سرویس‌های ویندوز بررسی کنید که RouterX Game Network در حال اجرا باشد.')}</li>
         <li>{text('Refresh installed games and select the exact version you launched.','فهرست بازی‌های نصب‌شده را به‌روز کنید و همان نسخه‌ای را که اجرا کرده‌اید انتخاب کنید.')}</li>
         <li>{text('If access expired, check your subscription and available seats. A status check never starts a session.','اگر دسترسی منقضی شده، اشتراک و ظرفیت اتصال را بررسی کنید. بررسی وضعیت، اتصال را آغاز نمی‌کند.')}</li>
       </ol>
       {canStop?controls:refreshButton}
       <button onClick={()=>leaveSheet('library')}>{libraryName}<ChevronRight/></button>
     </>:sheet==='guide'?<>
       <div className="brand" dir="ltr"><FrameMark/>RouterX</div>
       <h4>{text('Choose your game','بازی خود را انتخاب کنید')}</h4>
       <p>{text('Select an approved build in Library, then launch that version. Check its route and traffic policy before connecting. Disconnect ends the session.','در کتابخانه، نسخهٔ تأییدشدهٔ بازی را انتخاب و همان نسخه را اجرا کنید. پیش از اتصال، مسیر و سیاست ترافیک را بررسی کنید. با قطع اتصال، نشست پایان می‌یابد.')}</p>
       <button className="primary" onClick={()=>{preference('frameGuide','done');introduce(true);leaveSheet('library')}}>{libraryName}</button>
       <button onClick={()=>open('recovery')}>{recovery}<ChevronRight/></button>
       <p>{t.privacy}</p>
     </>:sheet==='menu'?<>
       <button onClick={()=>open('account')}>{account}<ChevronRight/></button>
       <button onClick={()=>open('sessions')}>{sessions}<ChevronRight/></button>
       <button onClick={()=>open('recovery')}>{recovery}<ChevronRight/></button>
       <button onClick={()=>leaveSheet('library')}>{libraryName}<ChevronRight/></button>
       <button onClick={()=>open('network')}>{network}<ChevronRight/></button>
       <button onClick={()=>open('settings')}>{text('Settings','تنظیمات')}<ChevronRight/></button>
       <button onClick={()=>open('guide')}>{guide}<ChevronRight/></button>
       <p>{t.build} <bdi>0.0.1-rc.1</bdi></p>
     </>:sheet==='network'?<>
       <h4 aria-live="polite">{title}</h4>
       <p>{hint}</p>
       <button className="primary" disabled={busy||sending} onClick={refresh}><RefreshCw size={17}/>{busy?t.checking:t.refresh}</button>
       <dl className="checks">
         <div><dt>{t.service}</dt><dd>{service}</dd></div>
         <div><dt>{t.route}</dt><dd>{route}</dd></div>
         <div><dt>{t.last}</dt><dd><bdi>{last?new Date(last.wall).toLocaleTimeString(fa?'fa-IR':'en-GB'):'—'}</bdi></dd></div>
       </dl>
       {warning&&<p role="status">{warning}</p>}
       {loss&&<p>{text('Possible congestion or a changing access link. Refresh before reconnecting.','شلوغی شبکه یا تغییر اتصال ممکن است باعث افت بسته شود. پیش از اتصال دوباره، وضعیت را تازه کنید.')}</p>}
       {!gameTimes&&<p>{text('No fresh direct comparison. Opt in before connecting. Supported games need three eligible lobby replies.','مقایسهٔ تازه‌ای با اتصال مستقیم ندارید. پیش از اتصال، مقایسه را فعال کنید. در بازی‌های پشتیبانی‌شده، سه پاسخ معتبر در لابی لازم است.')}</p>}
       {!stale&&legs.length>0&&<div className="networkMap"><PathMap fa={fa} legs={legs}/></div>}
       {live&&legs.length>0&&<dl className="checks">{legs.map(([id,,delta,loss])=>
         <div key={id}><dt>{text('Path','مسیر')} <bdi>{id===0?'A':'B'}</bdi></dt><dd>
           {text('RTT change','تغییر تأخیر')} <bdi dir="ltr">{delta<0?'—':latency(fa,delta)}</bdi>
           <br/>{text('QUIC loss','اتلاف بسته‌های QUIC')} <bdi dir="ltr">{packetLoss(fa,loss)}</bdi>
         </dd></div>)}</dl>}
       {gameTimes&&!stale&&status==='ready'&&<>
       <p>{text('Signed game echo · under 10 seconds old','پژواک بازی با مجوز امضاشده · کمتر از ۱۰ ثانیه پیش')}</p>
       <p role="status">{!comparable?text('Incomplete comparison. No route recommendation.','مقایسه کامل نیست. مسیری پیشنهاد نمی‌شود.'):
        gameTimes[0]===0?text('Direct · no consistent relay advantage in eight probes.','مستقیم · در هشت آزمون، برتری پایدار رله تأیید نشد.'):
        text('Relay advantage in at least seven of eight probes.','رله در دست‌کم هفت آزمون از هشت آزمون بهتر بود.')}</p>
       <p>{comparable?text('Limited confidence · one set of eight probes.','اطمینان محدود است. مقایسه بر پایهٔ هشت آزمون انجام شد.'):text('Confidence unavailable.','اطمینان نامشخص است.')}</p>
       <dl className="checks">{[text('Direct game RTT','پینگ مستقیم بازی'),text('Routed game RTT','پینگ بازی از مسیر رله'),text('Alternate RTT','پینگ مسیر جایگزین')].map((label,i)=>
         <div key={i}><dt>{label}</dt><dd><bdi dir="ltr">{gameTimes[i+1]<0?'—':latency(fa,gameTimes[i+1])}</bdi>
           {quality&&quality[i*2+1]>=0&&<><br/>{text('Jitter','نوسان')} <bdi dir="ltr">{quality[i*2]<0?'—':latency(fa,quality[i*2])}</bdi>
           <br/>{text('Missed echoes','پژواک بی‌پاسخ')} <bdi dir="ltr">{count(quality[i*2+1])} / {count(8)}</bdi></>}
         </dd></div>)}</dl></>}
       <button onClick={()=>{open('account');showIdentity(true);showSupport(true)}}>{text('Contact support','تماس با پشتیبانی')}<ChevronRight/></button>
       <button onClick={()=>{open('account');showIdentity(true)}}>{text('Game usage','مصرف بازی‌ها')}<ChevronRight/></button>
       <button onClick={()=>open('multipath')}>{multi}<ChevronRight/></button>
       <button onClick={()=>open('recovery')}>{recovery}<ChevronRight/></button>
     </>:sheet==='settings'?<>
       <button onClick={()=>setFa(!fa)}>{text('Language','زبان')}<bdi>{fa?'فارسی':'English'}</bdi></button>
       <button onClick={()=>setLight(!light)}>{t.theme}<span>{light?text('Light','روشن'):text('Dark','تیره')}</span></button>
       <button role="switch" aria-checked={reduce} aria-label={text('Reduce motion','کاهش حرکت')}
         onClick={()=>{preference('frameMotion',reduce?'system':'reduce');setReduce(!reduce)}}>
         {text('Reduce motion','کاهش حرکت')}<span>{reduce?text('On','روشن'):text('Use system setting','طبق تنظیمات سیستم')}</span>
       </button>
       <button role="switch" aria-checked={textOnly} aria-label={text('Text only','فقط متن')}
         onClick={()=>{preference('frameText',textOnly?'off':'on');setTextOnly(!textOnly)}}>
         {text('Text only','فقط متن')}<span>{textOnly?text('On','روشن'):text('Off','خاموش')}</span>
       </button>
       <button aria-pressed={auto} onClick={()=>setAuto(!auto)}>{t.automatic}<span>{auto?t.seconds:t.inactive}</span></button>
       <p>{t.privacy}</p>
       <p><bdi dir="ltr">Ctrl K</bdi> · {libraryName}<br/><bdi dir="ltr">Esc</bdi> · {text('Close panel or clear search','بستن پنل یا پاک کردن جست‌وجو')}</p>
     </>:<div className="paths">
       <section>
         <strong>{title}</strong>
         {!stale&&legs.length>0?<PathMap fa={fa} legs={legs}/>:<p>{hint}</p>}
       </section>
       <div>
         <h4>{text('Connection policy','سیاست اتصال')}</h4>
         <p>{catalog?.booking?text('Reserved sessions use Automatic.','نشست‌های رزروشده از حالت خودکار استفاده می‌کنند.'):modes?text('Choose a limit for extra repair traffic.','سقف ترافیک اضافی برای بازیابی بسته‌ها را انتخاب کنید.'):text('Select the repair limit before starting an eligible session.','پیش از شروع نشست مجاز، سقف ترافیک بازیابی را انتخاب کنید.')}</p>
         {elapsed}
         {modes}
         {modes&&selected&&policy.canSave&&<section className="buildPolicy">
           <strong><bdi dir="ltr">{selected.game} · {selected.version}</bdi></strong>
           <p>{text('Save only the repair mode on this PC. Select the build and confirm each connection.','فقط حالت بازیابی بسته‌ها در این رایانه ذخیره می‌شود. برای هر اتصال، نسخه را انتخاب و اتصال را تأیید کنید.')}</p>
           {policy.saved!==undefined&&<p role="status">{text('Saved mode','حالت ذخیره‌شده')} · {profiles[policy.saved]}</p>}
           {policy.saved!==profile&&<button disabled={sending} onClick={()=>policy.update(true)}>{text('Save mode for this build','ذخیرهٔ حالت برای این نسخه')}</button>}
           {policy.saved!==undefined&&<button disabled={sending} onClick={()=>policy.update(false)}>{text('Forget saved mode','حذف حالت ذخیره‌شده')}</button>}
           {policy.error&&<p role="alert">{text('Could not update this preference. Check local storage.','ذخیرهٔ تنظیمات انجام نشد. فضای ذخیره‌سازی محلی را بررسی کنید.')}</p>}
         </section>}
         <button onClick={()=>open('network')}>{network}<ChevronRight/></button>
       </div>
     </div>}
   </dialog>
 </main>
}
createRoot(document.getElementById('root')!).render(<App/>)
