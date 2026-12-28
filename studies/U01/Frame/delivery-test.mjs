import {fromRelease} from './bundle.mjs'
import {upload,approve,publish} from './operator.mjs'
import {generateKeyPairSync} from 'node:crypto'
import {mkdtempSync,readFileSync,writeFileSync} from 'node:fs'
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
 assert.equal(fromRelease(root,release.publicKey).length,0)
 // Exercise private file handoff separately from API tests.
 const file=(name,bytes)=>{
  const path=dir+'/'+name
  writeFileSync(path,bytes,{mode:0o600})
  return path
 }
 const invoke=job=>execFileSync(process.execPath,['artwork-cli.mjs',file('job',JSON.stringify(job))])
 const priv=(name,pair)=>file(name,pair.privateKey.export({format:'pem',type:'pkcs8'}))
 const pub=(name,pair)=>file(name,pair.publicKey.export({format:'pem',type:'spki'}))
 const operator=pub('operator.pub',op),reviewer=pub('reviewer.pub',review)
 const pending=dir+'/pending',approved=dir+'/approved'
 invoke({action:'upload',privateKey:priv('op',op),input:file('blank.png',pixel),grant:file('grant',JSON.stringify(grant)),staging:dir,output:pending})
 invoke({action:'approve',privateKey:priv('review',review),operator,draft:pending,output:approved})
 invoke({action:'publish',privateKey:priv('release',release),operator,reviewer,approvals:[approved],version:1,until,staging:dir,origin:dir+'/preview'})
 assert.equal(JSON.parse(readFileSync(dir+'/preview/manifest.json')).body,first.body)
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
 await page.evaluate(async()=>{
  const cache=await caches.open('frame-media-v1')
  const target=(await cache.keys()).find(x=>x.url.includes('/objects/'))
  await cache.put(target,new Response('damaged cache'))
 })
 await open()
 await show()
 assert.equal(hits,2)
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
 issue([approve(stage({...grant,bundle:true}),op.publicKey,review.privateKey)],5)
 assert.equal(fromRelease(root,release.publicKey).length,1)
 assert.throws(()=>fromRelease(root,op.publicKey))
 await page.close()
 console.log('Operator approvals, offline recovery, delta, integrity, cache denial and withdrawal passed')
}
