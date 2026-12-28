import './private-frame.mjs'
import {chromium} from 'playwright'
import {readFileSync as read,writeFileSync as write,mkdirSync} from 'node:fs'
import {pathToFileURL} from 'node:url'
import {execFileSync} from 'node:child_process'
import {createHash} from 'node:crypto'
import assert from 'node:assert/strict'
const rows=JSON.parse(read('../../../control/registry/directory.json')).map(r=>({name:r.Name,alias:[r.Persian,r.Alias],id:r.Game,cat:0,Windows:!!r.Windows,Android:!!r.Android}))
rows.push({name:'Discord',alias:['دیسکورد'],cat:3,id:'chat',Windows:true,Android:true})
rows.push({name:'Spotify',alias:['اسپاتیفای'],cat:4,id:'music',Windows:true,Android:true})
for(let i=0;i<3200;i++)rows.push({name:'Fixture '+i,id:'f'+i,cat:i%10,alias:[],Windows:true,Android:true})
write('entries.json',JSON.stringify(rows))
write('catalog.js','const frameRecords='+JSON.stringify(rows))
write('links.json','{"fixture":"chat"}')
const dir='scratch/games/fixture/Windows/'
mkdirSync(dir,{recursive:true})
const sync=()=>execFileSync('pwsh',['-NoProfile','-File','Sync.ps1','-Roots','scratch'])
function add(slot){
 const bytes=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=','base64')
 const images={}
 for(const key of slot){
  write(dir+key+'.png',bytes)
  images[key]={file:key+'.png',sha256:createHash('sha256').update(bytes).digest('hex'),source:'fixture'}
 }
 write(dir+'download-record.json',JSON.stringify({platform:'Windows',rights:'fixture',images}))
 sync()
}
add(['icon'])
const browser=await chromium.launch()
const results=[]
for(const [os,width,height] of [['Windows',1440,900],['Android',390,844],['Android',320,640]]){
 const page=await browser.newPage({viewport:{width,height},offline:true})
 page.on('pageerror',console.error);page.setDefaultTimeout(6000)
 const errors=[]
 page.on('pageerror',e=>errors.push(String(e)))
 page.on('request',r=>{if(/^https?:/.test(r.url()))errors.push(r.url())})
 const url=pathToFileURL('FramePreview.html').href+'?library&os='+os.toLowerCase()
 await page.goto(url)
 assert.deepEqual(errors,[])
 const count=await page.locator('.card').count()
 assert.ok(count>0&&count<80)
 const shot=async lang=>{
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth))
  await page.screenshot({path:os+width+lang+'.png'})
 }
 await shot('en')
 await page.click('#lang')
 await shot('fa')
 const latency=await page.evaluate(()=>{
  const a=[]
  for(let i=0;i<40;i++){
   const start=performance.now()
   document.querySelector('#search').value=i%2?'':'Fixture ۱۲۳'
   document.querySelector('#search').dispatchEvent(new Event('input'))
   grid.getBoundingClientRect()
   a.push(performance.now()-start)
  }
  return a.sort((a,b)=>a-b)[37]
 })
 const heap=await (await page.context().newCDPSession(page)).send('Runtime.getHeapUsage')
 results.push({os,width,count,latency,heap})
 await page.locator('.star').first().click()
 await page.locator('.card').first().click()
 await page.click('dialog .gold')
 await page.fill('#search','ديسكورد')
 assert.equal(await page.locator('.card').count(),1)
 await page.click('.card')
 await page.locator('dialog select').first().selectOption({index:2})
 await page.click('dialog .gold')
 await page.click('#connect')
 await page.click('#session')
 assert.equal(await page.locator('.card').count(),2)
 if(os==='Windows'){
  add(['icon','cover'])
  await page.reload()
  await page.selectOption('#filter',{index:2})
  assert.equal(await page.locator('.card').count(),2)
  await page.getByText('Discord',{exact:true}).first().click()
  assert.equal(await page.locator('figure').count(),2)
  assert.equal(await page.locator('dialog select').first().evaluate(e=>e.selectedIndex),2)
  await page.click('#close')
  await page.selectOption('#os','Android')
  await page.selectOption('#filter',{index:1})
  assert.equal(await page.locator('.card').count(),0)
 }
 assert.deepEqual(errors,[])
 await page.click('#home')
 await page.waitForSelector('.hero')
 assert.deepEqual(errors,[])
 await page.locator('.hero [data-a="games"]').first().click()
 await page.waitForSelector('#grid')
 if(os==='Windows'){
  assert.equal(await page.locator('#filter').evaluate(e=>e.selectedIndex),1)
  assert.equal(await page.locator('.card').count(),0)
  await page.selectOption('#filter',{index:0})
 }
 await page.waitForSelector('#grid article')
 assert.deepEqual(errors,[])
 await page.close()
}
const journey=await browser.newPage({offline:true,viewport:{width:1366,height:768}})
journey.setDefaultTimeout(5000)
journey.on('pageerror',console.error)
const url=pathToFileURL('FramePreview.html').href
await journey.goto(url+'?library&os=windows')
for(const [term,route,mode,region] of [['CS2',2,3,2],['Discord',1,1,1],['Spotify',0,5,4]]){
 await journey.keyboard.press('Control+k')
 assert.ok(await journey.locator('#search').evaluate(e=>document.activeElement===e))
 await journey.fill('#search',term)
 await journey.locator('.card').first().click()
 for(const [i,index] of [route,mode,region].entries())await journey.locator('dialog select').nth(i).selectOption({index})
 await journey.click('dialog .gold')
}
await journey.click('#home')
await journey.waitForSelector('.hero')
for(const reload of [false,true]){
 if(reload)await journey.reload()
 assert.deepEqual(await journey.locator('.companions bdi').allTextContents(),['Discord','Spotify'])
 assert.deepEqual(await journey.evaluate(()=>[game,route,mode,region,access]),['Counter-Strike 2',3,3,1,false])
 await journey.click('[data-a=connect]')
 await journey.click('[data-a=allow]')
 await journey.waitForFunction(()=>phase===2)
 assert.equal(await journey.locator('.companions button').count(),2)
 await journey.click('[data-a=connect]')
}
await journey.click('.hero [data-a=games]')
await journey.waitForSelector('#grid')
assert.equal(await journey.inputValue('#search'),'Spotify')
assert.deepEqual(await journey.evaluate(()=>['cs2','chat','music'].map(id=>[state.prefs[id],state.modes[id],state.regions[id]])),[[2,3,2],[1,1,1],[0,5,4]])
await journey.selectOption('#os','Android')
assert.equal(await journey.evaluate(()=>state.apps.length),0)
await journey.selectOption('#os','Windows')
assert.equal(await journey.evaluate(()=>state.apps.length),2)
// Each shelf must resolve to its own filter, including a legitimately empty shelf.
await journey.fill('#search','')
for(const [tab,index] of [[3,1],[4,7],[5,2],[0,0]]){
 await journey.locator('#tabs button').nth(tab).click()
 assert.equal(await journey.locator('#filter').evaluate(e=>e.selectedIndex),index)
 assert.equal(await journey.locator('#tabs button').nth(tab).getAttribute('aria-pressed'),'true')
}
await journey.click('#dest [data-page="route"]')
await journey.waitForSelector('[data-view="route"]')
await journey.goBack()
await journey.waitForSelector('#grid')
assert.deepEqual(await journey.evaluate(()=>state.apps),['chat','music'])
await journey.click('#home')
await journey.waitForSelector('.hero')
await journey.click('[data-a=connect]')
assert.match(await journey.locator('[data-view=consent]').innerText(),/Discord/)
await journey.click('[data-a=allow]')
await journey.waitForFunction(()=>phase===2)
for(const stage of [3,4,6,0]){
 await journey.evaluate(i=>act('case'+i),stage)
 assert.deepEqual(await journey.locator('.companions bdi').allTextContents(),['Discord','Spotify'])
}
await journey.reload()
assert.equal(await journey.evaluate(()=>access),false)
await journey.evaluate(()=>{
 const s=FrameStore.load('Windows')
 s.apps.push('missing','cs2')
 s.game='removed'
 FrameStore.save('Windows',s,true,true)
})
await journey.goto(url+'?library&os=windows')
assert.deepEqual(await journey.evaluate(()=>[state.game,state.apps,state.unavailable]),[null,['chat','music'],true])
assert.equal(await journey.locator('html').getAttribute('dir'),'rtl')
assert.ok(await journey.locator('body.light').count())
// Do not infer consent or a companion launch from selections.
await journey.fill('#search','')
await journey.locator('#tabs button').first().click()
await journey.locator('.card').first().focus()
await journey.keyboard.press('ArrowDown')
assert.equal(await journey.evaluate(()=>document.activeElement.dataset.focus),await journey.evaluate(()=>matches[cols].id))
await journey.keyboard.press('Enter')
await journey.waitForSelector('dialog[open]')
await journey.keyboard.press('Escape')
await journey.waitForSelector('dialog',{state:'hidden'})
await journey.click('#home')
await journey.waitForSelector('.hero')
await journey.click('.top [data-a=more]')
await journey.click('[data-a=organize]')
await journey.waitForSelector('[data-view=games] #group')
await journey.keyboard.press('Escape')
await journey.keyboard.press('Escape')
await journey.click('.bar [data-a=region]')
await journey.click('[data-a=region1]')
await journey.waitForSelector('.hero')
assert.equal(await journey.evaluate(()=>FrameStore.load(platform).regions[nameIds.get(game)]),2)
await journey.click('.bar [data-a=region]')
await journey.click('[data-a=automaticCity]')
assert.equal(await journey.evaluate(()=>FrameStore.load(platform).regions[nameIds.get(game)]),0)
await journey.close()
console.log(JSON.stringify(results))
write('metrics.json',JSON.stringify(results,null,2))
await browser.close()
