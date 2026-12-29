import './private-frame.mjs'
import {chromium} from 'playwright'
import {readFileSync as read, writeFileSync as write, mkdirSync} from 'node:fs'
import {execFileSync as run} from 'node:child_process'
import {createHash} from 'node:crypto'
import {pathToFileURL} from 'node:url'
import assert from 'node:assert/strict'
mkdirSync('shots',{recursive:true})
const manifest=read('acquire.mjs','utf8')
const pins=JSON.parse(manifest.match(/const expected=(\[[^\]]+\])/)[1])
const records=manifest.split('const files=[\n')[1].split('\n]')
const media={},credits=[]
for(const i of [0,3,5,6,7,8,10,11]){
 const [id,role,file,author,license]=records[0].split('\n')[i].split("'").filter((_,j)=>j%2)
 const prefix=createHash('md5').update(file).digest('hex')
 const src='https://upload.wikimedia.org/wikipedia/commons/'+prefix[0]+'/'+prefix.slice(0,2)+'/'+encodeURIComponent(file)
 const bytes=run('curl',['--max-filesize','12000000','-fsS','--max-time','35','--retry','2','-A','RouterX-FrameReview/1.0 (https://github.com/devprogrmer/RouterX)',src],{maxBuffer:12000000})
 assert.equal(createHash('sha256').update(bytes).digest('hex'),pins[i])
 const output='shot-'+i+'.'+file.split('.').pop()
 write(output,bytes)
 credits.push([id,file,author,'https://creativecommons.org/licenses/'+license+'/',src,'Review capture, scaled and cropped'])
 const slot=role==='alternate'?'background':role
 for(const os of ['Windows','Android'])(media[id]??=[]).push({os,slot,url:pathToFileURL(output).href})
 await new Promise(resolve=>setTimeout(resolve,1300))
}
write('shots/Credits.txt',credits.map(x=>x.join(' | ')).join('\n'))
const rows=JSON.parse(read('../../../control/registry/directory.json')).map(r=>({name:r.Name,alias:[r.Persian,r.Alias],id:r.Game,cat:0,Windows:!!r.Windows,Android:!!r.Android}))
rows.push({name:'Discord',alias:['دیسکورد'],cat:3,id:'chat',Windows:true,Android:true},{name:'Spotify',alias:['اسپاتیفای'],cat:4,id:'music',Windows:true,Android:true})
rows.sort((a,b)=>Number(!!media[b.id])-Number(!!media[a.id]))
write('catalog.js','const frameRecords='+JSON.stringify(rows))
write('media.js','const media='+JSON.stringify(media))
const browser=await chromium.launch()
const base=pathToFileURL('FramePreview.html').href
for(const [os,width,height] of [['Windows',1440,900],['Android',390,844],['Windows',1024,768],['Android',320,676],['Android',460,956],['Windows',1920,1080]]){
 for(const lang of ['en','fa'])for(const theme of ['dark','light']){
  if(![1440,390].includes(width)&&theme==='light')continue
  const page=await browser.newPage({deviceScaleFactor:width===390?2:1,offline:true,viewport:{width,height},reducedMotion:'reduce'})
  const errors=[]
  page.setDefaultTimeout(6000)
  page.on('pageerror',e=>{errors.push(e.message);console.error(e)})
  page.on('request',req=>{if(/^https?:/.test(req.url()))errors.push(req.url())})
  const url=base+'?os='+os.toLowerCase()
  const name='shots/'+width+'-'+lang+'-'+theme+'-'
  async function capture(label){
   await page.evaluate(async()=>{await document.fonts.ready;await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));await Promise.all([...document.images].filter(im=>im.getBoundingClientRect().top<innerHeight).map(im=>im.decode()))})
   await page.evaluate(async()=>{
    const scene=document.querySelector('.hero')?.style.getPropertyValue('--scene')
    if(scene?.startsWith('url("')){const im=new Image();im.src=scene.slice(5,-2);await im.decode()}
    const pending=[...document.querySelectorAll('.card img')].filter(el=>el.getBoundingClientRect().top<innerHeight)
    await Promise.all(pending.map(img=>img.decode()))
   })
   await page.waitForTimeout(140)
   await page.screenshot({path:name+label+'.jpg',quality:92})
   assert.deepEqual(errors,[])
   assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),name+label)
  }
  await page.goto(url+'&library')
  await page.evaluate(({os,lang,theme})=>{
   const s=FrameStore.load(os)
   Object.assign(s,{game:os==='Android'?'minecraft':'scp-secret-laboratory',apps:['chat','music'],recent:['factorio','eve-online','rocket-league','war-robots','minecraft'],fav:['chat'],pins:['music']})
   state=s;fa=lang==='fa';light=theme==='light';save()
  },{os,lang,theme})
  await page.reload()
  await capture('library')
  await page.click('#connect')
  await page.click('[data-session=all]')
  await capture('sessions')
  assert.equal(await page.locator('[data-session=all]').textContent(),lang==='fa'?'اتصال همه (۳)':'Connect All (3)')
  assert.ok(await page.locator('.sessions').evaluate(el=>el.scrollWidth<=el.clientWidth+1))
  await page.click('[data-session=off]')
  await page.click('[data-session=close]')
  if(width>=1024){
   const fit=await page.evaluate(()=>{
    const key=document.querySelector('.find kbd').getBoundingClientRect()
    const icon=document.querySelector('.find svg').getBoundingClientRect()
    return document.dir==='rtl'?key.right<icon.left:icon.right<key.left
   })
   assert.ok(fit,'Keyboard hint must be at the opposite end from the search glyph')
  }
  if(width===1920){
   const title=page.locator('.card bdi').filter({hasText:'PUBG: BATTLEGROUNDS'}).first()
   await title.evaluate(el=>el.scrollIntoView({block:'nearest'}))
   await page.waitForFunction(()=>first===Math.max(0,Math.floor(viewport.scrollTop/height)-1))
   assert.ok(await title.evaluate(node=>{
    const word=document.createRange()
    word.setStart(node.firstChild,node.textContent.indexOf('BATTLEGROUNDS'))
    word.setEnd(node.firstChild,node.textContent.length)
    return Math.max(...[...word.getClientRects()].map(r=>r.top))-Math.min(...[...word.getClientRects()].map(r=>r.top))<1
   }),'Unbroken fallback title at full desktop width')
   await page.locator('#scroll').evaluate(el=>el.scrollTop=0)
  }
  assert.ok(await page.locator('.card img').first().evaluate(i=>i.naturalWidth>0))
  if(width===390||width===1440){
   await page.click('#view');await capture('list');await page.click('#view')
   if(width===390)await page.click('#moreFilters')
   await page.selectOption('#filter',{index:6})
   await capture('fallback')
   await page.selectOption('#filter',{index:0},{force:true})
  }
  await page.click('#home')
  await page.waitForSelector('.hero')
  await capture('home')
  assert.equal(await page.locator('.bar [data-a=group]').textContent(),lang==='fa'?'اتصال همه (۳)':'Connect All (3)')
  if(width===320)assert.ok(await page.evaluate(()=>[...document.querySelectorAll('.desk [data-a=more]')].every(b=>b.getBoundingClientRect().bottom<=innerHeight+1)),'Visible compact navigation')
  if(width===1440||width===390){
   for(const [phase,label] of [[1,'connecting'],[2,'connected'],[3,'failover'],[4,'recovery'],[6,'offline']]){
    await page.evaluate(i=>act('case'+i),phase)
    await capture(label)
   }
  }
  if(width===1440||width===390){
   await page.evaluate(()=>act('case0'))
   for(const panel of ['route','stats','region','more','diag','history','report','account','sub','devices','settings','alerts','support','welcome']){
    await page.evaluate(k=>k==='report'?act('report0'):go(k),panel)
    await page.waitForSelector('[data-view="'+panel+'"]')
    assert.equal(await page.locator('html').getAttribute('dir'),lang==='fa'?'rtl':'ltr')
    assert.equal(await page.locator('body.light').count(),Number(theme==='light'))
    if(panel==='welcome'){
     const copy=await page.locator('[data-view="welcome"]').innerText()
     assert.ok(copy.includes(lang==='fa'?'ترافیکی منتقل نمی‌شود.':'No traffic is routed.'),copy)
    }
    await capture(panel)
   }
  }
  if(width===320||width===1440){
   await page.goto(url+'&library')
   await page.evaluate(()=>{
    document.documentElement.style.fontSize='20px'
    const title=frameRecords.find(r=>r.id===state.game)
    title.name='The Long Journey Across the Mountains — Anniversary Edition'
    matches=[title,...matches.filter(r=>r!==title)]
    layout()
   })
   await capture('scaling')
   assert.ok(await page.evaluate(()=>[...document.querySelectorAll('#tabs button')].every(b=>b.scrollWidth<=b.clientWidth+1)))
   await page.locator('.card').first().focus()
   await page.keyboard.press('ArrowDown')
   assert.ok(await page.evaluate(()=>document.activeElement.matches('.card')))
   await page.locator('#scroll').evaluate(el=>el.scrollTop=el.scrollHeight)
   await page.waitForFunction(()=>first>0)
   assert.ok(await page.locator('.card').count()<80)
   await page.locator('#scroll').evaluate(el=>el.scrollTop=0)
   await page.waitForFunction(()=>first===0)
   await page.locator('.card').first().click()
   await capture('detail')
  }
  await page.close()
 }
}
await browser.close()
