import {useState} from 'react'
import {ChartNoAxesCombined, ChevronDown, Trash2} from 'lucide-react'

type Point={time:number,paths:number[][],recovering:boolean}
type Report={started:number,ended?:number,points:Point[]}
export type History=Report[]

// Window memory only. Store relay snapshots without process, game or network
// identifiers. Empty polls remain gaps instead of inventing a zero RTT.
export function observe(history:History,state:string,paths:number[][],time:number):History{
 const [last,...older]=history
 const active=last&&last.ended===undefined
 if(!['ready','dual','single','recovering'].includes(state)){
   if(!active||state==='connecting')return history
   return [{...last,ended:time},...older]
 }
 const point={time,paths,recovering:state==='recovering'}
 if(!active)return [{started:time,points:[point]},...history.slice(0,4)]
 return [{...last,points:[...last.points.slice(-59),point]},...older]
}

function quantile(values:number[],fraction:number){
 const sorted=[...values].sort((a,b)=>a-b)
 return sorted[Math.ceil(sorted.length*fraction)-1]
}

function Trace({report,id,fa}:{report:Report,id:number,fa:boolean}){
 const t=(f:string,e:string)=>fa?f:e
 const slots=report.points.map(p=>p.paths.find(row=>row[0]===id))
 const rtt=slots.flatMap(leg=>leg?[leg[1]]:[])
 if(!rtt.length)return null
 const peak=Math.max(...rtt,1)
 const loss=Math.max(...slots.flatMap(leg=>leg?[leg[3]]:[]))
 const count=slots.length
 const ms=(n:number)=>(n/1000).toFixed(1)+' ms'
 const title=t('مسیر','Path')+' '+(id===0?'A':'B')
 return <div className={'trace path'+id}>
   <div className="traceHeading"><strong>{title}</strong><small>{rtt.length} {t('نمونه',rtt.length===1?'sample':'samples')}</small></div>
   <svg viewBox="0 0 360 70" preserveAspectRatio="none" dir="ltr" role="img"
     aria-label={title+' · '+t('زمان رفت‌وبرگشت رله در هر بررسی','Relay RTT by observation')}>
     {[14,36,58].map(y=><path key={y} d={'M0 '+y+'h360'} stroke="var(--line)" strokeDasharray="3 4"/>)}
     {slots.map((leg,i)=>{
       const x=354-(count-i-1)*Math.min(18,348/Math.max(1,count-1))
       const h=leg?Math.max(2,leg[1]/peak*56):0
       return leg?<rect key={i} x={x-2} y={65-h} width={4} height={h} rx={2} fill="currentColor">
         <title>{ms(leg[1])}</title></rect>:<circle key={i} cx={x} cy={64} r={2} fill="var(--muted)"/>
     })}
   </svg>
   <dl>{[
    [t('میانه','Median'),ms(quantile(rtt,.5))],
    [t('صدک ۹۵','P95'),rtt.length>=20?ms(quantile(rtt,.95)):'—'],
    [t('اوج اتلاف QUIC','Peak QUIC loss'),(loss/100).toFixed(2)+'%']
   ].map(([label,v])=><div key={label}><dt>{label}</dt><dd dir="ltr">{v}</dd></div>)}</dl>
 </div>
}

export default function SessionReports({history,fa,clear}:{history:History,fa:boolean,clear:()=>void}){
 const [expanded,show]=useState(false)
 const [selected,select]=useState<number>()
 const t=(f:string,e:string)=>fa?f:e
 const time=(stamp:number)=>new Date(stamp).toLocaleTimeString(fa?'fa-IR':'en-GB')
 const report=history.find(r=>r.started===selected)??history[0]
 if(!report)return null
 const count=report.points.filter(p=>p.recovering).length
 const live=report.ended===undefined
 return <section className="reports">
  <button className="reportButton" aria-expanded={expanded} aria-controls="reportContent" onClick={()=>show(!expanded)}>
    <ChartNoAxesCombined size={19}/>{t('گزارش اتصال‌ها','Session reports')}<ChevronDown size={17}/>
  </button>
  <div id="reportContent" hidden={!expanded}>
   {expanded&&<>
   <div className="reportBar">
     <label>{t('بازه مشاهده','Observation window')}
       <select value={report.started} onChange={e=>select(Number(e.target.value))}>
        {history.map(r=><option key={r.started} value={r.started}>{time(r.started)} – {r.ended===undefined?t('اکنون','Now'):time(r.ended)}</option>)}
       </select>
     </label>
     <button onClick={()=>{select(undefined);show(false);clear()}}><Trash2 size={16}/>{t('پاک کردن گزارش‌ها','Clear reports')}</button>
   </div>
   <h3>{live?t('اتصال فعلی','Current connection'):t('اتصال گذشته','Past connection')} · {t('بررسی در زمان بازیابی','Recovery observations')} {count}</h3>
   <div className="traces">{[0,1].map(id=><Trace key={id} report={report} id={id} fa={fa}/>)}</div>
   {!report.points.some(p=>p.paths.length>0)&&<p>{t('اندازه‌گیری رله در دسترس نیست.','No relay measurements available.')}</p>}
   <p>{t('زمان رفت‌وبرگشت رله با پینگ بازی تفاوت دارد. هر ستون یک بررسی است و نقطه به معنی نبود داده است. صدک ۹۵ به ۲۰ نمونه نیاز دارد. تا ۶۰ بررسی از پنج اتصال در حافظه این پنجره می‌ماند.',
    'Each bar shows a relay RTT reading. Dots mark gaps. Game ping can differ. P95 needs 20 samples. This window keeps up to 60 checks per connection for the last five connections in memory.')}</p>
   </>}
  </div>
 </section>
}
