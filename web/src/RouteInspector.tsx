import {useState} from 'react'
import {ChevronRight, Network, Route, RadioTower} from 'lucide-react'

type Row=Record<string,string|number|boolean|null>
type Props={rows:Row[],fa:boolean,health:Map<string,string>}

// The server has already verified the signed graph. Follow directed edges
// only, in signed order. Do not rank routes by unmeasured latency.
function shortest(rows:Row[],start:string,end:string){
 const nodes=new Map(rows.filter(r=>r.state==='active').map(r=>[String(r.node),r]))
 if(!nodes.has(start)||!nodes.has(end))return []
 const parents=new Map([[start,'']])
 const queue=[start]
 for(let i=0;i<queue.length;i++){
   const id=queue[i]
   if(id===end){
     const result:Row[]=[]
     for(let current=id;current;current=parents.get(current)!)result.push(nodes.get(current)!)
     return result.reverse()
   }
   for(const next of String(nodes.get(id)?.outbound||'').split(', ')){
     if(nodes.has(next)&&!parents.has(next)){
       parents.set(next,id)
       queue.push(next)
     }
   }
 }
 return []
}

export default function RouteInspector({rows,fa,health}:Props){
 const t=(f:string,e:string)=>fa?f:e
 const inputs=rows.filter(r=>r.state==='active'&&r.role==='ingress')
 const outputs=rows.filter(r=>r.state==='active'&&r.role==='egress')
 const [from,chooseFrom]=useState('')
 const [to,chooseTo]=useState('')
 const selected=(options:Row[],id:string)=>options.some(r=>r.node===id)?id:String(options[0]?.node||'')
 const start=selected(inputs,from),end=selected(outputs,to)
 const path=shortest(rows,start,end)
 const fmt=(n:number)=>n.toLocaleString(fa?'fa-IR':'en-US')
 const picker=(label:string,options:Row[],value:string,change:(id:string)=>void)=>
   <label>{label}<select dir="ltr" value={value} onChange={event=>change(event.target.value)}>
     {options.map(r=><option key={String(r.node)} value={String(r.node)}>{r.node} · {r.region}</option>)}
   </select></label>
 return <section className="inspector" aria-label={t('بررسی مسیر','Path inspector')}>
   <div className="routeTitle"><small><Route size={19}/>{t('کمترین تعداد پیوند','Fewest configured links')}</small>
   <span>{t('نسخه','Generation')} <bdi>{rows[0].generation}</bdi></span></div>
   {!start||!end?<p>{t('مبدأ و مقصد فعال برای بررسی وجود ندارد.','An active ingress and egress are required.')}</p>:<>
   <div className="routePick">{picker(t('گره ورودی','Ingress node'),inputs,start,chooseFrom)}
     {picker(t('گره خروجی','Egress node'),outputs,end,chooseTo)}</div>
   <div aria-live="polite">
   {path.length?<><ol className="hops" dir="ltr">
     {path.map((r,i)=>{
       const Icon=i===0||i===path.length-1?RadioTower:Network
       const full=Number(r.links)>=Number(r.capacity)
       return <li key={String(r.node)}>{i!==0&&<ChevronRight className="step" aria-hidden="true"/>}
       <div className={full?'hop full':'hop'} dir={fa?'rtl':'ltr'}>
         <strong><Icon size={17} aria-hidden="true"/><bdi>{r.node}</bdi></strong>
         <span><bdi>{r.region}</bdi> · {t('پیوندها','Links')} <bdi dir="ltr">{fmt(Number(r.links))} / {fmt(Number(r.capacity))}</bdi></span>
         <span>{health.get(String(r.node))||'—'}</span>
         <meter min={0} max={Number(r.capacity)} value={Number(r.links)} aria-label={t('پیوندهای تخصیص‌یافته','Assigned links')}/>
         {full&&<em>{t('ظرفیت پیوند تکمیل است','Link limit reached')}</em>}
       </div></li>
     })}
   </ol></>:<p>{t('در این نسخه مسیری بین دو گره وجود ندارد.','No configured path between these nodes.')}</p>}
   </div></>}
   <p>{t('این مسیر از پیکربندی امضاشده به دست آمده است. گزارش گره‌ها تأخیر یا تحویل سرتاسری را تأیید نمی‌کند.','Based on the signed configuration. Node reports cannot establish end-to-end delivery or latency.')}</p>
 </section>
}
