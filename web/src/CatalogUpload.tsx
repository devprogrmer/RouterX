import {FormEvent,useState} from 'react'
import {FileCheck2,ShieldCheck,Upload} from 'lucide-react'

import {prove} from './OwnerSetup'

async function confirmedUpload(url:string,headers:Headers,body:ArrayBuffer){
  headers.set('X-RouterX-Proof','begin')
  const challenge=await fetch(url,{method:'POST',headers,body})
  if(challenge.status!==200)throw Error('challenge')
  const assertion=await prove((await challenge.json()).publicKey)
  headers.set('X-RouterX-Proof',btoa(JSON.stringify(assertion)))
  return fetch(url,{method:'POST',headers,body})
}
type Props={
  reviewer:boolean,
  fa:boolean,busy:boolean,working:(busy:boolean)=>void,notify:(message:string)=>void,
  refresh:()=>Promise<void>
}
type Title={
  Game:string,Name:string,Revision:string,Withdrawn:boolean,
  Persian:string,Aliases:string,Approved:boolean,
  Builds:{Platform:string,Role:string,Version:string,Regions:string[],Channel:string,Edition:string,Publisher:string}[]
}
type Review={
  Titles:Title[]|null,
  Current:string,Next:string,Games:number,Rules:number,Added:number,Removed:number,
  Expires:string,body:ArrayBuffer
}

function TitleReview({titles,fa,decide,busy}:{titles:Title[],fa:boolean,decide?: (row:Title)=>void,busy:boolean}){
  const [query,search]=useState('')
  const [page,go]=useState(0)
  const needle=query.trim().toLowerCase().replace(/[۰-۹٠-٩]/g,d=>String(d.charCodeAt(0)&15))
  const rows=titles.filter(row=>!needle||[row.Game,row.Name,row.Persian,row.Aliases,...row.Builds.flatMap(b=>
    [b.Platform,b.Role,b.Version,b.Channel,b.Edition,b.Publisher,...b.Regions])].some(field=>field?.toLowerCase().includes(needle)))
  const t=(f:string,e:string)=>fa?f:e
  const size=10
  return <section>
    <p>{t('عنوان‌های حذف‌شده از سرویس','Withdrawn titles')} · {titles.filter(row=>row.Withdrawn).length}</p>
    <label>{t('جست‌وجوی عنوان، نسخه یا منطقه','Search titles, versions or regions')}
      <input type="search" dir="auto" autoComplete="off" maxLength={96} value={query}
        onKeyDown={e=>{if(e.key==='Enter')e.preventDefault()}}
        onChange={e=>{search(e.target.value);go(0)}}/>
    </label>
    {rows.length===0&&<p>{t('نتیجه‌ای پیدا نشد.','No matches.')}</p>}
    {rows.slice(page*size,(page+1)*size).map(row=><details key={row.Game}>
      <summary><bdi>{row.Name}</bdi> · <bdi>{row.Game}</bdi> · {t('ویرایش','Revision')} {row.Revision} · {
        row.Withdrawn?t('لغو دسترسی','Withdrawn'):row.Builds.length===0?t('بدون نسخهٔ مجاز','No approved builds'):
        t('تعداد نسخه‌ها','Builds')+' '+row.Builds.length}</summary>
      <p><bdi>{row.Persian}</bdi> <bdi>{row.Aliases}</bdi></p>
      {row.Builds.map((b,i)=><p key={i}><bdi dir="ltr">{[b.Platform,b.Channel,b.Edition,b.Publisher,b.Role,b.Version,b.Regions.join(', ')].filter(Boolean).join(' · ')}</bdi></p>)}
      {row.Builds.length>0&&<p>{row.Approved?t('تأیید شده','Approved'):t('در انتظار بازبینی مستقل','Independent review required')}</p>}
      {decide&&row.Builds.length>0&&<button type="button" disabled={busy} onClick={()=>decide(row)}>
        {row.Approved?t('پس گرفتن تأیید','Withdraw approval'):t('تأیید این بازی','Approve title')}
      </button>}
    </details>)}
    {rows.length>size&&<div>
      <button type="button" disabled={!page} onClick={()=>go(page-1)}>{t('قبلی','Previous')}</button>
      <bdi>{page+1} / {Math.ceil(rows.length/size)}</bdi>
      <button type="button" disabled={(page+1)*size>=rows.length} onClick={()=>go(page+1)}>{t('بعدی','Next')}</button>
    </div>}
  </section>
}

export default function CatalogUpload({fa,busy,working,notify,refresh,reviewer}:Props){
  const [review,setReview]=useState<Review>()
  const t=(f:string,e:string)=>fa?f:e
  const reject=t('فهرست رد شد. امضا، نسخه و تاریخ انقضا را بررسی کنید.','Catalog rejected. Check signature, revision and expiry.')
  const decide=async(row:Title)=>{
    if(!review||busy||!reviewer)return
    working(true)
    try{
      const headers={'X-RouterX':'1','Content-Type':'application/octet-stream','X-RouterX-Game':row.Game}
      const response=await confirmedUpload('/v1/admin-catalog-'+(row.Approved?'withdraw':'approve'),new Headers(headers),review.body)
      if(response.status!==204)throw Error()
      setReview({...review,Titles:review.Titles?.map(t=>t.Game===row.Game?{...t,Approved:!row.Approved}:t)??null})
      notify(t('تصمیم ثبت شد.','Decision recorded.'))
    }catch{
      setReview(undefined)
      notify(t('وضعیت تأیید را دوباره بررسی کنید.','Recheck the approval status.'))
    }finally{working(false)}
  }
  const submit=async(event:FormEvent<HTMLFormElement>)=>{
    event.preventDefault()
    if(busy||(review&&reviewer))return
    const file=event.currentTarget.querySelector<HTMLInputElement>('input[type=file]')?.files?.[0]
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
      const response=review?await confirmedUpload('/v1/admin-catalog',headers,body):await fetch('/v1/admin-catalog-preview',{method:'POST',headers,body})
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
      {review.Titles&&<TitleReview titles={review.Titles} fa={fa} busy={busy} decide={reviewer?decide:undefined}/>}
      {review.Rules===0&&<p role="alert">{t('همه قوانین حذف می‌شوند. اتصال جدیدی مجاز نخواهد بود.','This withdraws every rule. No new game connections will be authorized.')}</p>}
      <p>{t('انقضا','Expires')} <bdi>{new Date(review.Expires).toLocaleString(fa?'fa-IR':'en-GB')}</bdi></p>
      <p>{t('مجوزهای فعلی تا پایان اعتبار باقی می‌مانند.','Existing grants remain valid until expiry.')}</p>
    </section>:<label>{t('فهرست امضاشده','Signed catalog')}<input type="file" accept=".signed" required disabled={busy}/></label>}
    {review&&<button type="button" disabled={busy} onClick={()=>setReview(undefined)}>{t('لغو','Cancel')}</button>}
    {(!review||!reviewer)&&<button className="primary" type="submit" disabled={busy||review?.Titles?.some(row=>row.Builds.length>0&&!row.Approved)}>{review?<ShieldCheck size={18}/>:<Upload size={18}/>}
      {review?t('انتشار تغییرات','Publish changes'):t('بررسی امضا','Review changes')}
    </button>}
  </form>
}
