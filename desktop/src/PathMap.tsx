import {latency,packetLoss} from './measurements'
import {useState} from 'react'
import {Monitor, Radio} from 'lucide-react'

// Show only the measured client-to-relay legs. A path number does not identify
// an egress region or prove that any particular game packet traversed it.
export default function PathMap({fa,legs}:{fa:boolean,legs:number[][]}){
 const [pinned,pin]=useState<number>()
 const t=(f:string,e:string)=>fa?f:e
 const slots=[0,1].map(id=>legs.find(row=>row[0]===id))
 const active=pinned??legs[0]?.[0]??0
 const current=slots[active]
 const name=(id:number)=>t('مسیر','Path')+' '+(id===0?'A':'B')
 return <section className="pathMap" aria-label={t('بررسی مسیر رله','Relay path explorer')}>
   <div className="mapTitle"><span>{t('رایانه من','This PC')}</span><span>{t('رله‌های بازی','Game relays')}</span></div>
   <div className="mapNetwork">
     <svg aria-hidden="true" viewBox="0 0 300 128" preserveAspectRatio="none">
       {[0,1].map(id=><g key={id} className={'arc slot'+id+(slots[id]?' present':'')+(active===id?' picked':'')}>
         <path d={'M20 64 C99 64 89 '+(id===0?32:96)+' 185 '+(id===0?32:96)+' H297'}/>
       </g>)}
     </svg>
     <div className="localPc"><Monitor size={20}/></div>
     <div className="relayList">
       {slots.map((leg,id)=><button type="button" className={'slot'+id} key={id}
         aria-label={t('بررسی ','Inspect ')+name(id)} aria-pressed={id===active}
         aria-description={leg?latency(fa,leg[1])+' RTT':t('بدون اندازه‌گیری','No measurement')}
         onClick={()=>pin(id)}>
         <Radio aria-hidden="true" size={16}/><bdi>{id===0?'A':'B'}</bdi>
         <bdi dir="ltr">{leg?latency(fa,leg[1])+' RTT':'—'}</bdi>
       </button>)}
     </div>
   </div>
   <div className="mapDetail">
     <span>{name(active)}</span>
     {current&&current[2]>=0&&<bdi dir="ltr" title={t('تغییر زمان رفت‌وبرگشت','RTT change')}>Δ {latency(fa,current[2])}</bdi>}
     {current?<bdi dir="ltr">QUIC · {packetLoss(fa,current[3])} {t('اتلاف','loss')}</bdi>:<span>{t('بدون اندازه‌گیری','No measurement')}</span>}
   </div>
 </section>
}
