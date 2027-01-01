import {FormEvent,useState} from 'react'

type Step = 'claim'|'register-primary'|'test-primary'|'approve-backup'|'register-backup'|'test-backup'|'complete'
type Ceremony = {Stage:Step,Options?:{publicKey:unknown}}
type Translator=(fa:string,en:string)=>string

export async function prove(publicKey:unknown,create=false){
 if(!window.isSecureContext || typeof PublicKeyCredential==='undefined')throw Error('unsupported')
 const methods=PublicKeyCredential as typeof PublicKeyCredential & {
   parseCreationOptionsFromJSON:(options:unknown)=>PublicKeyCredentialCreationOptions
   parseRequestOptionsFromJSON:(options:unknown)=>PublicKeyCredentialRequestOptions
 }
 const key=create
   ?await navigator.credentials.create({publicKey:methods.parseCreationOptionsFromJSON(publicKey)})
   :await navigator.credentials.get({publicKey:methods.parseRequestOptionsFromJSON(publicKey)})
 if(!(key instanceof PublicKeyCredential)||!('toJSON' in key)||typeof key.toJSON!=='function')throw Error('cancelled')
 return key.toJSON()
}

export default function OwnerSetup({t,replacement=false}:{t:Translator,replacement?:boolean}){
 const [pairing,setPairing]=useState('')
 const endpoint=replacement?'/v1/privileged/replacement':'/v1/privileged/enrollment'
 const [step,setStep]=useState<Ceremony>({Stage:'claim'})
 const [busy,setBusy]=useState(false)
 const [error,setError]=useState('')
 const stage=step.Stage
 const labels:Record<Step,string>={
   claim:replacement?(pairing?t('تعیین رمز جدید','Set new password'):t('دریافت شناسهٔ تطبیق','Get pairing reference')):t('بررسی مجوز کنسول','Check console permit'),
   'register-primary':t('ثبت کلید اصلی','Register primary passkey'),
   'test-primary':t('آزمایش کلید اصلی','Test primary passkey'),
   'approve-backup':t('تأیید نگهداری جداگانه','Confirm separate storage'),
   'register-backup':t('ثبت کلید پشتیبان','Register backup passkey'),
   'test-backup':t('آزمایش کلید پشتیبان','Test backup passkey'),
   complete:t('هر دو کلید فعال شدند','Both passkeys are active')
 }
 async function submit(e:FormEvent<HTMLFormElement>){
   e.preventDefault()
   if(busy)return
   const form=e.currentTarget
   setBusy(true)
   setError('')
   try{
     if(replacement&&!pairing){
       const response=await fetch(endpoint,{method:'POST',cache:'no-store',headers:{'X-RouterX':'1','Content-Type':'application/json'},body:JSON.stringify({Action:'pair'})})
       if(!response.ok)throw Error('denied')
       const {Pairing}=await response.json()
       if(!/^[a-f0-9]{64}$/.test(Pairing))throw Error('invalid')
       setPairing(Pairing)
       return
     }
     const data=new FormData(form)
     const fields=stage==='claim'&&replacement?{Password:data.get('Password')}:stage==='claim'?{Name:data.get('Name'),Password:data.get('Password'),Permit:data.get('Permit')}:
       stage==='approve-backup'?{Separated:data.has('separate')}:
       {Response:await prove(step.Options?.publicKey,stage.startsWith('register-'))}
     form.reset()
     const result=await fetch(endpoint,{method:'POST',cache:'no-store',
       headers:{'X-RouterX':'1','Content-Type':'application/json'},body:JSON.stringify({Action:stage,...fields})})
     if(!result.ok)throw Error('denied')
     setStep(await result.json())
   }catch{
     setError(replacement?t('بازیابی انجام نشد. تأیید حضوری و اعتبار مجوز را بررسی کنید.','Recovery failed. Check the in-person approval and permit expiry.'):t('ثبت کامل نشد. کلید انتخابی و اعتبار مجوز را بررسی کنید. اگر مجوز منقضی شده است، از کنسول مجوز جدید بگیرید.','Setup did not finish. Check the selected key and permit. Request a new console permit if the current one expired.'))
   }finally{setBusy(false)}
 }
 return <section aria-labelledby="owner-title">
   <small>{replacement?t('بازیابی مالک','Owner recovery'):t('راه‌اندازی اولیهٔ مالک','First owner setup')}</small>
   <h2 id="owner-title" aria-live="polite">{labels[stage]}</h2>
   {error&&<p role="alert">{error}</p>}
   {stage!=='complete'&&<form onSubmit={submit} key={stage}>
     {stage==='claim'&&replacement&&<>
       <p>{t('پس از پایان مهلت اعتراض، شناسه را از روی همین دستگاه به مسئول احراز هویت نشان دهید. شناسهٔ دریافتی از دیگران را تأیید نکنید.','After the objection period, show the officer the reference on this device in person. Never use a reference sent by someone else.')}</p>
       {pairing&&<>
         <code dir="ltr" style={{overflowWrap:'anywhere'}}>{pairing}</code>
         <p>{t('از زمان تأیید حضوری ۱۵ دقیقه برای تعیین رمز و آزمون هر دو کلید فرصت دارید.','After in-person approval you have 15 minutes to set your password and test both keys.')}</p>
         <label>{t('رمز عبور جدید','New password')}<input type="password" name="Password" dir="ltr" autoComplete="new-password" minLength={12} maxLength={256} required/></label>
       </>}
     </>}
     {stage==='claim'&&!replacement&&<>
       <label>{t('نام کاربری مالک','Owner username')}<input name="Name" dir="ltr" autoComplete="username" required/></label>
       <label>{t('گذرواژه','Password')}<input type="password" name="Password" dir="ltr" autoComplete="current-password" required/></label>
       <label>{t('مجوز یک‌بارمصرف کنسول','Single-use console permit')}<input name="Permit" type="password" dir="ltr" autoComplete="off" required maxLength={129} minLength={129}/></label>
     </>}
     {stage==='approve-backup'&&<label><input type="checkbox" required name="separate"/>
       {t('تأیید می‌کنم کلید پشتیبان را جدا از کلید اصلی نگه می‌دارم. سامانه نمی‌تواند جدایی فیزیکی را ثابت کند.','I will store the backup separately. The service cannot verify physical separation.')}</label>}
     {stage==='register-backup'&&<p>{t('کلیدی را انتخاب کنید که همگام‌سازی‌پذیر نیست.','Choose a device-bound key that cannot sync.')}</p>}
     <button type="submit" className="primary" disabled={busy}>{busy?t('در حال بررسی…','Checking…'):labels[stage]}</button>
   </form>}
   {replacement&&stage==='complete'&&<p>{t('با رمز و کلید جدید دوباره وارد شوید.','Sign in again with your new password and key.')}</p>}
   <a href="/">{t('بازگشت به ورود','Return to sign in')}</a>
 </section>
}
