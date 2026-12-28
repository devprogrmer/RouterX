import assert from 'node:assert/strict'
import {readFileSync as read} from 'node:fs'
for(const os of ['Windows','Android']){
 const html=read('out/'+os+'Local.html','utf8')
 assert.ok(html.includes('creativecommons.org/licenses/'),'Missing offline artwork package and credit for '+os)
}
if(process.argv.includes('--static'))process.exit(0)
import {chromium} from 'playwright'
import {pathToFileURL} from 'node:url'
import {writeFileSync as write} from 'node:fs'
import {createHash} from 'node:crypto'
import {sources} from './sources.mjs'
const stats={revision:process.env.GITHUB_SHA}
for(const os of ['Windows','Android']){
 const info=JSON.parse(read('out/'+os+'-package.json'))
 const file='out/'+os+'Local.html'
 const raw=read(file,'utf8')
 assert.equal(createHash('sha256').update(raw).digest('hex'),info.htmlSHA256)
 const url=pathToFileURL(file).href
 const metrics=stats[os]={...info,samples:[]}
 const phone=os==='Android'
 for(let trial=0;trial<3;trial++){
  const browser=await chromium.launch()
  try{
   const context=await browser.newContext({offline:true,viewport:phone?{width:412,height:915}:{width:1440,height:940}})
   const p=await context.newPage()
   p.setDefaultTimeout(7500)
   const errors=[],requests=[]
   p.on('pageerror',err=>errors.push(err.message))
   p.on('request',req=>{if(/^https?:/.test(req.url()))requests.push(req.url())})
   const cdp=await context.newCDPSession(p)
   const measure=async()=>p.evaluate(async()=>{
    await ready
    const entries=[...artwork.cache.values()]
    const hero=artwork.get(game,'background')
    const img=new Image()
    img.src=hero
    await img.decode()
    return {visible:document.body.style.getPropertyValue('--scene').includes(hero)&&hero.length>0,entries:entries.length,
      width:img.naturalWidth,format:hero.split(';')[0],ms:performance.now()}
   })
   await p.goto(url)
   const cold=await measure()
   assert.ok(cold.visible&&cold.width>=1280)
   assert.equal(cold.entries,info.images.length)
   const memory=await cdp.send('Runtime.getHeapUsage')
   const decodedRGBA=await p.evaluate(async()=>{
    let n=0
    for(const entry of artwork.cache.values()){
     const img=new Image();img.src=entry.url;await img.decode()
     n+=img.naturalWidth*img.naturalHeight*4
    }
    return n
   })
   await p.reload()
   const restart=await measure()
   assert.ok(restart.visible)
   metrics.samples.push({cold,restart,heapBytes:memory.usedSize,decodedRGBAEstimate:decodedRGBA})
   if(!trial){
    // Exercise both codecs even when the browser normally prefers AVIF.
    metrics.renders=await p.evaluate(async()=>{
     const results=[]
     const canvas=document.createElement('canvas')
     canvas.width=canvas.height=64
     const ctx=canvas.getContext('2d',{willReadFrequently:true})
     for(const item of approvedAssets){
      for(const variant of [item,item.avif].filter(Boolean)){
       const {bytes,format,sha256}=variant
       const binary=Uint8Array.from(atob(bytes),c=>c.charCodeAt(0))
       const digest=await crypto.subtle.digest('SHA-256',binary)
       if(Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,'0')).join('')!==sha256)throw Error('Incorrect image hash')
       const image=new Image()
       image.src='data:image/'+format+';base64,'+bytes
       await image.decode()
       ctx.clearRect(0,0,64,64)
       ctx.drawImage(image,0,0,64,64)
       const pixels=ctx.getImageData(0,0,64,64).data
       if(!pixels.some((v,i)=>i%4===3&&v))throw Error('Empty image '+item.id)
       results.push({id:item.id,slot:item.slot,format,sha256,width:image.naturalWidth,height:image.naturalHeight})
      }
     }
     return results
    })
    assert.deepEqual(metrics.renders.map(r=>r.sha256),info.images.flatMap(r=>[r.sha256,r.avif].filter(Boolean)))

    const snap=key=>p.screenshot({path:'out/'+os+'-offline-'+key+'.jpg',quality:90,animations:'disabled'})
    await snap('home')
    await p.evaluate(()=>go('games'))
    const cards=await p.locator('article .cover.photo img:not(.deviceIcon)').evaluateAll(async images=>{
     for(const image of images){await image.decode();if(!image.naturalWidth)throw Error('Missing card')}
     return images.length
    })
    assert.equal(cards,info.titles)
    await p.waitForTimeout(150)
    await snap('library')
    for(const id of new Set(info.images.map(x=>x.id))){
     const name=sources.find(x=>x.id===id).name
     await p.fill('#search',name)
     await p.locator('article[aria-label="'+name+'"] .cover').click()
     const expected=info.images.filter(x=>x.id===id)
     const shown=await p.evaluate(async()=>{
      const images=[...document.querySelectorAll('.gameMedia img')]
      for(const img of images){img.loading='eager';await img.decode()}
      return images.map(i=>i.dataset.slot)
     })
     assert.deepEqual(shown.sort(),expected.map(i=>i.slot).sort())
     if(shown.includes('background'))assert.ok(await p.evaluate(()=>document.body.style.getPropertyValue('--scene').includes(artwork.get(chosen,'background'))))
     if(id==='cossacks-3'){
      assert.ok(await p.locator('.sheet pre').textContent().then(s=>/GNU Free Documentation License/i.test(s)))
      assert.ok(info.images.filter(r=>r.id===id).every(r=>r.credit.digest===r.sha256))
     }
     await snap(id)
     for(const {slot} of expected.filter(r=>r.slot.startsWith('extra-'))){
      const img=p.locator('.gameMedia img[data-slot="'+slot+'"]')
      await img.scrollIntoViewIfNeeded()
      await img.screenshot({path:'out/'+os+'-offline-'+id+'-'+slot+'.jpg',quality:90,animations:'disabled'})
     }
     await p.evaluate(()=>go('games'))
    }
    await p.evaluate(()=>{
     const item=approvedAssets.find(x=>x.slot==='background')
     window.fixture=item
     artwork.cache.clear()
     artwork.revisions.clear()
     item.avif.bytes='broken'
    })
    await p.evaluate(()=>loadArtwork())
    assert.ok(await p.evaluate(()=>artwork.get(game,'background').startsWith('data:image/webp;')))
    await p.evaluate(()=>{
     artwork.cache.clear()
     artwork.revisions.clear()
     const item=window.fixture
     item.bytes='broken'
     if(item.avif)item.avif.bytes='broken'
    })
    await p.evaluate(()=>loadArtwork())
    assert.equal(await p.evaluate(()=>artwork.get(game,'background')),'')
    await p.evaluate(()=>{approvedAssets.length=0;artwork.cache.clear();return loadArtwork()})
    assert.equal(await p.evaluate(()=>artwork.cache.size),0)
    await p.reload()
    assert.ok((await measure()).visible)
   }
   assert.deepEqual(errors,[])
   assert.deepEqual(requests,[])
  }finally{await browser.close()}
 }
 console.log(os,metrics.samples)
}
write('out/offline.json',JSON.stringify(stats,null,2))
