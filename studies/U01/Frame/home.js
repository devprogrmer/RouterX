const saved=FrameStore.load(platform)
const namesFor=ids=>ids.map(id=>FrameStore.index.get(id)?.name).filter(name=>nameIds.has(name))
const routeIds=[4,0,3,1,2]
const simulations=Sessions.live.get(platform)
let focusBefore='',synced=false
let autoCity=true,lastWrite=''
function restoreHome(){
 access=false
 tog.allowed=false
 for(const [name,id] of nameIds){
  if(!(id in saved.prefs||id in saved.modes||id in saved.regions||name===game))continue
  profiles.set(name,{...profile(name),mode:saved.modes[id]||0,region:Math.max(0,(saved.regions[id]||0)-1),route:routeIds[saved.prefs[id]||0]})
 }
 choose(saved.game?FrameStore.index.get(saved.game).name:game)
 focusBefore=game
 standby=saved.paths[nameIds.get(game)]===1
 const active=simulations.get(nameIds.get(game))
 phase=active?.status==='on'?2:0
 elapsed=phase?active.start:0
 synced=!!phase
 autoCity=!saved.regions[nameIds.get(game)]
 fav.clear()
 for(const name of namesFor(saved.fav))fav.add(name)
 pins=new Set(namesFor(saved.pins))
 recent=namesFor(saved.recent).slice(0,8)
 const target=q.get('page')
 if(['route','stats','more'].includes(target))page=target
}
function rememberHome(){
 const id=nameIds.get(game)
 if(saved.game&&saved.game!==id)access=tog.allowed=false
 if(saved.game!==id)autoCity=!saved.regions[id]
 // A degraded path still carries the focused entry. Offline and failed scenarios do not.
 const carrying=phase>=2&&phase<=4&&elapsed
 if(game!==focusBefore||carrying){
  Sessions.focus(saved,id)
  focusBefore=game
 }
 if(carrying){
  simulations.set(id,{status:'on',start:elapsed})
  synced=true
 }else if(synced){
  simulations.delete(id);synced=false
 }
 if(saved.game===id)saved.paths[id]=Number(standby)
 for(const [field,set] of [['pins',pins],['fav',fav]]){
  saved[field]=saved[field].filter(x=>FrameStore.index.get(x)?.cat).concat([...set].map(n=>nameIds.get(n)))
 }
 if(phase===2)saved.recent=[...new Set([id,...saved.recent])].slice(0,100)
 const check=JSON.stringify([saved,fa,light])
 if(check!==lastWrite){
  if(FrameStore.save(platform,saved,fa,light))lastWrite=check
  else persisted=false
 }
}
function goLibrary(filter='',edit=''){
 Sessions.persist()
 rememberHome()
 location.href='?library&os='+platform.toLowerCase()+'&filter='+filter+'&edit='+encodeURIComponent(edit)
}
function homeAction(a){
 if(a==='sessions'||a==='group'){
  rememberHome()
  clearTimeout(timer)
  Sessions.panel(saved,platform,t,()=>FrameStore.save(platform,saved,fa,light),()=>{
   clearTimeout(timer)
   restoreHome()
   draw()
  },updateHomeCount,()=>act('connect'))
  return true
 }
 if(a==='connect'&&!connected()){
  const id=nameIds.get(game)
  if(simulations.has(id)||route&&[...simulations.keys()].filter(x=>saved.prefs[x]!==1).length>=4||!saved.game&&saved.apps.length)return homeAction('sessions')
 }
 if(a==='forget'&&simulations.size)return homeAction('sessions')
 if(a==='forget'&&!connected()){saved.modes={};saved.regions={};saved.prefs={};autoCity=true}
 if(a==='games'){goLibrary();return true}
 if(a==='organize'){if(connected())go('stats');else{filter=5;go('games')}return true}
 if(a==='favorites'||a==='pinned'){goLibrary(a==='favorites'?1:7);return true}
 if(a.startsWith('companion-')){goLibrary('',a.slice(10));return true}
 if(a==='automaticCity'&&!connected()){
  autoCity=true;region=0;storeProfile(game,{...profile(game),region});go('home');return true
 }
 if(/^region\d$/.test(a)&&!connected())autoCity=false
 return false
}
function homeImage(r,slots){
 const a=FrameStore.slot(r,platform,slots)
 if(!a)return null
 const img=new Image()
 img.alt='';img.decoding='async';img.onerror=()=>img.remove();img.src=a.url
 return img
}
function updateHomeCount(){
 const text=root.querySelector('.sample[data-a=sessions]')
 if(!text)return
 const {active,selected,tunnels,direct}=Sessions.counts(saved,platform)
 const label=Sessions.describe({active,selected,tunnels,direct},t)
 Object.assign(text.dataset,{active,selected,tunnels,direct})
 const group=root.querySelector('.bar [data-a=group]')
 if(group){
  group.textContent=active===selected?t('Manage sessions','مدیریت نشست‌ها'):Sessions.command(selected,t)
  group.title=label
 }
 text.title=label
 text.setAttribute('aria-label',t('Simulation','شبیه‌سازی')+' · '+label)
 text.textContent=(innerWidth<=370?'':t('Simulation · ','شبیه‌سازی · '))+(fa?n(active)+' از '+n(selected)+' فعال':n(active)+'/'+n(selected)+' active')+(text.dataset.paths||'')
}
window.addEventListener('frame-recovered',e=>{
 if(e.detail!==platform)return
 if(document.querySelector('.sessions'))updateHomeCount()
 else {restoreHome();draw()}
})
function decorateHome(){
 rememberHome()
 syncClock()
 const theme=root.querySelector('.top [data-a=theme] svg')
 if(theme)theme.innerHTML='<circle cx="12" cy="12" r="8"/><path d="M12 4v16a8 8 0 0 0 0-16" fill="currentColor"/>'
 const hero=root.querySelector('.hero')
 if(!hero)return
 hero.dataset.phase=phase
 const recents=root.querySelector('.recents>small')
 if(recents&&!recent.some(n=>n!==game))recents.hidden=true
 if(saved.unavailable||!persisted){
  const alert=document.createElement('span')
  alert.setAttribute('role','alert')
  alert.textContent=saved.unavailable?t('Selection unavailable','انتخاب قبلی در دسترس نیست'):t('Session only','فقط در این نشست')
  hero.querySelector('.status').append(alert)
 }
 const r=FrameStore.index.get(nameIds.get(game))
 const scene=FrameStore.slot(r,platform,['background','screen-01','cover'])
 if(scene&&!tog.noart){
  hero.style.setProperty('--scene','url("'+scene.url+'")')
  hero.classList.toggle('plate',scene.slot==='cover')
  hero.classList.remove('sceneFallback')
  hero.querySelector('.imprint')?.remove()
 }
 const title=hero.querySelector('.switch')
 if(title&&!tog.noart){
  const mark=homeImage(r,['logo'])
  if(mark){
   mark.onload=()=>{if(mark.naturalWidth>=150&&mark.naturalHeight>=36){title.classList.add('branded');title.classList.toggle('csMark',r.id==='cs2')}}
   title.prepend(mark)
  }
 }
 const stack=document.createElement('div')
 stack.className='companions'
 for(const id of [...saved.games,...saved.apps].slice(0,3)){
  const app=FrameStore.index.get(id),item=document.createElement('button')
  item.dataset.a='companion-'+id
  const img=homeImage(app,['icon','logo'])
  if(img&&!tog.noart)item.append(img)
  const name=document.createElement('bdi');name.textContent=app.name;item.append(name)
  item.title=routes()[routeIds[saved.prefs[id]||0]]+' · '+modes()[saved.modes[id]||0]+' · '+(saved.regions[id]?regions()[saved.regions[id]-1]:t('Auto','خودکار'))
  item.setAttribute('aria-label',app.name+' · '+item.title)
  stack.append(item)
 }
 if(stack.children.length)title.closest('h1').after(stack)
 const quality=hero.querySelector('.quality')
 if(quality&&valid()&&route){
  const direct=quality.querySelector('span')
  direct?.prepend(Object.assign(document.createElement('small'),{textContent:t('Direct','مستقیم')}))
  quality.querySelector('b').prepend(Object.assign(document.createElement('small'),{textContent:t('Selected','انتخابی')}))
 }
 const switchGame=hero.querySelector('.heroActions [data-a=games]')
 if(switchGame)switchGame.lastChild.textContent=t('Library','کتابخانه')
 if(!saved.game&&saved.apps.length&&title){
  title.classList.remove('branded')
  title.dataset.a='sessions'
  title.textContent=t('Applications','برنامه‌ها')
  hero.style.setProperty('--scene','none')
  hero.querySelector('.imprint')?.remove()
  hero.querySelectorAll('[data-a=fav],[data-a=stats]').forEach(node=>node.remove())
  hero.querySelectorAll('.quality').forEach(node=>node.remove())
 }
 const power=root.querySelector('.bar [data-a=connect]')
 const totals=Sessions.counts(saved,platform)
 if(power&&(totals.selected>1||!saved.game&&saved.apps.length)){
  power.dataset.a='group'
  power.setAttribute('aria-haspopup','dialog')
 }else if(power&&saved.game&&!connected()&&signed&&days&&phase<5&&!slow){
  power.lastChild.textContent=Sessions.command(1,t)
 }
 const pathHealth=root.querySelector('.bar [data-a=health]')
 if(pathHealth&&connected()&&route>=3){
  pathHealth.textContent=phase===3?(failed===0?t('Backup active','مسیر پشتیبان فعال است'):t('Primary active','مسیر اصلی فعال است')):
   phase===2?(standby?t('Backup ready','مسیر پشتیبان آماده است'):t('Both paths active','هر دو مسیر فعال‌اند')):t('Checking…','در حال بررسی…')
 }
 const statusNode=hero.querySelector('.status')
 if(statusNode){
  const text=document.createElement('button')
  text.dataset.a='sessions'
  text.className='sample'
  text.setAttribute('aria-label',t('Simulation · Sessions','شبیه‌سازی · نشست‌ها'))
  text.dataset.paths=(phase===2&&route>=3?' · '+(standby?t('1 active path','۱ مسیر فعال'):t('2 active paths','۲ مسیر فعال')):phase===3?' · '+(failed===0?t('Backup','پشتیبان'):t('Primary','اصلی')):'')
  statusNode.append(text,document.createElement('time'))
  updateHomeCount()
  tickFrame()
 }
 const regionButton=root.querySelector('.bar [data-a=region]')
 if(regionButton){
  const label=regionButton.querySelector('small')
  label.textContent=autoCity?(recommend()?t('Auto · recommended','خودکار · پیشنهادی'):t('Automatic','خودکار')):t('Manual','دستی')
  regionButton.querySelector('strong').prepend(flags[region]+' ')
 }
 const list=root.querySelector('.recents')
 if(list){
  for(const node of list.querySelectorAll('[data-a^=recent]')){
   const record=FrameStore.index.get(catalog[Number(node.dataset.a.slice(6))]?.[4])
   const thumb=homeImage(record,['icon','portrait','cover','screen-01','background','preview'])
   if(thumb&&!tog.noart)node.querySelector('.dot')?.replaceWith(thumb)
  }
  list.insertAdjacentHTML('beforeend',btn('favorites',icon('star')+t('Favorites','علاقه‌مندی‌ها'))+btn('pinned',icon('pin')+t('Pinned','سنجاق‌شده‌ها')))
 }
}
function tickFrame(){
 const node=root.querySelector('.hero time')
 if(document.hidden||!elapsed||!node||!connected())return
 const seconds=Math.max(0,Math.floor((Date.now()-elapsed)/1000))
 node.dir='ltr'
 node.textContent=[Math.floor(seconds/60),seconds%60].map(v=>v.toLocaleString(fa?'fa-IR':'en-US',{minimumIntegerDigits:2,useGrouping:false})).join(':')
}
let clock
function syncClock(){
 clearInterval(clock)
 if(connected()&&elapsed&&!document.hidden&&page==='home'){tickFrame();clock=setInterval(tickFrame,1000)}
}
document.addEventListener('visibilitychange',syncClock)
window.addEventListener('pageshow',e=>{if(e.persisted)location.replace(location.href)})
window.addEventListener('keydown',e=>{if(!document.querySelector('.sessions[open]')&&(e.ctrlKey||e.metaKey)&&e.code==='KeyK'){e.preventDefault();goLibrary('search')}})
restoreHome()
