import assert from 'node:assert/strict'
import {readFileSync as read, writeFileSync as write} from 'node:fs'
import {resolve} from 'node:path'
import {widgets,widgetURL} from './sources.mjs'

// Store-confirmed redirects, scoped to offer display. Registry identity is unchanged.
const unavailable=new Set(['252950','271590','9050','2252570','562810','291480'])
const offers=new Map([['115300','42680'],['476620','476600'],['34330','201270']])
export const offerId=app=>offers.get(app)||app
export const panels=widgets.map(item=>({...item,app:offerId(item.app)}))
assert.equal(new Set(panels.map(x=>x.app)).size,widgets.length)
// A measured public display is distinct from a standalone asset grant.
export async function confirmed(browser){
 const prior=JSON.parse(read('widget-review.json'))
 assert.equal(prior.revision,'628fed3947aba68bd60e48591684afeb8fd2f317')
 assert.equal(prior.observations.length,widgets.length)
 const byApp=new Map(prior.observations.map(o=>[o.app,o]))
 for(const {app,id} of widgets){
  const item=byApp.get(app)
  assert.equal(item?.id,id)
  assert.equal(item.url,widgetURL(app))
 }
 const checked=new Set(prior.observations.filter(o=>o.result==='visible capsule').map(o=>o.app))
 assert.equal(checked.size,403)
 for(const app of unavailable)assert.equal(byApp.get(app)?.result,'unconfirmed')
 const page=await browser.newPage({viewport:{width:1440,height:940},reducedMotion:'reduce'})
 const evidence=[]
 try{
  let limited=false
  page.on('response',r=>{if([403,429].includes(r.status())&&r.request().resourceType()==='document')limited=true})
  await page.goto('file://'+resolve('out/Frame.html')+'?os=windows')
  await page.evaluate(()=>ready)
  await page.locator('[data-a=games]:visible').first().click()
  // Render the library and opt in for a single title at a time.
  for(const {id,name,app} of panels.filter(x=>!unavailable.has(x.app)&&(!checked.has(x.app)||x.app==='730'))){
   if(limited)break
   await page.fill('#search',name)
   await page.locator('article').filter({has:page.getByText(name,{exact:true})}).first().locator('.cover').click({timeout:3000})
   await page.locator('[data-a=showStore]').click({timeout:3000})
   const panel=page.locator('.steamSlot iframe')
   assert.equal(await panel.getAttribute('src'),widgetURL(app))
   await panel.scrollIntoViewIfNeeded()
   let status='no matching capsule decoded'
   try{
    const img=panel.contentFrame().locator('img[src*="/apps/'+app+'/"]').first()
    await img.waitFor({state:'visible',timeout:8500})
    const ok=await img.evaluate(async el=>{
     await el.decode()
     return /(^|\.)(steamstatic\.com|steampowered\.com|steamcontent\.com)$/.test(new URL(el.currentSrc).hostname)&&el.naturalWidth>=100&&el.naturalHeight>=40
    },null,{timeout:3500})
    if(ok){checked.add(app);status='visible capsule'}
   }catch{ /* Keep the fallback and record the missing proof. */ }
   evidence.push({id,app,status})
   await page.locator('.sheet [data-a=back]').click({timeout:4000})
  }
 }finally{await page.close()}
 write('out/online.json',JSON.stringify({revision:process.env.GITHUB_SHA,priorRun:'52254004829',evidence,displayed:checked.size},null,2))
 return checked
}
