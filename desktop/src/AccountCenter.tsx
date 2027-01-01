import {invoke} from '@tauri-apps/api/core'
import {useState,useRef,useEffect} from 'react'

type Center={
 active:boolean,until:number,seats:number,alerts:boolean,
 plans:{code:string,toman:string,days:number,months:number,seats:number}[],
 orders:{id:string,plan:string,toman:string,state:'pending'|'reserved'|'paid'|'reversed',created:number}[],
 devices:{ref:string}[],sessions:{ref:string,current:boolean,expires:number}[],
 leases:{ref:string,device:string,expires:number}[],
 notices:{id:number,en:string,fa:string,seen:boolean}[],
 tickets:{id:number,question:string,reply:string|null,closed:boolean,opened:number}[],
 messages:{ticket:number,message:string,staff:boolean,created:number}[]
}
type Change={action:'renew'|'checkout'|'pay'|'payment'|'revoke'|'signout'|'stopplay'|'alerts'|'readnotice'|'ticket'|'followup',text?:string,target?:number,key?:string,discount?:string,toman?:number}
const sections=['plan','devices','support','notices'] as const
type Section=typeof sections[number]
const resumeKey='frame.account.section'
function interrupted(){try{return sections.find(s=>s===localStorage.getItem(resumeKey))}catch{return undefined}}
function remember(section?:Section){try{if(section)localStorage.setItem(resumeKey,section);else localStorage.removeItem(resumeKey)}catch{/* storage disabled */}}
export default function AccountCenter({fa,host,busy,lock,expired}:{fa:boolean,host:string,busy:boolean,lock:(on:boolean)=>void,expired:()=>void}){
 const t=(en:string,ir:string)=>fa?ir:en
 const names={plan:t('Subscription','اشتراک'),devices:t('Devices & sessions','دستگاه‌ها و نشست‌ها'),support:t('My tickets','درخواست‌های من'),notices:t('Notifications','اعلان‌ها')}
 const [page,setPage]=useState<Section>()
 const [data,setData]=useState<Center>()
 const [pending,confirm]=useState<{change:Change,label:string}>()
 const [message,status]=useState('')
 const [draft,setDraft]=useState<{id:number,text:string}>()
 const [saved,showSaved]=useState<{text:string,target:number,version:number}>()
 async function draftAction(action:'loaddraft'|'savedraft'|'discarddraft',target=0,text=''){
   if(active.current||busy)return
   active.current=true;lock(true);status('')
   const request=(op:string)=>invoke<{state:string,text:string,target:number,version:number}>('account',{input:{action:op,expected:host,consent:op!=='loaddraft',target,text:op==='savedraft'?text:'',version:saved?.version??0}})
   try{
     if(action!=='loaddraft'&&(await request(action)).state!=='sent')throw Error()
     const reply=await request('loaddraft')
     if(reply.state!=='draft')throw Error()
     showSaved(reply)
     if(action==='loaddraft'&&reply.version)setDraft({id:reply.target,text:reply.text})
     status(reply.version?t('Draft saved in your account. Sending is separate.','پیش‌نویس در حساب شما ذخیره شده است. برای ارسال، جداگانه اقدام کنید.'):t('No saved draft.','پیش‌نویس ذخیره‌شده‌ای ندارید.'))
   }catch(e){
     if(e==='changed'||e==='denied'){expired();return}
     status(t('Draft unavailable or changed. Check the session and reload the draft.','پیش‌نویس تغییر کرده یا در دسترس نیست. نشست را بررسی کنید و پیش‌نویس را دوباره بگیرید.'))
   }finally{active.current=false;lock(false)}
 }
 function saveButton(id:number){
   return <button type="button" disabled={draft?.id!==id||!draft.text.trim()} onClick={()=>void draftAction('savedraft',id,draft?.text)}>
     {saved?.version?t('Replace draft in account','جایگزینی پیش‌نویس حساب'):t('Save draft in account','ذخیرهٔ پیش‌نویس در حساب')}
   </button>
 }
 const active=useRef(false)
 const browserOrder=useRef<string|undefined>(undefined)
 const [outcomes,updatePayments]=useState<Record<string,string>>({})
 const paymentText:Record<string,string>={
   reserved:t('Awaiting dispatch','در انتظار ارسال'),continue:t('Ready to pay','آمادهٔ پرداخت'),
   successful:t('Payment verified','پرداخت تأیید شد'),reversed:t('Reversed','برگشت خورد'),
   pending_verification:t('Checking with gateway','در حال بررسی درگاه'),expired:t('Expired','منقضی شده'),
   failed:t('Payment failed','پرداخت ناموفق'),cancelled:t('Cancelled','لغو شده')
 }
 const [discount,setDiscount]=useState('')
 async function quote(plan:string,warning:string){
   if(active.current||busy)return
   const code=discount.trim()
   active.current=true;lock(true);status(t('Checking discount…','در حال بررسی کد تخفیف…'))
   try{
     const result=await invoke<{state:string,toman:number}>('account',{input:{action:'quote',expected:host,text:plan,discount:code}})
     if(result.state!=='quote'||!Number.isSafeInteger(result.toman)||result.toman<=0)throw Error()
     status('')
     confirm({label:warning+' · '+plan+' · '+code+' · '+price(String(result.toman)),change:{
       action:'renew',text:plan,discount:code,toman:result.toman,key:crypto.randomUUID().replaceAll('-','')+crypto.randomUUID().replaceAll('-','')}})
   }catch(e){
     if(e==='changed'||e==='denied'){expired();return}
     status(t('Could not apply this code. Check the code and try again.','کد تخفیف اعمال نشد. کد را بررسی و دوباره تلاش کنید.'))
   }finally{active.current=false;lock(false)}
 }
 const resume=interrupted()
 const date=(s:number)=>new Date(s*1000).toLocaleString(fa?'fa-IR':'en',{dateStyle:'medium',timeStyle:'short'})
 const num=(n:string|number)=>Number(n).toLocaleString(fa?'fa-IR':'en')
 const price=(n:string)=>num(n)+t(' toman',' تومان')
 async function refresh(section:Section,change?:Change){
   if(active.current||busy)return
   active.current=true;lock(true);setPage(section);remember(section);confirm(undefined);setData(undefined)
   status(t('Updating account…','در حال به‌روزرسانی حساب…'))
   const request=(body:object)=>invoke<{state:string,data:Center}>('account',{input:{expected:host,...body}})
   try{
     if(change&&change.action!=='payment'){
       const ack=await request({...change,consent:true})
       if(ack.state!=='sent')throw Error()
       if(change.action==='pay')browserOrder.current=change.text
       if(change.action==='followup'||change.action==='ticket')setDraft(undefined)
     }
     const reply=await request({action:'center'})
     if(reply.state!=='center'||!reply.data)throw Error()
     setData(reply.data);status('')
     if(section==='plan'){
       const reserved=reply.data.orders.filter(o=>o.state==='reserved')
       const order=reserved.find(o=>o.id===change?.text)??reserved[0]
       if(order){
         const check=await invoke<{state:string,outcome:string}>('account',{input:{expected:host,action:'payment',text:order.id}})
         if(check.state!=='payment'||!paymentText[check.outcome])throw Error()
         updatePayments(previous=>({...previous,[order.id]:check.outcome}))
       }
     }
   }catch(e){
     if(e==='denied'||e==='changed'){expired();return}
     if(e==='conflict'){status(t('Request declined. Refresh before trying again.','درخواست رد شد. پیش از تلاش دوباره، اطلاعات را تازه کنید.'));return}
     status(change?t('Result unconfirmed. Refresh before trying again.','نتیجه تأیید نشد. پیش از تلاش دوباره، اطلاعات را تازه کنید.'):t('Account unavailable. Check your connection and retry.','حساب در دسترس نیست. اتصال را بررسی کنید و دوباره تلاش کنید.'))
   }finally{active.current=false;lock(false)}
 }
 // Explicit Resume loads fresh orders after sign-in or restart.
 useEffect(()=>{
   // Ordinary WebView focus changes must not tear down an order confirmation.
   const returned=()=>{
     const order=browserOrder.current
     if(!order||active.current||busy||page!=='plan'||pending)return
     browserOrder.current=undefined
     void refresh('plan',{action:'payment',text:order})
   }
   window.addEventListener('focus',returned)
   return ()=>window.removeEventListener('focus',returned)
 },[busy,page,pending,host])
 function ask(label:string,change:Change,detail:string){
   return <button type="button" onClick={()=>confirm({change,label:label+' · '+detail})}>{label}</button>
 }
 const empty=<p role="status">{t('Nothing here yet.','هنوز موردی ثبت نشده است.')}</p>
 const states={pending:t('Awaiting payment','در انتظار پرداخت'),paid:t('Paid','پرداخت شد'),reserved:t('Checkout reserved · unpaid','درگاه رزرو شد · پرداخت نشده'),reversed:t('Reversed','برگشت خورد')}
 return <fieldset className="accountCenter" disabled={busy}>
   <legend>{t('Manage account','مدیریت حساب')}</legend>
   {!page&&resume&&<button onClick={()=>void refresh(resume)}>{t('Resume','ادامهٔ')} · {names[resume]}</button>}
   <nav aria-label={t('Account sections','بخش‌های حساب')}>{sections.map(s=><button key={s} aria-pressed={s===page} onClick={()=>void refresh(s)}>{names[s]}</button>)}</nav>
   {data?.alerts&&page!=='notices'&&data.notices.some(n=>!n.seen)&&<button role="button" onClick={()=>void refresh('notices')}>
     {t('Unread notifications','اعلان‌های خوانده‌نشده')} · {num(data.notices.filter(n=>!n.seen).length)}
   </button>}
   <div role="status">{message}</div>
   {page&&<>
     <div className="centerActions"><button onClick={()=>void refresh(page)}>{t('Refresh','تازه‌سازی')}</button>
     <button onClick={()=>{setPage(undefined);setData(undefined);confirm(undefined);status('');remember()}}>{t('Back to account','بازگشت به حساب')}</button></div>
     {pending?<section role="group" aria-label={t('Confirm action','تأیید اقدام')}>
       <p dir="auto">{pending.label}</p>
       <button autoFocus onClick={()=>confirm(undefined)}>{t('Cancel','انصراف')}</button>
       <button onClick={()=>void refresh(page,pending.change)}>{t('Confirm','تأیید')}</button>
     </section>:data&&<>
       {page==='plan'&&<>
         <h4>{data.active?t('Active until','معتبر تا'):data.until>0?t('Expired on','پایان اعتبار'):t('Inactive subscription','اشتراک غیرفعال')} {data.until>0&&date(data.until)}</h4>
         <p>{t('Seats','ظرفیت')} · {num(data.seats)}</p>
         <h4>{t('Renew subscription','تمدید اشتراک')}</h4>
         {!!data.plans.length&&<label>{t('Discount code (optional)','کد تخفیف (اختیاری)')}
           <input dir="ltr" maxLength={32} value={discount} onChange={e=>setDiscount(e.target.value)}/>
         </label>}
         {!data.plans.length&&empty}
         {data.plans.map(p=>{
           const unpaid=data.orders.some(o=>o.plan===p.code&&(o.state==='pending'||o.state==='reserved'))
           const warning=unpaid?t('You have an unpaid order for this plan. Create another?','برای این طرح سفارش پرداخت‌نشده دارید. سفارش دیگری ثبت شود؟'):t('Create this order?','سفارش ثبت شود؟')
           return <article key={p.code} className="accountPlan">
             <strong><bdi>{p.code}</bdi></strong>
             <span>{p.months?num(p.months)+t(' months',' ماه'):num(p.days)+t(' days',' روز')} · {t('Seats','ظرفیت')} {num(p.seats)}</span>
             <strong>{price(p.toman)}</strong>
             <button onClick={()=>discount.trim()?void quote(p.code,warning):confirm({label:warning+' · '+p.code+' · '+price(p.toman),change:{action:'renew',text:p.code,key:crypto.randomUUID().replaceAll('-','')+crypto.randomUUID().replaceAll('-','')}})}>{t('Create order','ثبت سفارش')}</button>
           </article>
         })}
         <small>{t('Creating an order does not charge you or extend access.','ثبت سفارش به‌تنهایی هزینه‌ای ندارد و اشتراک را تمدید نمی‌کند.')}</small>
         {data.orders.length>0&&<details>
           <summary>{t('View orders','مشاهدهٔ سفارش‌ها')} · {num(data.orders.length)}</summary>
           {data.orders.map(o=><article key={o.id}>
             <small><bdi dir="ltr">#{o.id.slice(-8)}</bdi> · {date(o.created)}</small>
             <div><bdi>{o.plan}</bdi> · {price(o.toman)}</div>
             <p>{o.state==='reserved'&&outcomes[o.id]?paymentText[outcomes[o.id]]:states[o.state]}</p>
             {o.state==='reserved'&&<>
               <button type="button" onClick={()=>void refresh('plan',{action:'payment',text:o.id})}>{t('Check payment status','بررسی وضعیت پرداخت')}</button>
               {outcomes[o.id]==='continue'&&ask(t('Continue in default browser','ادامه در مرورگر پیش‌فرض'),{action:'pay',text:o.id},'#'+o.id.slice(-8)+' · '+price(o.toman))}
             </>}
             {o.state==='pending'&&ask(t('Reserve checkout with automatic gateway selection','رزرو پرداخت با انتخاب خودکار درگاه'),{action:'checkout',text:o.id},'#'+o.id.slice(-8)+' · '+price(o.toman))}
           </article>)}
         </details>}
       </>}
       {page==='devices'&&<>
         {!data.devices.length&&empty}
         {data.devices.map(d=><article key={d.ref}><bdi>{d.ref.slice(0,12)}</bdi>
           {data.leases.filter(l=>l.device===d.ref).map(l=><div key={l.ref}>{date(l.expires)} {ask(t('End play','پایان بازی'),{action:'stopplay',text:l.ref},d.ref.slice(0,12))}</div>)}
           {ask(t('Revoke device','لغو دسترسی دستگاه'),{action:'revoke',text:d.ref},d.ref.slice(0,12))}
         </article>)}
         <h4>{t('Sign-in sessions','نشست‌های ورود')}</h4>
         {data.sessions.map(s=><article key={s.ref}><bdi>{s.ref.slice(0,10)}</bdi> · {date(s.expires)}
           {s.current?<strong>{t('This session','نشست فعلی')}</strong>:ask(t('End session','پایان نشست'),{action:'signout',text:s.ref},s.ref.slice(0,10))}
         </article>)}
       </>}
       {page==='support'&&<>
         <button onClick={()=>void draftAction('loaddraft')}>{t('Restore saved draft','بازیابی پیش‌نویس')}</button>
         {!!saved?.version&&<button onClick={()=>void draftAction('discarddraft')}>{t('Delete saved draft','حذف پیش‌نویس ذخیره‌شده')}</button>}
         {draft&&draft.id>0&&!data.tickets.some(row=>row.id===draft.id&&!row.closed)&&<p dir="auto">{draft.text}</p>}
         <form onSubmit={e=>{e.preventDefault();if(draft?.id===0&&draft.text.trim())void refresh('support',{action:'ticket',text:draft.text})}}>
           <label>{t('New ticket without personal details','درخواست جدید بدون اطلاعات شخصی')}<textarea dir="auto" required maxLength={750} value={draft?.id===0?draft.text:''} onChange={e=>setDraft({id:0,text:e.target.value})}/></label>
           {saveButton(0)}
           <button>{t('Submit ticket','ثبت درخواست')}</button>
         </form>
         {!data.tickets.length&&empty}
         {data.tickets.map(row=><article key={row.id}><strong>{num(row.id)} · {row.closed?t('Resolved','حل‌شده'):t('Open','باز')}</strong> · {date(row.opened)}
           <p dir="auto">{row.question}</p>{row.reply&&<p dir="auto">{row.reply}</p>}
           {data.messages.filter(m=>m.ticket===row.id).reverse().map((m,i)=><div key={i}><small>{m.staff?t('Support','پشتیبانی'):t('You','شما')} · {date(m.created)}</small><p dir="auto">{m.message}</p></div>)}
           {!row.closed&&<form onSubmit={e=>{e.preventDefault();if(draft?.id===row.id&&draft.text.trim())void refresh('support',{action:'followup',target:row.id,text:draft.text})}}>
             <label>{t('Reply without personal details','پاسخ بدون اطلاعات شخصی')}<textarea dir="auto" required maxLength={750} value={draft?.id===row.id?draft.text:''} onChange={e=>setDraft({id:row.id,text:e.target.value})}/></label>
             {saveButton(row.id)}
             <button>{t('Send reply','ارسال پاسخ')}</button>
           </form>}
         </article>)}
       </>}
       {page==='notices'&&<>
         {ask(data.alerts?t('Disable account alerts','غیرفعال‌سازی هشدارهای حساب'):t('Allow account alerts','اجازهٔ هشدارهای حساب'),{action:'alerts',text:data.alerts?'off':'on'},t('Show unread reminders when you open account sections','نمایش یادآوری هنگام باز کردن بخش‌های حساب'))}
         {!data.notices.length&&empty}
         {data.notices.map(n=><article key={n.id}><p dir="auto">{fa?n.fa:n.en}</p>{n.seen?<small>{t('Read','خوانده‌شده')}</small>:<button onClick={()=>void refresh('notices',{action:'readnotice',target:n.id})}>{t('Mark as read','علامت‌گذاری به‌عنوان خوانده‌شده')}</button>}</article>)}
       </>}
     </>}
   </>}
 </fieldset>
}
