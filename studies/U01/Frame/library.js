'use strict'
const $=s=>document.querySelector(s), make=(tag,text)=>Object.assign(document.createElement(tag),{textContent:text})
const query=new URLSearchParams(location.search), os=$('#os'), kind=$('#kind'), filter=$('#filter'), sort=$('#sort'), search=$('#search')
const grid=$('#grid'), viewport=$('#scroll'), modal=$('dialog'), details=$('#details')
let light=FrameStore.pref('theme','dark')==='light',fa=query.has('fa')||FrameStore.pref('lang','en')==='fa', state, matches=[], first=-1, running=false, cols=1, height=230
os.value=query.has('android')||query.get('os')==='android'?'Android':query.get('os')==='windows'?'Windows':FrameStore.pref('os','Windows')
let loadedPlatform=os.value
const t=(a,b)=>fa?b:a, num=n=>n.toLocaleString(t('en','fa'))
const categories=['Games','Launchers and stores','Browsers','Voice and messaging','Streaming and media','Social applications','AI applications','Emulators','Cloud gaming','Gaming services and utilities']
const persian=['بازی‌ها','لانچرها و فروشگاه‌ها','مرورگرها','گفت‌وگو و پیام‌رسان‌ها','پخش و رسانه','شبکه‌های اجتماعی','هوش مصنوعی','شبیه‌سازها','بازی ابری','ابزارها و خدمات بازی']
const fold=s=>s.normalize('NFKD').toLowerCase().replace(/ي/g,'ی').replace(/ك/g,'ک').replace(/[۰-۹٠-٩]/g,d=>d.charCodeAt(0)%16).replace(/[^\p{L}\p{N}]/gu,'')
function sounds(s){
 return fold(s).replace(/sh/g,'ش').replace(/ch/g,'چ').replace(/kh/g,'خ').replace(/th/g,'ت')
  .replace(/[bcdfghjklmnpqrstvwxyz]/g,c=>'بکدفگهجکلمنپقرستووسیز'['bcdfghjklmnpqrstvwxyz'.indexOf(c)])
  .replace(/[aeiouآایوئءع]/g,'').replace(/[صث]/g,'س').replace(/ق/g,'ک').replace(/(.)\1+/g,'$1')
}
const catalog=frameRecords
const byId=new Map(catalog.map(r=>[r.id,r]))
for(const r of catalog){r.keys=[r.name,...r.alias].map(fold);r.sound=sounds(r.name)}
const art=r=>media[r.id]?.filter(a=>!a.os||a.os===os.value)||[]
const selected=r=>Sessions.ids(state).includes(r.id)
function symbol(key){
 const template=document.getElementById('symbol-'+key)
 return template?.firstElementChild.cloneNode(true)
}
const destinations=['home','games','route','stats','more']
function navigation(){
 const labels=t(['Home','Library','Multipath','Network','Menu'],['خانه','کتابخانه','چندمسیری','شبکه','منو'])
 const dest=$('#dest')
 dest.role='navigation'
 dest.setAttribute('aria-label',t('Main','اصلی'))
 dest.replaceChildren(...destinations.map((page,i)=>{
  const b=make('button',labels[i])
  b.dataset.page=page
  const path=symbol(page)
  if(path)b.prepend(path)
  if(page==='games')b.setAttribute('aria-current','page')
  b.onclick=()=>page==='games'?search.focus():openFrame(state.game,page)
  return b
 }))
 $('#reviewHome').textContent=t('Home','خانه')
 $('#reviewHome').onclick=()=>openFrame(state.game)
}
function save(){
 state.view=[search.value,kind.selectedIndex,filter.selectedIndex,sort.selectedIndex,viewport.scrollTop]
 if(!FrameStore.save(loadedPlatform,state,fa,light))$('#status').textContent=t('Session only','فقط در این نشست')
}
function options(el,label,values){
 const i=el.selectedIndex
 el.setAttribute('aria-label',label)
 el.replaceChildren(...values.map(v=>make('option',v)))
 el.selectedIndex=Math.max(0,i)
}
function localize(){
 document.body.classList.toggle('light',light)
 $('#theme').setAttribute('aria-label',t('Switch theme','تغییر پوسته'))
 $('#moreFilters').textContent=t('Filters','فیلترها')
 $('#view').textContent=state.list?t('Grid','شبکه'):t('List','فهرست')
 document.documentElement.lang=t('en','fa')
 document.documentElement.dir=t('ltr','rtl')
 navigation()
 $('h1').textContent=t('Library','کتابخانه')
 $('#status').textContent=state.unavailable?t('Some titles unavailable','برخی عنوان‌ها در دسترس نیستند'):''
 $('#lang').textContent=t('فا','EN')
 $('#lang').setAttribute('aria-label',t('فارسی','English'))
 $('#lang').after($('#theme'))
 $('#home').title=t('Frame home','خانهٔ فریم')
 os.setAttribute('aria-label',t('Platform','پلتفرم'))
 $('#close').setAttribute('aria-label',t('Close','بستن'))
 search.placeholder=t('Search games and apps','جست‌وجوی بازی یا برنامه')
 search.setAttribute('aria-label',search.placeholder)
 options(kind,t('Category','دسته'),[t('All categories','همهٔ دسته‌ها'),...t(categories,persian),t('Applications','برنامه‌ها')])
 options(filter,t('Filter','فیلتر'),t(['All titles','Favorites','Recent','Installed · demo','Selected','With art','Without art','Pinned'],['همه','علاقه‌مندی‌ها','اخیر','نصب‌شده · نمونه','انتخاب‌شده','با تصویر','بدون تصویر','سنجاق‌شده‌ها']))
 options(sort,t('Order','ترتیب'),t(['Library order','Title A–Z','Title Z–A','Recent first'],['ترتیب کتابخانه','نام صعودی','نام نزولی','تازه‌ترین']))
 refresh()
}
function switchPlatform(){
 running=false
 loadedPlatform=os.value
 state=FrameStore.load(loadedPlatform)
 localize()
 const [value='',k=0,f=0,s=0,top=0]=state.view
 search.value=value
 kind.selectedIndex=k;filter.selectedIndex=f;sort.selectedIndex=s
 const params=new URLSearchParams(location.search)
 const preset=params.get('filter')
 if(preset==='7'||preset==='1'){kind.selectedIndex=0;search.value='';filter.selectedIndex=+preset}
 refresh();viewport.scrollTop=top
 search.disabled=false
 if(preset==='search')search.focus()
 const edit=byId.get(params.get('edit'))
 if(edit&&FrameStore.visible(edit,os.value))inspect(edit)
 if(preset||edit)history.replaceState(null,'','?library&os='+os.value.toLowerCase())
 if(state.unavailable)$('#status').textContent=t('Some titles unavailable','برخی عنوان‌ها در دسترس نیستند')
}
function refresh(reset=true){
 const q=fold(search.value), phon=/[آ-ی]/.test(q)?sounds(q):'', group=kind.selectedIndex-1, f=filter.selectedIndex
 matches=catalog.filter(r=>FrameStore.visible(r,os.value)&&(group<0||r.cat===group||group===10&&r.cat)&&(!q||r.keys.some(k=>k.includes(q))||phon.length>=3&&r.sound.includes(phon))&&
 (!f||(f===1?state.fav.includes(r.id):f===2?state.recent.includes(r.id):f===3?state.installed.includes(r.id):f===4?selected(r):f===5?art(r).length:f===6?!art(r).length:state.pins.includes(r.id))))
 if(q){
  const rank=r=>r.keys.includes(q)?0:r.keys.some(k=>k.startsWith(q))?1:r.keys.some(k=>k.includes(q))?2:3
  matches.sort((a,b)=>rank(a)-rank(b))
 }
 const order=sort.selectedIndex
 if(order===3||(!order&&f===2)){
  const rank=id=>(state.recent.indexOf(id)+101)%101
  matches.sort((a,b)=>rank(a.id)-rank(b.id))
 }else if(order)matches.sort((a,b)=>(order===1?1:-1)*a.name.localeCompare(b.name,'en'))
 const tabs=$('#tabs')
 const values=[t('All','همه'),t('Games','بازی‌ها'),t('Apps','برنامه‌ها'),t('Favorites','علاقه‌مندی‌ها'),t('Pinned','سنجاق‌شده‌ها'),t('Recent','اخیر')]
 if(tabs.lang!==document.documentElement.lang){
  tabs.lang=document.documentElement.lang
  tabs.replaceChildren(...values.map((v,i)=>{
   const b=make('button',v)
   if(i>=3){
    const glyph=symbol(['star','pin','clock'][i-3])
    if(glyph){b.replaceChildren(glyph,make('span',v));b.title=v;b.setAttribute('aria-label',v)}
   }
   b.onclick=()=>{search.value='';kind.selectedIndex=[0,1,11,0,0,0][i];filter.selectedIndex=[0,0,0,1,7,2][i];refresh();save()}
   return b
  }))
 }
 for(const [i,b] of [...tabs.children].entries())b.setAttribute('aria-pressed',i===(!f?group===0?1:group===10?2:group===-1?0:-1:({1:3,7:4,2:5})[f]))
 $('#suggest').replaceChildren(...(q?matches.slice(0,6).map(r=>r.name):state.searches).map(v=>Object.assign(make('option',''),{value:v})))
 $('output').textContent=num(matches.length)+' '+t(matches.length===1?'title':'titles','عنوان')
 $('#moreFilters').classList.toggle('filtered',!!f||!!order)
 updateSelection()
 if(reset)viewport.scrollTop=0
 layout()
}
function updateSelection(){
 const chosen=Sessions.ids(state).map(id=>byId.get(id)).filter(Boolean)
 $('#session').replaceChildren()
 $('#session').dir=fa?'rtl':'ltr'
 if(chosen.length){
  const label=make('small',t('Selected','انتخاب‌شده')+' · '+num(chosen.length))
  label.className='chosenCount'
  $('#session').append(label)
 }
 $('#session').classList.toggle('many',chosen.length>1)
 for(const r of chosen.slice(0,3)){
  if($('#session').children.length>1)$('#session').append(make('span','+'))
  const icon=FrameStore.slot(r,os.value,['icon','portrait'])
  const item=make('span','')
  item.className='selectedItem'
  if(icon){
   const img=image(icon)
   img.onload=()=>{if(img.naturalWidth<16||img.naturalHeight<16)img.remove()}
   item.append(img)
  }
  item.append(make('bdi',r.name))
  $('#session').append(item)
 }
 if(chosen.length>3)$('#session').append(make('span','+'+num(chosen.length-3)))
 if(!chosen.length)$('#session').dir='auto'
 if(!chosen.length)$('#session').textContent=t('Choose a game or app','بازی یا برنامه را انتخاب کنید')
 const totals=Sessions.counts(state,os.value)
 Object.assign($('#connect').dataset,totals)
 $('#connect').setAttribute('aria-haspopup','dialog')
 $('#connect').textContent=totals.selected&&!totals.active?Sessions.command(totals.selected,t):t('Sessions','نشست‌ها')+' · '+num(totals.active)
 $('#connect').title=Sessions.describe(Sessions.counts(state,os.value),t)
 $('#connect').setAttribute('aria-label',$('#connect').textContent+' · '+$('#connect').title)
 $('#connect').disabled=false
 $('#reviewHome').hidden=!state.game
}
window.addEventListener('frame-recovered',e=>{if(e.detail===os.value)updateSelection()})
function layout(){
 grid.classList.toggle("compact",state.list)
 cols=Math.max(1,Math.floor((viewport.clientWidth+12)/(innerWidth<=700?145:212)))
 height=Math.max(185,Math.min(290,Math.round(viewport.clientWidth/cols*1.1)))
 const rem=parseFloat(getComputedStyle(document.documentElement).fontSize)
 if(state.list){cols=viewport.clientWidth>900?2:1;height=Math.max(98,Math.ceil(rem*6.2))}
 else height=Math.max(218,Math.round(height*1.14),Math.ceil(rem*13))
 grid.style.gridTemplateColumns='repeat('+cols+',minmax(0,1fr))'
 grid.style.gridAutoRows=height+'px'
 $('#space').style.height=Math.ceil(matches.length/cols)*height+'px'
 first=-1
 paint()
}
function image(a){
 const img=make('img','')
 img.alt='';img.loading='lazy'
 img.decoding='async'
 img.onerror=()=>img.remove()
 if(/^(file:\/\/\/|data:image\/(?:jpeg|png|webp);base64,)/i.test(a.url))img.src=a.url
 if(/icon|logo/.test(a.slot))img.className='logo'
 return img
}
function flip(array,id){
 const i=array.indexOf(id)
 if(i<0)array.push(id)
 else array.splice(i,1)
}
function paint(){
 const row=Math.max(0,Math.floor(viewport.scrollTop/height)-1)
 if(row===first)return
 first=row
 const focus=document.activeElement?.dataset.focus
 grid.style.top=row*height+'px'
 let nodesPainted=0
 const nodes=matches.slice(row*cols,(row+Math.ceil(viewport.clientHeight/height)+3)*cols).map(r=>{
  const card=make('article',''),open=make('button',''),star=make('button','')
  open.className='card'
  open.style.setProperty('--tone',String([...r.id].reduce((h,c)=>(h*31+c.codePointAt(0))%360,0)))
  open.dataset.focus=r.id
  open.setAttribute('aria-pressed',selected(r))
  const cover=FrameStore.slot(r,os.value,r.cat?['icon','logo','portrait','cover']:['portrait','cover','icon','logo','background','screen-01','preview'])
  if(cover){const img=image(cover);img.dataset.slot=cover.slot;if(row===0&&nodesPainted++<cols*2)img.loading='eager';open.append(img)}
  open.append(make('small',(state.pins.includes(r.id)?'◆ ':'')+t(categories,persian)[r.cat]),make('bdi',r.name))
  open.classList.toggle('longName',r.name.length>31)
  open.classList.toggle('wideWord',r.name.split(/\s+/).some(word=>word.length>=12))
  open.title=r.name
  open.dir=fa?'rtl':'ltr'
  open.onclick=()=>inspect(r)
  star.replaceChildren(symbol('star'))
  star.className='star'
  star.dataset.focus='fav-'+r.id
  star.setAttribute('aria-label',t('Favorite ','محبوب ')+r.name)
  star.setAttribute('aria-pressed',state.fav.includes(r.id))
  star.onclick=()=>{
   flip(state.fav,r.id);save();refresh(false)
   const target=grid.querySelector('[data-focus="'+CSS.escape(star.dataset.focus)+'"]')
   ;(target||search).focus({preventScroll:true})
  }
  card.append(open,star)
  return card
 })
 grid.replaceChildren(...nodes)
 if(focus)grid.querySelector('[data-focus="'+CSS.escape(focus)+'"]')?.focus({preventScroll:true})
 if(!nodes.length){
  const empty=make('div',''),undo=make('button',t('Show all titles','نمایش همهٔ عنوان‌ها'))
  empty.className='empty'
  undo.onclick=()=>{kind.selectedIndex=filter.selectedIndex=0;search.value='';refresh();save();search.focus()}
  empty.append(make('p',t('No matches','نتیجه‌ای پیدا نشد')),undo)
  grid.append(empty)
 }
}
function inspect(r){
 if(!FrameStore.visible(r,os.value))return
 if(search.value.trim()){state.searches=[...new Set([search.value.trim(),...state.searches])].slice(0,6);save()}
 $('h2').textContent=r.name
 const gallery=make('div','')
 gallery.id='gallery'
 const files=art(r)
 const alternate=FrameStore.slot(r,os.value,['icon'])
 if(alternate?.brand&&!files.includes(alternate))files.unshift(alternate)
 files.forEach((a,i)=>{
  const fig=make('figure','')
  const slot=a.slot.split('-')[0]
  const title=t({logo:'Logo',icon:'Icon',portrait:'Poster',cover:'Cover',background:'Background',screen:'Screenshot',preview:'Preview'},
   {logo:'نشان',icon:'نماد',portrait:'پوستر',cover:'جلد',background:'پس‌زمینه',screen:'نمای بازی یا برنامه',preview:'پیش‌نمایش'})[slot]
  fig.append(image(a),make('figcaption',num(i+1)+t(' of ',' از ')+num(files.length)+' · '+(title||t('Image','تصویر'))))
  gallery.append(fig)
 })
 const policy=make('select',''),label=make('label',t('Connection preference ','ترجیح اتصال '))
 options(policy,label.textContent,t(['Smart route','Direct','Multipath','Single relay','Multi-hop'],['مسیر هوشمند','مستقیم','چندمسیری','یک واسطه','چندمرحله‌ای']))
 policy.selectedIndex=state.prefs[r.id]||0
 policy.onchange=()=>{state.prefs[r.id]=policy.selectedIndex;save()}
 label.append(policy)
 label.className='row'
 const toggle=make('button',selected(r)?t('Remove','حذف'):r.cat?t('Add companion','افزودن برنامه'):t('Select game','انتخاب بازی'))
 toggle.className='gold'
 toggle.onclick=()=>{
  Sessions.toggle(state,os.value,r)
  running=false
  modal.close();save();refresh(false)
 }
 const installed=make('button',t('Installed · demo','نصب‌شده · نمونه'))
 installed.setAttribute('aria-pressed',state.installed.includes(r.id))
 installed.onclick=()=>{flip(state.installed,r.id);installed.setAttribute('aria-pressed',state.installed.includes(r.id));save();refresh(false)}
 const actions=make('div','')
 actions.className='row'
 const pin=make('button',t('Pin','سنجاق'))
 pin.setAttribute('aria-pressed',state.pins.includes(r.id))
 pin.onclick=()=>{flip(state.pins,r.id);pin.setAttribute('aria-pressed',state.pins.includes(r.id));save();refresh(false)}
 actions.append(toggle,installed,pin)
 details.replaceChildren(gallery,make('p',t(categories,persian)[r.cat]+' · '+os.value+' · '+t('Review only','فقط برای بررسی')),label,actions)
 for(const [key,title,values] of [
  ['modes',t('Policy','سیاست اتصال'),t(['Automatic','Low data','Lowest latency','Maximum stability','Competitive','Balanced'],['خودکار','کم‌مصرف','کمترین تأخیر','بیشترین پایداری','رقابتی','متعادل'])],
  ['regions',t('Server','سرور'),t(['Automatic','Frankfurt','Istanbul','Dubai','Amsterdam'],['خودکار','فرانکفورت','استانبول','دبی','آمستردام'])]]){
  const field=make('label',title),select=make('select','')
  field.className='row';field.append(select);options(select,title,values)
  select.selectedIndex=state[key][r.id]||0
  select.onchange=()=>{state[key][r.id]=select.selectedIndex;save()}
  actions.before(field)
 }
 if(!r.cat){
  const home=make('button',t('View in Frame','نمایش در فریم'))
  home.onclick=()=>openFrame(r.id)
  actions.append(home)
 }
 if(files.length>1){
  const next=make('button',t('Next image','تصویر بعدی'))
  let index=0
  next.onclick=()=>gallery.children[++index%files.length].scrollIntoView({block:'nearest',inline:'start'})
  gallery.after(next)
 }
 if(Sessions.live.get(os.value).has(r.id))for(const field of details.querySelectorAll('select'))field.disabled=true
 modal.showModal()
}
$('#close').onclick=()=>modal.close()
$('#lang').onclick=()=>{fa=!fa;localize();save()}
$('#connect').onclick=()=>{
 Sessions.panel(state,os.value,t,save,()=>refresh(false),updateSelection)
}
$('#session').onclick=()=>{search.value='';kind.selectedIndex=0;filter.selectedIndex=state.game||state.apps.length?4:0;refresh();save()}
function openFrame(id,page='home'){
 if(id&&id!==state.game)Sessions.focus(state,id)
 save()
 location.href='FramePreview.html?os='+os.value.toLowerCase()+'&page='+page
}
$('#home').onclick=()=>openFrame(state.game)
os.onchange=()=>{
 const next=os.value
 if(next===loadedPlatform)return
 save()
 try{history.replaceState(null,'','?library&os='+next.toLowerCase())}catch{}
 switchPlatform()
 save()
}
$('#theme').onclick=()=>{light=!light;localize();save()}
$('#view').onclick=()=>{state.list=!state.list;localize();save()}
$('#moreFilters').onclick=()=>$('#moreFilters').setAttribute('aria-expanded',$('nav').classList.toggle('expanded'))
window.addEventListener('keydown',e=>{
 if(document.querySelector('.sessions[open]'))return
 if((e.ctrlKey||e.metaKey)&&e.code==='KeyK'){e.preventDefault();modal.close();search.focus();search.select()}
 if(e.key==='Escape'&&!modal.open&&document.activeElement===search){search.value='';refresh();save()}
 const steps={ArrowDown:cols,ArrowUp:-cols,ArrowLeft:fa?1:-1,ArrowRight:fa?-1:1}
 if(e.target.matches('.card')&&steps[e.key]){
  e.preventDefault()
  const i=matches.findIndex(r=>r.id===e.target.dataset.focus)+steps[e.key]
  if(!matches[i])return
  const y=Math.floor(i/cols)*height
  if(y<viewport.scrollTop||y+height>viewport.scrollTop+viewport.clientHeight)viewport.scrollTop=y
  paint();grid.querySelector('[data-focus="'+CSS.escape(matches[i].id)+'"]')?.focus()
 }
})
window.addEventListener('pagehide',save)
document.addEventListener('visibilitychange',()=>{if(document.hidden)save()})
window.addEventListener('pageshow',e=>{if(e.persisted)location.replace(location.href)})
for(const el of [kind,filter,sort,search])el.oninput=()=>refresh()
let pending
viewport.onscroll=()=>{if(!pending)pending=requestAnimationFrame(()=>{pending=0;paint()})}
new ResizeObserver(layout).observe(viewport)
switchPlatform()
