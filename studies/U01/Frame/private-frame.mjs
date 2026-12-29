// Assemble only the private review shell on hosted runners. No collector bytes here.
import {readFileSync,writeFileSync} from 'node:fs'
const read=file=>readFileSync(file,'utf8')
const head=read('Library.html').match(/<meta http-equiv=.*?>/)[0].replace("script-src ","script-src 'unsafe-inline' ")
const bridge=`
const platform=android?'Android':'Windows'
const listed=r=>FrameStore.visible(r,platform)
const picked=FrameStore.index.get(FrameStore.load(platform).game)

function privateScene(name){
 const id=nameIds.get(name)
 const url=FrameStore.slot(FrameStore.index.get(id),platform,['background','screen-01','cover'])?.url
 return url?.startsWith('file:///')?url:null
}
`
const html=read('frame.html')
 .replace("t('Boost game','بهبود اتصال')","t('Connect','اتصال')")
 .replace("One game at a time','هر بار یک بازی","Choose your games and apps','بازی‌ها و برنامه‌ها را انتخاب کنید")
 .replace("Select a detected game, compare routes and connect. Other apps stay on their normal network.','بازی شناسایی‌شده را انتخاب کنید، مسیرها را بسنجید و وصل شوید. اتصال برنامه‌های دیگر تغییری نمی‌کند.","Select titles in Library. In Sessions, choose routes and simulate connections together or separately. No traffic is routed.','از کتابخانه انتخاب کنید. در بخش نشست‌ها، مسیر هر عنوان را انتخاب کنید و اتصال‌ها را با هم یا جداگانه شبیه‌سازی کنید. ترافیکی منتقل نمی‌شود.")
 .replace('<title>',head+'<title>')
 .replace("android=q.has('os')?q.get('os')==='android':mobile.matches","android=q.has('os')?q.get('os')==='android':FrameStore.pref('os',mobile.matches?'Android':'Windows')==='Android'")
 .replace("fa=q.get('lang')==='fa',light=q.has('light')","fa=FrameStore.pref('lang','en')==='fa',light=FrameStore.pref('theme','dark')==='light'")
 .replace('<script>','<script src="catalog.js"></script><script src="media.js"></script><script src="shared.js"></script><script>')
 .replace('/*FRAME*/',()=>read('frame.css')+'\n'+read('polish.css'))
 .replace('/*LOGIC*/',()=>['delivery.js','resolver.js','frame.js'].map(read).join('\n'))
 .replace('/*DEVICE*/false','true')
 .replace('const catalog=/*CATALOG*/[]',()=>bridge+'const catalog=frameRecords.filter(r=>!r.cat&&listed(r)).map(r=>[r.name,FrameStore.visible(r,"Windows"),FrameStore.visible(r,"Android"),r.alias.join(" "),r.id])')
 .replace("const preferred=android?'Albion Online':'Factorio'","const preferred=picked?.name||(android?'Albion Online':'Factorio')")
 .replace("const scene=artwork.get(","const scene=privateScene(page==='game'?chosen:game)||artwork.get(")
 .replace('function content(){',`function content(){
 if(page==='consent'){
  const apps=[...saved.games,...saved.apps].map(id=>bi(FrameStore.index.get(id).name)).join(' · ')
  return head(bi(game))+para(t('Simulate this game only. No traffic will be routed.','فقط اتصال این بازی شبیه‌سازی می‌شود. هیچ ترافیکی مسیریابی نمی‌شود.'))+
   (apps?para(t('Managed separately in Sessions','مدیریت جداگانه در نشست‌ها')+'<br>'+apps):'')+
   cta('allow',t('Allow simulation','اجازهٔ شبیه‌سازی'))+btn('deny',t('Cancel','انصراف'))
 }
`)
 .replace("case 'more':return links(", "case 'more':return row('organize',t('Game collections','مجموعه‌های بازی'))+links(")
 .replace("bi(standby?'Active–Passive':'Active–Active')", "standby?t('Primary and backup','اصلی و پشتیبان'):t('Both paths active','هر دو مسیر فعال')")
 .replace("catalog.filter(([name])=>artwork.get(name,'icon')).length", "frameRecords.filter(r=>listed(r)&&FrameStore.slot(r,platform,['icon'])).length")
 .replace("const scene=privateScene(", "const scene=tog.noart?null:privateScene(")
 .replace('function act(a){',`function act(a){
 if(homeAction(a))return
`)
 .replace("case 'region':return btn('onlystars'", "case 'region':return row('automaticCity',t('Choose automatically','انتخاب خودکار'),autoCity?'✓':'')+btn('onlystars'")
 .replace('profiles.set(name,p)',`profiles.set(name,p)
 const id=nameIds.get(name)
 saved.modes[id]=p.mode;saved.prefs[id]=routeIds.indexOf(p.route)
 saved.regions[id]=name===game?(autoCity?0:p.region+1):(saved.regions[id]||0)`)
 .replace("if(id==='homeRegion')p.region=j;", "if(id==='homeRegion'){p.region=j;if(chosen===game)autoCity=false;saved.regions[nameIds.get(chosen)]=j+1}")
 .replace('root.innerHTML=renderStudy()', 'root.innerHTML=renderStudy();decorateHome()')
 .replace('const ready=loadArtwork()',()=>read('home.js')+'\nconst ready=loadArtwork()')
const fonts=['manrope','vazirmatn'].map((f,i)=>{
 const dir='node_modules/@fontsource-variable/'+f
 const file=f+'-'+(i?'arabic':'latin')+'-wght-normal.woff2'
 const bytes=readFileSync(dir+'/files/'+file,'base64')
 const name=i?'Vazirmatn':'Manrope'
 writeFileSync(f+'-LICENSE.txt',read(dir+'/LICENSE'))
 return '@font-face{font-family:'+name+';font-weight:100 900;font-display:swap;src:url(data:font/woff2;base64,'+bytes+') format("woff2")}'
}).join('')
// Select between two trusted static review documents at the same local file URL.
// Catalog strings never enter the document parser.
const glyphs=['home','games','route','stats','more','star','pin','clock'].map(key=>{
 const d=key==='clock'?'M12 7v5l3 2M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0':html.match(new RegExp(key+":'([Mm][0-9 .a-zA-Z,-]+)'"))?.[1]
 if(!d)throw Error('Missing Frame glyph '+key)
 return '<span id="symbol-'+key+'"><svg aria-hidden="true" viewBox="0 0 24 24"><path d="'+d+'"/></svg></span>'
}).join('')
const library=read('Library.html').replace('<main>','<div hidden id="symbols">'+glyphs+'</div><main>').replace('<style>','<style>'+fonts).replace('<link rel="stylesheet" href="polish.css">',()=>'<style>'+read('polish.css')+'</style>')
const home=html.replace('<style>','<style>'+fonts)
const literal=page=>JSON.stringify(page).replaceAll('<','\\u003c')
writeFileSync('FramePreview.html','<!doctype html><meta charset="utf-8">'+head+'<script>document.write(new URLSearchParams(location.search).has("library")?'+literal(library)+':'+literal(home)+')</script>')

