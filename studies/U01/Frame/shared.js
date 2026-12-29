// Only IDs and simulator choices persist. Never restore a live session or consent.
const FrameStore=(()=>{
 const key=os=>'frame.library.v1.'+os
 const visible=(r,os)=>(os==='Windows'||os==='Android')&&r?.[os]===true
 const index=new Map(frameRecords.map(r=>[r.id,r]))
 const pref=(name,fallback)=>{try{return localStorage.getItem('frame.'+name)??fallback}catch{return fallback}}
 function load(os){
  let s={}
  try{s=JSON.parse(localStorage.getItem(key(os)))||{}}catch{}
  const known=id=>index.has(id)&&visible(index.get(id),os)
  const ids=k=>[...new Set(Array.isArray(s[k])?s[k].filter(known):[])]
  const map=k=>Object.fromEntries(Object.entries(s[k]||{}).filter(([id,v])=>known(id)&&Number.isInteger(v)&&v>=0&&v<({prefs:5,modes:6,regions:5})[k]))
  return Sessions.restore({games:s.games,groups:s.groups,paths:s.paths,servers:s.servers,game:known(s.game)&&!index.get(s.game).cat?s.game:null,apps:ids('apps').filter(id=>index.get(id).cat),
   pins:ids('pins'),fav:ids('fav'),recent:ids('recent').slice(0,100),installed:ids('installed'),
   prefs:map('prefs'),modes:map('modes'),regions:map('regions'),list:s.list===true,
   searches:Array.isArray(s.searches)?s.searches.filter(x=>typeof x==='string').slice(0,6):[],
   view:Array.isArray(s.view)&&typeof s.view[0]==='string'&&[11,7,3,1e8].every((max,i)=>Number.isFinite(s.view[i+1])&&s.view[i+1]>=0&&s.view[i+1]<=max)?s.view:[],unavailable:(s.game&&!known(s.game))||Array.isArray(s.apps)&&s.apps.some(id=>!known(id))},os)
 }
 function save(os,s,fa,light){
  try{
   localStorage.setItem(key(os),JSON.stringify(s))
   for(const [k,v] of Object.entries({os,lang:fa?'fa':'en',theme:light?'light':'dark'}))localStorage.setItem('frame.'+k,v)
   return true
  }catch{return false}
 }
 const slot=(r,os,order)=>{
  if(!visible(r,os))return
  const files=media[r?.id]?.filter(a=>(a.os===os||a.brand===true&&a.slot==='icon'&&r.cat>0)&&/^file:\/\/\/[^"'<>\r\n]+$/i.test(a.url))||[]
  for(const key of order){const item=files.find(a=>a.slot===key&&a.eligible!==false&&(!a.w||!a.h||(key==='portrait'?a.w/a.h<1.12:key==='background'||key.startsWith('screen-')?a.w/a.h>=1.15:true)));if(item)return item}
 }
 return {pref,load,save,visible,index,slot}
})()

// Keep the legacy game as the focused title. Other games have equal session rights.
const Sessions=(()=>{
 const fields={prefs:5,modes:6,regions:5,servers:3,paths:2}
 const ids=s=>[...new Set([s.game,...s.games,...s.apps].filter(Boolean))]
 const live=new Map()
 const key=os=>'frame.demo.'+os
 function restore(s,os){
  const valid=id=>FrameStore.visible(FrameStore.index.get(id),os)
  const clean=list=>Array.isArray(list)?[...new Set(list.filter(valid))]:[]
  const profile=p=>Object.fromEntries(Object.entries(fields).map(([k,n])=>[k,Object.fromEntries(
   Object.entries(p[k]||{}).filter(([id,v])=>valid(id)&&Number.isInteger(v)&&v>=0&&v<n))]))
  Object.assign(s,profile(s))
  s.games=clean(s.games).filter(id=>id!==s.game&&!FrameStore.index.get(id).cat)
  s.groups=(Array.isArray(s.groups)?s.groups:[]).filter(g=>typeof g?.name==='string'&&clean(g.ids).length)
   .slice(0,8).map(g=>({name:g.name.slice(0,32),ids:clean(g.ids),...profile(g)}))
  if(!live.has(os)){
   const table=new Map()
   live.set(os,table)
   try{
    const raw=sessionStorage.getItem(key(os))
    sessionStorage.removeItem(key(os))
    if(performance.getEntriesByType('navigation')[0]?.type!=='reload'){
     for(const [id,x] of JSON.parse(raw||'[]')){
      if(ids(s).includes(id)&&['on','down','retry'].includes(x?.status)&&Number.isFinite(x.start)&&x.start<=Date.now())table.set(id,x)
     }
    }
   }catch{}
  }
  recover(os)
  return s
 }
 function persist(){
  try{for(const [os,map] of live)sessionStorage.setItem(key(os),JSON.stringify([...map]))}catch{}
 }
 addEventListener('pagehide',persist)
 function focus(s,id){
  const games=[s.game,...s.games].filter(x=>x&&x!==id)
  s.game=id||games.shift()||null
  s.games=games
 }
 function toggle(s,os,r){
  if(!FrameStore.visible(r,os))return
  const id=r.id
  if(ids(s).includes(id)){
   live.get(os).delete(id)
   if(s.game===id){s.game=null;focus(s,null)}
   else {s.games=s.games.filter(x=>x!==id);s.apps=s.apps.filter(x=>x!==id)}
  }else if(r.cat)s.apps.push(id)
  else focus(s,id)
 }
 function counts(s,os){
  const list=ids(s),map=live.get(os)
  const on=list.filter(id=>map.get(id)?.status==='on')
  const direct=on.filter(id=>s.prefs[id]===1).length
  return {active:on.length,tunnels:on.length-direct,direct,selected:list.length}
 }
 // Retry belongs to the platform session, even while the dialog is closed.
 const timers=new Map()
 function recover(os){
  clearTimeout(timers.get(os))
  let next=Infinity,changed=false
  for(const entry of live.get(os).values()){
   if(entry.status!=='retry')continue
   const remaining=entry.start+1500-Date.now()
   if(remaining>0)next=Math.min(next,remaining)
   else {entry.status='on';changed=true}
  }
  if(next<Infinity)timers.set(os,setTimeout(()=>recover(os),next))
  if(changed){
   persist()
   window.dispatchEvent(new CustomEvent('frame-recovered',{detail:os}))
  }
 }
 function command(count,t){
  return count>1?t('Connect All','اتصال همه')+' ('+count.toLocaleString(t('en','fa'))+')':t('Connect','اتصال')
 }
 function describe({selected,active,tunnels,direct},t){
  const pair=(label,n)=>label+' '+n.toLocaleString(t('en','fa'))
  return [pair(t('Selected','انتخاب‌شده'),selected),pair(t('Active','فعال'),active),
   pair(t('Tunneled','با تونل'),tunnels),pair(t('Direct','مستقیم'),direct)].join(' · ')
 }
 function panel(s,os,t,save,done,update,focusOnly){
  const map=live.get(os), d=document.createElement('dialog')
  d.className='sessions'
  d.setAttribute('aria-label',t('Sessions','نشست‌ها'))
  document.body.append(d)
  const node=(tag,text='')=>Object.assign(document.createElement(tag),{textContent:text})
  const button=(label,fn,key)=>{
   const b=node('button',label)
   b.dataset.session=key
   b.onclick=fn
   return b
  }
  const num=n=>n.toLocaleString(t('en','fa'))
  const routes=t(['Smart route','Direct · no tunnel','Multipath','Single relay','Multi-hop'],['مسیر هوشمند','مستقیم · بدون تونل','چندمسیری','یک واسطه','چندمرحله‌ای'])
  const cities=t(['Automatic','Frankfurt','Istanbul','Dubai','Amsterdam'],['خودکار','فرانکفورت','استانبول','دبی','آمستردام'])
  const status={on:t('Connected','متصل'),down:t('Failed','قطع شده'),retry:t('Reconnecting…','اتصال دوباره…'),off:t('Disconnected','قطع')}
  const direct=id=>s.prefs[id]===1
  const demo=['Counter-Strike 2','VALORANT','Discord','Spotify'].map(name=>
   frameRecords.find(r=>r.name===name&&FrameStore.visible(r,os))?.id)
  function example(){
   if(map.size){message=t('Disconnect before loading the example.','ابتدا اتصال‌ها را قطع کنید.');draw();return}
   const [first,second,...apps]=demo
   s.game=first;s.games=[second];s.apps=apps
   demo.forEach((id,i)=>{
    s.prefs[id]=[2,0,3,1][i]
    s.regions[id]=[1,4,1,0][i]
    s.modes[id]=s.servers[id]=s.paths[id]=0
   })
   message=t('Example loaded. Choose Connect All to begin.','نمونه آماده است. برای شروع، «اتصال همه» را بزنید.')
   draw()
  }
  let focusRequested=false,message='',meters=[],draft='',opened=new Set()
  function start(id){
   const prev=map.get(id)
   if(prev&&prev.status!=='down')return
   if(!prev&&!direct(id)&&[...map.keys()].filter(x=>!direct(x)).length>=4){
    message=t('Four tunnels in use. Disconnect one to continue.','چهار تونل در حال استفاده است. یکی را قطع کنید.')
    return
   }
   map.set(id,{start:Date.now(),status:prev?'retry':'on'})
   s.recent=[id,...s.recent.filter(x=>x!==id)].slice(0,100)
  }
  function tick(){
   if(document.hidden)return
   for(const [id,m] of meters){
    const x=map.get(id)
    if(!x)continue
    const age=Math.max(0,Date.now()-x.start)
    const sec=Math.floor(age/1000)
    const latency=24+id.length+(s.regions[id]||0)*6+(s.servers[id]||0)*2
    m.textContent=x.status==='on'?[num(latency)+' ms',num(sec*(8+id.length))+' KB',num(Math.floor(sec/60))+':'+num(sec%60).padStart(2,t('0','۰'))].join('   ·   '):'—'
   }
  }
  function draw(){
   const current=document.activeElement?.dataset.session
   const typing=document.activeElement===d.querySelector('input')&&d.querySelector('input')
   const caret=typing&&[typing.selectionStart,typing.selectionEnd]
   const topOffset=d.scrollTop
   const list=ids(s)
   meters=[]
   const top=node('div'),tools=node('div'),footer=node('div')
   top.className=tools.className=footer.className='sessionTools'
   const totals=counts(s,os)
   const summary=node('div',describe(totals,t))
   summary.className='sessionCounts'
   Object.assign(summary.dataset,totals)
   summary.setAttribute('aria-live','polite')
   top.append(node('strong',t('Active sessions','نشست‌های فعال')+' · '+num(totals.active)),button(t('Close','بستن'),()=>d.close(),'close'))
   const all=button(command(list.length,t),()=>{message='';list.forEach(start);draw()},'all')
   all.className='sessionGold'
   all.disabled=!list.some(id=>!map.has(id)||map.get(id).status==='down')
   const off=button(t('Disconnect all','قطع همه'),()=>{message='';map.clear();draw()},'off')
   off.disabled=!map.size
   if(list.length>1)tools.append(all,off)
   if(demo.every(Boolean))tools.append(button(t('Load example','بارگذاری نمونه'),example,'example'))
   const notice=node('p',message)
   notice.setAttribute('role','status')
   d.replaceChildren(top,summary,node('p',t('Simulation only · No traffic routed. Four tunnel slots. Direct uses none. Multipath requires two compatible links.','شبیه‌سازی است و ترافیکی منتقل نمی‌شود. اتصال مستقیم از سهمیهٔ چهار تونل کم نمی‌کند. چندمسیری به دو ارتباط سازگار نیاز دارد.')),tools,notice)
   for(const id of list){
    const r=FrameStore.index.get(id),x=map.get(id),row=node('section'),line=node('div')
    row.dataset.entry=id
    line.className='sessionTools'
    const art=FrameStore.slot(r,os,['icon','logo'])
    const mark=node('span',Array.from(r.name.trim())[0])
    mark.className='sessionMark'
    mark.setAttribute('aria-hidden','true')
    if(art&&(!art.w||art.w>=16)){
     const img=new Image()
     img.alt='';img.onload=()=>{if(img.naturalWidth>=16&&img.naturalHeight>=16)mark.replaceChildren(img)};img.src=art.url
    }
    line.append(mark)
    const name=node('bdi',r.name)
    const active=x&&x.status!=='down'
    const action=button(active?t('Disconnect','قطع اتصال'):x?t('Reconnect','اتصال دوباره'):t('Connect','اتصال'),()=>{
     message=''
     if(active)map.delete(id);else start(id)
     draw()
    },'power-'+id)
    if(list.length===1){
     action.className='sessionGold'
     action.dataset.session=active?'off':'all'
    }
    action.setAttribute('aria-label',action.textContent+' · '+r.name)
    line.append(name,action)
    const info=node('div',[status[x?.status||'off'],routes[s.prefs[id]||0],direct(id)?'':cities[s.regions[id]||0]+(s.servers[id]?' · '+['','A','B'][s.servers[id]]:'')].filter(Boolean).join(' · '))
    info.className=x?.status||'off'
    const glyph=node('span',({on:'✓',down:'!',retry:'↻',off:'○'})[info.className]+' ')
    glyph.setAttribute('aria-hidden','true')
    info.prepend(glyph)
    if(focusOnly&&id===s.game&&!x&&list.length>1){
     action.onclick=()=>{focusRequested=true;d.close()}
    }
    const meter=node('bdi')
    meter.dir='ltr';meter.className='meter'
    if(x)meters.push([id,meter])
    const detail=node('details')
    detail.open=opened.has(id)
    detail.ontoggle=()=>detail.open?opened.add(id):opened.delete(id)
    detail.append(node('summary',t('Preferences','تنظیمات')))
    for(const [k,label,options] of [
     ['prefs',t('Route','مسیر'),routes],['regions',t('Region','منطقه'),cities],
     ['servers',t('Server','سرور'),[cities[0],'A','B']],
     ['modes',t('Policy','سیاست اتصال'),t(['Automatic','Low data','Lowest latency','Maximum stability','Competitive','Balanced'],['خودکار','کم‌مصرف','کمترین تأخیر','بیشترین پایداری','رقابتی','متعادل'])],
     ['paths',t('Multipath','چندمسیری'),t(['Both active','Standby'],['هر دو فعال','پشتیبان'])]]){
     const field=node('label',label),select=node('select')
     select.dataset.session=k+'-'+id
     for(const opt of options)select.append(node('option',opt))
     select.selectedIndex=s[k][id]||0
     select.disabled=!!x||k!=='prefs'&&direct(id)||k==='paths'&&s.prefs[id]!==2
     select.onchange=()=>{s[k][id]=select.selectedIndex;opened.add(id);draw()}
     field.append(select);detail.append(field)
    }
    row.append(line,info,meter,detail)
    if(x?.status==='on')detail.append(button(t('Simulate failure','شبیه‌سازی اختلال'),()=>{x.status='down';draw()},'fail-'+id))
    if(x?.status==='down')row.append(button(t('Disconnect','قطع اتصال'),()=>{map.delete(id);draw()},'stop-'+id))
    d.append(row)
   }
   const input=node('input')
   input.maxLength=32;input.value=draft;input.placeholder=t('Group name','نام گروه');input.setAttribute('aria-label',input.placeholder)
   input.oninput=()=>draft=input.value
   footer.append(input,button(t('Save group','ذخیرهٔ گروه'),()=>{
    const name=draft.trim()
    if(!name||!list.length||s.groups.length>=8||s.groups.some(g=>g.name===name))message=t('Use a unique name and select titles. Up to eight groups.','عنوان‌ها را انتخاب کنید و نامی تازه بنویسید. حداکثر هشت گروه.')
    else{
     const group={name,ids:list}
     for(const k in fields)group[k]=Object.fromEntries(list.map(id=>[id,s[k][id]||0]))
     s.groups.push(group);draft=message=''
    }
    draw()
   },'save'))
   d.append(footer)
   s.groups.forEach((g,i)=>{
    const line=node('div');line.className='sessionTools'
    line.append(node('bdi',g.name),button(t('Load','بارگذاری'),()=>{
     if(map.size)message=t('Disconnect before loading a group.','پیش از بارگذاری گروه، اتصال‌ها را قطع کنید.')
     else{
      message=''
      s.apps=g.ids.filter(id=>FrameStore.index.get(id).cat)
      s.games=g.ids.filter(id=>!s.apps.includes(id));s.game=s.games.shift()||null
      for(const k in fields)Object.assign(s[k],g[k])
     }
     draw()
    },'load-'+i),button(t('Delete','حذف'),()=>{s.groups.splice(i,1);draw()},'delete-'+i))
    d.append(line)
   })
   save();persist();update();recover(os);tick();d.scrollTop=topOffset
   if(typing){input.focus({preventScroll:true});input.setSelectionRange(...caret)}
   if(current){
    const target=d.querySelector('[data-session="'+CSS.escape(current)+'"]:enabled')
    ;(target||top.querySelector('button')).focus({preventScroll:true})
   }
  }
  const refresh=e=>{if(e.detail===os)draw()}
  window.addEventListener('frame-recovered',refresh)
  const interval=setInterval(tick,500)
  d.onclose=()=>{clearInterval(interval);window.removeEventListener('frame-recovered',refresh);d.remove();done();if(focusRequested)focusOnly()}
  draw();d.showModal()
 }
 return {command,describe,counts,restore,focus,toggle,ids,live,panel,persist}
})()
