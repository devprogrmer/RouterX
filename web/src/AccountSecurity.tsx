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
