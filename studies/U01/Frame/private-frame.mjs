// Assemble only the private review shell on hosted runners. No collector bytes here.
import {readFileSync,writeFileSync} from 'node:fs'
const read=file=>readFileSync(file,'utf8')
const head=read('Library.html').match(/<meta http-equiv=.*?>/)[0].replace("script-src ","script-src 'unsafe-inline' ")
const bridge=`
const platform=android?'Android':'Windows'
const listed=r=>r[platform]||media[r.id]?.some(a=>a.os===platform)
const picked=frameRecords.find(r=>r.id===q.get('id')&&!r.cat&&listed(r))
const libraryURL='Library.html?'+(android?'android&':'')+(q.get('lang')==='fa'?'fa':'')
function privateScene(name){
 const id=nameIds.get(name)
 const url=media[id]?.find(a=>a.os===platform&&a.slot==='background')?.url
 return url?.startsWith('file:///')?url:null
}
`
const html=read('frame.html')
 .replace('<title>',head+'<title>')
 .replace('<script>','<script src="catalog.js"></script><script src="media.js"></script><script>')
 .replace('/*FRAME*/',()=>read('frame.css'))
 .replace('/*LOGIC*/',()=>['delivery.js','resolver.js','frame.js'].map(read).join('\n'))
 .replace('/*DEVICE*/false','true')
 .replace('const catalog=/*CATALOG*/[]',()=>bridge+'const catalog=frameRecords.filter(r=>!r.cat&&listed(r)).map(r=>[r.name,true,true,r.alias.join(" "),r.id])')
 .replace("const preferred=android?'Albion Online':'Factorio'","const preferred=picked?.name||(android?'Albion Online':'Factorio')")
 .replace("const scene=artwork.get(","const scene=privateScene(page==='game'?chosen:game)||artwork.get(")
 .replace('function act(a){',`function act(a){
 if(a==='games'&&!connected()){location.href=libraryURL;return}
`)
 .replace('const ready=loadArtwork()',`if(picked){access=false;tog.allowed=false;route=[4,0,3][Number(q.get('policy'))]??4}
const ready=loadArtwork()`)
writeFileSync('FramePreview.html',html)

