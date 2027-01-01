import {useState} from 'react'
import {prove} from './OwnerSetup'

type Item={ID:string,At:string,Current:boolean,Backup:boolean}
type Inventory={Keys:Item[],Sessions:Item[]}
type Props={fa:boolean,t:(f:string,e:string)=>string,api:(op:string,p:Record<string,unknown>)=>Promise<any>}

export function AccountSecurity({fa,t,api}:Props){
 const [items,setItems]=useState<Inventory>()
 const [busy,setBusy]=useState(false)
 const [message,setMessage]=useState('')
 const [pending,setPending]=useState<{Stage:string,Options:{publicKey:unknown}}>()
 const when=(time:string)=>new Date(time).toLocaleString(fa?'fa-IR':'en-GB')
 const endpoint='privileged/security'
 async function send(Action:string,item?:Item){
   if(busy)return
   const Target=item?.ID||''
   if(Action==='add-backup'&&!window.confirm(t('آیا کلید پشتیبان را جداگانه نگه می‌دارید؟','Will you store the new backup separately?')))return
   if(Action.startsWith('revoke-')&&!window.confirm(t('دسترسی انتخابی باطل شود؟','Revoke the selected access?')))return
   if(Action==='logout-all'&&!window.confirm(t('از همهٔ دستگاه‌ها خارج می‌شوید. ادامه می‌دهید؟','Sign out everywhere, including here?')))return
   setBusy(true)
   setMessage('')
   try{
     if(Action!=='list'){
       const payload={Action,Target,Separated:Action==='add-backup'}
       const challenge=pending?pending.Options:await api(endpoint,payload)
       const Response=await prove(challenge.publicKey,Action.startsWith('register-'))
       const reply=await api(endpoint,{...payload,Response})
       if(reply.Stage){setPending(reply);return}
       setPending(undefined)
       if(Action==='logout-all'||(Action.startsWith('revoke-')&&item?.Current)){location.replace('/');return}
       setMessage(t('تأیید شد.','Verified.'))
     }
     setItems(await api(endpoint,{Action:'list'}))
   }catch{
     setPending(undefined)
     setMessage(t('درخواست تأیید نشد. کلید و وضعیت نشست را بررسی کنید.','Request denied. Check the passkey and session.'))
   }finally{setBusy(false)}
 }
 return <details>
   <summary>{t('امنیت کلیدها و نشست‌ها','Passkeys and sessions')}</summary>
   <p role="status">{message}</p>
   {pending?<button disabled={busy} onClick={()=>void send(pending.Stage)}>{pending.Stage.startsWith('register-')?t('ثبت کلید جدید','Register new key'):t('آزمایش و فعال‌سازی','Test and activate')}</button>:<>
    <button disabled={busy} onClick={()=>void send('list')}>{t('نمایش وضعیت','Show status')}</button>
    {items&&<>
     <h3>{t('کلیدهای فعال','Active passkeys')}</h3>
     {items.Keys.map(k=><div key={k.ID}>
       <p>{k.Backup?t('پشتیبان','Backup'):t('اصلی','Primary')} · <bdi>{k.ID.slice(0,8)}</bdi> {k.Current&&t('در حال استفاده','In use')}</p>
       <p>{t('آخرین آزمایش','Last tested')} {when(k.At)}</p>
       <button disabled={busy} onClick={()=>void send('test-key',k)}>{t('آزمایش','Test')}</button>
       <button disabled={busy||items.Keys.filter(o=>o.Backup===k.Backup).length<2} onClick={()=>void send('revoke-key',k)}>{t('ابطال کلید','Revoke key')}</button>
     </div>)}
     <p>{t('پیش از ابطال آخرین کلید هر گروه، جایگزین را ثبت و آزمایش کنید.','Register and test a replacement before revoking the last key of either type.')}</p>
     <button disabled={busy} onClick={()=>void send('add-primary')}>{t('افزودن کلید اصلی','Add primary')}</button>
     <button disabled={busy} onClick={()=>void send('add-backup')}>{t('افزودن کلید پشتیبان','Add backup')}</button>
     <h3>{t('نشست‌های فعال','Active sessions')}</h3>
     {items.Sessions.map(s=><div key={s.ID}>
       <p>{s.Current?t('این نشست','This session'):s.ID.slice(0,8)} · {t('انقضا','Expires')} {when(s.At)}</p>
       <button disabled={busy} onClick={()=>void send('revoke-session',s)}>{t('پایان نشست','End session')}</button>
     </div>)}
     <button disabled={busy} onClick={()=>void send('logout-all')}>{t('خروج از همهٔ دستگاه‌ها','Sign out everywhere')}</button>
    </>}
   </>}
 </details>
}

export function IdentityCase({t,api}:Pick<Props,'t'|'api'>){
 const [next,setNext]=useState<{Stage:string,Options:{publicKey:unknown}}>()
 const [id,setID]=useState('')
 const [busy,setBusy]=useState(false)
 const [message,setMessage]=useState('')
 async function submit(){
   if(busy)return
   setBusy(true)
   setMessage('')
   try{
     const endpoint='privileged/security'
     if(!next){
       const existing=await api(endpoint,{Action:'identity-status'})
       if(existing.Case){setID(existing.Case);return}
     }
     const result=next?await api(endpoint,{Action:next.Stage,Response:await prove(next.Options.publicKey,next.Stage==='identity-register')}):await api(endpoint,{Action:'identity-start'})
     if(result.Case){setID(result.Case);setNext(undefined)}
     else setNext(result)
   }catch{
     setNext(undefined)
     setMessage(t('ثبت کلید انجام نشد. دوباره تلاش کنید.','Key setup failed. Please try again.'))
   }finally{setBusy(false)}
 }
 return <section aria-labelledby="candidate-title">
   <h2 id="candidate-title">{t('پروندهٔ احراز هویت همکاران','Staff identity case')}</h2>
   <p>{t('این مرحله فقط برای متقاضیان دسترسی ممتاز است. برای بازی یا خرید اشتراک لازم نیست.','Only for privileged access candidates. Playing and buying a subscription require no identity case.')}</p>
   <p role="status">{message}</p>
   {id?<p>{t('شناسهٔ پرونده برای بررسی حضوری','Case ID for in-person review')} <bdi>{id}</bdi></p>:
    <button disabled={busy} onClick={()=>void submit()}>{!next?t('بررسی پرونده یا شروع ثبت','Check case or start setup'):next.Stage==='identity-register'?t('ثبت کلید شخصی','Register personal key'):t('اثبات مالکیت کلید','Prove key ownership')}</button>}
   <p>{t('ثبت کلید به‌تنهایی دسترسی ممتاز ایجاد نمی‌کند.','Registering a key grants no privileged access.')}</p>
   <a href="/">{t('بازگشت به حساب','Return to account')}</a>
 </section>
}

export function OfficerActions({t,api,owner}:Pick<Props,'t'|'api'>&{owner:boolean}){
 const [target,setTarget]=useState('')
 const [busy,setBusy]=useState(false)
 const [result,setResult]=useState('')
 const controls=owner?[
   ['appoint-officer',t('تعیین مسئول پس از بررسی حضوری','Appoint officer after in-person check')],
   ['suspend-officer',t('تعلیق مسئول','Suspend officer')],
   ['resume-officer',t('فعال‌سازی مجدد','Resume officer')],
   ['revoke-officer',t('لغو دائم دسترسی مسئول','Revoke officer permanently')]
 ]:[['attest-in-person',t('امضای نتیجهٔ احراز هویت حضوری','Sign in-person verification')],['attest-owner-replacement',t('هویت مالک و شناسهٔ روی دستگاه او را حضوری بررسی کردم. مجوز ۱۵ دقیقه‌ای صادر شود','I verified the owner and the reference on their device in person. Issue a 15-minute replacement permit')]]
 async function act(Action:string,title:string){
   const Target=target.trim()
   if(busy||!window.confirm(title+' — '+Target+'?'))return
   setBusy(true)
   setResult('')
   try{
     const endpoint='privileged/security'
     const challenge=await api(endpoint,{Action,Target})
     const Response=await prove(challenge.publicKey)
     await api(endpoint,{Action,Target,Response})
     setResult(t('عملیات ثبت شد.','Action recorded.'))
     setTarget('')
   }catch{
     setResult(t('عملیات تأیید نشد. شناسه و دسترسی را بررسی کنید.','Action denied. Check the case ID and your access.'))
   }finally{setBusy(false)}
 }
 return <details>
   <summary>{owner?t('مدیریت مسئولان احراز هویت','Manage identity officers'):t('بررسی حضوری متقاضی','In-person identity review')}</summary>
   <p>{t('شناسه را حضوری با دارندهٔ کلید تطبیق دهید. اطلاعات مدرک هویتی را وارد نکنید.','Match the case ID in person with the key holder. Do not enter document details.')}</p>
   <label>{t('شناسهٔ پرونده','Case ID')}<input autoComplete="off" maxLength={owner?36:64} dir="ltr" value={target} disabled={busy} onChange={e=>setTarget(e.target.value)}/></label>
   {controls.map(([action,title])=><button key={action} type="button" disabled={busy||target.trim().length!==(action==='attest-owner-replacement'?64:36)} onClick={()=>void act(action,title)}>{title}</button>)}
   <p role="status">{result}</p>
 </details>
}

type Invitation={ID:string,Case:string,Scope:string,Status:string,Expires:string}
export function Invitations({t,api,owner}:Pick<Props,'t'|'api'>&{owner:boolean}){
 const [rows,setRows]=useState<Invitation[]>([])
 const [target,setTarget]=useState('')
 const [scope,setScope]=useState('')
 const [busy,setBusy]=useState(false)
 const [message,setMessage]=useState('')
 const [pending,setPending]=useState<{Stage:string,Options?:{publicKey:unknown},ID:string}>()
 const endpoint='privileged/security'
 const scopes:Record<string,string>={
   publisher:t('انتشار','Publishing'),users:t('کاربران','Users'),subscriptions:t('اشتراک‌ها','Subscriptions'),
   devices:t('دستگاه‌ها','Devices'),billing:t('مالی','Billing'),referrals:t('معرفی','Referrals'),
   support:t('پشتیبانی','Support'),audit:t('ممیزی','Audit'),'catalog-review':t('بررسی فهرست','Catalog review')
 }
 const states:Record<string,string>={active:t('فعال','Active'),claimed:t('در حال ثبت','Claimed'),pending:t('در انتظار','Pending'),expired:t('منقضی','Expired'),revoked:t('لغوشده','Revoked')}
 const steps:Record<string,string>={
   'staff-register-primary':t('ثبت کلید اصلی','Register primary key'),
   'staff-test-primary':t('آزمایش کلید اصلی','Test primary key'),
   'staff-approve-backup':t('نگهداری جداگانهٔ کلید پشتیبان را تأیید می‌کنم','I will store my backup separately'),
   'staff-register-backup':t('ثبت کلید پشتیبان غیرقابل همگام‌سازی','Register device-bound backup'),
   'staff-test-backup':t('آزمایش پشتیبان و تکمیل ثبت','Test backup and complete enrollment')
 }
 async function send(Action:string,Target=''){
   if(busy)return
   setBusy(true)
   setMessage('')
   try{
     if(Action!=='invitations'){
       const payload={Action,Target}
       const separate=Action==='staff-approve-backup'
       const options=separate?null:pending?.Options??await api(endpoint,payload)
       const answer=separate?{Separated:true}:{Response:await prove(options.publicKey,Action.startsWith('staff-register-'))}
       const response=await api(endpoint,{...payload,...answer})
       if(response.Stage==='complete'){location.replace('/');return}
       if(response.Stage){setPending({...response,ID:Target});return}
       setMessage(t('عملیات ثبت شد.','Action recorded.'))
     }
     setRows(await api(endpoint,{Action:'invitations'}))
   }catch{
     setMessage(t('تأیید نشد. وضعیت دعوت، کلید و نشست را بررسی کنید.','Denied. Check invitation status, key and session.'))
   }finally{setBusy(false)}
 }
 return <details>
   <summary>{t('دعوت‌های دسترسی ممتاز','Privileged invitations')}</summary>
   <p>{t('دعوت فقط ده دقیقه معتبر است. ثبت کلیدها پیش از دریافت دسترسی الزامی است.','Invitations expire after ten minutes. Both keys must be proven before access.')}</p>
   <p role="status">{message}</p>
   {pending?<button disabled={busy} onClick={()=>void send(pending.Stage,pending.ID)}>{steps[pending.Stage]}</button>:<>
     {owner&&<>
       <label>{t('شناسهٔ پروندهٔ تأییدشده','Verified case ID')}<input dir="ltr" maxLength={36} value={target} onChange={e=>setTarget(e.target.value)} disabled={busy}/></label>
       <label>{t('دامنهٔ دسترسی','Access scope')}<select disabled={busy} value={scope} onChange={e=>setScope(e.target.value)}>
         <option value="">{t('انتخاب کنید','Choose scope')}</option>
         {Object.entries(scopes).map(([code,title])=><option key={code} value={code}>{title}</option>)}
       </select></label>
       <button disabled={busy||!scope||target.length!==36} onClick={()=>void send('invite-'+scope,target)}>{t('صدور دعوت با تأیید کلید','Verify and invite')}</button>
     </>}
     <button disabled={busy} onClick={()=>void send('invitations')}>{t('نمایش سوابق دعوت','Load invitation history')}</button>
     {rows.map(row=><div key={row.ID}>
       <p><bdi>{row.Case}</bdi> · {scopes[row.Scope]} · {states[row.Status]} · <time dateTime={row.Expires}>{new Date(row.Expires).toLocaleString()}</time></p>
       {owner&&['pending','claimed'].includes(row.Status)&&<button disabled={busy} onClick={()=>void send('revoke-invite',row.ID)}>{t('لغو فوری دعوت','Revoke invitation')}</button>}
       {!owner&&row.Status==='pending'&&<button disabled={busy} onClick={()=>void send('accept-invite',row.ID)}>{t('پذیرش با کلید شخصی','Accept with personal key')}</button>}
     </div>)}
   </>}
 </details>
}

type RecoveryStatus={PendingAfter?:string,History?:{Opened:string,Closed:string,Objected:boolean}[],Roster:string,ID?:string,Delivered:number,DeliverySlots?:boolean[],Votes:number,Window?:{Time:string,Valid:boolean},Ready:boolean}
export function TrusteePanel({t,owner,api}:Pick<Props,'t'|'api'>&{owner:boolean}){
 const [members,setMembers]=useState(['','',''])
 const [status,setStatus]=useState<RecoveryStatus>()
 const [busy,setBusy]=useState(false)
 const [message,setMessage]=useState('')
 const endpoint='privileged/security'
 async function send(Action:string,Target:string,label:string){
   if(busy||Action!=='recovery-status'&&!window.confirm(label+'?'))return
   setBusy(true)
   setMessage('')
   try{
     if(Action!=='recovery-status'){
       const payload={Action,Target}
       const options=await api(endpoint,payload)
       await api(endpoint,{...payload,Response:await prove(options.publicKey)})
       if(Action==='trustees-propose'){
         setMembers(['','',''])
         setMessage(t('درخواست ثبت شد. تغییر پس از هفت روز قابل اعمال است.','Change recorded. It cannot take effect for seven days.'))
         return
       }
       setMessage(t('عملیات ثبت شد.','Action recorded.'))
     }
     setStatus(await api(endpoint,{Action:'recovery-status'}))
   }catch{
     setStatus(undefined)
     setMessage(t('عملیات تأیید نشد. عضویت فعال و کلید خود را بررسی کنید.','Denied. Check active membership and your passkey.'))
   }finally{setBusy(false)}
 }
 function button(op:string,id:string,label:string,disabled=false){
   return <button type="button" disabled={busy||disabled} onClick={()=>void send(op,id,label)}>{label}</button>
 }
 return <details>
   <summary>{t('امین‌های بازیابی مالک','Owner recovery trustees')}</summary>
   <p role="status">{message}</p>
   {owner&&<fieldset disabled={busy}>
     <legend>{t('تغییر امین‌ها با مهلت هفت روزه','Change trustees after a seven-day wait')}</legend>
     {members.map((value,i)=><label key={i}>{t('شناسهٔ پروندهٔ امین','Trustee case ID')} {i+1}
       <input dir="ltr" autoComplete="off" maxLength={36} value={value} onChange={e=>setMembers(members.map((v,j)=>i===j?e.target.value:v))}/>
     </label>)}
     {button('trustees-propose',members.join(','),t('ثبت سه امین','Propose three trustees'),new Set(members).size!==3||members.some(v=>v.length!==36)||!!status?.ID||!!status?.PendingAfter)}
   </fieldset>}
   {button('recovery-status','',t('بررسی وضعیت بازیابی','Check recovery status'))}
   {owner&&status?.PendingAfter&&<p>{t('زودترین زمان اعمال تغییر امین‌ها','Trustee change eligible from')} <time dateTime={status.PendingAfter}>{new Date(status.PendingAfter).toLocaleString(t('fa-IR','en-US'))}</time></p>}
   {owner&&status?.History?.length? <ol aria-label={t('سوابق بازیابی مالک','Owner recovery history')}>
     {status.History.map((event,index)=><li key={index}>
       {event.Objected?t('توقف با اعتراض','Stopped by objection'):t('بازیابی تکمیل شد','Recovery completed')} · <time dateTime={event.Opened}>{new Date(event.Opened).toLocaleString(t('fa-IR','en-US'))}</time> – <time dateTime={event.Closed}>{new Date(event.Closed).toLocaleString(t('fa-IR','en-US'))}</time>
     </li>)}
   </ol>:null}
   {status&&!status.ID&&<p>{t('درخواست فعالی وجود ندارد.','No active request.')}</p>}
   {!owner&&status&&!status.ID&&<>
     <p>{t('شروع بازیابی رأی محسوب نمی‌شود.','Starting recovery does not count as a vote.')}</p>
     {button('recovery-start',status.Roster,t('شروع بازیابی مالک','Start owner recovery'))}
   </>}
   {status?.ID&&<>
     <p>{t('تحویل تأییدشده','Confirmed deliveries')} {status.Delivered}/4 · {t('تأییدهای معتبر','Valid approvals')} {status.Votes}/2</p>
     {owner&&status.DeliverySlots&&<ul aria-label={t('وضعیت تحویل پیام بازیابی','Recovery notice delivery')}>
       {status.DeliverySlots.map((confirmed,i)=><li key={i}>
         {i===0?t('مالک','Owner'):t('امین','Trustee')+' '+i} · {confirmed?t('تحویل تأیید شد','Delivery confirmed'):t('در انتظار تأیید تحویل','Awaiting delivery confirmation')}
       </li>)}
     </ul>}
     <p>{status.Window?.Valid?t('آغاز مهلت ۴۸ ساعتهٔ اعتراض','Start of the 48-hour objection period')+' '+new Date(status.Window.Time).toLocaleString():t('مهلت اعتراض هنوز شروع نشده است.','The objection period has not started.')}</p>
     {!owner&&<>
       {button('recovery-approve',status.ID,t('تأیید مستقل هفت‌روزه','Approve separately for seven days'))}
       {button('recovery-withdraw',status.ID,t('پس گرفتن رأی','Withdraw approval'))}
     </>}
     {button('recovery-object',status.ID,t('اعتراض و توقف بازیابی','Object and stop recovery'))}
   </>}
 </details>
}
