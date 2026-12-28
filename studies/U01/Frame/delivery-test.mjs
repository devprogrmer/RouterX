import {upload,approve,publish} from './operator.mjs'
import {generateKeyPairSync} from 'node:crypto'
import {mkdtempSync,readFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {execFileSync} from 'node:child_process'
import assert from 'node:assert/strict'
export async function exercise(browser){
 const pair=()=>generateKeyPairSync('ec',{namedCurve:'prime256v1'})
 const op=pair(),review=pair(),release=pair()
 const dir=mkdtempSync(tmpdir()+'/frame-'),root=dir+'/cdn'
 const until=Date.now()+3600000
 const grant={id:'factorio',slot:'logo',until,reference:'fixture',branding:true,worldwide:true,commercial:true,nativeDisplay:true,redistribute:true,resize:true,noCreditRequired:true,cache:true}
 // Transparent pixel for transport only. Never written to the review bundle or captured.
 const pixel=execFileSync('convert',['-size','2x2','xc:none','png:-'])
 const stage=g=>upload(pixel,g,dir,op.privateKey)
 for(const flag of ['commercial','nativeDisplay','redistribute','resize','branding'])assert.throws(()=>stage({...grant,[flag]:false}))
 const draft=stage(grant)
 assert.throws(()=>approve(draft,op.publicKey,op.privateKey))
 const record=approve(draft,op.publicKey,review.privateKey)
 const issue=(records,version)=>publish(records,version,until,dir,root,op.publicKey,review.publicKey,release.privateKey)
 assert.throws(()=>issue([{...record,reviewer:draft.operator}],1))
 const first=issue([record],1)
 assert.throws(()=>issue([record],1))
 const page=await browser.newPage()
 let manifest=first,hits=0,broken=false
 const config={root:'https://assets.invalid/',key:release.publicKey.export({format:'jwk'})}
 await page.route('https://assets.invalid/**',route=>{
  const path=new URL(route.request().url()).pathname
  if(path==='/')return route.fulfill({contentType:'text/html',body:readFileSync('out/Frame.html')})
  if(path==='/manifest.json')return manifest?route.fulfill({json:manifest}):route.abort()
  if(!/^\/objects\/[a-f0-9]{64}$/.test(path))return route.abort()
  hits++
  return route.fulfill({body:broken?Buffer.from('bad'):readFileSync(root+path)})
 })
 const open=async()=>{
  await page.goto(config.root+'?os=windows')
  await page.evaluate(async config=>{await ready;window.syncArt=await startDelivery(config)},config)
 }
 const show=()=>page.waitForFunction(()=>artwork.get('Factorio','logo').startsWith('blob:'),null,{timeout:4000})
 const absent=()=>page.evaluate(()=>!artwork.get('Factorio','logo'))
 await open()
 await show()
 assert.equal(hits,1)
 manifest=null
 await open()
 await show()
 assert.equal(hits,1)
 manifest=issue([record],2)
 await page.evaluate(()=>syncArt())
 await show()
 assert.equal(hits,1)
 manifest={...first,body:'{}'}
 await page.evaluate(()=>syncArt())
 await show()
 manifest=issue([],3)
 await page.evaluate(()=>syncArt())
 assert.ok(await absent())
 manifest=first
 await page.evaluate(()=>syncArt())
 assert.ok(await absent())
 manifest=issue([approve(stage({...grant,cache:false}),op.publicKey,review.privateKey)],4)
 broken=true
 await page.evaluate(()=>syncArt())
 await page.waitForTimeout(300)
 assert.ok(await absent())
 broken=false
 await page.evaluate(()=>syncArt())
 await show()
 assert.equal(await page.evaluate(async()=> (await (await caches.open('frame-media-v1')).keys()).length),1)
 await page.close()
 console.log('Operator approvals, offline recovery, delta, integrity, cache denial and withdrawal passed')
}
