import './private-frame.mjs'
import {chromium} from 'playwright'
import {readFileSync as read,writeFileSync as write,mkdirSync} from 'node:fs'
import {pathToFileURL} from 'node:url'
import {execFileSync} from 'node:child_process'
import {createHash} from 'node:crypto'
import assert from 'node:assert/strict'
const rows=JSON.parse(read('../../../control/registry/directory.json')).map(r=>({name:r.Name,alias:[r.Persian,r.Alias],id:r.Game,cat:0,Windows:!!r.Windows,Android:!!r.Android}))
rows.push({name:'Discord',alias:['دیسکورد'],cat:3,id:'chat',Windows:true,Android:true})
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
 await page.waitForSelector('#grid article')
 assert.deepEqual(errors,[])
 await page.close()
}
console.log(JSON.stringify(results))
write('metrics.json',JSON.stringify(results,null,2))
await browser.close()
