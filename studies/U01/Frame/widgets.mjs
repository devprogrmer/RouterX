// Measure only whether a title image rendered in the official unmodified embed.
// No accounts, clicks, asset extraction, image capture or rehosting.
import {chromium} from 'playwright'
import {widgets,widgetURL} from './sources.mjs'
import {writeFileSync} from 'node:fs'
const browser=await chromium.launch()
const context=await browser.newContext({serviceWorkers:'block'})
let stop=false
context.on('response',response=>{
 if(response.request().resourceType()==='document'&&[403,429].includes(response.status()))stop=true
})
const observations=[]
let misses=0
try{
 for(const {app,id} of widgets){
  const url=widgetURL(app)
  let result='not checked after provider limit'
  if(!stop){
   const page=await context.newPage()
   try{
    await page.setContent('<iframe width="646" height="190" referrerpolicy="no-referrer" src="'+url+'"></iframe>',{timeout:10000,waitUntil:'domcontentloaded'})
    const frame=page.frameLocator('iframe')
    const img=frame.locator('img[src*="/apps/'+app+'/"]').first()
    await img.waitFor({state:'visible',timeout:6500})
    const ok=await img.evaluate(async el=>{
     await el.decode()
     const host=new URL(el.currentSrc).hostname
     return /(^|\.)(steamstatic\.com|steampowered\.com|steamcontent\.com)$/.test(host)&&el.naturalWidth>=100&&el.naturalHeight>=40
    },null,{timeout:3500})
    result=ok?'visible capsule':'unconfirmed'
   }catch{result='unconfirmed'}
   finally{await page.close()}
   misses=result==='visible capsule'?0:misses+1
   if(misses>=8)stop=true
   await new Promise(resolve=>setTimeout(resolve,750))
  }
  observations.push({id,app,url,result})
 }
}finally{await browser.close()}
const displayed=observations.filter(o=>o.result==='visible capsule').length
writeFileSync('widget-results.json',JSON.stringify({revision:process.env.GITHUB_SHA,displayed,observations},null,2))
console.log('Steam web embeds with visible capsule',displayed,'of',widgets.length)
if(!displayed)process.exitCode=1
