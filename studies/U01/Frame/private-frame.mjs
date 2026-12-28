// Assemble only the private review shell on hosted runners. No collector bytes here.
import {readFileSync,writeFileSync} from 'node:fs'
const read=file=>readFileSync(file,'utf8')
const head=read('Library.html').match(/<meta http-equiv=.*?>/)[0].replace("script-src ","script-src 'unsafe-inline' ")
const bridge=`
const platform=android?'Android':'Windows'
const listed=r=>r[platform]||media[r.id]?.some(a=>a.os===platform)
const picked=frameRecords.find(r=>r.id===FrameStore.load(platform).game&&!r.cat&&listed(r))

function privateScene(name){
 const id=nameIds.get(name)
 const url=media[id]?.find(a=>a.os===platform&&a.slot==='background')?.url
 return url?.startsWith('file:///')?url:null
}
`
const html=read('frame.html')
 .replace('<title>',head+'<title>')
 .replace("android=q.has('os')?q.get('os')==='android':mobile.matches","android=q.has('os')?q.get('os')==='android':FrameStore.pref('os',mobile.matches?'Android':'Windows')==='Android'")
 .replace("fa=q.get('lang')==='fa',light=q.has('light')","fa=FrameStore.pref('lang','en')==='fa',light=FrameStore.pref('theme','dark')==='light'")
 .replace('<script>','<script src="catalog.js"></script><script src="media.js"></script><script src="shared.js"></script><script>')
 .replace('/*FRAME*/',()=>read('frame.css')+'\n'+read('polish.css'))
 .replace('/*LOGIC*/',()=>['delivery.js','resolver.js','frame.js'].map(read).join('\n'))
 .replace('/*DEVICE*/false','true')
 .replace('const catalog=/*CATALOG*/[]',()=>bridge+'const catalog=frameRecords.filter(r=>!r.cat&&listed(r)).map(r=>[r.name,true,true,r.alias.join(" "),r.id])')
 .replace("const preferred=android?'Albion Online':'Factorio'","const preferred=picked?.name||(android?'Albion Online':'Factorio')")
 .replace("const scene=artwork.get(","const scene=privateScene(page==='game'?chosen:game)||artwork.get(")
 .replace('function act(a){',`function act(a){
 if(homeAction(a))return
`)
 .replace("case 'region':return btn('onlystars'", "case 'region':return row('automaticCity',t('Choose automatically','انتخاب خودکار'),autoCity?'✓':'')+btn('onlystars'")
 .replace('profiles.set(name,p)',`profiles.set(name,p)
 const id=nameIds.get(name)
 saved.modes[id]=p.mode;saved.prefs[id]=routeIds.indexOf(p.route)
 saved.regions[id]=name===game&&autoCity?0:p.region+1`)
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
const library=read('Library.html').replace('<style>','<style>'+fonts).replace('<link rel="stylesheet" href="polish.css">',()=>'<style>'+read('polish.css')+'</style>')
const home=html.replace('<style>','<style>'+fonts)
const literal=page=>JSON.stringify(page).replaceAll('<','\\u003c')
writeFileSync('FramePreview.html','<!doctype html><meta charset="utf-8">'+head+'<script>document.write(new URLSearchParams(location.search).has("library")?'+literal(library)+':'+literal(home)+')</script>')

