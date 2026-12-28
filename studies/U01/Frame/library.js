'use strict'
const $=s=>document.querySelector(s), make=(tag,text)=>Object.assign(document.createElement(tag),{textContent:text})
const query=new URLSearchParams(location.search), os=$('#os'), kind=$('#kind'), filter=$('#filter'), sort=$('#sort'), search=$('#search')
const grid=$('#grid'), viewport=$('#scroll'), modal=$('dialog'), details=$('#details')
let fa=query.has('fa'), state, matches=[], first=-1, running=false, cols=1, height=230
os.value=query.has('android')?'Android':'Windows'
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
const selected=r=>state.game===r.id||state.apps.includes(r.id)
const key=()=> 'frame.library.v1.'+os.value
function save(){
 try{localStorage.setItem(key(),JSON.stringify(state))}
 catch{$('#status').textContent=t('Session only','فقط در این نشست')}
}
function options(el,label,values){
 const i=el.selectedIndex
 el.setAttribute('aria-label',label)
 el.replaceChildren(...values.map(v=>make('option',v)))
 el.selectedIndex=Math.max(0,i)
}
function localize(){
 document.documentElement.lang=t('en','fa')
 document.documentElement.dir=t('ltr','rtl')
 $('h1').textContent=t('Library','کتابخانه')
 $('#status').textContent=t('Frame · Private simulation','فریم · شبیه‌سازی خصوصی')
 $('#lang').textContent=t('فارسی','English')
 $('#home').title=t('Frame home','خانهٔ فریم')
 os.setAttribute('aria-label',t('Platform','سکو'))
 $('#close').setAttribute('aria-label',t('Close','بستن'))
 search.placeholder=t('Search titles and aliases','جست‌وجوی نام یا نام دیگر')
 search.setAttribute('aria-label',search.placeholder)
 options(kind,t('Category','دسته'),[t('All categories','همهٔ دسته‌ها'),...t(categories,persian)])
 options(filter,t('Filter','فیلتر'),t(['All titles','Favorites','Recent','Installed · demo','Selected','With art','Without art'],['همه','محبوب‌ها','اخیر','نصب‌شده‌ · نمونه','انتخاب‌شده','با تصویر','بدون تصویر']))
 options(sort,t('Order','ترتیب'),t(['Library order','Title A–Z','Title Z–A','Recent first'],['ترتیب کتابخانه','نام صعودی','نام نزولی','تازه‌ترین']))
 refresh()
}
function switchPlatform(){
 running=false
 state={game:null,apps:[],fav:[],recent:[],installed:[],prefs:{}}
 try{Object.assign(state,JSON.parse(localStorage.getItem(key())))}catch{}
 search.value=''
 for(const s of [kind,filter,sort])s.selectedIndex=0
 localize()
}
function refresh(reset=true){
 const q=fold(search.value), phon=/[آ-ی]/.test(q)?sounds(q):'', group=kind.selectedIndex-1, f=filter.selectedIndex
 matches=catalog.filter(r=>(r[os.value]||art(r).length)&&(group<0||r.cat===group)&&(!q||r.keys.some(k=>k.includes(q))||phon.length>=3&&r.sound.includes(phon))&&
 (!f||(f===1?state.fav.includes(r.id):f===2?state.recent.includes(r.id):f===3?state.installed.includes(r.id):f===4?selected(r):f===5?art(r).length:!art(r).length)))
 const order=sort.selectedIndex
 if(order===3||(!order&&f===2)){
  const rank=id=>(state.recent.indexOf(id)+101)%101
  matches.sort((a,b)=>rank(a.id)-rank(b.id))
 }else if(order)matches.sort((a,b)=>(order===1?1:-1)*a.name.localeCompare(b.name,'en'))
 $('output').textContent=num(matches.length)+' '+t('titles','عنوان')
 $('#session').textContent=[state.game,...state.apps].filter(Boolean).map(id=>byId.get(id)?.name).join(' + ')||t('Pick a game or app','بازی یا برنامه را انتخاب کنید')
 $('#connect').textContent=running?t('End demo','پایان آزمایش'):t('Simulate','شبیه‌سازی')
 $('#connect').disabled=!state.game&&!state.apps.length
 if(reset)viewport.scrollTop=0
 layout()
}
function layout(){
 cols=Math.max(1,Math.floor((viewport.clientWidth+12)/(innerWidth<=700?145:212)))
 height=Math.max(185,Math.min(290,Math.round(viewport.clientWidth/cols*1.1)))
 grid.style.gridTemplateColumns='repeat('+cols+',minmax(0,1fr))'
 grid.style.gridAutoRows=height+'px'
 $('#space').style.height=Math.ceil(matches.length/cols)*height+'px'
 first=-1
 paint()
}
function image(a){
 const img=make('img','')
 img.alt=''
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
 const nodes=matches.slice(row*cols,(row+Math.ceil(viewport.clientHeight/height)+3)*cols).map(r=>{
  const card=make('article',''),open=make('button',''),star=make('button',state.fav.includes(r.id)?'★':'☆')
  open.className='card'
  open.dataset.focus=r.id
  open.setAttribute('aria-pressed',selected(r))
  const files=art(r),cover=files.find(a=>a.slot==='portrait')||files.find(a=>a.slot==='cover')||files[0]
  if(cover)open.append(image(cover))
  open.append(make('bdi',r.name))
  open.onclick=()=>inspect(r)
  star.className='star'
  star.dataset.focus='fav-'+r.id
  star.setAttribute('aria-label',t('Favorite ','محبوب ')+r.name)
  star.setAttribute('aria-pressed',state.fav.includes(r.id))
  star.onclick=()=>{flip(state.fav,r.id);save();refresh(false)}
  card.append(open,star)
  return card
 })
 grid.replaceChildren(...nodes)
 if(focus)grid.querySelector('[data-focus="'+CSS.escape(focus)+'"]')?.focus({preventScroll:true})
 if(!nodes.length)grid.append(make('p',t('No matches','نتیجه‌ای پیدا نشد')))
}
function inspect(r){
 $('h2').textContent=r.name
 const gallery=make('div','')
 gallery.id='gallery'
 const files=art(r)
 files.forEach((a,i)=>{
  const fig=make('figure','')
  fig.append(image(a),make('figcaption',num(i+1)+' / '+num(files.length)+' · '+a.slot))
  gallery.append(fig)
 })
 const policy=make('select',''),label=make('label',t('Connection preference ','ترجیح اتصال '))
 options(policy,label.textContent,t(['Automatic','Direct','Optimized'],['خودکار','مستقیم','بهینه']))
 policy.selectedIndex=state.prefs[r.id]||0
 policy.onchange=()=>{state.prefs[r.id]=policy.selectedIndex;save()}
 label.append(policy)
 label.className='row'
 const toggle=make('button',selected(r)?t('Remove','حذف'):r.cat?t('Add companion','افزودن برنامه'):t('Select game','انتخاب بازی'))
 toggle.className='gold'
 toggle.onclick=()=>{
  if(r.cat)flip(state.apps,r.id)
  else state.game=selected(r)?null:r.id
  running=false
  modal.close();save();refresh(false)
 }
 const installed=make('button',t('Installed · demo','نصب‌شده · نمونه'))
 installed.setAttribute('aria-pressed',state.installed.includes(r.id))
 installed.onclick=()=>{flip(state.installed,r.id);installed.setAttribute('aria-pressed',state.installed.includes(r.id));save();refresh(false)}
 const actions=make('div','')
 actions.className='row'
 actions.append(toggle,installed)
 details.replaceChildren(gallery,make('p',t(categories,persian)[r.cat]+' · '+os.value+' · '+t('Review only','فقط برای بررسی')),label,actions)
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
 modal.showModal()
}
$('#close').onclick=()=>modal.close()
$('#lang').onclick=()=>{fa=!fa;localize()}
$('#connect').onclick=()=>{
 running=!running
 if(running)state.recent=[...new Set([state.game,...state.apps,...state.recent].filter(Boolean))].slice(0,100)
 save();refresh(false)
}
$('#session').onclick=()=>{search.value='';kind.selectedIndex=0;filter.selectedIndex=state.game||state.apps.length?4:0;refresh()}
function openFrame(id){
 const params=new URLSearchParams({os:os.value.toLowerCase(),lang:t('en','fa'),id:id||'',policy:state.prefs[id]||0})
 location.href='FramePreview.html?'+params
}
$('#home').onclick=()=>openFrame(state.game)
os.onchange=switchPlatform
for(const el of [kind,filter,sort,search])el.oninput=()=>refresh()
viewport.onscroll=()=>requestAnimationFrame(paint)
new ResizeObserver(layout).observe(viewport)
switchPlatform()




