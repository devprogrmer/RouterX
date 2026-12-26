import {useEffect,useState} from 'react'

type Row=Record<string,string|number|boolean|null>
type Job={From:string,To:string,Generation:string,ID:string,Profile:string,Family:number}
type Evidence={Observed:number,Authenticated:boolean,Delivered:[number,number],Expected:number,
 Window:null|{MedianUS:number,P95US:number,P99US:number,JitterUS:number,OverheadPermille:number,Returns:number,Attempts:number,SupportPermille:number}}
type Report={Evidence:Evidence|null,Job:Job,State:string,Forward:string,Reverse:string,Expires:number}
type Props={
 data:Record<string,Row[]>,fa:boolean,busy:boolean,tab:string,
 links:Record<string,string[]>,navigate:(name:'enrollments'|'weights'|'incidents'|'topology')=>void,
 api:(name:string,body:Record<string,unknown>,time:(n:number)=>void)=>Promise<Report>
}
const states:Record<string,string[]>={
 running:['در حال بررسی','Checking'],ready:['آمادهٔ بررسی','Ready for review'],skipped:['انجام نشد','Skipped'],unsupported:['پشتیبانی نمی‌شود','Unsupported'],
 denied:['دسترسی رد شد','Denied'],auth_failed:['احراز هویت ناموفق بود','Authentication failed'],
 timeout:['مهلت به پایان رسید','Timed out'],partial:['ناقص','Partial'],degraded:['افت کیفیت','Degraded'],
 passed:['موفق','Passed'],inconclusive:['نتیجه نامشخص است','Inconclusive'],expired:['منقضی شد','Expired'],cancelled:['لغو شد','Cancelled']
}
const sources:Record<string,string[]>={
 model:['مدل','Model'],deterministic:['قواعد ثابت','Rules'],hold:['بدون تغییر','Hold'],rollback:['بازگردانی','Rollback']
}
export function Operations({data,fa,busy,tab,links,navigate,api}:Props){
 const t=(f:string,e:string)=>fa?f:e
 const locale=fa?'fa-IR':'en-US'
 const fmt=(n:Row[string])=>n==null?'—':BigInt(String(n)).toLocaleString(locale)
 const summary=data.operations?.[0]
 const nodes=data.topology||[]
 const reports=new Map((data.link_health||[]).map(r=>[r.node,r]))
 const active=new Set(nodes.filter(n=>n.state==='active').map(n=>n.node))
 const [profile,setProfile]=useState('wireguard/1')
 const [family,setFamily]=useState(4)
 const [age,setAge]=useState<number>()
 const edges=nodes.filter(n=>active.has(n.node)).flatMap(n=>String(n.outbound||'').split(', ').filter(id=>active.has(id))
    .map(id=>({From:String(n.node),To:id,Generation:String(n.generation),ID:'',Profile:profile,Family:family})))
 const [index,choose]=useState(0)
 const [report,setReport]=useState<Report>()
 const [error,setError]=useState('')
 const [history,remember]=useState<Pick<Report,'State'|'Forward'|'Reverse'>[]>([])
 const [pending,wait]=useState(false)
 const [stale,expire]=useState(false)
 const [deadline,setDeadline]=useState(0)
 const edge=edges[index]
 const metrics=stale?undefined:report?.Evidence
 const windowStats=metrics?.Window
 useEffect(()=>{
   if(!metrics)return
   const id=setInterval(()=>setAge(value=>value==null?undefined:value+1),1000)
   return ()=>clearInterval(id)
 },[metrics])
 const label=(key:string)=>states[key]?.[fa?0:1]||'—'
 useEffect(()=>{
   if(!deadline)return
   const check=()=>{if(Date.now()>=deadline)expire(true)}
   const timer=window.setTimeout(()=>expire(true),Math.max(0,deadline-Date.now()))
   document.addEventListener('visibilitychange',check)
   return ()=>{clearTimeout(timer);document.removeEventListener('visibilitychange',check)}
 },[deadline])
 async function send(op:string){
   if(pending||busy||!edge)return
   const job=op==='prepare'||op==='retest'?edge:report?.Job
   if(!job)return
   wait(true);setError('');setReport(undefined);setDeadline(0)
   const start=Date.now()
   let server=NaN
   try{
     const r=await api('admin-pair-'+op,{Job:job},v=>{server=v})
     if(!Number.isFinite(server)||!Number.isSafeInteger(r.Expires)||r.Job.From!==job.From||r.Job.To!==job.To||
        r.Job.Profile!==job.Profile||r.Job.Family!==job.Family||r.Job.Generation!==job.Generation||!(/^[a-f0-9]{32}$/).test(r.Job.ID)||(job.ID&&job.ID!==r.Job.ID)||
        ![r.State,r.Forward,r.Reverse].every(s=>Object.hasOwn(states,s))||
        (r.State==='passed'&&(!r.Evidence?.Authenticated||!r.Evidence.Window||r.Evidence.Window.Returns<100||r.Forward!=='passed'||r.Reverse!=='passed')))throw Error()
     const until=start+Math.min(60000,r.Expires*1000-server-1000)
     setAge(r.Evidence?Math.max(0,Math.floor(server/1000)-r.Evidence.Observed):undefined)
     expire(until<=Date.now());setDeadline(until);setReport(r)
     if(!['ready','running'].includes(r.State)&&until>Date.now()){
       const entry={State:r.State,Forward:r.Forward,Reverse:r.Reverse}
       remember(old=>[entry,...old].slice(0,8))
     }
   }catch(e){setError((e as Error).message==='403'?'denied':'unavailable')}
   finally{wait(false)}
 }
 function download(){
   // An allowlisted historical summary. No raw job, session, server or route identifiers.
   const url=URL.createObjectURL(new Blob([JSON.stringify({version:1,history})],{type:'application/json'}))
   const a=document.createElement('a')
   a.href=url;a.download='pair-history.json';a.click()
   setTimeout(()=>URL.revokeObjectURL(url),1000)
 }
 const ready=(report?.State==='ready'||report?.State==='running')&&!stale
 const faults=[...reports.values()].filter(r=>['absent','unexpected','mismatch'].includes(String(r.link))).length
 const unknown=[...reports.values()].filter(r=>['stale','missing'].includes(String(r.link))).length
 const decision=data.weights?.[0]
 const health=<span>{t('خطای پیوند','Link faults')} <b>{fmt(faults)}</b> · {t('گزارش قدیمی یا ناموجود','Stale or missing')} <b>{fmt(unknown)}</b></span>
 const time=summary&&new Date(Number(summary.observed)*1000).toLocaleString(locale)
 if(!summary)return <p role="status">{t('گزارش عملیات در دسترس نیست.','Operations summary unavailable.')}</p>
 return <section className="ops" aria-label={t('عملیات شبکه','Network operations')}>
  <div className="opsLine"><strong>{tab==='topology'?t('وضعیت شبکه','Network snapshot'):t('بازیابی و کنترل مسیر','Recovery and route control')}</strong>
  <span>{t('آخرین دریافت','Last refresh')} · <bdi>{time}</bdi></span></div>
  {tab==='topology'?<>
   <div className="opsStats">
    {[[t('نشست فعال','Active leases'),fmt(summary.active)],[t('ارسال (بایت)','Sent (bytes)'),fmt(summary.sent)],[t('دریافت (بایت)','Received (bytes)'),fmt(summary.received)]].map(([key,v])=><div key={key}>{key}<strong>{v}</strong></div>)}
   </div>
   <p>{t('گروه‌های دارای اجماع در بازهٔ فعلی طی ۱۴ روز','ISP groups with consensus in this time slot over 14 days')} · {t('ثابت','Fixed')} {fmt(summary.fixed)} · {t('همراه','Mobile')} {fmt(summary.mobile)} · {t('منطقه‌ای','Regional')} {fmt(summary.regional)}</p>
   <div className="opsLine">{nodes.length?health:t('طرح در دسترس نیست','Plan unavailable')}
    <button disabled={busy} onClick={()=>navigate('enrollments')}>{t('مدیریت گواهی سرورها','Manage server certificates')}</button>
   </div>
   <div className="opsNodes">{nodes.map(n=>{
     const row=reports.get(n.node),state=String(row?.link||'missing')
     return <div key={String(n.node)}><bdi>{n.node}</bdi><span>{links[state]?.[fa?0:1]}</span>
       <span>{t('پیوند','Links')} <bdi>{fmt(n.links)} / {fmt(n.capacity)}</bdi> · {t('بار','Load')} {row?.load_pct==null||state==='stale'?'—':fmt(row.load_pct)+'%'}</span></div>
   })}</div>
   <h4>{t('آزمون سازگاری دو سر پیوند','Pair compatibility test')}</h4>
   {!edges.length?<p>{t('پیوند فعالی برای بررسی وجود ندارد.','No active edge to review.')}</p>:<>
    <p>{t('آزمون جداگانه ممکن است نشست کوتاهی بین گره‌ها برقرار کند. ترافیک بازیکن و مسیر فعال تغییر نمی‌کنند.','An isolated test may open a short session between nodes. Player traffic and the active route stay unchanged.')}</p>
    <div className="opsActions"><label>{t('پیوند امضاشده','Signed edge')}
    <select dir="ltr" value={index} disabled={pending||ready} onChange={e=>{choose(Number(e.target.value));setReport(undefined);setError('')}}>
     {edges.map((j,i)=><option key={i} value={i}>{j.From} → {j.To}</option>)}
    </select></label>
    <label>{t('پروتکل و نسخه','Transport and version')}
     <select dir="ltr" disabled={pending||ready} value={profile} onChange={e=>{setProfile(e.target.value);setReport(undefined);setError('')}}>
      {['wireguard/1','quic-datagram/1','tls-stream/1'].map(p=><option key={p}>{p}</option>)}
     </select>
    </label>
    <label>{t('خانوادهٔ نشانی','Address family')}
     <select dir="ltr" disabled={pending||ready} value={family} onChange={e=>{setFamily(Number(e.target.value));setReport(undefined);setError('')}}>
      <option value="4">IPv4</option><option value="6">IPv6</option>
     </select>
    </label>
    {ready?<><button disabled={busy||pending} onClick={()=>send('check')}>{t('دریافت نتیجه','Check result')}</button>
    <button disabled={busy||pending} onClick={()=>send('cancel')}>{t('لغو بررسی','Cancel review')}</button></>:
    <button disabled={busy||pending} onClick={()=>send(report?'retest':'prepare')}>{report?t('آزمون دوباره','Retest'):t('آزمون سازگاری','Test compatibility')}</button>}</div>
    <div role="status">{pending?t('در حال بررسی…','Checking…'):error==='denied'?label(error):error?t('ارتباط برقرار نشد. دوباره تلاش کنید.','Service unavailable. Try again.'):report&&<>
     <strong>{label(stale?'expired':report.State)}</strong>
     {!stale&&<div className="opsLine"><span><bdi dir="ltr">{report.Job.From} → {report.Job.To}</bdi> · {label(report.Forward)}</span>
      <span><bdi dir="ltr">{report.Job.To} → {report.Job.From}</bdi> · {label(report.Reverse)}</span></div>}
    </>}</div>
    {report&&!stale&&!ready&&<>
      <div className="opsStats">
       <div>{t('احراز هویت','Authenticated')}<strong>{metrics?metrics.Authenticated?t('بله','Yes'):t('خیر','No'):'—'}</strong></div>
       <div>{t('عمر آزمون (ثانیه)','Age (seconds)')}<strong>{fmt(age??null)}</strong></div>
       <div>{t('تحویل رفت و برگشت','Forward and return delivery')}<strong dir="ltr">{metrics?.Authenticated?metrics.Delivered.map(n=>fmt(n)+'/'+fmt(metrics.Expected)).join(' · '):'—'}</strong></div>
       <div>{t('پاسخ‌های زمان‌سنجی','Timed replies')}<strong dir="ltr">{windowStats?fmt(windowStats.Returns)+'/'+fmt(windowStats.Attempts):'—'}</strong></div>
      </div>
      <p><bdi dir="ltr">RTT p50 / p95 / p99 (µs) · {windowStats?[windowStats.MedianUS,windowStats.P95US,windowStats.P99US].map(fmt).join(' / '):'—'}</bdi></p>
      <p>{t('نوسان','Jitter')} {windowStats?fmt(windowStats.JitterUS)+' µs':'—'} · {t('سربار','Overhead')} {windowStats?fmt(windowStats.OverheadPermille)+'‰':'—'} · {t('پوشش نمونه','Sample support')} {windowStats?fmt(windowStats.SupportPermille)+'‰':'—'}</p>
      <p>{t('سقف بار داده مشخص نیست. این آزمون پینگ بازی را نشان نمی‌دهد.','Payload ceiling unknown. Timing covers the two nodes only.')}</p>
      <p>{report.State==='passed'?t('شرایط این پروتکل تأیید شد. مسیر فعال تغییری نکرد.','This profile met the thresholds. The active route is unchanged.'):t('پیش از آزمون دوباره، گزارش هر دو گره را بررسی کنید.','Check both node reports before retesting.')}</p>
    </>}
    <button disabled>{t('ایجاد پیوند','Create link')}</button>
    {history.length>0&&<details><summary>{t('سوابق این نما','History in this view')} · {fmt(history.length)}</summary>
      <ol>{history.map((item,i)=><li key={i}>{label(item.State)} · {t('رفت','Forward')} {label(item.Forward)} · {t('برگشت','Return')} {label(item.Reverse)}</li>)}</ol>
      <button onClick={download}>{t('دریافت گزارش بدون شناسه','Export without identifiers')}</button>
    </details>}
    <p>{t('نتیجهٔ انتقال فقط از کنترل‌گر دریافت می‌شود. بررسی مسیر را فعال نمی‌کند.','Only the controller can provide delivery results. Review leaves the route unchanged.')}</p>
   </>}
  </>:<>
   <div className="opsLine">{nodes.length?health:t('وضعیت پیوندها نامشخص است','Link status unknown')}
    <button onClick={()=>navigate('topology')}>{t('بررسی پیوندها','Inspect links')}</button></div>
   <p>{t('بازیابی خودکار','Automatic recovery')} · {!nodes.length||!summary.recovery?t('وضعیت زمان‌بندی نامشخص است.','Scheduler status unknown.'):
    summary.recovery==='paused'?t('پذیرش متوقف شده است. منتظر پایان نشست‌های فعلی بمانید.','Admissions paused. Wait for existing leases to finish.'):
    summary.recovery==='manual'?t('زمان‌بندی خودکار غیرفعال است.','Automatic scheduling disabled.'):
    t('زمان‌بندی فعال است. بازگشت گره به گزارش پایدار و بار کمتر از ۷۵٪ نیاز دارد.','Scheduling enabled. Re-entry requires a stable report and load below 75%.')}</p>
   {nodes.length>0&&<p>{t('در حال تخلیه','Draining')} {fmt(nodes.filter(n=>n.state==='drain').length)} · {t('قرنطینه','Quarantined')} {fmt(nodes.filter(n=>n.state==='quarantine').length)}</p>}
   <div className="opsLine"><span>{summary.model?t('مدل پیکربندی شده است','Model configured'):t('کنترل مبتنی بر قواعد','Rules-based control')}</span>
    {decision?<span>{t('آخرین تصمیم','Latest decision')} · <bdi>{decision.pair}</bdi> · {sources[String(decision.source)]?.[fa?0:1]||'—'} · {t('اطمینان','Confidence')} {fmt(decision.confidence)}%</span>:t('هنوز تصمیمی ثبت نشده است.','No recorded decision.')}
    {tab==='incidents'&&<button onClick={()=>navigate('weights')}>{t('بررسی سیاست مسیر','Review route policy')}</button>}
   </div>
  </>}
 </section>
}
