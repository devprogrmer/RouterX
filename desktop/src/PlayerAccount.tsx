import AccountCenter from './AccountCenter'
import {invoke} from '@tauri-apps/api/core'
import {useEffect,useRef,useState,type FormEvent} from 'react'

type Summary={active:boolean,until:number,seats:number,devices:number,leases:number,open:number,pending?:number|null,undelivered?:number|null,lastPayment?:'paid'|'pending'|'reversed'|null,lastToman?:string|null}
type Usage={enabled:boolean,more:boolean,games:{game:string,week:string,month:string}[]}
type Notice={ID:number,English:string,Persian:string}
type Mode='login'|'register'|'recover'
type Result={state:'guest',host:string}|{state:'player',host:string,name:string}|
  {state:'unconfigured'}|{state:'recovery',code:string}

export default function PlayerAccount({fa,lock,support=false}:{fa:boolean,lock:(pending:boolean)=>void,support?:boolean}){
 const t=(en:string,ir:string)=>fa?ir:en
 const [mode,choose]=useState<Mode>('login')
 const [result,display]=useState<Result>()
 const [error,warn]=useState('')
 const [busy,working]=useState(false)
 const [usage,showUsage]=useState<Usage>()
 const [overview,details]=useState<Summary>()
 const [notices,showNotices]=useState<Notice[]>()
 const [sent,confirmSent]=useState(false)
 const num=(n:number)=>n.toLocaleString(fa?'fa':'en')
 const pending=useRef(false)
 const title=useRef<HTMLHeadingElement>(null)
 const actions={login:t('Sign in','ورود'),register:t('Create account','ساخت حساب'),recover:t('Reset password','بازنشانی گذرواژه')}
 const host=result&&'host' in result?result.host:undefined
 const errors:Record<string,string>={
   enrollment:t('Device setup could not finish. Check your connection and retry. If all five slots are in use, remove an old device from another signed-in session.','ثبت دستگاه کامل نشد. اتصال را بررسی کنید و دوباره تلاش کنید. اگر پنج دستگاه ثبت شده است، از یک نشست فعال دیگر دستگاه قدیمی را حذف کنید.'),
   invalid:t('Check the username, password length and recovery code.','نام کاربری، طول گذرواژه و کد بازیابی را بررسی کنید.'),
   denied:t('The service declined this request. Check the details and try again.','سرویس درخواست را نپذیرفت. مشخصات را بررسی کنید و دوباره تلاش کنید.'),
   limited:t('Too many requests. Wait a minute before trying again.','تعداد درخواست‌ها زیاد است. یک دقیقه دیگر دوباره تلاش کنید.'),
   local:t('Signed out here. The server could not confirm sign-out.','در این دستگاه خارج شدید. سرور خروج را تأیید نکرد.'),
   changed:t('The account server changed. Check it again before signing in.','سرور حساب تغییر کرد. پیش از ورود، آن را دوباره بررسی کنید.')
 }
 async function send(action:Mode|'status'|'logout'|'history'|'enablehistory'|'erasehistory'|'summary'|'ticket'|'inbox'|'ack',form?:HTMLFormElement,target?:number){
   if(pending.current)return
   pending.current=true
   working(true);lock(true);warn('')
   showUsage(undefined);details(undefined);confirmSent(false)
   if(action!=='ack')showNotices(undefined)
   const input=action.endsWith('history')||action==='summary'||action==='inbox'||action==='ack'?{action,expected:host,target}:form?{action,expected:host,...Object.fromEntries(new FormData(form))}:{action}
   if(action!=='ticket')form?.reset()
   try{
     const response=await invoke<Result|{state:'history',data:Usage}|{state:'overview',data:Summary}|{state:'sent'}|{state:'inbox',notices:Notice[]}|{state:'acknowledged'}>('account',{input})
     if(response.state==='history'){showUsage(response.data);return}
     if(response.state==='inbox'){showNotices(response.notices);return}
     if(response.state==='acknowledged'){showNotices(rows=>rows?.filter(row=>row.ID!==target));return}
     if(response.state==='overview'){details(response.data);return}
     if(response.state==='sent'){form?.reset();confirmSent(true);return}
     display(response)
     choose('login')
   }catch(e){
     if(action==='status'||action==='logout'||e==='changed'||e==='denied'&&(action==='ack'||action.endsWith('history'))){
       display(undefined);showNotices(undefined)
     }
     if(action==='ticket'){
       warn(t('Delivery unconfirmed. Check your tickets before resending.','ارسال تأیید نشد. پیش از ارسال دوباره، درخواست‌ها را بررسی کنید.'))
       return
     }
     warn(errors[String(e)]??t('Account service unavailable. Check your connection before retrying.','سرویس حساب در دسترس نیست. پیش از تلاش دوباره، اتصال را بررسی کنید.'))
   }finally{
     pending.current=false;working(false);lock(false)
     requestAnimationFrame(()=>{
       const ticket=title.current?.closest('.playerAccount')?.querySelector<HTMLTextAreaElement>('textarea')
       if(support&&ticket&&action==='status')ticket.focus()
       else title.current?.focus()
     })
   }
 }
 useEffect(()=>{
   // Never automatically replay submitted credentials or mutations.
   void send('status')
 },[])
 function submit(event:FormEvent<HTMLFormElement>){
   event.preventDefault()
   void send(mode,event.currentTarget)
 }
 return <section className="playerAccount" aria-busy={busy}>
   <h4 tabIndex={-1} ref={title}>{result?.state==='guest'?actions[mode]:t('Player account','حساب بازیکن')}</h4>
   {host&&<small>{t('Account server','سرور حساب')} · <bdi dir="ltr">{host}</bdi></small>}
   {busy&&<p role="status">{t('Checking with the service…','در حال بررسی درخواست…')}</p>}
   {error&&<p role="alert">{error}</p>}
   {result?.state==='unconfigured'&&<p>{t('No account server is configured on this device. Contact your administrator.','سرور حساب روی این دستگاه تنظیم نشده است. با مدیر سامانه تماس بگیرید.')}</p>}
   {(!result||result.state==='unconfigured')&&!busy&&<button onClick={()=>void send('status')}>{t('Check again','بررسی دوباره')}</button>}
   {result?.state==='guest'&&<form key={mode} onSubmit={submit} autoComplete="off">
     <label>{t('Username','نام کاربری')}
       <input dir="ltr" name="name" autoComplete="username" required minLength={3} maxLength={32} pattern="[a-z0-9][a-z0-9_\x2d]{2,31}" aria-describedby="accountName"/>
     </label>
     <small id="accountName">{t('3–32 lowercase English letters, digits, hyphens or underscores. Start with a letter or digit.','۳ تا ۳۲ نویسه شامل حروف کوچک انگلیسی، رقم، خط تیره یا زیرخط. با حرف یا رقم شروع کنید.')}</small>
     {mode==='register'&&<label>{t('Referral code (optional)','کد معرفی (اختیاری)')}
       <input name="referral" dir="ltr" autoComplete="off" maxLength={23} pattern="RX[.][0-9a-f]{20}"/>
     </label>}
     {mode==='recover'&&<label>{t('Recovery code','کد بازیابی')}
       <input name="recovery" dir="ltr" type="password" autoComplete="off" maxLength={64} pattern="[a-f0-9]{64}" required/>
     </label>}
     <label>{mode==='recover'?t('New password','گذرواژهٔ جدید'):t('Password','گذرواژه')}
       <input name="password" dir="auto" type="password" autoComplete={mode==='login'?'current-password':'new-password'} maxLength={256} required aria-describedby="passwordHelp"/>
     </label>
     <small id="passwordHelp">{t('Use 12–256 bytes in UTF-8.','طول گذرواژه باید بین ۱۲ تا ۲۵۶ بایت در UTF-8 باشد.')}</small>
     <button className="primary" type="submit" disabled={busy}>{actions[mode]}</button>
     <div>{(Object.keys(actions) as Mode[]).filter(key=>key!==mode).map(key=>
       <button type="button" disabled={busy} key={key} onClick={()=>{choose(key);warn('');title.current?.focus()}}>{actions[key]}</button>)}</div>
   </form>}
   {result?.state==='recovery'&&<>
     <p>{t('Save the new recovery code privately. It will disappear when you leave this screen.','کد بازیابی جدید را در جای امنی نگه دارید. با خروج از این صفحه، کد محو می‌شود.')}</p>
     <code dir="ltr">{result.code}</code>
     <button onClick={()=>{display(undefined);void send('status')}}>{t('I saved the code','کد را ذخیره کردم')}</button>
   </>}
   {result?.state==='player'&&<>
     <p>{t('Signed in as','وارد شده با نام کاربری')} <bdi dir="ltr">{result.name}</bdi></p>
     <p>{t('Signing in does not reserve a seat or start a game route.','ورود به حساب به‌تنهایی ظرفیت رزرو نمی‌کند و مسیر بازی را فعال نمی‌کند.')}</p>
     <AccountCenter key={result.host+result.name} host={result.host} fa={fa} busy={busy} lock={v=>{working(v);lock(v)}} expired={()=>{display(undefined);showUsage(undefined);details(undefined);showNotices(undefined);void send('status')}}/>
     <button disabled={busy} onClick={()=>void send('history')}>{t('Game usage','مصرف بازی‌ها')}</button>
     {usage&&<section aria-live="polite">
       {!usage.enabled?<><p>{t('Save game IDs and relay payload totals for new sessions on this account? View the last 30 UTC days. You can stop and erase this history at any time.','شناسهٔ بازی و حجم دادهٔ رله برای نشست‌های جدید این حساب ذخیره شود؟ مصرف ۳۰ روز اخیر بر پایهٔ زمان جهانی نمایش داده می‌شود. هر زمان می‌توانید ثبت را متوقف و سابقه را پاک کنید.')}</p>
         <button disabled={busy} onClick={()=>void send('enablehistory')}>{t('Enable usage history','فعال‌سازی سابقهٔ مصرف')}</button></>:<>
       <p>{t('Relay payload in bytes by UTC report date. Direct traffic and missing reports are excluded.','حجم دادهٔ رله به بایت، بر پایهٔ تاریخ دریافت گزارش به وقت جهانی. ترافیک مستقیم و گزارش‌های نرسیده محاسبه نمی‌شوند.')}</p>
       {usage.games.length===0?<p>{t('No relay reports yet.','هنوز گزارشی از رله نرسیده است.')}</p>:
       <dl className="accountFacts">{usage.games.map(g=><div key={g.game} style={{display:'contents'}}>
         <dt style={{overflowWrap:'anywhere'}}><bdi dir="ltr">{g.game}</bdi></dt>
         <dd style={{overflowWrap:'anywhere'}}>{t('7 days','۷ روز')} · <bdi>{BigInt(g.week).toLocaleString(fa?'fa':'en')}</bdi><br/>{t('30 days','۳۰ روز')} · <bdi>{BigInt(g.month).toLocaleString(fa?'fa':'en')}</bdi></dd>
       </div>)}</dl>}
       {usage.more&&<p>{t('Showing the 20 games with the most traffic.','۲۰ بازی پرمصرف نمایش داده می‌شود.')}</p>}
       <button disabled={busy} onClick={()=>void send('erasehistory')}>{t('Stop and erase usage history','توقف ثبت و پاک کردن سابقهٔ مصرف')}</button>
       </>}
     </section>}
     <button disabled={busy} onClick={()=>void send('summary')}>{t('Subscription and devices','اشتراک و دستگاه‌ها')}</button>
     {overview&&<dl className="accountFacts" aria-live="polite">
       <dt>{t('Subscription','اشتراک')}</dt><dd>{overview.active?t('Active','فعال'):t('Inactive','غیرفعال')}</dd>
       {overview.until>0&&<><dt>{t('Expiry','انقضا')}</dt><dd>{new Date(overview.until*1000).toLocaleString(fa?'fa-IR':'en')}</dd></>}
       <dt>{t('Reserved seats','ظرفیت رزروشده')}</dt><dd>{num(overview.leases)} / {num(overview.seats)}</dd>
       <dt>{t('Registered devices','دستگاه‌های ثبت‌شده')}</dt><dd>{num(overview.devices)}</dd>
       <dt>{t('Open support tickets','درخواست‌های پشتیبانی باز')}</dt><dd>{num(overview.open)}</dd>
       {overview.pending!=null&&<><dt>{t('Orders awaiting payment','سفارش‌های در انتظار پرداخت')}</dt><dd>{num(overview.pending)}</dd></>}
       {overview.undelivered!=null&&<><dt>{t('Undelivered notices','اعلان‌های تحویل‌نشده')}</dt><dd>{num(overview.undelivered)}</dd></>}
     </dl>}
     {overview?.lastPayment&&overview.lastToman&&<p>
       {t('Latest order','آخرین سفارش')} · {BigInt(overview.lastToman).toLocaleString(fa?'fa':'en')} {t('toman','تومان')} · {
         {paid:t('Paid','پرداخت شد'),pending:t('Awaiting payment','در انتظار پرداخت'),reversed:t('Reversed','برگشت خورد')}[overview.lastPayment]}
     </p>}
     <button disabled={busy||!!notices?.length} onClick={()=>void send('inbox')}>{t('Check notifications','دریافت اعلان‌ها')}</button>
     {notices?.length===0&&<p role="status">{t('No notifications ready for delivery.','اعلان آمادهٔ تحویل ندارید.')}</p>}
     {notices?.map(n=><div key={n.ID}>
       <p dir="auto">{fa?n.Persian:n.English}</p>
       <button disabled={busy} onClick={()=>void send('ack',undefined,n.ID)}>{t('Mark as read','خواندم')}</button>
     </div>)}
     <details open={support||undefined}>
       <summary>{t('Contact support','تماس با پشتیبانی')}</summary>
       <form onSubmit={event=>{event.preventDefault();void send('ticket',event.currentTarget)}}>
         <label>{t('Describe the problem','شرح مشکل')}
           <textarea required name="text" disabled={busy} maxLength={750} dir="auto" aria-describedby="ticketPrivacy"/>
         </label>
         <small id="ticketPrivacy">{t('Only this message is sent. Leave out passwords, recovery codes and personal data.','فقط این پیام ارسال می‌شود. گذرواژه، کد بازیابی و اطلاعات شخصی را ننویسید.')}</small>
         <button disabled={busy}>{t('Send to support','ارسال برای پشتیبانی')}</button>
       </form>
       {sent&&<p role="status">{t('Ticket received','درخواست ثبت شد')}</p>}
     </details>
     <button disabled={busy} onClick={()=>void send('status')}>{t('Check session','بررسی نشست')}</button>
     <button disabled={busy} onClick={()=>void send('logout')}>{t('Sign out','خروج از حساب')}</button>
   </>}
 </section>
}
