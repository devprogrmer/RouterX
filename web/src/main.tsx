import {AccountSecurity,IdentityCase,OfficerActions,Invitations,TrusteePanel} from './AccountSecurity'
import OwnerSetup,{prove} from './OwnerSetup'
import {FormEvent,useEffect,useState} from 'react'
import {createRoot} from 'react-dom/client'
import {KeyRound,Network,RadioTower,Languages,LogOut,RefreshCw,ShieldCheck,ArrowUpRight,Gamepad2,Activity,Ticket,Users,Wallet,Monitor,Route,History} from 'lucide-react'
import '@fontsource-variable/vazirmatn'
import '@fontsource-variable/space-grotesk'
import {Operations} from './Operations'
import RouteInspector from './RouteInspector'
import CatalogUpload from './CatalogUpload'
import Orbit from './Orbit'
import './theme.css'

type User={Scope?:string,ID:number,Name:string,Role:string,Until:string,Seats:number}
type Row=Record<string,string|number|boolean|null>
type Data=Record<string,Row[]>
type Input=Record<string,unknown>
const tabs={
 releases:[ShieldCheck,'مدیریت انتشار','Releases'],
 staff:[ShieldCheck,'دسترسی همکاران','Staff access'],journal:[History,'سابقهٔ تغییرات','Change history'],
 policy_history:[History,'تاریخچه جبران اختلال','Policy history'],
 messages:[Ticket,'گفت‌وگوها','Messages'],relief:[RadioTower,'جبران اختلال','Outage policy'],affected:[Users,'بررسی اعتبار','Credit review'],
 notices:[History,'پیام‌ها','Inbox'],credits:[Wallet,'اعتبارها','Credits'],referrals:[Users,'کد معرفی','Referral code'],
 campaign:[Users,'پاداش معرفی','Referral policy'],discounts:[Wallet,'تخفیف‌ها','Discounts'],
 notice_history:[Wallet,'تحویل اعلان‌ها','Notification delivery'],refunds:[Wallet,'بازپرداخت‌ها','Refunds'],gateways:[Wallet,'درگاه‌ها','Gateways'],payments:[Wallet,'پرداخت‌ها','Payments'],
 phone_requests:[KeyRound,'درخواست‌های گوشی','Phone requests'],
 accounts:[Users,'بازیکنان','Accounts'],plans:[Wallet,'طرح‌ها','Plans'],tickets:[Ticket,'پشتیبانی','Support'],
 reservations:[Gamepad2,'اتصال‌های بازی','Game sessions'],devices:[Monitor,'دستگاه‌ها','Devices'],orders:[Gamepad2,'سفارش‌ها','Orders'],usage:[Activity,'مصرف','Usage'],
 catalog:[Gamepad2,'فهرست بازی‌ها','Game catalog'],enrollments:[KeyRound,'ثبت گره‌ها','Enrollment'],link_health:[Activity,'گزارش پیوندها','Link reports'],topology:[Network,'توپولوژی مصوب','Desired topology'],incidents:[RadioTower,'وضعیت شبکه','Network status'],weights:[Route,'سیاست مسیر','Route policy'],events:[History,'رویدادها','Events']
} as const
const fields:Record<string,string>={
 probe_ms:'زمان پاسخ (میلی‌ثانیه)',failure_streak:'خطاهای پیاپی',blocked_until:'توقف تا',failure_threshold:'آستانهٔ خطا',cooldown_seconds:'زمان توقف (ثانیه)',min_toman:'کمینهٔ مبلغ',max_toman:'بیشینهٔ مبلغ',fee_bps:'کارمزد (صدم درصد)',surface:'پلتفرم',distribution:'کانال انتشار',retry_limit:'سقف تلاش مجدد',retry_seconds:'فاصلهٔ تلاش (ثانیه)',suggest_alternative:'پیشنهاد جایگزین',
 dispatched_count:'تعداد ارسال‌ها',unresolved:'پرداخت‌های بلاتکلیف',missing_response:'بدون پاسخ درگاه',success_percent:'درصد پرداخت موفق',
 refund_reason:'دلیل بازپرداخت',solo:'تک‌مالک',single_allowed:'مجاز برای تک‌مالک',request_id:'شناسه درخواست',sensitive:'حساس',requested:'زمان درخواست',closed:'زمان بسته شدن',
 channel:'کانال',sequence:'شمارهٔ انتشار',previous:'نسخهٔ قبلی',author:'ثبت‌کننده',action:'عملیات',target:'شناسهٔ هدف',detail:'جزئیات',recorded:'زمان ثبت',scope:'دسترسی',until_at:'پایان دسترسی',
 ticket:'درخواست',message:'پیام',staff:'پشتیبانی',resolved:'زمان حل مشکل',diagnostic:'کد عیب‌یابی',attempts:'تعداد تلاش',delivered:'تحویل',incident:'اختلال',minimum_seconds:'حداقل مدت به ثانیه',approved:'زمان تأیید',approved_by:'تأییدکننده',version:'نسخه',
 months:'ماه',discount:'کد تخفیف',percent:'درصد',sale:'سفارش',receipt:'رسید',seconds:'ثانیه',earned:'ثبت اعتبار',removed:'لغو اعتبار',enabled:'فعال',starts:'شروع',ends:'پایان',minimum:'حداقل خرید',inviter:'روزهای معرف',invited:'روزهای کاربر جدید',monthly:'سقف ماهانه',provider:'درگاه',priority:'اولویت',healthy:'در دسترس',credential_valid:'اعتبار کلید',reloaded_at:'آخرین بارگذاری موفق',reservation_minutes:'رزرو (دقیقه)',continuation_minutes:'ادامهٔ پرداخت (دقیقه)',default_reservation:'پیش‌فرض رزرو',default_continuation:'پیش‌فرض ادامهٔ پرداخت',dispatched:'ارسال',
 device:'دستگاه',assignments:'رله‌های تخصیص‌یافته',games:'بازی‌ها',rules:'قوانین',id:'شناسه',handle:'نام کاربری',role:'نقش',active_until:'پایان اشتراک',account:'حساب',blocked:'مسدود',plan:'طرح',seats:'اتصال هم‌زمان',
 requested_at:'زمان ثبت درخواست',proven:'اثبات مالکیت کلید',decision:'وضعیت بررسی',approved_until:'مهلت صدور',device_type:'نوع دستگاه',reference:'شناسه درخواست',player:'بازیکن',key_hash:'اثر انگشت کلید عمومی',code:'کد',toman:'تومان',days:'روز',available:'فعال',start_until:'مهلت شروع بازی',fingerprint:'اثر انگشت گواهی',revoked:'لغو شده',created:'ثبت',payment:'وضعیت پرداخت',paid:'پرداخت',reversed:'برگشت کامل وجه',
 question:'پیام',reply:'پاسخ',opened:'تاریخ',kind:'نوع',subject:'حساب',at:'زمان',sent:'ارسال (بایت)',received:'دریافت (بایت)',active:'فعال',
 renew_until:'مجوز تمدید تا',used:'ثبت گره',valid_until:'اعتبار گواهی',node:'گره',state:'وضعیت',region:'منطقه',outbound:'گره‌های بعدی',links:'پیوندها',capacity:'ظرفیت پیوند',generation:'نسخه',expires:'انقضا',
 load_pct:'درصد بار',link:'وضعیت پیوند',observed:'زمان مشاهده',
 prior:'وزن قبلی',affected:'مسیر تحت تأثیر',reason:'پیشنهاد بررسی',
 updated:'آخرین تغییر',en:'انگلیسی',fa:'فارسی',pair:'مسیر',revision:'نسخه',actor:'کاربر',weight:'وزن',confidence:'اطمینان',source:'منبع'
}
const linkLabels:Record<string,[string,string]>={
 missing:['بدون گزارش','No report'],stale:['گزارش قدیمی','Report expired'],
 pending:['در انتظار دست‌دهی','Awaiting handshake'],recent:['دست‌دهی اخیر','Recent handshake'],
 quiet:['بدون دست‌دهی اخیر','No recent handshake'],mismatch:['پیکربندی ناسازگار','Configuration mismatch'],
 absent:['رابط در دسترس نیست','Interface unavailable'],unexpected:['رابط غیرمنتظره','Unexpected interface'],
 unassigned:['بدون پیوند تخصیص‌یافته','No link assigned']
}
const reviews:Record<string,[string,string]>={
 primary:['اصلی','Primary'],reserve:['ذخیره','Reserve'],both:['هر دو','Both'],neither:['هیچ‌کدام','Neither'],
 median:['بررسی میانه تأخیر','Check median latency'],tail:['بررسی جهش‌های تأخیر','Inspect latency spikes'],
 jitter:['بررسی نوسان تأخیر','Check jitter'],loss:['بررسی اتلاف بسته','Inspect packet loss'],
 capacity:['بررسی بار مسیر','Review path load'],failures:['بررسی خرابی‌های اخیر','Check recent failures'],
 incidents:['بررسی اختلال‌های ثبت‌شده','Review incident history'],drift:['تطبیق تنظیمات','Reconcile configuration'],
 unavailable:['بررسی سلامت هر دو مسیر','Check both paths before use'],stable:['تغییر لازم نیست','No change needed'],
 severe_loss:['بررسی اتلاف شدید بسته','Investigate severe loss'],saturated:['بررسی افزایش ظرفیت','Review capacity limits']
}
type Tab=keyof typeof tabs
async function api(action:string,body:Input={},serverTime?:(value:number)=>void){
 const data=JSON.stringify(body)
 const headers:Record<string,string>={'X-RouterX':'1','Content-Type':'application/json'}
 const send=()=>fetch('/v1/'+action,{method:'POST',headers,body:data})
 if(['admin-plan','admin-discount','admin-expire-discount','admin-campaign',
     'admin-grant','admin-block','admin-revoke','admin-subscription','admin-release',
     'admin-gateway','admin-gateway-reload','admin-checkout-policy','admin-trial-policy','admin-trial-review','admin-notice-policy','admin-notice-test','admin-refund-policy','admin-refund-own','admin-refund-single','admin-refund-dispatch','admin-refund-approve','admin-refund-submit','admin-refund-initiate','admin-refund-finance','admin-stop-renewal',
     'admin-approve-relief','admin-relief','admin-end-play','admin-phone','admin-phone-policy'].includes(action)){
   headers['X-RouterX-Proof']='begin'
   const challenge=await send()
   if(!challenge.ok)throw Error(String(challenge.status))
   headers['X-RouterX-Proof']=btoa(JSON.stringify(await prove((await challenge.json()).publicKey)))
 }
 const response=await send()
 if(!response.ok)throw Error(String(response.status))
 serverTime?.(Date.parse(response.headers.get('Date')||''))
 return response.json()
}
function CheckoutTimer({expiry,clock,fa}:{expiry:number,clock:{server:number,monotonic:number},fa:boolean}){
 const remaining=()=>Math.max(0,Math.ceil((expiry-clock.server-performance.now()+clock.monotonic)/1000))
 const [seconds,setSeconds]=useState(remaining)
 useEffect(()=>{
   let id:number|undefined
   function update(){
     window.clearTimeout(id)
     const left=remaining()
     setSeconds(left)
     if(left>0&&!document.hidden)id=window.setTimeout(update,1000)
   }
   update()
   document.addEventListener('visibilitychange',update)
   return ()=>{window.clearTimeout(id);document.removeEventListener('visibilitychange',update)}
 },[clock,expiry])
 const digits=(n:number)=>n.toLocaleString(fa?'fa-IR':'en-US',{minimumIntegerDigits:2})
 return seconds?<span>{seconds<=180?(fa?'زمان کمی مانده است ':'Expiring soon '):null}<bdi>{digits(Math.floor(seconds/60))}:{digits(seconds%60)}</bdi></span>
 :<span>{fa?'مهلت پایان یافت. وضعیت را بررسی کنید.':'Expired. Refresh payment status.'}</span>
}
function App(){
 const [fa,language]=useState(localStorage.getItem('language')!=='en')
 const t=(f:string,e:string)=>fa?f:e
 const [mode,setMode]=useState('login')
 const [replaceOwner,setReplaceOwner]=useState(location.hash==='#owner-recovery')
 const [account,setAccount]=useState<User>()
 const [tab,select]=useState<Tab>('plans')
 const [policyScope,setPolicyScope]=useState('global')
 const [data,setData]=useState<Data>({})
 const [busy,working]=useState(true)
 const [message,notify]=useState('')
 useEffect(()=>{
   if(tab!=='notices'||!account)return
   let closed=false
   let timer:number|undefined
   let failures=0
   const deliver=async()=>{
     try{
       const batch:{ID:number,English:string,Persian:string}[]=await api('inbox')
       if(closed)return
       const delivered=new Map<number,string>()
       for(const item of batch){
         if(closed)return
         delivered.set(item.ID,await api('ack',{Target:item.ID}))
       }
       if(!closed&&batch.length){
         setData(old=>({...old,notices:(old.notices||[]).map(row=>delivered.has(Number(row.id))?{...row,delivered:delivered.get(Number(row.id))!}:row)}))
       }
       failures=0
       if(batch.length===20&&!closed)timer=window.setTimeout(deliver,1000)
     }catch{
       if(closed)return
       if(++failures<5)timer=window.setTimeout(deliver,1000*2**failures)
       else notify(fa?'تحویل پیام کامل نشد. صفحه را به‌روز کنید.':'Delivery interrupted. Refresh to retry.')
     }
   }
   void deliver()
   return ()=>{closed=true;window.clearTimeout(timer)}
 },[tab,account,fa])
 const [setup,setSetup]=useState<{code:string,device:string}>()
 useEffect(()=>{
   if(!setup)return
   if(tab!=='devices'||!account||!data.devices?.some(r=>r.fingerprint===setup.device&&r.setup_ready&&!r.revoked)){
     setSetup(undefined)
     return
   }
   const timer=window.setTimeout(()=>setSetup(undefined),120000)
   return ()=>window.clearTimeout(timer)
 },[setup,account,tab,data.devices])
 const [recovery,show]=useState('')
 const [query,filter]=useState('')
 const [editing,edit]=useState<Row>()
 const admin=account?.Role==='admin'||!!account?.Scope
 const [reason,setReason]=useState('review')
 const [desk,setDesk]=useState('')
 const exportHistory=async()=>{
   working(true)
   try{
     let Version=0
     const output:Row[]=[]
     for(;;){
       const page:Row[]=await api('admin-history',{Version})
       output.push(...page)
       if(page.length<500)break
       Version=Number(page[page.length-1].version)
     }
     const link=document.createElement('a')
     link.href=URL.createObjectURL(new Blob([JSON.stringify(output)],{type:'application/json'}))
     link.download='routerx-history.json'
     link.click()
     window.setTimeout(()=>URL.revokeObjectURL(link.href),10000)
   }catch{notify(t('دریافت سابقه انجام نشد','History export failed'))}
   finally{working(false)}
 }
 useEffect(()=>{
   document.documentElement.lang=fa?'fa':'en'
   document.documentElement.dir=fa?'rtl':'ltr'
   document.title='RouterX · '+t('شبکه بازی','Game network')
   localStorage.setItem('language',fa?'fa':'en')
 },[fa])
 // A skewed desktop clock must not hide a new approval or prolong an old one.
 const [playerClock,setPlayerClock]=useState<{server:number,monotonic:number}>()
 const playerNow=playerClock?playerClock.server+performance.now()-playerClock.monotonic:Date.now()
 const paid=!!account&&Date.parse(account.Until)>playerNow
 useEffect(()=>{
   if(!playerClock||!data.devices)return
   let timer:number|undefined
   const devices=data.devices
   const update=()=>{
     window.clearTimeout(timer)
     const now=playerClock.server+performance.now()-playerClock.monotonic
     const expires=devices.filter(row=>row.start_until).map(row=>Date.parse(String(row.start_until))).filter(Number.isFinite)
     if(!expires.length)return
     const left=Math.min(...expires)-now
     if(left>0){timer=window.setTimeout(update,Math.ceil(left));return}
     setData(previous=>previous.devices!==devices?previous:{...previous,devices:devices.map(row=>
       Date.parse(String(row.start_until))<=now?{...row,start_until:null}:row)})
   }
   update()
   document.addEventListener('visibilitychange',update)
   return ()=>{window.clearTimeout(timer);document.removeEventListener('visibilitychange',update)}
 },[data.devices,playerClock])
 const [reportClock,setReportClock]=useState<{wall:number,monotonic:number,server:number}>()
 useEffect(()=>{
   if(!reportClock||!data.link_health?.length)return
   const {wall,monotonic,server}=reportClock
   const estimatedNow=()=>server+1000+Math.max(Date.now()-wall,performance.now()-monotonic)
   let timer:number|undefined
   function update(){
     window.clearTimeout(timer)
     const now=estimatedNow()
     const fresh=data.link_health.filter(row=>row.link!=='stale'&&Number(row.fresh_until)>0)
     if(!fresh.length)return
     const left=Math.min(...fresh.map(row=>Number(row.fresh_until)*1000))-now
     if(left>0){timer=window.setTimeout(update,left);return}
     setData(previous=>previous.link_health===data.link_health?{...previous,
       link_health:previous.link_health.map(row=>Number(row.fresh_until)>0&&Number(row.fresh_until)*1000<=now?{...row,link:'stale',load_pct:null}:row)
     }:previous)
   }
   update()
   document.addEventListener('visibilitychange',update)
   return ()=>{window.clearTimeout(timer);document.removeEventListener('visibilitychange',update)}
 },[data.link_health,reportClock])
 const [lease,setLease]=useState<{wall:number,monotonic:number}>()
 useEffect(()=>{
   if(!lease)return
   let timer:number|undefined
   function expire(){
     if(!lease)return
     window.clearTimeout(timer)
     const left=Math.min(lease.wall-Date.now(),lease.monotonic-performance.now())
     if(left>0){timer=window.setTimeout(expire,left);return}
     setData(previous=>previous.topology?{...previous,topology:[],link_health:[]}:previous)
     setLease(undefined)
   }
   expire()
   document.addEventListener('visibilitychange',expire)
   return ()=>{window.clearTimeout(timer);document.removeEventListener('visibilitychange',expire)}
 },[lease])
 const load=async(fresh=false)=>{
   const user:User=await api('me')
   const staff=user.Role==='admin'||!!user.Scope
   setDesk('')
   let server=NaN
   const wall=Date.now(),monotonic=performance.now()
   const records:Data=await api(staff?'admin-overview':'dashboard',{},time=>{server=time})
   // Start the lease before the request and round down for HTTP Date precision.
   // Discard the graph on expiry even when the operator switches tabs.
   const ttl=Math.min(900000,Date.parse(String(records.topology?.[0]?.expires))-server-1000)
   if(staff&&ttl>performance.now()-monotonic){
     setReportClock({wall,monotonic,server})
     setLease({wall:wall+ttl,monotonic:monotonic+ttl})
   }else{
     if(staff&&!user.Scope){records.topology=[];records.link_health=[]}
     setReportClock(undefined)
     setLease(undefined)
   }
   setPlayerClock(!staff&&Number.isFinite(server)?{server,monotonic:performance.now()}:undefined)
   setData(records);setAccount(user)
   if(!staff&&fresh){
     const attempt=location.hash.slice(1)
     const match=records.payments?.find(row=>row.attempt===attempt)
     if(match){
       history.replaceState(null,'',location.pathname)
       select('payments');filter(String(match.sale));return
     }
     if(records.payments?.some(row=>row.resumable||row.retryable)){
       select('payments');filter('');return
     }
   }
   if(fresh||!records[tab])select(user.Scope?(Object.keys(tabs) as Tab[]).find(k=>records[k])||'plans':staff?'accounts':'plans')
 }
 useEffect(()=>{load(true).catch(e=>{if(e.message!=='403')notify(t('ارتباط برقرار نشد','Service unreachable'))}).finally(()=>working(false))},[])
 async function action(op:string,p:Input={},form?:HTMLFormElement){
   if(busy)return
   working(true);notify('');setSetup(undefined)
   try{
     if(op==='submit-phone-key'){
       const file=p.Public
       if(!(file instanceof File)||file.size!==91)throw Error('key')
       const raw=await file.arrayBuffer()
       const key=await crypto.subtle.importKey('spki',raw,{name:'ECDSA',namedCurve:'P-256'},true,['verify']).catch(()=>{throw Error('key')})
       const encode=(bytes:ArrayBuffer)=>btoa(String.fromCharCode(...new Uint8Array(bytes)))
       const canonical=encode(await crypto.subtle.exportKey('spki',key))
       if(canonical!==encode(raw))throw Error('key')
       p={Device:canonical}
     }
     if(/^admin-(grant|subscription|block|revoke|phone|phone-policy|plan|discount|expire-discount|gateway|gateway-reload|checkout-policy|trial-policy|trial-review|notice-policy|notice-test|refund-policy|refund-own|refund-single|refund-dispatch|refund-approve|refund-submit|refund-initiate|refund-finance|reply|resolve|campaign)$/.test(op)){
       p={...p,Reason:reason,Version:data.head?.[0]?.version}
     }
     if(op==='checkout-ticket'){
       const ticket=await api(op,p)
       const opened=await api('checkout-open',{...p,Code:ticket.Code})
       if(typeof opened.URL!=='string'||!/^https:\/\/[a-z0-9]+(?:[.-][a-z0-9]+)+\/pay\/[a-zA-Z0-9_-]{16,128}$/.test(opened.URL))throw Error('invalid')
       history.replaceState(null,'','#'+String(p.RequestKey))
       location.assign(opened.URL)
       return
     }
     const result=await api(op,p)
     if(op==='login'&&result?.publicKey)await api('privileged/assert',{Response:await prove(result.publicKey)})
     if(op==='desk-code'){setDesk(result);return}
     if(op==='download-phone-key'){
       if(typeof result!=='string'||result.length!==124)throw Error('invalid')
       const bytes=Uint8Array.from(atob(result),c=>c.charCodeAt(0))
       const digest=new Uint8Array(await crypto.subtle.digest('SHA-256',bytes))
       if(Array.from(digest,b=>b.toString(16).padStart(2,'0')).join('')!==p.Device)throw Error('invalid')
       const link=document.createElement('a')
       const url=URL.createObjectURL(new Blob([bytes],{type:'application/octet-stream'}))
       link.href=url
       link.download='device.spki'
       document.body.appendChild(link)
       link.click()
       link.remove()
       window.setTimeout(()=>URL.revokeObjectURL(url),10000)
       return
     }
     if(op==='phone-setup'){
       if(!/^[a-f0-9]{32}$/.test(result.Code)||typeof result.File!=='string'||result.File.length>87384)throw Error('invalid')
       const bytes=Uint8Array.from(atob(result.File),c=>c.charCodeAt(0))
       const link=document.createElement('a')
       const url=URL.createObjectURL(new Blob([bytes],{type:'application/json'}))
       link.href=url
       link.download='routerx-phone.json'
       document.body.appendChild(link)
       link.click()
       link.remove()
       window.setTimeout(()=>URL.revokeObjectURL(url),10000)
       setSetup({code:result.Code,device:String(p.Device)})
       return
     }
     if(form){
       delete form.dataset.retry
       const days=form.elements.namedItem('Days')
       if(days instanceof HTMLInputElement){days.disabled=false;days.required=true}
     }
     form?.reset()
     edit(undefined)
     if(op==='logout'){setPlayerClock(undefined);setReportClock(undefined);setLease(undefined);setAccount(undefined);setData({});filter('');return}
     if(op==='register'||op==='recover'){show(result.recovery);setMode('login');return}
     if(op==='order')notify(t('سفارش ثبت شد. پرداخت هنوز انجام نشده است.','Order saved. Payment is pending.'))
     else if(op==='admin-refund-dispatch')notify(result==='confirmed'?t('بازپرداخت تأیید شد.','Refund confirmed.'):t('پاسخ درگاه نامشخص است. درخواست را دوباره ارسال نکنید.','Provider result unknown. Do not dispatch again.'))
     else if(op==='admin-refund-submit'||op==='admin-refund-initiate'||op==='admin-refund-own')notify(t('شناسه درخواست بازپرداخت','Refund request ID')+' '+String(result))
     else if(op==='checkout'||op==='checkout-status')notify(t('وضعیت را در بخش پرداخت‌ها بررسی کنید.','Check the Payments tab for the latest status.'))
     else if(op==='allow-mobile-start')notify(t('در اندروید «بررسی دوباره» را بزنید و بازی را انتخاب کنید.','Tap Check again on Android and choose a game.'))
     else if(op==='cancel-mobile-start')notify(t('مجوز شروع لغو شد.','Approval cancelled.'))
     else if(op==='end-play'||op==='admin-end-play')notify(t('جایگاه آزاد شد. دسترسی آفلاین ممکن است تا انقضا ادامه یابد.','Seat released. Offline access may continue until expiry.'))
     else if(op!=='login')notify(t('ذخیره شد','Saved'))
     await load(op==='login')
     if(op==='checkout'){select('payments');filter(String(p.Order))}
   }catch(e){
     const reason=(e as Error).message
     notify(reason==='key'?t('فقط فایل کلید عمومی ذخیره‌شده در برنامه را انتخاب کنید.','Select the public key file saved by RouterX.'):reason==='429'?t('کمی بعد تلاش کنید','Too many requests. Try again shortly.'):reason==='403'?t('درخواست پذیرفته نشد. اطلاعات و دسترسی را بررسی کنید.','Request denied. Check your details and permissions.'):t('ارتباط با سرویس برقرار نشد','Service unreachable'))
   }finally{working(false)}
 }
 const submit=(op:string,extra:Input={})=>(event:FormEvent<HTMLFormElement>)=>{
   event.preventDefault()
   const form=event.currentTarget
   const values:Input={...extra}
   for(const input of Array.from(form.elements)){
     if(input instanceof HTMLInputElement && input.name&&!input.disabled)values[input.name]=input.type==='checkbox'&&(op==='admin-notice-policy'||op==='admin-refund-policy'||op==='admin-checkout-policy'||op==='admin-trial-policy')?input.checked:input.type==='number'?input.valueAsNumber:input.type==='datetime-local'?new Date(input.value).toISOString():input.value
     if(input instanceof HTMLSelectElement && input.name)values[input.name]=['Months','ReservationMinutes','ContinuationMinutes'].includes(input.name)?Number(input.value):input.value
   }
   if(op==='checkout'&&values.Provider==='auto')values.Provider=''
   if(op==='order'){
     form.dataset.retry??=crypto.randomUUID()
     values.RequestKey=form.dataset.retry
   }
   if(op==='ticket')values.Consent=Boolean(values.Diagnostic)
   void action(op,values,form)
 }
 const login=t('ورود','Sign in'),register=t('ساخت حساب','Create account'),reset=t('بازیابی حساب','Recover account')
 const input=(key:string,label:string,min=1,max=366)=><label>{label}<input required name={key} type="number" min={min} max={max}/></label>
 const rows=data[tab]||[]
 const policyRow=data.gateways?.find(g=>g.provider===policyScope)??data.gateways?.[0]
 const watching=tab==='payments'&&account?.Role==='player'?rows.find(r=>r.dispatched&&!r.receipt&&r.en!=='failed'&&r.en!=='cancelled'&&(!query||r.sale===query))?.sale:null
 useEffect(()=>{
   if(!watching)return
   let stopped=false,step=0,timer=0
   const schedule=()=>{
     if(stopped||step>=5)return
     timer=window.setTimeout(async()=>{
       try{
         const status=await api('checkout-status',{Order:watching})
         if(stopped)return
         const current:Data=await api('dashboard')
         if(stopped)return
         if(current.payments?.some(r=>r.sale===watching))setData(previous=>({...previous,payments:current.payments,orders:current.orders}))
         if(['successful','reversed','cancelled','failed'].includes(status.State))return
       }catch{ /* The backend continues reconciliation. */ }
       schedule()
     },[5,10,20,30,60][step++]*1000)
   }
   schedule()
   return ()=>{stopped=true;window.clearTimeout(timer)}
 },[watching,account?.ID])
 const trial=data.trial_policy?.[0]
 const trialTime=(date:unknown)=>{
   const d=new Date(String(date))
   if(!Number.isFinite(d.getTime())||d.getTime()<=0)return ''
   return new Date(d.getTime()-d.getTimezoneOffset()*60000).toISOString().slice(0,16)
 }
 const refundCapacity=data.refund_capacity?.[0]
 const route=data.notice_route?.[0]
 const channel=data.release_policy?.[0]?.channel
 const release=data.releases?.find(r=>r.channel===channel)
 const publisher=account?.Scope==='publisher'
 const servingVersion=data.release_policy?.[0]?.live
 const nextStep=({0:5,5:25,25:50,50:100} as Record<number,number>)[Number(release?.percent)]
 function transition(name:string,Percent=0){
   if(!release)return
   const question=name==='halt-live'?t('نسخهٔ پیشنهادی لغو و انتشار نسخهٔ فعال متوقف شود؟','Discard any pending candidate and halt the current rollout?')+' '+servingVersion:t('وضعیت انتشار این نسخه تغییر کند؟','Change rollout for this version?')+' '+release.version
   if(!confirm(question))return
   void action('admin-release',{Name:name,Channel:channel,Target:release.sequence,Revision:release.revision,Reason:reason,Percent})
 }
 const keys=Object.keys(rows[0]||{}).filter(k=>!(tab==='payments'&&['attempt','retryable','resumable','suggest_alternative'].includes(k))&&k!=='setup_ready'&&k!=='reservation'&&k!=='fresh_until'&&k!=='renewal_version'&&k!==(fa?'en':'fa'))
 const active=data.incidents?.filter(r=>r.revision!==3)||[]
 const visible=rows.filter(row=>keys.some(k=>String(row[k]).toLowerCase().includes(query.toLowerCase())))
 const money=(n:number)=>n.toLocaleString(fa?'fa-IR':'en-US')+t(' تومان',' Toman')
 function value(k:string,v:Row[string]){
   if(tab==='refunds'&&k==='state'){
     const labels:Record<string,string>={review:t('در انتظار بررسی مالی','Awaiting finance'),finance:t('در انتظار مالک','Awaiting owner'),approved:t('رزرو شده','Reserved'),uncertain:t('نیاز به تطبیق با درگاه','Reconciliation required'),confirmed:t('تأیید شده','Confirmed'),expired:t('منقضی','Expired'),declined:t('رد شده','Declined')}
     return labels[String(v)]||'—'
   }
   if(tab==='refunds'&&['requested','closed'].includes(k))return v?new Date(String(v)).toLocaleString(fa?'fa-IR':'en-GB'):'—'
   if(fa&&((tab==='topology'&&['role','state'].includes(k))||(tab==='weights'&&k==='source'))){
     const terms:Record<string,string>={active:'فعال',drain:'در حال تخلیه',quarantine:'قرنطینه',ingress:'ورودی',egress:'خروجی',relay:'رله',model:'مدل',hold:'بدون تغییر',rollback:'بازگردانی',deterministic:'قواعد ثابت'}
     return terms[String(v)]||'—'
   }
   if(fa&&typeof v==='number'&&['links','capacity','confidence','weight','prior','load_pct'].includes(k))return v.toLocaleString('fa-IR')
   if(tab==='link_health'&&k==='link')return linkLabels[String(v)]?.[fa?0:1]||'—'
   if(tab==='link_health'&&k==='observed')return v?new Date(Number(v)*1000).toLocaleString(fa?'fa-IR':'en-GB'):'—'
   if(tab==='weights'&&(k==='affected'||k==='reason')&&v!=null){
     const label=reviews[String(v)]
     return label?label[fa?0:1]:'—'
   }
   if(k==='renew_until'&&v==null)return t('غیرفعال','Disabled')
   if(tab==='phone_requests'&&k==='decision'){
     const labels:Record<string,string>={approved:t('تأیید شد؛ در انتظار صدور','Approved, awaiting issuance'),rejected:t('رد شد','Rejected'),cancelled:t('لغو شد','Cancelled'),pending:t('در انتظار بررسی','Pending review'),retry:t('صدور ناموفق؛ تلاش دوباره','Issuance pending retry'),expired:t('مهلت صدور تمام شد','Approval expired')}
     return labels[String(v)]||'—'
   }
   if(["requested_at","approved_until","start_until","updated","expires","used","valid_until","renew_until"].includes(k)&&v!=null)return new Date(String(v)).toLocaleString(fa?"fa-IR":"en-GB")
   if(tab==="incidents"&&k==="revision")return [t("در حال بررسی","Investigating"),t("زیر نظر","Monitoring"),t("برطرف شد","Resolved")][Number(v)-1]
   if(v==null)return '—'
   if(typeof v==='boolean')return v?t('بله','Yes'):t('خیر','No')
   if(k==='active_until' && new Date(String(v)).getTime()<=0)return t('بدون اشتراک','No subscription')
   if(k==='recorded'||k==='until_at')return new Date(String(v)).toLocaleString(fa?'fa-IR':'en-GB')
   if(k==='payment')return v==='reversed'?t('وجه برگشت داده شد','Reversed'):v==='paid'?t('پرداخت شد','Settled'):t('در انتظار پرداخت','Awaiting payment')
   if(k==='toman'||k==='minimum')return money(Number(v))
   if(['earned','removed','starts','ends','dispatched'].includes(k))return new Date(String(v)).toLocaleString(fa?'fa-IR':'en-GB')
   if(k==='kind'&&v==='referral')return t('پاداش معرفی','Referral')
   if(k==='kind'&&v==='incident')return t('جبران اختلال','Outage credit')
   if(['resolved','approved','delivered'].includes(k))return new Date(String(v)).toLocaleString(fa?'fa-IR':'en-GB')
   if(['at','opened','paid','reversed','created','active_until'].includes(k))return new Date(String(v)).toLocaleDateString(fa?'fa-IR':'en-GB')
   return String(v)
 }
 function controls(row:Row){
   if(tab==='refunds'&&account?.Role==='admin'&&row.state==='review'&&row.single_allowed===true)return <button disabled={busy}
     onClick={()=>void action('admin-refund-single',{Order:row.sale,RequestKey:row.request_id,Provider:row.provider,Toman:row.toman})}>
     {t('تأیید با استثنای تک‌مالک','Approve using single-owner exception')}</button>
   if(tab==='refunds'&&account?.Role==='admin'&&row.state==='approved')return <button disabled={busy}
     onClick={()=>{if(confirm(t('بازپرداخت کامل ارسال شود؟','Send full refund?')+' '+row.sale+' / '+money(Number(row.toman))))
       void action('admin-refund-dispatch',{RequestKey:row.request_id,Order:row.sale,Toman:row.toman,Provider:row.provider})}}>
     {t('ارسال به درگاه','Dispatch to provider')}</button>
   if(tab==='refunds'&&account?.Role==='admin'&&row.state==='finance')return <button disabled={busy}
     onClick={()=>void action('admin-refund-approve',{RequestKey:row.request_id,Order:row.sale,Toman:row.toman,Provider:row.provider})}>
     {t('تأیید مالک و رزرو ظرفیت','Approve and reserve capacity')}</button>
   if(tab==='refunds'&&account?.Scope==='billing'&&row.state==='review')return <button disabled={busy}
     onClick={()=>void action('admin-refund-finance',{RequestKey:row.request_id,Order:row.sale,Toman:row.toman,Provider:row.provider})}>
     {t('تأیید مالی با کلید امنیتی','Approve as finance with security key')}</button>
   if(tab==='payments'&&!admin)return <>
     {row.resumable===true&&<button disabled={busy} onClick={()=>void action('checkout-ticket',{Order:row.sale,RequestKey:row.attempt})}>{t('ادامهٔ پرداخت در درگاه','Continue to payment')}</button>}
     {row.retryable===true&&(data.gateways?.some(g=>g.provider===row.provider)?
       <button disabled={busy} onClick={()=>void action('checkout',{Order:row.sale,Provider:row.provider})}>{t('رزرو دوبارهٔ پرداخت','Reserve payment again')}</button>:
       <><p>{t('درگاه انتخابی در دسترس نیست.','The selected gateway is unavailable.')}</p>
       {row.suggest_alternative===true&&!!data.gateways?.length&&<form onSubmit={submit('checkout',{Order:row.sale})}>
        <label>{t('انتخاب درگاه جایگزین','Choose an alternative gateway')}<select required name="Provider" defaultValue=""><option value="" disabled>{t('انتخاب کنید','Select provider')}</option>
        {data.gateways.map(g=><option key={String(g.provider)}>{String(g.provider)}</option>)}</select></label>
        <button disabled={busy}>{t('تأیید تغییر درگاه','Confirm gateway change')}</button></form>}</>)}
     {playerClock&&row.expires!=null&&<CheckoutTimer expiry={Date.parse(String(row.expires))} clock={playerClock} fa={fa}/>}
     <button disabled={busy} onClick={()=>void action('checkout-status',{Order:row.sale})}>{t('بررسی وضعیت پرداخت','Refresh payment status')}</button></>
   if(tab==='gateways'&&admin)return <><button disabled={busy} onClick={()=>void action('admin-gateway-reload',{Provider:row.provider})}>{t('بارگذاری مجدد کلید','Reload credential')}</button>{row.enabled===true&&<button disabled={busy} onClick={()=>void action('admin-gateway',{Provider:row.provider,Priority:row.priority,Available:false})}>{t('غیرفعال‌سازی','Disable gateway')}</button>}</>
   if(tab==='discounts'&&admin)return <button disabled={busy} onClick={()=>void action('admin-expire-discount',{Discount:row.code})}>{t('پایان تخفیف','Expire discount')}</button>
   if(tab==='orders'&&!admin&&row.payment==='pending'&&data.gateways?.length&&!data.payments?.some(p=>p.sale===row.sale))return <form onSubmit={submit('checkout',{Order:row.sale})}>
     <label>{t('درگاه پرداخت','Payment gateway')}<select name="Provider" required defaultValue=""><option value="" disabled>{t('انتخاب کنید','Choose a provider')}</option><option value="auto">{t('انتخاب خودکار','Automatic')}</option>{data.gateways.map(g=><option key={String(g.provider)}>{String(g.provider)}</option>)}</select></label>
     <button disabled={busy}>{t('انتخاب درگاه','Choose gateway')}</button></form>
   if(tab==='phone_requests'&&admin){
     if(row.decision!=='pending')return <span>{value('decision',row.decision)}</span>
     const decide=(Name:string,label:string)=>{
       if(confirm([label,row.player,row.key_hash,row.expires].join('\n')))
         void action('admin-phone',{Name,Target:row.account,Pair:row.reference,Device:row.key_hash,Ends:row.expires})
     }
     return <div>
       <p>{row.proven?t('مالکیت کلید تأیید شده','Key possession verified'):t('در انتظار اثبات مالکیت در برنامه','Awaiting proof in the app')}</p>
       <button disabled={busy||!row.proven} onClick={()=>decide('approved',t('ثبت گوشی تأیید شود؟','Approve enrollment?'))}>{t('تأیید','Approve')}</button>
       <button disabled={busy} onClick={()=>decide('rejected',t('درخواست رد شود؟','Reject request?'))}>{t('رد درخواست','Reject')}</button>
       <button disabled={busy} onClick={()=>decide('cancelled',t('درخواست لغو شود؟','Cancel request?'))}>{t('لغو درخواست','Cancel request')}</button>
       <button disabled={busy} onClick={()=>void action('download-phone-key',{Pair:row.reference,Device:row.key_hash})}>{t('دریافت کلید عمومی','Download public key')}</button>
     </div>
   }
   if(tab==='phone_requests')return (
     <button disabled={busy} onClick={()=>{
       if(confirm(t('درخواست ثبت گوشی لغو شود؟','Cancel this phone request?')))void action('cancel-phone-key',{Pair:row.reference})
     }}>{t('لغو درخواست','Cancel request')}</button>)
   const Target=row.id
   if(tab==='reservations')return <button disabled={busy} onClick={()=>{
     const message=t('جایگاه اتصال این دستگاه آزاد شود؟ ممکن است بازی در حال اجرا قطع شود.','Free this device’s seat? This may interrupt the current game.')
     if(confirm(message+'\n'+row.device))void action(row.account===account?.ID?'end-play':'admin-end-play',{Target:row.account,Reservation:row.reservation})
   }}>{t('آزاد کردن جایگاه','Free seat')}</button>
   if(tab==='accounts' && row.role==='player'&&account?.Scope!=='subscriptions')return <button disabled={busy} onClick={()=>{if(confirm(t('وضعیت این حساب تغییر کند؟','Change access for this account?')))void action('admin-block',{Target,Blocked:!row.blocked})}}>{row.blocked?t('رفع مسدودی','Unblock'):t('مسدود کردن','Block')}</button>
   if(tab==='enrollments'&&admin&&row.renewal_version)return <button disabled={busy} onClick={()=>{
     if(confirm(t('تمدید گواهی این گره متوقف شود؟ گواهی فعلی تا زمان انقضا معتبر می‌ماند.','Stop renewal for this node? Its existing certificate will remain valid until expiry.')+'\n'+row.node))
       void action('admin-stop-renewal',{Name:row.node,Revision:row.renewal_version})
   }}>{t('توقف تمدید','Stop renewal')}</button>
   if(tab==='tickets'&&!row.resolved&&(admin||row.reply))return <>
     <form onSubmit={submit(admin?'admin-reply':'follow-up',{Target})}><input name="Text" required maxLength={700} aria-label={t('پاسخ','Reply')}/><button disabled={busy}>{t('ارسال','Send')}</button></form>
     {admin&&row.reply&&<button disabled={busy} onClick={()=>void action('admin-resolve',{Target})}>{t('پایان پشتیبانی','Resolve ticket')}</button>}
   </>
   if(tab==='notices'&&!row.delivered&&Number(row.attempts)>=5)return <button disabled={busy} onClick={()=>void action('retry-notice',{Target})}>{t('تلاش دوباره','Retry delivery')}</button>
   if(tab==='relief'&&admin&&row.enabled)return <button disabled={busy} onClick={()=>void action('admin-relief',{Incident:row.incident,Available:false})}>{t('غیرفعال‌سازی','Disable policy')}</button>
   if(tab==='affected'&&admin&&!row.approved)return <button disabled={busy} onClick={()=>{
     if(confirm(t('این اعتبار ثبت شود؟','Apply this service credit?')))void action('admin-approve-relief',{Incident:row.incident,Target:row.account,Revision:row.version})
   }}>{t('تأیید اعتبار','Approve credit')}</button>
   if(tab==='devices'&&!row.revoked&&(admin||row.account===account?.ID))return <>
    {!admin&&row.setup_ready===true&&<button disabled={busy} onClick={()=>void action('phone-setup',{Device:row.fingerprint})}>
     {t('دریافت فایل اتصال','Download phone setup')}
    </button>}
    {!admin&&account&&paid&&(
      row.start_until?
      <button disabled={busy} onClick={()=>void action('cancel-mobile-start',{Device:row.fingerprint})}>{t('لغو مجوز شروع','Cancel approval')}</button>:
      <button disabled={busy} onClick={()=>{
        if(confirm(t('این دستگاه تا پنج دقیقه اجازهٔ رزرو یک جایگاه بازی را داشته باشد؟ خروج از این حساب مجوز استفاده‌نشده را لغو می‌کند.','Allow this device to reserve one game seat within five minutes? Signing out here cancels unused approval.')))
          void action('allow-mobile-start',{Device:row.fingerprint})
      }}>{t('مجوز شروع در اندروید','Approve Android start')}</button>)}
    <button disabled={busy} onClick={()=>{
     if(confirm(t('دسترسی این دستگاه لغو شود؟','Revoke this device?')))void action(row.account===account?.ID?'revoke':'admin-revoke',{Target:row.account,Device:row.fingerprint})
   }}>{t('لغو دسترسی','Revoke')}</button></>
   if(tab==='incidents'&&admin&&row.revision!==3)return <button disabled={busy} onClick={()=>edit(row)}>{row.revision===1?t('شروع پایش','Start monitoring'):t('رفع مشکل','Resolve')}</button>
   if(tab==='plans'&&!admin)return <form onSubmit={submit('order',{Plan:row.code})}><input name="Discount" placeholder={t('کد تخفیف','Discount code')} aria-label={t('کد تخفیف','Discount code')}/><button>{t('ثبت سفارش','Order')}</button></form>
   if(tab==='weights' && row.source!=='rollback' && rows.find(v=>v.pair===row.pair)===row)return <button disabled={busy} onClick={()=>{
     const prior=row.prior??rows.find(v=>v.pair===row.pair&&Number(v.revision)<Number(row.revision))?.weight
     const impact=prior==null?t('وزن قبلی در دسترس نیست.','Previous weight unavailable.'):t('وزن مسیر اصلی','Primary weight')+' '+String(row.weight)+' → '+String(prior)
     if(window.confirm(String(row.pair)+' · '+impact+'\n'+t('نسخهٔ جدیدی ثبت می‌شود. بازگردانی انجام شود؟','This records a new revision. Roll back?')))void action('admin-rollback',{Pair:row.pair,Revision:row.revision})
   }}>{t('بازگردانی','Roll back')}</button>
   return null
 }
 return <>
 <header><strong dir="ltr"><img width="40" height="40" src="/mark.svg" alt=""/>ROUTERX</strong>
 <div><button onClick={()=>{notify("");language(!fa)}}><Languages size={18}/>{t('English','فارسی')}</button>
 {account&&<button disabled={busy} onClick={()=>void action('logout')}><LogOut size={17}/>{t('خروج','Sign out')}</button>}</div></header>
 <div className="notice" role="status">{busy?t('در حال بررسی…','Working…'):message}</div>
 {!account?<section className="entry">
 <article><Orbit/><div className="intro"><small dir="ltr">ROUTERX / GPN</small>
 <h1>{t('مسیر مخصوص','A private route')}<br/><em>{t('بازی تو','for your game')}</em></h1>
 <p>{t('شبکه اختصاصی بازی برای ویندوز و اندروید. فقط بازی‌های تأییدشده از مسیر بازی عبور می‌کنند.','A dedicated gaming network for Windows and Android. Only approved game traffic uses the game route.')}</p></div></article>
 <aside>
 {location.hash==='#owner-setup'||replaceOwner?<OwnerSetup t={t} replacement={replaceOwner}/>:recovery?<><h2>{t('کد بازیابی را نگه دارید','Save your recovery code')}</h2><p>{t('این کد فقط یک بار نمایش داده می‌شود. آن را در جای امن نگه دارید.','This code appears once. Keep it in a safe place.')}</p><code dir="ltr">{recovery}</code><button className="primary" onClick={()=>show('')}>{t('ذخیره کردم','Saved it')}</button></>:
 <><small><ShieldCheck size={18}/>{t('حساب روترایکس','RouterX account')}</small><h2>{mode==='login'?login:mode==='register'?register:reset}</h2>
 <form key={mode} onSubmit={submit(mode)}>
 <label>{t('نام کاربری','Username')}<input name="Name" autoComplete="username" required pattern={"[a-z0-9][a-z0-9_\\-]{2,31}"} dir="ltr" placeholder="player_01"/></label>
 {mode==='register'&&<label>{t('معرف (اختیاری)','Referrer (optional)')}<input name="Referral" dir="ltr"/></label>}
 {mode==='recover'&&<label>{t('کد بازیابی','Recovery code')}<input name="Recovery" type="password" dir="ltr" required/></label>}
 <label>{t('گذرواژه','Password')}<input type="password" name="Password" required minLength={12} dir="ltr" autoComplete={mode==='login'?'current-password':'new-password'} placeholder={t('حداقل ۱۲ نویسه','12 or more characters')}/></label>
 <button disabled={busy} className="primary">{mode==='login'?login:mode==='register'?register:reset}<ArrowUpRight size={19}/></button>
 </form><div className="links">{['login','register','recover'].filter(op=>op!==mode).map(op=><button key={op} disabled={busy} onClick={()=>{setMode(op);notify('')}}>{op==='login'?login:op==='register'?register:reset}</button>)}</div>{mode==='recover'&&<button type="button" onClick={()=>setReplaceOwner(true)}>{t('بازیابی مالک با امین‌ها','Recover owner credentials with trustees')}</button>}</>}
 </aside></section>:<section className="console">
 <div className="bar"><div><small dir="ltr">{admin?'ROUTERX / OPS':'ROUTERX / PLAYER'} · {account.Name}</small>
 <h2>{admin?t('مدیریت شبکه','Network operations'):t('حساب بازی','Game account')}</h2>
 {!admin&&<p>{paid?t('پایان اشتراک ','Active until ')+value('active_until',account.Until):t('اشتراک فعال ندارید','No active subscription')}</p>}</div>
 <button disabled={busy} onClick={()=>{working(true);notify('');load().catch(()=>notify(t('به‌روزرسانی انجام نشد','Refresh failed'))).finally(()=>working(false))}}><RefreshCw size={17}/>{t('به‌روزرسانی','Refresh')}</button></div>
 {!admin&&location.hash==='#staff-identity'&&<IdentityCase t={t} api={api}/> }
 {(account.Role==='admin'||location.hash==='#identity-review')&&<OfficerActions owner={account.Role==='admin'} t={t} api={api}/> }
 {(account.Role==='admin'||location.hash==='#staff-identity')&&<Invitations owner={account.Role==='admin'} t={t} api={api}/> }
 {(account.Role==='admin'||location.hash==='#trustee')&&<TrusteePanel owner={account.Role==='admin'} t={t} api={api}/> }
 {admin&&<AccountSecurity fa={fa} t={t} api={api}/>}
 {admin?<label>{t('دلیل تغییر','Change reason')}
 <select value={reason} onChange={e=>setReason(e.target.value)}>
 <option value="review">{t('بازبینی','Review')}</option><option value="support">{t('درخواست پشتیبانی','Support request')}</option>
 <option value="abuse">{t('جلوگیری از سوءاستفاده','Abuse prevention')}</option><option value="policy">{t('تغییر سیاست','Policy change')}</option>
 <option value="correction">{t('اصلاح اشتباه','Correction')}</option></select></label>:
 <details><summary>{t('دسترسی همکاران','Staff access')}</summary>
 <button disabled={busy} onClick={()=>void action('desk-code',{})}>{t('نمایش کد این نشست','Show session code')}</button>
 {desk&&<bdi dir="ltr">{account.ID} / {desk}</bdi>}</details>}
 {active.length>0&&tab!=='incidents'&&<button className="networkAlert" onClick={()=>{select('incidents');filter('');edit(undefined)}}><RadioTower size={19}/><bdi>{String(active[0][fa?'fa':'en'])}</bdi></button>}
 <nav>{(Object.keys(tabs) as Tab[]).filter(key=>data[key]).map(key=>{
   const [Icon,f,e]=tabs[key]
   return <button key={key} aria-pressed={tab===key} onClick={()=>{edit(undefined);select(key);filter('');notify('')}}><Icon size={17}/>{t(f,e)}</button>
 })}</nav>
 <section className="panel"><div className="bar"><h3>{tabs[tab][fa?1:2]}{tab!=='catalog'&&' · '+visible.length}</h3>
 {tab!=='catalog'&&<input type="search" value={query} aria-label={t('جستجو','Search')} placeholder={t('جستجو در این فهرست','Filter these results')} onChange={e=>filter(e.target.value)}/>}</div>
 {tab==='releases'&&(!channel?<p>{t('سیاست انتشار تنظیم نشده است.','Release policy is not configured.')}</p>:<>
 <p><bdi>{channel} · windows-x64</bdi> · {t('مراحل انتشار برای حساب‌های واجد شرایط','Rollout steps for eligible accounts')} <bdi dir="ltr">5% → 25% → 50% → 100%</bdi></p>
 {!publisher&&(!release||release.state==='cancelled'||release.state==='reverted'||(release.state==='active'&&release.percent===100))&&
 <form onSubmit={submit('admin-release',{Name:'prepare',Channel:channel,Revision:release?.revision||0,Reason:reason})}>
 {input('Target',t('شمارهٔ انتشار امضاشده','Signed sequence'),1,Number.MAX_SAFE_INTEGER)}
 <button disabled={busy}>{t('بررسی و ثبت نسخه','Verify and prepare')}</button></form>}
 {release&&<div className="tools">
 {!publisher&&release.state==='prepared'&&<button disabled={busy} onClick={()=>transition('cancel')}>{t('لغو نسخهٔ پیشنهادی','Cancel candidate')}</button>}
 {publisher&&nextStep!=null&&(release.state==='prepared'||release.state==='active')&&<button disabled={busy} onClick={()=>transition('promote',nextStep)}>{t('انتشار برای ','Promote to ')}{nextStep}%</button>}
 {servingVersion&&(release.state==='prepared'||release.state==='cancelled')&&<button disabled={busy} onClick={()=>transition('halt-live')}>{t('توقف انتشار نسخهٔ فعال ','Halt current rollout ')}{servingVersion}</button>}
 {release.state==='active'&&<button disabled={busy} onClick={()=>transition('halt')}>{t('توقف انتشار','Halt rollout')}</button>}
 {publisher&&release.state==='halted'&&<button disabled={busy} onClick={()=>transition('resume')}>{t('ادامهٔ انتشار','Resume rollout')}</button>}
 {publisher&&(release.state==='active'||release.state==='halted')&&<button disabled={busy} onClick={()=>transition('rollback')}>{t('بازگشت به نسخهٔ ','Roll back to ')}{release.previous}</button>}
 </div>}
 </>)}
 {tab==='journal'&&<button disabled={busy} onClick={()=>void exportHistory()}>{t('دریافت سابقهٔ تغییرات','Export history')}</button>}
 {tab==='staff'&&<form onSubmit={submit('admin-grant')}>
 {input('Target',t('شناسهٔ همکار','Staff account ID'),1,Number.MAX_SAFE_INTEGER)}
 <label>{t('کد نشست برای اعطای دسترسی','Session code for grant')}<input name="Code" dir="ltr" maxLength={24}/></label>
 <label>{t('دسترسی یک‌ساعته','One-hour permission')}<select name="Scope">
 <option value="revoke">{t('لغو دسترسی','Revoke access')}</option>
 <option value="publisher">{t('تأیید انتشار','Release publisher')}</option>
 <option value="catalog-review">{t('بازبینی بازی‌ها','Game reviewer')}</option>
 <option value="users">{t('حساب‌ها','Accounts')}</option><option value="subscriptions">{t('اشتراک‌ها','Subscriptions')}</option>
 <option value="devices">{t('دستگاه‌ها','Devices')}</option><option value="support">{t('پشتیبانی','Support')}</option>
 <option value="billing">{t('صورتحساب','Billing')}</option><option value="referrals">{t('معرفی دوستان','Referrals')}</option>
 <option value="audit">{t('بازبینی تغییرات','Audit')}</option></select></label>
 <button disabled={busy}>{t('ثبت دسترسی','Apply permission')}</button></form>}
 {tab==='accounts'&&account.Scope!=='users'&&<form onSubmit={submit('admin-subscription')}>
 {input('Target',t('شناسهٔ بازیکن','Player ID'),1,Number.MAX_SAFE_INTEGER)}
 {input('Days',t('روزهای جبرانی','Credit days'),1,31)}
 <button disabled={busy}>{t('تمدید اشتراک','Extend subscription')}</button></form>}
 {tab==="phone_requests"&&admin&&data.phone_policy?.[0]&&<form key={String(data.head?.[0]?.version)} onSubmit={submit('admin-phone-policy')}>
   <label>{t('مهلت درخواست به ثانیه','Request lifetime in seconds')}<input type="number" name="Seconds" required min={300} max={86400} defaultValue={Number(data.phone_policy[0].request_seconds)}/></label>
   <label>{t('مهلت صدور پس از تأیید به ثانیه','Issuance window in seconds')}<input type="number" name="MinimumSeconds" required min={60} max={3600} defaultValue={Number(data.phone_policy[0].approval_seconds)}/></label>
   <button disabled={busy}>{t('ذخیره برای درخواست‌های بعدی','Save for future requests')}</button>
 </form>}
 {tab==="phone_requests"&&<aside className="pairing">
   <strong>{admin?t('بررسی هویت گوشی','Verify phone identity'):t('ثبت گوشی شخصی','Register a personal phone')}</strong>
   <p>{admin?t('پیش از صدور گواهی، هویت بازیکن و اثر انگشت کلید را جداگانه بررسی کنید.','Confirm the player and key fingerprint independently before issuing a certificate.'):
    t('در برنامه، کلید عمومی دستگاه را ذخیره و فقط همان فایل را ارسال کنید. مهلت درخواست را در جدول ببینید. مالکیت کلید را از برنامه تأیید کنید. پس از تأیید، فایل اتصال را از بخش دستگاه‌ها بگیرید.',
    'Use Save device public key in RouterX. Submit only that file. Check the displayed deadline and prove key possession in the app. After approval, open Devices to download setup.')}</p>
   {!admin&&!rows.length&&<form onSubmit={event=>{
     event.preventDefault()
     const form=event.currentTarget
     void action('submit-phone-key',{Public:new FormData(form).get('Public')},form)
   }}>
    <label>{t('کلید عمومی گوشی','Phone public key')}<input type="file" name="Public" required disabled={busy}/></label>
    <button className="primary" disabled={busy}>{t('ارسال کلید عمومی','Submit public key')}</button>
   </form>}
 </aside>}
 {tab==="devices"&&!admin&&setup&&<aside className="pairing" role="region" aria-live="polite" aria-label={t('اتصال گوشی','Phone setup')}>
   <strong>{t('کد تأیید گوشی','Phone verification code')}</strong>
   <code dir="ltr">{setup.code}</code>
   <p>{t('در برنامه «افزودن گوشی» را بزنید و فایل routerx-phone.json را باز کنید. فقط کد همین صفحه را وارد کنید. پس از اتصال، فایل را حذف کنید.',
'In RouterX, choose Add this phone and open routerx-phone.json. Enter only the code on this page. Delete the file after setup.')}</p>
   <button onClick={()=>setSetup(undefined)}>{t('پنهان کردن کد','Hide code')}</button>
 </aside>}
 {tab==="devices"&&!admin&&<p>{t('فقط دستگاه اندرویدی خود را تأیید کنید. برای رزرو، بازی نصب‌شده و مسیر سازگار لازم است.','Approve only your own Android device. Booking requires an installed game with a matching route.')}</p>}
 {tab==="reservations"&&<p>{t('این فهرست جایگاه‌های رزروشده را در زمان آخرین به‌روزرسانی نشان می‌دهد. تخصیص رله نشانهٔ جریان ترافیک نیست. آزاد کردن جایگاه دستگاه را حذف نمی‌کند. رلهٔ آفلاین ممکن است تا انقضا فعال بماند.','Seats reserved at the last refresh. Relay assignments do not confirm active traffic. Freeing a seat keeps the device registered. An offline relay may continue until expiry.')}</p>}
 {tab==="enrollments"&&<p>{t("برای قطع دسترسی فوری، تخصیص مسیر امضاشده را نیز لغو کنید. فعال‌سازی تمدید به تأیید جداگانه نیاز دارد.","Withdraw the signed route assignment separately to remove access. Enabling renewal requires separate operator approval.")}</p>}
 {tab==='catalog'&&admin&&<CatalogUpload key={String(rows[0]?.revision)} reviewer={account.Scope==='catalog-review'} {...{fa,busy,working,notify}} refresh={()=>load()}/>}
 {tab==='link_health'&&admin&&<div className="healthSummary">
   <div><small>{t('گزارش تازه','Fresh reports')}</small><strong>{rows.filter(row=>row.link!=='missing'&&row.link!=='stale').length} / {rows.length}</strong></div>
   <div><small>{t('دست‌دهی در ۱۵۰ ثانیه گذشته','Handshake within 150s of check')}</small><strong>{rows.filter(row=>row.link==='recent').length}</strong></div>
   <p>{t('این گزارش‌ها از عامل هر گره دریافت می‌شوند و پس از ۱۵ ثانیه اعتبار ندارند. برای دریافت آخرین وضعیت، به‌روزرسانی کنید. دست‌دهی کیفیت بازی را نشان نمی‌دهد.','Agents report local WireGuard state. Reports expire after 15 seconds. Refresh for the latest readings. A handshake alone cannot establish game quality.')}</p>
 </div>}
 {admin&&['topology','weights','incidents'].includes(tab)&&<Operations key={JSON.stringify([tab,data.operations?.[0]?.observed,data.topology?.[0]?.generation])} data={data} busy={busy} tab={tab} links={linkLabels} api={api} fa={fa} navigate={name=>{edit(undefined);select(name);filter('');notify('')}}/>}
 {tab==='weights'&&admin&&<p>{t('وزن مسیر اصلی و مهم‌ترین عامل اختلاف امتیاز در زمان تصمیم‌گیری نمایش داده می‌شود. بازگردانی فقط وزن را تغییر می‌دهد.','Primary weights and the leading score difference at decision time. Rollback restores the prior weight and preserves the review.')}</p>}
 {tab==="topology"&&admin&&(rows.length?<RouteInspector key={String(rows[0].generation)} rows={rows} fa={fa} health={new Map(data.link_health.map(row=>[String(row.node),linkLabels[String(row.link)]?.[fa?0:1]||'—']))}/>:<p role="alert">{t('طرح امضاشده معتبر در دسترس نیست. اطلاعات شبکه را به‌روز کنید.','No current signed plan. Refresh the network data.')}</p>)}
 <div className="scroll">{visible.length?<table><thead><tr>{keys.map(k=><th key={k}>{tab==='incidents'&&k==='revision'?t('وضعیت','Status'):fa?fields[k]||k:k.replace('_',' ')}</th>)}<th/></tr></thead>
 <tbody>{visible.map((row,i)=><tr key={JSON.stringify([row.reservation,row.id,row.code,row.revision,row.fingerprint,i])}>{keys.map(k=><td key={k} data-field={tab==='incidents'&&k==='revision'?t('وضعیت','Status'):fa?fields[k]||k:k.replace('_',' ')}><bdi>{value(k,row[k])}</bdi></td>)}<td className="tools">{controls(row)}</td></tr>)}</tbody></table>:<p>{t('موردی پیدا نشد','No matching records')}</p>}</div>
 {tab==='incidents'&&admin&&<form key={String(editing?.id)} onSubmit={submit('admin-publish',editing?{Target:editing.id,Revision:editing.revision}:{})}>
 <label>{t('پیام عمومی فارسی','Public Persian update')}<input name="Persian" maxLength={240} dir="rtl" required/></label>
 <label>{t('پیام عمومی انگلیسی','Public English update')}<input name="English" maxLength={240} dir="ltr" required/></label>
 <button disabled={busy} className="primary">{!editing?t('انتشار اختلال','Publish incident'):editing.revision===1?t('انتشار گزارش پایش','Publish monitoring update'):t('اعلام رفع مشکل','Publish resolution')}</button>
 {editing&&<button type="button" onClick={()=>edit(undefined)}>{t('انصراف','Cancel')}</button>}</form>}
 {tab==='tickets'&&!admin&&<form onSubmit={submit('ticket')}><label>{t('پیام جدید','New request')}<input name="Text" required maxLength={700}/></label>
 <label>{t('ارسال کد عیب‌یابی (اختیاری)','Share diagnostic code (optional)')}<select name="Diagnostic">
 <option value="">{t('ارسال نشود','Do not share')}</option><option value="connect_timeout">{t('پایان مهلت اتصال','Connection timeout')}</option>
 <option value="profile_expired">{t('پایان اعتبار نمایه','Expired profile')}</option><option value="lease_busy">{t('جایگاه اشغال است','Seat busy')}</option>
 </select></label><p>{t('رمز، کد بازیابی یا گزارش شبکه را نفرستید.','Keep passwords, recovery codes and network logs out of your message.')}</p>
 <button className="primary">{t('ارسال درخواست','Send request')}</button></form>}
 {tab==='relief'&&admin&&<form onSubmit={submit('admin-relief',{Available:true})}>
 {input('Incident',t('شناسه اختلال رفع‌شده','Resolved incident ID'),1,Number.MAX_SAFE_INTEGER)}
 {input('MinimumSeconds',t('حداقل مدت اختلال به ثانیه','Minimum outage seconds'),0,Number.MAX_SAFE_INTEGER)}
 {input('Seconds',t('اعتبار به ثانیه','Credit seconds'),1,9223372036)}
 <button disabled={busy}>{t('فعال‌سازی برای این اختلال','Enable for incident')}</button></form>}
 {tab==='affected'&&admin&&<form onSubmit={submit('admin-preview-relief')}>
 {input('Incident',t('شناسه اختلال','Incident ID'),1,Number.MAX_SAFE_INTEGER)}
 {input('Target',t('شناسه حساب آسیب‌دیده','Affected account ID'),1,Number.MAX_SAFE_INTEGER)}
 <button disabled={busy}>{t('بررسی شرایط','Preview eligibility')}</button></form>}
 {tab==='campaign'&&admin&&<>
 <form onSubmit={submit('admin-campaign',{Available:true})}>
 <label>{t('شروع به وقت محلی','Local start')}<input type="datetime-local" name="Starts" required/></label>
 <label>{t('پایان به وقت محلی','Local end')}<input type="datetime-local" name="Ends" required/></label>
 <label>{t('طرح مشمول (اختیاری)','Eligible plan (optional)')}<input name="Plan" dir="ltr"/></label>
 {input('Toman',t('حداقل خرید به تومان','Minimum Toman'),1,1000000000)}
 {input('Inviter',t('روزهای پاداش معرف','Inviter days'),0,106751)}
 {input('Invited',t('روزهای پاداش کاربر جدید','Invitee days'),0,106751)}
 {input('Monthly',t('سقف ماهانه برای هر معرف','Monthly limit per inviter'),1,2147483647)}
 <button disabled={busy}>{t('ذخیره و فعال‌سازی','Save and enable')}</button></form>
 <button disabled={busy} onClick={()=>void action('admin-campaign',{Available:false})}>{t('غیرفعال کردن پاداش','Disable rewards')}</button></>}
 {((tab==='refunds'&&(account?.Scope==='billing'||(account?.Role==='admin'&&data.refund_policy?.[0]?.single_owner===true)))||(tab==='tickets'&&account?.Scope==='support'))&&
 <form onSubmit={submit(account?.Role==='admin'?'admin-refund-own':account?.Scope==='billing'?'admin-refund-initiate':'admin-refund-submit')}>
 <label>{t('شناسه سفارش برای بازپرداخت کامل','Order ID for full refund')}<input required dir="ltr" name="Order"/></label>
 {input('Toman',t('مبلغ کامل (تومان)','Full amount (Toman)'),1,Number.MAX_SAFE_INTEGER)}
 <label>{t('دلیل بازپرداخت','Refund reason')}<select name="RefundReason" required defaultValue="">
 <option disabled value="">{t('دلیل را انتخاب کنید','Select reason')}</option>
 <option value="duplicate">{t('پرداخت تکراری','Duplicate payment')}</option>
 <option value="service">{t('مشکل سرویس','Service issue')}</option>
 <option value="purchase_error">{t('اشتباه در خرید','Purchase error')}</option>
 <option value="customer_request">{t('درخواست مشتری','Customer request')}</option></select></label>
 <button disabled={busy}>{t('ثبت برای بررسی','Submit for review')}</button></form>}
 {tab==='notice_history'&&account?.Role==='admin'&&route&&<>
 <form key={String(route.revision)} onSubmit={submit('admin-notice-policy')}>
 <h3>{t('تحویل اعلان‌ها','Notification delivery')}</h3>
 <p>{t('اعلان‌های حیاتی همیشه در صندوق داخلی ثبت می‌شوند. کانال‌های بیرونی به سرویس تأییدشده نیاز دارند.','Critical alerts always stay in the inbox. External channels require a verified service.')}</p>
 {(['Channel','Fallback'] as const).map(key=><label key={key}>{key==='Channel'?t('کانال اصلی','Primary channel'):t('کانال جایگزین','Fallback channel')}
 <select name={key} defaultValue={String(route[key.toLowerCase()])}>
 <option value="inbox">{t('صندوق داخلی','Inbox')}</option><option value="email">{t('ایمیل','Email')}</option>
 <option value="sms">{t('پیامک','SMS')}</option><option value="push">{t('اعلان دستگاه','Push')}</option></select></label>)}
 <label>{t('گیرندگان مجاز','Authorized recipients')}<select name="Audience" defaultValue={String(route.audience)}>
 <option value="owner">{t('مالک','Owner')}</option><option value="owner_finance">{t('مالک و مالی برای رویدادهای مجاز','Owner and finance for permitted events')}</option></select></label>
 <label>{t('پیام فارسی بدون اطلاعات مالی','Persian message without financial data')}<input name="Persian" dir="rtl" maxLength={240} required defaultValue={String(route.fa)}/></label>
 <label>{t('پیام انگلیسی بدون اطلاعات مالی','English message without financial data')}<input name="English" dir="ltr" maxLength={240} required defaultValue={String(route.en)}/></label>
 {([['DailyReport','daily',t('گزارش روزانه','Daily report')],['WeeklyReport','weekly',t('گزارش هفتگی','Weekly report')],
 ['MonthlyReport','monthly',t('گزارش ماهانه','Monthly report')],['ActivitySummary','summary',t('خلاصه فعالیت','Activity summary')],
 ['AnalyticsReport','analytics',t('گزارش تحلیلی','Analytics report')],['NearLimit','near_limit',t('هشدار مصرف ۹۰ درصد','90% usage warning')]] as const).map(([name,key,label])=>
 <label key={name}><input type="checkbox" name={name} defaultChecked={Boolean(route[key])}/>{label}</label>)}
 {([['ScheduleMinute','schedule_minute',t('زمان گزارش، دقیقه از نیمه‌شب','Report time, minutes after midnight'),0,1439],
 ['QuietStart','quiet_start',t('شروع سکوت، دقیقه از نیمه‌شب','Quiet start, minutes after midnight'),0,1439],
 ['QuietEnd','quiet_end',t('پایان سکوت، دقیقه از نیمه‌شب','Quiet end, minutes after midnight'),0,1439],
 ['RepeatMinutes','repeat_minutes',t('فاصله یادآوری (دقیقه)','Reminder interval (minutes)'),1,43200],
 ['Reminders','reminders',t('تعداد یادآوری','Reminder count'),0,20]] as const).map(([name,key,label,min,max])=>
 <label key={name}>{label}<input type="number" required name={name} min={min} max={max} defaultValue={Number(route[key])}/></label>)}
 <button disabled={busy}>{t('تأیید و ذخیره تنظیمات','Authenticate and save settings')}</button></form>
 <button disabled={busy} onClick={()=>void action('admin-notice-test')}>{t('ارسال اعلان آزمایشی','Send test alert')}</button></>}
 {tab==='gateways'&&account?.Role==='admin'&&trial&&<section>
 <h2>{t('دورهٔ آزمایشی','Free trial')}</h2>
 <p>{t('دوره‌های اعطاشده','Grants')} {String(trial.grants)} · {t('تبدیل به خرید','Conversions')} {String(trial.conversions)}</p>
 <form key={'trial-'+trial.revision} onSubmit={submit('admin-trial-policy')}>
 <label>{t('حجم دوره (صفر یعنی نامحدود)','Trial volume (zero for unlimited)')}
 <input required type="number" name="TrialVolume" min={0} max={9000000000} defaultValue={Number(trial.quota_mb)}/></label>
 <label>{t('واحد حجم','Volume unit')}<select name="TrialUnit"><option>MB</option><option>GB</option></select></label>
 <label><input type="checkbox" name="Available" defaultChecked={trial.enabled===true}/>{t('فعال در بازهٔ تعیین‌شده','Enable during this window')}</label>
 <label>{t('شروع به وقت محلی','Local start')}<input required name="Starts" type="datetime-local" defaultValue={trialTime(trial.starts)}/></label>
 <label>{t('پایان به وقت محلی','Local end')}<input required name="Ends" type="datetime-local" defaultValue={trialTime(trial.ends)}/></label>
 {([
 ['TrialWarnFirst','warn_first',t('هشدار اول مصرف (درصد)','First usage warning (%)')],
 ['TrialWarnLast','warn_last',t('هشدار دوم مصرف (درصد)','Second usage warning (%)')],
 ['TrialMinutes','minutes',t('مدت به دقیقه','Duration in minutes')],
 ['TrialDevices','devices',t('سقف دستگاه','Device limit')],
 ['Seats','seats',t('بازی هم‌زمان','Concurrent games')],
 ['TrialDaily','daily',t('سقف روزانه','Daily cap')],
 ['TrialMonthly','monthly',t('سقف ماهانه','Monthly cap')],
 ['TrialLifetime','lifetime',t('سقف کل','Lifetime cap')],
 ['TrialThreshold','threshold',t('آستانهٔ بررسی دستگاه مشترک','Shared device review threshold')],
 ['TrialRetention','retention',t('نگهداری نشانه‌ها به روز','Signal retention in days')]
 ] as const).map(([name,field,label])=><label key={name}>{label}
 <input required name={name} type="number" min={field==='retention'?30:1} max={field==='retention'?180:field==='devices'||field==='seats'?10:undefined} defaultValue={Number(trial[field])||undefined}/></label>)}
 <button disabled={reason!=='policy'}>{t('ذخیره با دلیل «سیاست»','Save with policy reason')}</button>
 </form>
 {data.trial_queue?.map(item=><article key={String(item.account)}>
 <p>{t('درخواست بررسی حساب','Account review request')} #{String(item.account)}</p>
 {([true,false] as const).map(allow=><form key={String(allow)} onSubmit={submit('admin-trial-review',{Target:item.account,Available:allow})}>
 <button disabled={!['review','support','abuse'].includes(reason)}>{allow?t('تأیید استثنا','Approve exception'):t('رد درخواست','Decline request')}</button>
 </form>)}
 </article>)}
 </section>}
 {tab==='gateways'&&account?.Role==='admin'&&data.refund_policy?.[0]&&
 <form key={String(data.refund_policy[0].revision)} onSubmit={submit('admin-refund-policy')}>
 <h3>{t('سیاست بازپرداخت','Refund policy')}</h3>
 <label><input type="checkbox" name="SingleOwner" defaultChecked={data.refund_policy[0].single_owner===true}/>
 {t('فعال‌سازی استثنای تک‌مالک برای مبالغ عادی زیر سقف','Allow single-owner approval for ordinary refunds below all limits')}</label>
 {refundCapacity&&<section aria-label={t('ظرفیت بازپرداخت','Refund capacity')}>
 {(['Day','Month'] as const).map(period=>{
   const used=Number(refundCapacity[period+'Used']),limit=Number(refundCapacity[period+'Limit'])
   const count=Number(refundCapacity[period+'Count']),max=Number(refundCapacity[period+'Max'])
   return <div key={period}><strong>{period==='Day'?t('روز مالی','Financial day'):t('ماه مالی','Financial month')}</strong>
   <p>{t('مصرف و رزرو','Used and reserved')} {money(used)} · {t('باقی‌مانده','Remaining')} {money(Math.max(0,limit-used))}</p>
   <p>{t('تعداد مصرف‌شده','Count used')} {count} · {t('تعداد باقی‌مانده','Count remaining')} {Math.max(0,max-count)}</p>
   <p>{t('پایان دوره','Period end')} <bdi>{String(refundCapacity[period+'End'])}</bdi></p>
   <p>{t('آزادسازی بعدی مبالغ قطعی','Next confirmed capacity release')} <bdi>{refundCapacity[period+'Release']?String(refundCapacity[period+'Release']):t('زمان قطعی ندارد','None scheduled')}</bdi></p></div>
 })}
 <p>{t('رزروهای تعیین‌تکلیف‌نشده در پایان دوره آزاد نمی‌شوند.','Unresolved reservations remain held across periods.')}</p>
 </section>}
 <label>{t('تقویم مالی','Financial calendar')}<select required name="CalendarName" defaultValue={String(data.refund_policy[0].calendar_name)}>
 <option value="jalali">{t('هجری شمسی','Jalali')}</option><option value="gregorian">{t('میلادی','Gregorian')}</option></select></label>
 <label>{t('منطقه زمانی','Time zone')}<input required name="ZoneName" dir="ltr" maxLength={64} defaultValue={String(data.refund_policy[0].zone_name)}/></label>
 <p>{t('صفر یعنی تعیین نشده و مجوز نامحدود نمی‌دهد. تغییرات فقط برای درخواست‌های جدید است.','Zero means unset and never grants unlimited access. Changes apply only to new requests.')}</p>
 {([
 ['StartMinute','start_minute',t('شروع روز مالی (دقیقه پس از نیمه‌شب)','Day start (minutes from midnight)'),0,1439],
 ['NormalMinutes','normal_minutes',t('اعتبار عادی (دقیقه)','Regular validity (minutes)'),15,4320],
 ['SensitiveMinutes','sensitive_minutes',t('اعتبار حساس (دقیقه)','Sensitive validity (minutes)'),15,4320],
 ['HighToman','high_toman',t('آستانه مبلغ بالا (تومان)','High-value threshold (Toman)'),0,Number.MAX_SAFE_INTEGER],
 ['TransactionToman','transaction_toman',t('سقف هر تراکنش (تومان)','Transaction limit (Toman)'),0,Number.MAX_SAFE_INTEGER],
 ['DailyToman','daily_toman',t('سقف روزانه (تومان)','Daily limit (Toman)'),0,Number.MAX_SAFE_INTEGER],
 ['MonthlyToman','monthly_toman',t('سقف ماهانه (تومان)','Monthly limit (Toman)'),0,Number.MAX_SAFE_INTEGER],
 ['DailyCount','daily_count',t('حداکثر تعداد روزانه','Daily count limit'),0,2147483647],
 ['MonthlyCount','monthly_count',t('حداکثر تعداد ماهانه','Monthly count limit'),0,2147483647]
 ] as const).map(([name,field,label,min,max])=><label key={name}>{label}
 <input name={name} type="number" dir="ltr" required min={min} max={max} defaultValue={Number(data.refund_policy[0][field])}/></label>)}
 <button disabled={busy}>{t('تأیید و ذخیره سیاست','Authenticate and save policy')}</button></form>}
 {tab==='gateways'&&admin&&<form onSubmit={submit('admin-checkout-policy')}>
 <label>{t('دامنهٔ تنظیمات','Policy scope')}<select name="Provider" value={policyScope} onChange={e=>setPolicyScope(e.target.value)}>
 <option value="global">{t('پیش‌فرض همهٔ درگاه‌ها','Global defaults')}</option>
 {data.gateways.map(g=><option key={String(g.provider)}>{String(g.provider)}</option>)}</select></label>
 {(['ReservationMinutes','ContinuationMinutes'] as const).map(key=><label key={key}>
 {key==='ReservationMinutes'?t('مهلت رزرو (دقیقه)','Reservation minutes'):t('مهلت ادامهٔ پرداخت (دقیقه)','Continuation minutes')}
 <select name={key} required defaultValue=""><option disabled value="">{t('انتخاب کنید','Select duration')}</option>
 <option value="0">{t('ارث‌بری از پیش‌فرض برای این درگاه','Inherit default for this provider')}</option>
 {Array.from({length:56},(_,i)=><option value={i+5} key={i}>{(i+5).toLocaleString(fa?'fa-IR':'en-US')}</option>)}</select></label>)}
 <fieldset key={policyScope}>
 {policyScope==='global'?<>
 <label>{t('سقف تلاش مجدد','Retry limit')}<input type="number" name="RetryLimit" required min={0} max={3} defaultValue={Number(policyRow?.retry_limit??3)}/></label>
 <label>{t('فاصلهٔ تلاش (ثانیه)','Retry interval in seconds')}<input type="number" name="RetrySeconds" required min={10} max={300} defaultValue={Number(policyRow?.retry_seconds??10)}/></label>
 <label><input type="checkbox" name="SuggestAlternative" defaultChecked={policyRow?.suggest_alternative!==false}/>{t('پیشنهاد درگاه جایگزین','Suggest an alternative gateway')}</label>
 </>:<>
 {([['FailureThreshold','failure_threshold',1,10],['CooldownSeconds','cooldown_seconds',10,3600],['MinToman','min_toman',0,1000000000000],['MaxToman','max_toman',0,1000000000000],['FeeBps','fee_bps',0,10000]] as const).map(([name,key,min,max])=><label key={name}>{fa?fields[key]:key.replaceAll('_',' ')}<input type="number" required name={name} min={min} max={max} defaultValue={Number(policyRow?.[key]??min)}/></label>)}
 <label>{t('پلتفرم','Platform')}<select name="Platform" defaultValue={String(policyRow?.surface??'all')}><option value="all">{t('همه','All')}</option><option value="web">{t('وب','Web')}</option><option value="windows">Windows</option><option value="android">Android</option></select></label>
 <label>{t('کانال انتشار','Distribution')}<select name="Channel" defaultValue={String(policyRow?.distribution??'direct')}><option value="direct">{t('مستقیم','Direct')}</option><option value="store">{t('فروشگاه (تا تأیید غیرفعال)','Store (disabled pending approval)')}</option></select></label>
 </>}
 </fieldset>
 <button disabled={busy}>{t('ذخیره برای پرداخت‌های جدید','Save for new checkouts')}</button></form>}
 {tab==='gateways'&&admin&&<form onSubmit={submit('admin-gateway',{Available:true})}>
 <label>{t('شناسه درگاه','Provider ID')}<input name="Provider" required dir="ltr"/></label>{input('Priority',t('اولویت','Priority'),0,2147483647)}
 <button disabled={busy}>{t('فعال‌سازی درگاه','Enable gateway')}</button></form>}
 {tab==='plans'&&admin&&<>
 <form onSubmit={submit('admin-plan',{Available:true})}><label>{t('نام طرح','Plan code')}<input dir="ltr" name="Plan" required/></label>{input('Days',t('روز','Days'))}{input('Seats',t('اتصال هم‌زمان','Seats'),1,10)}{input('Toman',t('تومان','Toman'),1,1000000000)}
 <label>{t('دوره','Term')}<select name="Months" onChange={e=>{
   const days=e.currentTarget.form?.elements.namedItem('Days')
   if(days instanceof HTMLInputElement){days.disabled=e.currentTarget.value!=='0';days.required=!days.disabled}
 }}><option value="0">{t('بر اساس روز','Use days')}</option>{[1,3,6,12].map(n=><option key={n} value={n}>{n} {t('ماه','month(s)')}</option>)}</select></label>
 <button className="primary">{t('ذخیره طرح','Save plan')}</button></form>
 <form onSubmit={submit('admin-discount')}><label>{t('کد تخفیف','Discount code')}<input dir="ltr" name="Discount" required/></label>{input('Percent',t('درصد','Percent'),1,95)}{input('Days',t('روز','Days'))}<button>{t('ساخت تخفیف','Create discount')}</button></form></>}
 </section></section>}
 </>
}
createRoot(document.getElementById('root')!).render(<App/>)
