const nativeOnly=process.argv.includes('--local')
import {sources} from './sources.mjs'
import {createHash} from 'node:crypto'
import {chromium} from 'playwright'
import {readFileSync as read, writeFileSync as write,copyFileSync,readdirSync} from 'node:fs'
import {execFileSync as run} from 'node:child_process'
import {resolve} from 'node:path'
import assert from 'node:assert/strict'
const data=JSON.parse(read('../../../control/registry/directory.json')).map(g=>[g.Name,!!g.Windows,!!g.Android,g.Persian+' '+g.Alias,g.Game])
const fonts=['manrope','source-sans-3','source-serif-4','vazirmatn','barlow-condensed','ibm-plex-mono'].map((f,i)=>{
 const dir='node_modules/@fontsource'+(i<4?'-variable':'')+'/'+f
 const name=['Manrope','Source Sans 3','Source Serif 4','Vazirmatn','Barlow','IBM Plex Mono'][i]
 const fn=f+'-'+(i===3?'arabic':'latin')+'-'+(i<4?'wght':i===4?'800':'500')+'-normal.woff2'
 console.log(fn)
 copyFileSync(dir+'/'+readdirSync(dir).find(x=>x.startsWith('LICENSE')),'out/'+f+'-LICENSE.txt')
 return "@font-face{font-family:'"+name+"';font-weight:"+(i<4?'100 900':i===4?'800':'500')+";src:url(data:font/woff2;base64,"+read(dir+'/files/'+fn,'base64')+")}"
}).join('')
function pack(src){return src.replace('/*CATALOG*/[]',()=>JSON.stringify(data).replaceAll('<','\\u003c')).replace('/*FONTS*/',fonts).replace('ART_URL',()=>assets[0]?'data:image/jpeg;base64,'+assets[0].bytes:'').replace('THUMB_URL',()=>assets[1]?'data:image/jpeg;base64,'+assets[1].bytes:'')}
import {prepare,platform,report as packageReport,fromRelease} from './bundle.mjs'
const commons=prepare()
const released=process.argv.includes('--release')?fromRelease(process.argv[3],read(process.argv[4])):[]
const assets=nativeOnly?[]:['background','landscape'].map((slot,i)=>{
 const bytes=read(i?'/tmp/tile.jpg':'/tmp/scene.jpg')
 return {slot,id:'factorio',version:1,expires:Number.MAX_SAFE_INTEGER,bytes:bytes.toString('base64'),sha256:createHash('sha256').update(bytes).digest('hex')}
})
assets.push(...commons)
const gfdl=read('/usr/share/common-licenses/GFDL-1.3','utf8')
assert.ok(/GNU Free Documentation License/i.test(gfdl))
write('out/GFDL-1.3.txt',gfdl)
const source=read('frame.html','utf8').replace('/*FRAME*/',()=>read('frame.css','utf8')).replace('/*LOGIC*/',()=>read('delivery.js','utf8')+'\n'+read('resolver.js','utf8').replace('/*LICENSE_TEXT*/null',()=>JSON.stringify(gfdl).replaceAll('<','\\u003c'))+'\n'+read('frame.js','utf8'))
const buildPage=()=>pack(source.replace('/*APPROVED*/[]',()=>JSON.stringify(assets)))
for(const os of ['Android','Windows']){
 const records=platform([...commons,...released],os)
 const native=pack(source.replace('/*DEVICE*/false','true').replace(/android=q\.has\('os'\).*?mobile\.matches/,'android='+(os==='Android'))
   .replace('/*APPROVED*/[]',()=>JSON.stringify(records))
   .replace("android?'Albion Online':'Factorio'","android?'Minecraft':'EVE Online'")
   .replace(/<a href="https:\/\/www\.factorio\.com\/".*?<\/a>/,'Factorio')
   .replace('<meta charset="utf-8">',`<meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src data:; base-uri 'none'; form-action 'none'">`))
 assert.ok(native.includes('/*DEVICE_ICONS*/[]'))
 write('out/'+os+'Local.html',native)
 packageReport(records,os,native)
}
write('out/devices.json',JSON.stringify(sources))
const fileHash=f=>createHash('sha256').update(read('out/'+f)).digest('hex')
write('out/FrameIcons.ps1',read('FrameIcons.ps1','utf8').replace('TEMPLATE_SHA',fileHash('WindowsLocal.html')).replace('DIRECTORY_SHA',fileHash('devices.json')))
if(nativeOnly)process.exit(0)
const browser=await chromium.launch()
const html=buildPage()
write('out/Frame.html',html)
write('out/Library.html',html.replace('const ready=loadArtwork()', "const ready=loadArtwork().then(()=>go('games'))"))

await (await import('./rights.mjs')).register(commons)
const previous=file=>read('../../../baseline/studies/U01/Frame/'+file,'utf8')
write('out/Before.html',pack(previous('frame.html').replace('/*FRAME*/',()=>previous('frame.css')).replace('/*LOGIC*/',()=>previous('frame.js'))))
for(const f of readdirSync('.').filter(x=>x.endsWith('.md')||x==='index.html'))copyFileSync(f,'out/'+f)
const transportTest=await import('./delivery-test.mjs')
await transportTest.exercise(browser)
const errors=[],timing=[],repeats=[],screens=[]
const inventory=['home',...new Set([...html.matchAll(/case '([a-z]+)':/g)].map(m=>m[1]))]
async function auditScreens(browserPage,key){
 const findings=await browserPage.evaluate(ids=>{
  report={game,region,route,outages,jitter:jitter(),loss:loss(route),tail:tail(route),recovered:repairs(),diff:calcDirect()-lat(),lat:lat(),sec:120}
  return ids.filter(id=>android?!['tray','shortcuts'].includes(id):id!=='setup').map(id=>{
   go(id)
   const view=root.querySelector(id==='home'?'.desk':'.sheet')
   const heading=view.querySelector('h1,h2')
   const controls=[...view.querySelectorAll('button,input,select,textarea,a')].filter(el=>el.getClientRects().length)
   const issues=[]
   if(!heading?.textContent.trim()||heading.textContent==='undefined')issues.push('missing heading')
   if(id!=='home'&&heading!==document.activeElement)issues.push('entry focus')
   if(document.documentElement.dir!==(fa?'rtl':'ltr'))issues.push('direction')
   if(view.scrollWidth>view.clientWidth+3)issues.push('horizontal overflow')
   for(const el of controls){
    if(!(el.getAttribute('aria-label')||el.textContent.trim()||el.labels?.[0]?.textContent.trim()))issues.push('unnamed '+(el.dataset.a||el.id))
    if(el.tagName==='BUTTON'&&el.scrollWidth>el.clientWidth+4)issues.push('clipped '+el.dataset.a)
   }
   return {id,title:heading?.textContent,controls:controls.length,issues}
  })
 },inventory)
 screens.push({key,findings})
 for(const {id,issues} of findings)if(issues.length){errors.push(key+' '+id+' '+issues.join(', '));console.error(errors.at(-1))}
}
try{
await Promise.all([false,true].map(async mobile=>{
 for(const lang of ['en','fa'])for(const light of [false,true]){
 const key=[mobile?'Android':'Windows',lang,light?'light':'dark'].join('-')
 const page=await browser.newPage({viewport:mobile?{width:412,height:915}:{width:1440,height:940},deviceScaleFactor:mobile?3:1.5,hasTouch:mobile,reducedMotion:'reduce'})
 page.on('pageerror',e=>{errors.push(key+' '+e);console.error(e)})
 page.setDefaultTimeout(4000)
 const open=async f=>{await page.goto('file://'+resolve('out/'+f+'.html')+'?lang='+lang+(light?'&light':''));await page.evaluate(()=>Promise.all([document.fonts.ready,typeof ready==='undefined'?null:ready]))}
 const click=async a=>page.locator('[data-a="'+a+'"]:visible:not([inert] *)').first().click()
 const snap=async (suffix='')=>{
 await page.evaluate(()=>Promise.all([document.fonts.ready,typeof ready==='undefined'?null:ready]));await page.mouse.move(0,0);await page.waitForTimeout(100)
 const overflow=await page.evaluate(()=>[document.documentElement.scrollWidth-innerWidth,...[...document.querySelectorAll('button,h1,h2,.sheet,header,.plot')].filter(x=>x.clientWidth&&x.scrollWidth>x.clientWidth+4).map(x=>x.textContent.slice(0,26))])
 if(overflow[0]>1||overflow.length>1) errors.push([key,suffix,overflow])
 await page.screenshot({path:'out/'+key+suffix+'.png',animations:'disabled'})
 }
 try{
 await open('Before');await snap('-before');await click('games');await snap('-old-library');await open('Frame');await snap()
 timing.push([key,await page.evaluate(()=>performance.getEntriesByType('navigation')[0].loadEventEnd)])
 console.log(key)
 const supported=data.filter(row=>row[mobile?2:1])
 assert.ok(supported.length>=(mobile?89:415))
 assert.ok(supported.filter(row=>row[1]&&row[2]).length>=4)
 assert.deepEqual(await page.evaluate(()=>catalog),supported)
 const foreign=data.find(row=>!row[mobile?2:1])
 await click('games');await snap('-library');
 const check=await page.evaluate(([foreign,shared])=>{
  const before={filter,query,selection,group}
  const name=foreign[0]
  fav.add(name);pins.add(name);recent.push(name);group='fixture';folders.set(group,new Set([name]))
  const names=()=>{
   const div=document.createElement('div')
   div.innerHTML=list()
   return [...div.querySelectorAll('article')].map(a=>a.getAttribute('aria-label'))
  }
  selection=catalog.length
  const views=sets().map((_,i)=>{filter=i;return names()})
  filter=0;query=name
  const search=names()
  const common=shared.map(x=>{query=x;return names().includes(x)})
  fav.delete(name);pins.delete(name);recent.pop();folders.delete(group)
  ;({filter,query,selection,group}=before)
  return {views,search,common}
 },[foreign,supported.filter(row=>row[1]&&row[2]).map(row=>row[0])])
 assert.deepEqual(check.views[0].sort(),supported.map(row=>row[0]).sort())
 assert.ok(check.common.every(Boolean))
 assert.ok(check.views[6].length>0)
 assert.ok([...check.views.flat(),...check.search].every(name=>supported.some(row=>row[0]===name)))
 const favorite=page.locator('#results [data-a^=star]').first()
 const pressed=await favorite.getAttribute('aria-pressed')
 await favorite.focus();await page.keyboard.press('Space')
 assert.equal(await favorite.evaluate(el=>el===document.activeElement),true)
 assert.notEqual(await favorite.getAttribute('aria-pressed'),pressed)
 await page.keyboard.press('Space')
 assert.equal(await favorite.getAttribute('aria-pressed'),pressed)
 if(!mobile){
  const photo=page.locator('article[aria-label="Factorio"] .cover.photo img')
  await photo.evaluate(img=>img.dispatchEvent(new Event('error')))
  assert.equal(await page.locator('article[aria-label="Factorio"] .cover.photo').count(),0)
 }
 await click('layout');await snap('-list')
 assert.equal(await page.locator('.listview img').count(),0)
 await page.fill('#search','No title called this');await click('resetfilters');await click('filter1')
 await page.locator('#results .cover').first().click();await snap('-profile')
 await click('collections');await page.fill('#newgroup','Weekend');await click('make');assert.ok(await page.evaluate(()=>folders.get('Weekend')?.has(chosen)));await click('back')
 await click('behavior');await click('automation0');await click('back');await click('select')
 await click('region');await snap('-servers');await click('server1');await click('region1')
 await click('route');await click('strategy');await click('path1');await page.locator('.sheet').evaluate(el=>el.scrollTop=0);await snap('-paths');await click('mode');await snap('-policies');await click('mode5');await click('home')
 await click('connect');if(mobile)await click('allow')
 await page.waitForFunction(()=>phase===2);await snap('-connected');await click('connect')
 await click('stats');await snap('-network');await click('history');await click('report0');await snap('-report');await click('home')
 await click('more');await click('ai');await click('toggle-ai');await snap('-insights');await click('home')
 await click('account');await snap('-account');await click('sub');await click('plan1');await snap('-subscription')
 await click('bill');await page.fill('#promo','DEMO');await click('apply');await click('decline');assert.equal(await page.evaluate(()=>days),12);await click('pay');await snap('-invoice')
 assert.equal(await page.evaluate(()=>days),102);await click('home')
 await click('more');await click('settings');await snap('-settings');await click('home')
 await click('scenario');await click('case6');await click('connect');await snap('-recovery');await click('check');await click('home')
 if(mobile){
 for(const width of [320,360,390]){await page.setViewportSize({width,height:800});for(const screen of ['home','games','route','region','account']){
 if(screen!=='home')await click(screen)
 const ov=await page.evaluate(()=>[document.documentElement.scrollWidth-innerWidth,...[...document.querySelectorAll('header,.sheet,.cover,.top,.plot,.bar,button')].filter(e=>e.clientWidth&&e.scrollWidth-e.clientWidth>5).map(e=>e.textContent.slice(0,20))])
 if(ov[0]>1||ov.length>1)errors.push([key,screen,width,ov])
 if(screen!=='home')await click('home')
 }}
 }
 if(!mobile){await click('mini');await snap('-mini');await click('expand')}
 // Exercise rendered controls, then check the corresponding session snapshot.
 await click('scenario');await click('degrade');await snap('-degraded')
 await click('analysis')
 assert.ok((await page.locator('.sheet [data-a=route3]').innerText()).includes(await page.evaluate(()=>ms(73+delta[region]))))
 await click('home');await click('connect');await click('acceptSlow')
 await page.waitForFunction(()=>phase===2);await click('connect')
 assert.equal(await page.evaluate(()=>records[0].diff),-9)
 await click('scenario');await click('case8');await click('route');await snap('-stale')
 assert.equal(await page.locator('.plot .metrics b').allTextContents().then(x=>x.join('')),'———')
 await click('home');await click('stats');await click('ai')
 assert.equal(await page.locator('.sheet [data-a=diag]').count(),1)
 await click('diag');await click('check');await click('home')
 for(const [which,scenario] of ['case3','backupFail'].entries()){
  await click('scenario');await click(scenario);if(!which)await click('route')
  await snap(which?'-backup':'-primary')
  assert.equal(await page.locator('.plot .metrics b').first().textContent(),'—')
  await click('path'+(1-which))
  assert.equal(await page.locator('.plot .metrics b').first().textContent(),await page.evaluate(()=>ms(lat())))
  await click('restorePath');await page.waitForFunction(()=>phase===2)
  await click('home');await click('connect')
  assert.equal(await page.evaluate(()=>records[0].outages),1)
 }
 const titles=await page.evaluate(()=>installed.slice(0,2).map(findGame))
 for(const [idx,id] of titles.entries()){
  await click('games');await click('filter1');await click('game'+id)
  await page.selectOption('#homeRegion',String(idx+2));await page.selectOption('#homePolicy',String(idx+3))
  await click('behavior');await click('automation'+(idx?1:2));await click('back');await click('select')
 }
 await page.reload()
 for(const [idx,id] of titles.entries()){
  await click('games');await click('filter1');await click('game'+id)
  assert.equal(await page.inputValue('#homeRegion'),String(idx+2))
  assert.equal(await page.inputValue('#homePolicy'),String(idx+3))
  await click('behavior')
  assert.equal(await page.getAttribute('[data-a=automation'+(idx?1:2)+']','aria-pressed'),'true')
  assert.equal(await page.getAttribute('[data-a=automation'+(idx?2:1)+']','aria-pressed'),'false')
  await click('home')
 }
 await page.evaluate(()=>sessionStorage.setItem(profileKey,JSON.stringify([[catalog[0][4],{region:-1,mode:6,route:8,auto:true,open:true,leave:false}]])))
 await page.reload();assert.equal(await page.evaluate(()=>profiles.size),0)
 await page.evaluate(id=>sessionStorage.setItem(profileKey,JSON.stringify([[id,profile(game)]])),foreign[4])
 await page.reload();assert.equal(await page.evaluate(()=>profiles.size),0)
 await page.evaluate(()=>sessionStorage.setItem(profileKey,'{'))
 await page.reload();assert.equal(await page.evaluate(()=>profiles.size),0)
 await click('games')
 await page.fill('#search',mobile?'آلبيون':'كانتر')
 assert.ok((await page.locator('#results .cover bdi').allTextContents()).includes(mobile?'Albion Online':'Counter-Strike 2'))
 await page.fill('#search','')
 await click('filter6')
 const suggestion=page.locator('#results article').first()
 const suggestedName=await suggestion.getAttribute('aria-label')
 await suggestion.locator('[data-a^=pin]').click()
 await click('filter3')
 assert.ok((await page.locator('#results .cover bdi').allTextContents()).includes(suggestedName))
 await click('filter6')
 await suggestion.locator('[data-a^=quick]').click()
 assert.deepEqual(await page.evaluate(()=>[game,page]),[suggestedName,'consent'])
 await click('allow');await page.waitForFunction(()=>phase===2,null,{timeout:4000})
 await click('connect')
 assert.equal(await page.evaluate(()=>recent[0]),suggestedName)
 await page.reload();await page.evaluate(()=>Promise.all([document.fonts.ready,typeof ready==='undefined'?null:ready]))
 await auditScreens(page,key)
 }catch(e){errors.push(key+' '+e.message);console.error(key,e.message)}
 await page.close()
 }
}))
const local=await browser.newPage()
await local.goto('file://'+resolve('out/WindowsLocal.html'))
await local.evaluate(()=>ready)
assert.deepEqual(await local.evaluate(()=>[android,localOnly,document.querySelectorAll('iframe').length,artwork.cache.size]),[false,true,0,platform(commons,'Windows').length])
assert.deepEqual(await local.evaluate(async()=>{
 // A blank, non-game test fixture never assigned to a real title or saved.
 const test=new Artwork(['fixture'])
 const c=document.createElement('canvas')
 c.width=c.height=2
 const bytes=c.toDataURL().split(',')[1]
 const digest=await crypto.subtle.digest('SHA-256',Uint8Array.from(atob(bytes),c=>c.charCodeAt(0)))
 const sha256=Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,'0')).join('')
 const record={id:'fixture',slot:'icon',version:1,expires:Date.now()+10000,bytes,sha256}
 const results=[]
 for(const patch of [{id:'foreign'},{slot:'logo'},{expires:1},{sha256:'bad'},{},{},{version:2}]){
  results.push(await test.put({...record,...patch},'local'))
 }
 test.revoke('local/fixture/icon',3)
 return [...results,test.cache.size,await test.put({...record,version:2},'local')]
}),[false,false,false,false,true,false,true,0,false])
await local.close()
for(const [os,count] of [['windows',data.filter(x=>x[1]).length],['android',data.filter(x=>x[2]).length]]){
 const libraryPage=await browser.newPage()
 const external=[]
 libraryPage.on('request',req=>{if(req.url().startsWith('https:'))external.push(req.url())})
 await libraryPage.goto('file://'+resolve('out/Library.html')+'?os='+os)
 await libraryPage.evaluate(()=>ready)
 assert.deepEqual(await libraryPage.evaluate(()=>[page,catalog.length,document.querySelectorAll('iframe,object,embed,a[href*=steampowered]').length]),['games',count,0])
 assert.deepEqual(external,[])
 await libraryPage.close()
}
for(const image of readdirSync('out').filter(file=>file.endsWith('-library.png'))){
 run('convert',['out/'+image,'-resize','1440x1440>','-quality','90','out/'+image.replace('.png','.jpg')])
}
const viewer=await browser.newPage()
await viewer.goto('file://'+resolve('out/index.html'))
await viewer.selectOption('#choice','AF')
await viewer.selectOption('#device','Android')
await viewer.selectOption('#language','fa')
assert.equal(await viewer.locator('iframe').count(),0)
assert.equal(await viewer.locator('main img').count(),2)
await viewer.locator('main img').last().evaluate(img=>img.decode())
assert.match(await viewer.locator('main a').last().getAttribute('href'),/Frame.html\?os=android&lang=fa/)
await viewer.click('#gray')
assert.equal(await viewer.locator('main').evaluate(el=>getComputedStyle(el).filter),'grayscale(1)')
await viewer.close()
const motion=await browser.newPage({reducedMotion:'no-preference',viewport:{width:1280,height:800}})
motion.on('pageerror',e=>errors.push('motion '+e))
await motion.goto('file://'+resolve('out/Frame.html'))
await motion.evaluate(()=>ready)
assert.deepEqual(await motion.evaluate(async()=>{
 const wrong={...approvedAssets[0],slot:'logo',sha256:'0'.repeat(64)}
 approvedAssets.push(wrong)
 const bad=await artwork.put(wrong,'study')
 const replay=await artwork.put(approvedAssets[0],'study')
 return [artwork.cache.size,bad,replay,document.querySelectorAll('iframe').length]
}),[2+platform(commons,'Windows').length,false,false,0])
await motion.locator('[data-a=games]:visible').first().click()
assert.equal(await motion.locator('iframe,object,embed').count(),0)
await motion.locator('article[aria-label="Factorio"] .cover').first().click()
await motion.locator('.gameMedia img.background').waitFor()
assert.ok(await motion.locator('.gameMedia img.background').evaluate(async img=>{await img.decode();return img.naturalWidth>=1920}))
await motion.locator('.sheet [data-a=home]').click()
const primary=motion.locator('[data-a=connect]').first()
await primary.click()
assert.equal(await motion.locator('.hero').evaluate(el=>getComputedStyle(el,'::before').animationName),'none')
await primary.click()
await motion.waitForTimeout(1200)
assert.equal(await motion.evaluate(()=>phase),0)
await motion.keyboard.press('Alt+b')
await motion.waitForFunction(()=>phase===2,null,{timeout:4000})
await motion.keyboard.press('Alt+b')
await motion.emulateMedia({reducedMotion:'reduce'})
assert.equal(await motion.locator('.hero').evaluate(el=>getComputedStyle(el,'::before').animationName),'none')
const press=async a=>motion.locator('[data-a="'+a+'"]:visible:not([inert] *)').first().click({timeout:4000})
for(let i=0;i<6;i++){
 await press('mode')
 await press('mode'+i)
 assert.deepEqual(await motion.evaluate(()=>[mode,limits[mode],route]),[i,[35,0,5,35,25,15][i],3])
}
await press('current');await press('behavior');await press('automation0');await press('automation1')
await press('simulate');await motion.waitForFunction(()=>phase===2,null,{timeout:4000})
assert.equal(await motion.evaluate(()=>launch),true)
await press('launch');await press('runGame')
assert.equal(await motion.evaluate(()=>phase),0)
await press('account');await press('edit');await motion.fill('#display','Sample player');await press('rename')
assert.equal(await motion.evaluate(()=>displayName),'Sample player')
await press('support');await motion.fill('#question','Example <b>safe</b>')
await press('send');assert.equal(await motion.locator('.sheet p').last().textContent(),'Example <b>safe</b>')
await motion.fill('#reply','Follow up');await press('respond');await press('inbox');await press('thread0')
assert.equal(await motion.locator('.sheet p').last().textContent(),'Follow up')
await press('home');await press('account');await press('devices');await press('confirm');await press('revoke')
assert.equal(await motion.evaluate(()=>other),false)
await press('home');await press('alerts');await press('read')
assert.equal(await motion.evaluate(()=>alert),false)
await press('home')
for(const plan of [0,1]){
 await press('account');await press('sub');await press('plan'+plan);await press('bill');await press('pay');await press('home')
}
await press('account');await press('payments');await press('invoice1')
assert.ok((await motion.locator('.sheet').innerText()).includes('RX-100'))
await press('home');await press('account');await press('privacy');await press('forget')
assert.equal(await motion.evaluate(()=>sessionStorage.getItem(profileKey)),null)
await motion.close()
// Sequential repeat navigation in the same context. No claim about native startup or frame rate.
for(const mobile of [false,true])for(const lang of ['en','fa'])for(const light of [false,true]){
 const key=[mobile?'Android':'Windows',lang,light?'light':'dark'].join('-')
 const page=await browser.newPage({viewport:mobile?{width:412,height:915}:{width:1440,height:940},deviceScaleFactor:mobile?3:1.5,hasTouch:mobile,reducedMotion:'reduce'})
 const times=[]
 for(let sample=0;sample<5;sample++){
  await page.goto('file://'+resolve('out/Frame.html')+'?lang='+lang+(light?'&light':''))
  await page.waitForFunction(()=>performance.getEntriesByType('navigation')[0]?.loadEventEnd>0,null,{timeout:10000})
  const value=await page.evaluate(()=>performance.getEntriesByType('navigation')[0].loadEventEnd)
  assert.ok(Number.isFinite(value)&&value>0)
  times.push(value)
 }
 repeats.push({key,loadEventMs:times,medianMs:[...times].sort((a,b)=>a-b)[2]})
 await page.close()
}
for(const os of ['Android','Windows'])for(const lang of ['en','fa'])for(const theme of ['dark','light']){
 const key=[os,lang,theme].join('-')
 const mont=(parts,name)=>{const imgs=parts.map(x=>'out/'+key+x+'.png');if(imgs.every(x=>readdirSync('out').includes(x.slice(4))))run('montage',[...imgs,'-tile',parts.length+'x1','-geometry',os==='Android'?'390x920+5+5':'760x510+5+5','-background','#777','out/'+key+name+'.jpg'])}
 mont(['-network','-degraded'],'-analytics')
 mont(['-primary','-backup','-stale'],'-failures')
 mont(['-before',''],'-comparison')
 mont(['-old-library','-library'],'-shelf')
 mont(['-library','-paths'],'-explore')
 mont(['-servers','-insights','-report'],'-details')
 mont(['-profile','-account','-settings'],'-controls')
}
}finally{await browser.close()}
write('out/screens.json',JSON.stringify({inventory,screens},null,2))
write('out/review.json',JSON.stringify({revision:process.env.GITHUB_SHA,errors,loadEventMs:timing,sequentialNavigation:repeats,frameBytes:Buffer.byteLength(html),method:'Chromium file navigation loadEventEnd, one parallel sample and five sequential navigations per view. No native performance inference.'},null,2))
assert.deepEqual(errors,[])
