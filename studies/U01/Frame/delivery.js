// Inject only a first-party HTTPS root and public verification key at build time.
const deliveryConfig=/*DELIVERY*/null
let demandArt=()=>{}
async function startDelivery({root:base,key}){
 const origin=new URL(base)
 if(origin.protocol!=='https:'||origin.href!==origin.origin+'/')throw Error('Invalid media origin')
 const publicKey=await crypto.subtle.importKey('jwk',key,{name:'ECDSA',namedCurve:'P-256'},false,['verify'])
 const decode=s=>Uint8Array.from(atob(s),x=>x.charCodeAt(0))
 const bucket=await caches.open('frame-media-v1')
 const pointer=base+'manifest.json'
 let current,active=new Map(),busy=false,expiry
 // Coalesce updates and preserve focus/selection during network refreshes.
 let queued=false
 function repaint(){
  if(queued)return
  queued=true
  requestAnimationFrame(()=>{
   queued=false
   const focused=document.activeElement,field=focused?.id
   const selection=field==='search'?[focused.selectionStart,focused.selectionEnd]:null
   const top=root.querySelector('.sheet')?.scrollTop
   draw()
   if(selection){
    const search=document.getElementById('search')
    search?.focus({preventScroll:true})
    search?.setSelectionRange(...selection)
   }
   const sheet=root.querySelector('.sheet')
   if(sheet&&top!==undefined)sheet.scrollTop=top
  })
 }
 const pending=new Set(),failed=new Set()
 async function readBounded(response,limit){
  if(!response?.ok||!response.body)throw Error('Unavailable')
  const reader=response.body.getReader(),chunks=[]
  let length=0
  while(true){
   const {done,value}=await reader.read()
   if(done)break
   length+=value.length
   if(length>limit){await reader.cancel();throw Error('Too large')}
   chunks.push(value)
  }
  return new Blob(chunks,{type:'image/webp'})
 }
 const request=url=>fetch(url,{credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',signal:AbortSignal.timeout(12000)})
 function remove(k){
  const entry=artwork.cache.get(k)
  if(entry)URL.revokeObjectURL(entry.url)
  artwork.cache.delete(k)
 }
 async function install(response,online){
  const raw=await (await readBounded(response,2000000)).text()
  const {body,signature}=JSON.parse(raw)
  if(!await crypto.subtle.verify({name:'ECDSA',hash:'SHA-256'},publicKey,decode(signature),new TextEncoder().encode(body)))throw Error('Signature')
  const manifest=JSON.parse(body),{version,entries,until}=manifest
  if(!Number.isSafeInteger(version)||version<1||!Number.isSafeInteger(until)||entries.length>7000)throw Error('Manifest')
  if(current&&version<=current.version)return
  if(until>Date.now()+86400000)throw Error('Excess lifetime')
  const next=new Map(),keep=new Set([pointer])
  for(const {id,slot,cache,variants} of entries){
   if(!/^[a-z0-9_-]+$/i.test(id)||!['background','portrait','landscape','icon','logo','cover','alternate'].includes(slot)||typeof cache!=='boolean'||variants.length!==2)throw Error('Invalid record')
   for(const v of variants)if(!/^[a-f0-9]{64}$/.test(v.sha)||!Number.isSafeInteger(v.size)||v.size<1||v.size>4000000)throw Error('Invalid object')
   if(!artwork.ids.has(id)||until<=Date.now())continue
   const k='managed/'+id+'/'+slot
   if(next.has(k))throw Error('Duplicate')
   const v=variants[innerWidth*devicePixelRatio>(slot==='background'?1280:540)?1:0]
   const url=base+'objects/'+v.sha
   next.set(k,{...v,cache,url,until})
   if(cache)keep.add(url)
  }
  if(online)await bucket.put(pointer,new Response(raw))
  current=manifest
  active=next
  failed.clear()
  for(const [k,item] of artwork.cache)if(k.startsWith('managed/')){
   if(item.sha!==active.get(k)?.sha)remove(k)
   else item.expires=until
  }
  clearTimeout(expiry)
  if(until>Date.now())expiry=setTimeout(()=>{
   for(const k of active.keys())remove(k)
   active.clear()
   repaint()
   purge(new Set([pointer])).catch(()=>{})
  },Math.min(until-Date.now(),86400000))
  repaint()
  await purge(keep)
 }
 async function purge(keep){
  for(const r of await bucket.keys())if(!keep.has(r.url))await bucket.delete(r)
 }
 async function load(k,item){
  const {url,sha,size,cache,until}=item
  const valid=()=>active.get(k)===item&&until>Date.now()
  for(const local of [true,false]){
   if(!valid())return
   if(local&&!cache)continue
   try{
    const blob=await readBounded(await (local?bucket.match(url):request(url)),size)
    const digest=await crypto.subtle.digest('SHA-256',await blob.arrayBuffer())
    if(blob.size!==size||Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,'0')).join('')!==sha)throw Error('Integrity')
    const bitmap=await createImageBitmap(blob)
    bitmap.close()
    if(!valid())return
    if(cache&&!local){
     await bucket.put(url,new Response(blob)).catch(()=>{})
     if(!valid()){await bucket.delete(url);return}
    }
    artwork.cache.set(k,{url:URL.createObjectURL(blob),expires:until,sha})
    return
   }catch{if(local)await bucket.delete(url)}
  }
  if(valid())failed.add(k)
 }
 demandArt=k=>{
  const item=active.get(k)
  if(!item||item.until<=Date.now()||pending.has(k)||failed.has(k)||pending.size>=4)return
  pending.add(k)
  load(k,item).catch(()=>failed.add(k)).finally(()=>{pending.delete(k);repaint()})
 }
 async function refresh(){
  if(busy)return
  busy=true
  try{await install(await request(pointer),true);failed.clear();repaint()}catch{}finally{busy=false}
 }
 try{await install(await bucket.match(pointer),false)}catch{}
 await refresh()
 addEventListener('online',refresh)
 setInterval(refresh,900000)
 return refresh
}
