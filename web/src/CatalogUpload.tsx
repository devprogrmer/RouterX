import {FormEvent,useState} from 'react'
import {FileCheck2,ShieldCheck,Upload} from 'lucide-react'

type Props={
  fa:boolean,busy:boolean,working:(busy:boolean)=>void,notify:(message:string)=>void,
  refresh:()=>Promise<void>
}
type Review={
  Current:string,Next:string,Games:number,Rules:number,Added:number,Removed:number,
  Expires:string,body:ArrayBuffer
}

export default function CatalogUpload({fa,busy,working,notify,refresh}:Props){
  const [review,setReview]=useState<Review>()
  const t=(f:string,e:string)=>fa?f:e
  const reject=t('فهرست رد شد. امضا، نسخه و تاریخ انقضا را بررسی کنید.','Catalog rejected. Check signature, revision and expiry.')
  const submit=async(event:FormEvent<HTMLFormElement>)=>{
    event.preventDefault()
    if(busy)return
    const file=event.currentTarget.querySelector('input')?.files?.[0]
    if(!review&&(!file||file.size<=64||file.size>1048576)){
      notify(t('اندازه فایل امضاشده معتبر نیست.','Choose a signed file up to 1 MiB.'))
      return
    }
    working(true);notify('')
    try{
      // Retain the reviewed bytes only in memory. A later filesystem change
      // cannot replace what the administrator has reviewed.
      const body=review?.body??await file!.arrayBuffer()
      const headers=new Headers({'X-RouterX':'1','Content-Type':'application/octet-stream'})
      if(review)headers.set('If-Match','"'+review.Current+'"')
      const response=await fetch('/v1/admin-catalog'+(review?'':'-preview'),{method:'POST',headers,body})
      if(response.status!==(review?204:200)){
        setReview(undefined)
        notify(review?t('نسخه تازه را دریافت و دوباره بررسی کنید.','Refresh the catalog and review the change again.'):reject)
        return
      }
      if(!review){
        setReview({...await response.json(),body})
        return
      }
      setReview(undefined)
      await refresh()
      notify(t('فهرست بازی‌ها به‌روز شد.','Game catalog updated.'))
    }catch{
      setReview(undefined)
      notify(t('برای بررسی نسخه، اطلاعات را تازه کنید.','Refresh to verify the current revision.'))
    }finally{working(false)}
  }
  return <form className="catalogUpload" onSubmit={submit}>
    {review?<section className="review" aria-live="polite">
      <small><FileCheck2 size={17}/>{t('امضا تأیید شد','Signature verified')}</small>
      <h3>{t('انتشار نسخه ','Publish revision ')}<bdi>{review.Next}</bdi></h3>
      <div className="changeStats">
        <span>{t('بازی‌ها','Games')}<strong>{review.Games}</strong></span>
        <span>{t('قوانین','Rules')}<strong>{review.Rules}</strong></span>
        <span>{t('قوانین افزوده','Added rules')}<strong>{review.Added}</strong></span>
        <span>{t('قوانین حذف‌شده','Removed rules')}<strong>{review.Removed}</strong></span>
      </div>
      {review.Rules===0&&<p role="alert">{t('همه قوانین حذف می‌شوند. اتصال جدیدی مجاز نخواهد بود.','This withdraws every rule. No new game connections will be authorized.')}</p>}
      <p>{t('انقضا','Expires')} <bdi>{new Date(review.Expires).toLocaleString(fa?'fa-IR':'en-GB')}</bdi></p>
      <p>{t('مجوزهای فعلی تا پایان اعتبار باقی می‌مانند.','Existing grants remain valid until expiry.')}</p>
    </section>:<label>{t('فهرست امضاشده','Signed catalog')}<input type="file" accept=".signed" required disabled={busy}/></label>}
    {review&&<button type="button" disabled={busy} onClick={()=>setReview(undefined)}>{t('لغو','Cancel')}</button>}
    <button className="primary" type="submit" disabled={busy}>{review?<ShieldCheck size={18}/>:<Upload size={18}/>}
      {review?t('انتشار تغییرات','Publish changes'):t('بررسی امضا','Review changes')}
    </button>
  </form>
}
