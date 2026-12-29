import {latency,packetLoss,numberLabel} from './measurements'
import {useEffect,useRef,useState} from 'react'
import {ChartNoAxesCombined, ChevronDown, Trash2, X} from 'lucide-react'

type Point={time:number,paths:number[][],state:string}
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
 const point={time,paths,state}
 if(!active)return [{started:time,points:[point]},...history.slice(0,4)]
 return [{...last,points:[...last.points.slice(-59),point]},...older]
}

function quantile(values:number[],fraction:number){
 const sorted=[...values].sort((a,b)=>a-b)
 return sorted[Math.ceil(sorted.length*fraction)-1]
}

type Inspection = {report:Report,fa:boolean,index:number,pick:(n:number)=>void}
function Trace({report,id,fa,index,pick,peak}:Inspection & {id:number,peak:number}){
 const t=(f:string,e:string)=>fa?f:e
 const slots=report.points.map(p=>p.paths.find(row=>row[0]===id))
 const rtt=slots.flatMap(leg=>leg?[leg[1]]:[])
 if(!rtt.length)return null
 const loss=Math.max(...slots.flatMap(leg=>leg?[leg[3]]:[]))
 const count=slots.length
 const step=Math.min(18,348/Math.max(1,count-1))
 const position=(i:number)=>354-(count-i-1)*step
 const ms=(n:number)=>latency(fa,n)
 const title=t('مسیر','Path')+' '+(id===0?'A':'B')
 return <div className={'trace path'+id}>
   <div className="traceHeading"><strong>{title}</strong><small>{numberLabel(fa,rtt.length)} {t('نمونه',rtt.length===1?'sample':'samples')}</small></div>
   <svg viewBox="0 0 360 70" preserveAspectRatio="none" role="img"
     onClick={event=>{
       const bounds=event.currentTarget.getBoundingClientRect()
       const x=(event.clientX-bounds.left)*360/bounds.width
       if(x>=position(0)-step/2)pick(Math.min(count-1,Math.round((x-position(0))/step)))
     }}
     aria-label={title+' · '+t('زمان رفت‌وبرگشت رله در هر بررسی','Relay RTT by observation')}>
     {[14,36,58].map(y=><path key={y} d={'M0 '+y+'h360'} stroke="var(--line)" strokeDasharray="3 4"/>)}
     <line x1={position(index)} x2={position(index)} y1="0" y2="70" stroke="currentColor" opacity=".24" strokeWidth="9"/>
     <line x1={position(index)} x2={position(index)} y1="0" y2="70" stroke="var(--ink)" strokeDasharray="2 4"/>
     {/* Do not bridge gaps in the relay series. Retain the observation
         bars and their full scale for picking individual measurements. */}
     {slots.map((leg,i)=>{
       const previous=slots[i-1]
       if(!leg||!previous)return null
       return <line key={i} x1={position(i-1)} x2={position(i)}
         y1={65-Math.max(2,previous[1]/peak*56)} y2={65-Math.max(2,leg[1]/peak*56)}
         stroke="currentColor" strokeWidth="1.8" vectorEffect="non-scaling-stroke"/>
     })}
     {slots.map((leg,i)=>{
       const x=position(i)
       const h=leg?Math.max(2,leg[1]/peak*56):0
       return leg?<rect key={i} x={x-2} y={65-h} width={4} height={h} rx={2} fill="currentColor" opacity={i===index?1:.4}>
         <title>{ms(leg[1])}</title></rect>:<circle key={i} cx={x} cy={64} r={2} fill="var(--muted)"/>
     })}
   </svg>
   <dl>{[
    [t('میانه','Median'),ms(quantile(rtt,.5))],
    [t('صدک ۹۵','P95'),rtt.length>=20?ms(quantile(rtt,.95)):'—'],
    [t('اوج اتلاف QUIC','Peak QUIC loss'),packetLoss(fa,loss)]
   ].map(([label,v])=><div key={label}><dt>{label}</dt><dd dir="ltr">{v}</dd></div>)}</dl>
 </div>
}

// Use the service's reported state independently of the metrics request.
// An empty metrics response does not imply that either path went down.
function RouteTimeline({report,fa,index,pick}:Inspection){
 const t=(f:string,e:string)=>fa?f:e
 const states:Record<string,string>={
   ready:t('مسیر آماده','Endpoint ready'),
   dual:t('دو مسیر متصل','Two paths online'),
   single:t('یک مسیر متصل','One path online'),
   recovering:t('بازیابی مسیرها','Restoring paths')
 }
 const points=report.points
 const runs=points.flatMap((p,i)=>i===0||p.state!==points[i-1].state?[i]:[])
 const current=runs.filter(i=>i<=index).length-1
 const point=points[index]
 const time=(p:Point)=>new Date(p.time).toLocaleTimeString(fa?'fa-IR':'en-GB')
 const prev=runs[current-1]
 const next=runs[current+1]
 const count=(runs[current+1]??points.length)-runs[current]
 const caption=t('شروع این وضعیت','First seen')+' '+time(points[runs[current]])+' · '+numberLabel(fa,count)+' '+t('بررسی',count===1?'check':'checks')
 return <section className="routeTimeline" aria-label={t('روند اتصال','Route timeline')}>
   <div className="timelineHead">
     <strong aria-live="polite" className={'routeState '+point.state}><i aria-hidden="true"/>{states[point.state]}</strong>
     <small>{t('تغییر وضعیت','State changes')} <bdi>{numberLabel(fa,runs.length-1)}</bdi></small>
     <div>
       <button type="button" disabled={prev===undefined} onClick={()=>pick(prev)}>{t('قبلی','Previous state')}</button>
       <button type="button" disabled={next===undefined} onClick={()=>pick(next)}>{t('بعدی','Next state')}</button>
     </div>
   </div>
   <div className="stateTrack" dir="ltr" aria-hidden="true">
     {points.map((p,i)=><span key={i} className={p.state+(i===index?' chosen':'')} title={time(p)+' · '+states[p.state]}/>)}
   </div>
   <div className="timelineFoot">
     <small>{caption}</small>
     {point.state!=='recovering'&&!point.paths.length&&<small>{t('اندازه‌گیری رله در دسترس نیست.','Relay measurements unavailable.')}</small>}
   </div>
 </section>
}

function Compare({report,fa,index,pick,follow,reset}:Inspection & {follow:boolean,reset:()=>void}){
 const t=(f:string,e:string)=>fa?f:e
 const point=report.points[index]
 const when=new Date(point.time).toLocaleTimeString(fa?'fa-IR':'en-GB')
 const legs=[0,1].map(id=>point.paths.find(leg=>leg[0]===id))
 const ms=(micros:number)=>latency(fa,micros)
 const position=numberLabel(fa,index+1)+' / '+numberLabel(fa,report.points.length)
 const delta=legs[0]&&legs[1]?ms(Math.abs(legs[0][1]-legs[1][1])):null
 const unavailable=t('بدون داده','No reading')
 const status=point.state==='recovering'?t('در حال بازیابی مسیر','Recovering paths'):
   delta?t('اختلاف زمان رفت‌وبرگشت رله','Relay RTT gap'):t('داده برای مقایسه کافی نیست','Insufficient data for comparison')
 const label=t('بررسی هم‌زمان دو مسیر','Compare paths at one observation')
 const describe=legs.map((row,id)=>(id===0?'A ':'B ')+(row?ms(row[1]):unavailable)).join(' · ')
 return <section className="inspect" aria-label={label}>
   <div className="inspectBar">
     <strong>{t('زمان بررسی','Observed at')} <bdi>{when}</bdi></strong>
     <small dir="ltr">{position}</small>
     <button type="button" aria-pressed={follow} onClick={reset}>
       {report.ended===undefined?t('دنبال کردن آخرین نمونه','Follow latest'):t('آخرین نمونه','Latest reading')}
     </button>
   </div>
   <input type="range" dir="ltr" min={1} max={report.points.length} step={1} value={index+1}
     disabled={report.points.length===1} aria-label={t('نمونه اتصال','Connection sample')}
     aria-valuetext={when+' · '+describe+' · '+status} onChange={e=>pick(e.currentTarget.valueAsNumber-1)}/>
   <div className="inspectValues">
     {legs.map((row,id)=><div key={id}>
        <small>{t('مسیر','Path')} {id===0?'A':'B'}</small>
        <bdi>{row?ms(row[1]):unavailable}</bdi>
        {row&&<small>QUIC · <bdi dir="ltr">{packetLoss(fa,row[3])}</bdi> {t('اتلاف','loss')}</small>}
     </div>)}
     <div><small>{status}</small>{delta&&<bdi>{delta}</bdi>}</div>
   </div>
 </section>
}

export default function SessionReports({history,fa,clear,uncertain}:{uncertain:boolean,history:History,fa:boolean,clear:()=>void}){
 const [expanded,show]=useState(false)
 const opener=useRef<HTMLButtonElement>(null)
 const heading=useRef<HTMLHeadingElement>(null)
 function closeReport(){
   show(false)
   opener.current?.focus()
 }
 useEffect(()=>{
   if(expanded)heading.current?.focus()
 },[expanded])
 const [pinned,pin]=useState<Point>()
 const [selected,select]=useState<number>()
 const t=(f:string,e:string)=>fa?f:e
 const time=(stamp:number)=>new Date(stamp).toLocaleTimeString(fa?'fa-IR':'en-GB')
 const report=history.find(r=>r.started===selected)??history[0]
 useEffect(()=>{
   if(pinned&&!report?.points.includes(pinned))pin(undefined)
 },[pinned,report])
 if(!report)return null
 const count=report.points.filter(p=>p.state==='recovering').length
 const live=report.ended===undefined
 const peak=Math.max(1,...report.points.flatMap(point=>point.paths.map(row=>row[1])))
 // Preserve the actual reading as new samples arrive. Once evicted, the
 // selection follows the newest reading instead of pointing at another time.
 const at=pinned?report.points.indexOf(pinned):-1
 const inspection={report,fa,index:at<0?report.points.length-1:at,pick:(n:number)=>pin(report.points[n])}
 return <section className="reports">
  <button ref={opener} className="reportButton" aria-expanded={expanded} aria-controls="reportContent" onClick={()=>show(!expanded)}>
    <ChartNoAxesCombined size={19}/>{t('گزارش اتصال‌ها','Session reports')}<ChevronDown size={17}/>
  </button>
  <aside id="reportContent" aria-labelledby="reportTitle" hidden={!expanded}
    onKeyDown={event=>{if(event.key==='Escape')closeReport()}}>
   {expanded&&<>
   <div className="sheetHead">
     <button onClick={closeReport}>{t('بازگشت','Back')}</button>
     <small dir="ltr">RouterX · Windows</small>
     <button onClick={closeReport} aria-label={t('بستن','Close')}><X size={20}/></button>
   </div>
   <h4 id="reportTitle" tabIndex={-1} ref={heading}>{t('گزارش نشست','Session report')}</h4>
   <div className="reportBar">
     <label>{t('بازه مشاهده','Observation window')}
       <select value={report.started} onChange={e=>{pin(undefined);select(Number(e.target.value))}}>
        {history.map(r=><option key={r.started} value={r.started}>{time(r.started)} – {r.ended===undefined?t('اکنون','Now'):time(r.ended)}</option>)}
       </select>
     </label>
     <button onClick={()=>{pin(undefined);select(undefined);show(false);clear()}}><Trash2 size={16}/>{t('پاک کردن گزارش‌ها','Clear reports')}</button>
   </div>
   <h3>{live&&uncertain?t('آخرین اتصال مشاهده‌شده','Last observed connection'):live?t('اتصال فعلی','Current connection'):t('اتصال گذشته','Past connection')} · {t('بررسی در زمان بازیابی','Recovery observations')} {numberLabel(fa,count)}</h3>
   <div className="traces">{[0,1].map(id=><Trace key={id} {...inspection} id={id} peak={peak}/>)}</div>
   <RouteTimeline {...inspection}/>
   <Compare {...inspection} follow={at<0} reset={()=>pin(undefined)}/>
   {!report.points.some(p=>p.paths.length>0)&&<p>{t('اندازه‌گیری رله در دسترس نیست.','No relay measurements available.')}</p>}
   <p>{t('مقیاس هر دو نمودار یکسان است. زمان رفت‌وبرگشت رله با پینگ بازی تفاوت دارد. هر ستون یک بررسی است و نقطه به معنی نبود داده است. صدک ۹۵ به ۲۰ نمونه نیاز دارد. تا ۶۰ بررسی از پنج اتصال در حافظه این پنجره می‌ماند.',
    'Both charts use the same scale. Each bar shows a relay RTT reading. Dots mark gaps. Game ping can differ. P95 needs 20 samples. This window keeps up to 60 checks per connection for the last five connections in memory.')}</p>
   </>}
  </aside>
 </section>
}
